package feature_test

import (
	"context"
	"strconv"
	"testing"
	"time"

	"go.laravel.com/db"

	"app/models"
	"app/servicios"
	"app/support/net"
	"app/tests"
)

// conClienteDeVisita es un cliente activo de esa ruta que se visita ese día.
func conClienteDeVisita(t *testing.T, ctx context.Context, nombre, dia string, ruta int64, activo bool) models.Cliente {
	t.Helper()
	c := models.Cliente{Documento: nombre, TipoDoc: "DNI", Nombre: nombre, Activo: activo, DiaVisita: &dia, RutaId: &ruta,
		FechaCreacion: net.Ahora()}
	crear(t, ctx, &c)
	return c
}

func conRutaACargo(t *testing.T, ctx context.Context, usuario, ruta int64) {
	t.Helper()
	if _, err := db.Exec(ctx, "insert into UsuarioRutas (UsuarioId, RutaId) values (?, ?)", usuario, ruta); err != nil {
		t.Fatal(err)
	}
}

// conPedidoDelDia es un pedido tomado a esa hora UTC, con sus líneas (cantidad, precio, anulada).
func conPedidoDelDia(t *testing.T, ctx context.Context, numero string, cliente int64, fecha time.Time, estado string,
	producto int64, lineas ...[3]string) models.Pedido {
	t.Helper()
	p := models.Pedido{Numero: numero, ClienteId: cliente, Fecha: net.Fecha{Time: fecha}, Estado: estado,
		CondicionPago: "CONTADO", FechaCreacion: net.Ahora()}
	crear(t, ctx, &p)
	for _, l := range lineas {
		d := models.PedidoDetalle{PedidoId: p.ID, ProductoId: producto, CantidadPresentacion: net.D(l[0]), Cantidad: net.D(l[0]),
			PrecioUnitario: net.D(l[1]), PrecioPresentacion: net.D(l[1]), Anulado: l[2] == "anulada"}
		crear(t, ctx, &d)
	}
	return p
}

func TestVisitasDelDiaConLoAtendidoComoDotNet(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	admin := token(t, conUsuario(t, ctx, "Administrador"))
	norte, sur := conRuta(t, ctx, "Norte"), conRuta(t, ctx, "Sur")
	vendedora := conUsuario(t, ctx, "Vendedora")
	conRutaACargo(t, ctx, vendedora.ID, norte.ID)
	producto := conProductoConStock(t, ctx, "P1", conUnidad(t, ctx, "KG", "Kilo", true)).ID

	ana := conClienteDeVisita(t, ctx, "Ana", "LUNES", norte.ID, true)
	beto := conClienteDeVisita(t, ctx, "Beto", "LUNES", sur.ID, true)
	conClienteDeVisita(t, ctx, "Carla", "MARTES", norte.ID, true)
	conClienteDeVisita(t, ctx, "Dora", "LUNES", norte.ID, false)

	// El lunes 7 a las 10 p. m. de Perú ya es martes en UTC: igual cuenta para el lunes. La línea anulada no suma.
	pedido := conPedidoDelDia(t, ctx, "PD-1", ana.ID, time.Date(2026, 12, 8, 3, 0, 0, 0, time.UTC), servicios.PedidoConfirmado,
		producto, [3]string{"2", "10.5", ""}, [3]string{"1", "100", "anulada"})
	// Uno anulado no la da por atendida.
	conPedidoDelDia(t, ctx, "PD-2", beto.ID, time.Date(2026, 12, 7, 15, 0, 0, 0, time.UTC), servicios.PedidoAnulado, producto,
		[3]string{"1", "5", ""})

	client.WithToken(admin).Get("/api/visita?desde=2026-12-07").AssertOK().AssertJSONCount("", 2).
		AssertJSONPath("0.cliente", "Beto").AssertJSONPath("0.atendido", false).AssertJSONPath("0.fecha", "2026-12-07T00:00:00").
		AssertJSONPath("1.cliente", "Ana").AssertJSONPath("1.atendido", true).AssertJSONPath("1.pedidoId", pedido.ID).
		AssertJSONPath("1.pedidoNumero", "PD-1").AssertJSONPath("1.total", 21).AssertJSONPath("1.dia", "LUNES").
		AssertJSONPath("1.ruta", "Norte").AssertJSONPath("1.vendedor", "Vendedora")
	client.WithToken(admin).Get("/api/visita/resumen?desde=2026-12-07").AssertOK().
		AssertJSONPath("programadas", 2).AssertJSONPath("atendidas", 1).AssertJSONPath("pendientes", 1).AssertJSONPath("total", 21)

	// Con día, los de ese día en la semana de desde; SEMANA, la semana entera.
	client.WithToken(admin).Get("/api/visita?dia=martes&desde=2026-12-10").AssertOK().AssertJSONCount("", 1).
		AssertJSONPath("0.cliente", "Carla").AssertJSONPath("0.fecha", "2026-12-08T00:00:00")
	client.WithToken(admin).Get("/api/visita?dia=SEMANA&desde=2026-12-10").AssertOK().AssertJSONCount("", 3)
	client.WithToken(admin).Get("/api/visita?desde=2026-12-07T10:00:00Z").AssertOK().
		AssertJSONPath("0.fecha", "2026-12-07T00:00:00Z")
	client.WithToken(admin).Get("/api/visita?rutaId="+strconv.FormatInt(norte.ID, 10)+"&desde=2026-12-07").AssertOK().AssertJSONCount("", 1)
	client.WithToken(admin).Get("/api/visita?vendedorId="+strconv.FormatInt(vendedora.ID, 10)+"&desde=2026-12-07").AssertOK().
		AssertJSONCount("", 1).AssertJSONPath("0.cliente", "Ana")

	client.WithToken(admin).Get("/api/visita?dia=feriado").AssertStatus(400).
		AssertJSONPath("message", "El día de visita no es válido.")
	client.WithToken(admin).Get("/api/visita?desde=abc").AssertStatus(400).
		AssertJSONPath("errors.desde.0", "The value 'abc' is not valid.")
	client.WithToken(admin).Get("/api/visita/rutas").AssertOK().AssertJSONCount("", 2).AssertJSONPath("0.nombre", "Norte")
}

func TestCadaQuienVeLasVisitasDeSusRutas(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	norte, sur := conRuta(t, ctx, "Norte"), conRuta(t, ctx, "Sur")
	vendedor := conUsuario(t, ctx, "Vendedor", [2]string{"dms.visitas", "ver"})
	conRutaACargo(t, ctx, vendedor.ID, norte.ID)
	sinRutas := conUsuario(t, ctx, "Cobrador", [2]string{"dms.visitas", "ver"})
	sinPermiso := conUsuario(t, ctx, "Almacenero")
	conClienteDeVisita(t, ctx, "Ana", "LUNES", norte.ID, true)
	conClienteDeVisita(t, ctx, "Beto", "LUNES", sur.ID, true)

	client.WithToken(token(t, vendedor)).Get("/api/visita?desde=2026-12-07").AssertOK().AssertJSONCount("", 1).
		AssertJSONPath("0.cliente", "Ana").AssertJSONPath("0.riesgo", nil)
	client.WithToken(token(t, vendedor)).Get("/api/visita/rutas").AssertOK().AssertJSONCount("", 1).
		AssertJSONPath("0.id", norte.ID)
	client.WithToken(token(t, sinRutas)).Get("/api/visita?desde=2026-12-07").AssertOK().AssertJSONCount("", 0)
	client.WithToken(token(t, sinRutas)).Get("/api/visita/rutas").AssertOK().AssertJSONCount("", 0)
	client.WithToken(token(t, sinPermiso)).Get("/api/visita").AssertStatus(403).
		AssertJSONPath("submodulo", "dms.visitas").AssertJSONPath("accion", "ver")
	client.WithToken(token(t, sinPermiso)).Get("/api/visita/dias").AssertOK().AssertJSONCount("", 7).
		AssertJSONPath("2", "MIERCOLES")
}
