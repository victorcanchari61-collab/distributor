package feature_test

import (
	"context"
	"strconv"
	"strings"
	"testing"
	"time"

	"go.laravel.com/db"

	"app/models"
	"app/servicios"
	"app/support/net"
	"app/tests"
)

// conMotivosDeTraslado siembra, además de los del sistema, los de transferencia y préstamo.
func conMotivosDeTraslado(t *testing.T, ctx context.Context) {
	t.Helper()
	conMotivosDelSistema(t, ctx)
	for _, m := range []struct {
		id           int64
		codigo, tipo string
	}{{7, "TRANSF_SALIDA", "SALIDA"}, {8, "TRANSF_INGRESO", "ENTRADA"}, {14, "PRESTAMO_DADO", "SALIDA"},
		{15, "DEV_PRESTAMO_DADO", "ENTRADA"}, {16, "PRESTAMO_RECIBIDO", "ENTRADA"}, {17, "DEV_PRESTAMO_RECIBIDO", "SALIDA"}} {
		if _, err := db.Exec(ctx, `insert into MotivosMovimiento (Id, Codigo, Nombre, Tipo, DelSistema, PideCosto, Activo, FechaCreacion)
			values (?, ?, ?, ?, 1, 0, 1, utc_timestamp(6))`, m.id, m.codigo, m.codigo, m.tipo); err != nil {
			t.Fatal(err)
		}
	}
}

func stockEn(t *testing.T, ctx context.Context, productoID, almacenID int64) string {
	t.Helper()
	s, err := db.SelectOne[net.Decimal](ctx, `select coalesce(sum(CantidadDisponible), 0) from CapasCosto
		where ProductoId = ? and AlmacenId = ?`, productoID, almacenID)
	if err != nil {
		t.Fatal(err)
	}
	return sinCeros(s)
}

type prestamoPrueba struct {
	ID      int64       `json:"id"`
	Numero  string      `json:"numero"`
	Estado  string      `json:"estado"`
	Total   net.Decimal `json:"total"`
	Detalle []struct {
		ID               int64       `json:"id"`
		CantidadDevuelta net.Decimal `json:"cantidadDevuelta"`
	} `json:"detalle"`
	Devoluciones []struct {
		ID     int64  `json:"id"`
		Numero string `json:"numero"`
	} `json:"devoluciones"`
}

func TestTransferenciaLlevaLasCapasConSuCostoYSeAnula(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	admin := token(t, conUsuario(t, ctx, "Administrador"))
	conMotivosDeTraslado(t, ctx)
	origen, destino := conAlmacen(t, ctx, "A1"), conAlmacen(t, ctx, "A2")
	p := conProductoConStock(t, ctx, "PT", conUnidad(t, ctx, "KG", "Kilo", true))
	ahora := time.Now().UTC()
	carga := models.DocumentoInventario{Tipo: servicios.InvAjuste, AlmacenId: origen, MotivoId: servicios.InvMotivoCargaInicial,
		Fecha: net.Fecha{Time: ahora.AddDate(0, 0, -2)}}
	conEntrada(t, ctx, &carga, p.ID, "10", "2", ahora.AddDate(0, 0, -2), nil)
	conEntrada(t, ctx, &carga, p.ID, "10", "3", ahora.AddDate(0, 0, -1), nil)

	client.WithToken(admin).PostJSON("/api/inventario/transferencias", map[string]any{"almacenOrigenId": origen,
		"almacenDestinoId": origen, "detalle": []any{map[string]any{"cantidad": 0}}}).
		AssertStatus(400).AssertJSONPath("errors", []string{"El origen y el destino no pueden ser el mismo almacén",
		"Elige el producto", "La cantidad debe ser mayor que cero"})

	// Se lleva lo más antiguo primero y cada capa llega al destino con su propio costo.
	transferencia := client.WithToken(admin).PostJSON("/api/inventario/transferencias", map[string]any{"almacenOrigenId": origen,
		"almacenDestinoId": destino, "detalle": []any{map[string]any{"productoId": p.ID, "cantidad": 15}}}).
		AssertOK().AssertJSONPath("numero", "TR-0001").AssertJSONPath("tipo", "TRANSFERENCIA").JSON[documentoPrueba]()
	capas, err := db.Select[net.Decimal](ctx, "select CostoUnitario from CapasCosto where AlmacenId = ? order by Id", destino)
	if err != nil {
		t.Fatal(err)
	}
	if len(capas) != 2 || sinCeros(capas[0]) != "2" || sinCeros(capas[1]) != "3" {
		t.Errorf("costos de las capas en destino: %v", capas)
	}
	if stockEn(t, ctx, p.ID, origen) != "5" || stockEn(t, ctx, p.ID, destino) != "15" {
		t.Errorf("stock tras transferir: %s / %s", stockEn(t, ctx, p.ID, origen), stockEn(t, ctx, p.ID, destino))
	}
	client.WithToken(admin).GetJSON("/api/inventario/transferencias/"+strconv.FormatInt(transferencia.ID, 10)).
		AssertOK().AssertJSONPath("numero", "TR-0001")

	if _, err := servicios.InventarioAnularDocumento(ctx, transferencia.ID, nil); err != nil {
		t.Fatal(err)
	}
	if stockEn(t, ctx, p.ID, origen) != "20" || stockEn(t, ctx, p.ID, destino) != "0" {
		t.Errorf("stock tras anular: %s / %s", stockEn(t, ctx, p.ID, origen), stockEn(t, ctx, p.ID, destino))
	}
	if _, err := servicios.InventarioAnularDocumento(ctx, transferencia.ID, nil); err == nil || err.Error() != "El documento ya está anulado" {
		t.Errorf("segunda anulación: %v", err)
	}
}

func TestPrestamoDadoSeDevuelveYSoloSeAnulaSinDevoluciones(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	admin := token(t, conUsuario(t, ctx, "Administrador"))
	conMotivosDeTraslado(t, ctx)
	almacen := conAlmacen(t, ctx, "A1")
	p := conProductoConStock(t, ctx, "PD", conUnidad(t, ctx, "KG", "Kilo", true))
	carga := models.DocumentoInventario{Tipo: servicios.InvAjuste, AlmacenId: almacen, MotivoId: servicios.InvMotivoCargaInicial,
		Fecha: net.Ahora()}
	conEntrada(t, ctx, &carga, p.ID, "10", "2", time.Now().UTC().AddDate(0, 0, -1), nil)

	client.WithToken(admin).PostJSON("/api/inventario/prestamos", map[string]any{"tipo": "otro", "contraparte": "  ",
		"detalle": []any{}}).AssertStatus(400).AssertJSONPath("errors", []string{"El tipo debe ser DADO o RECIBIDO",
		"Indica a quién le prestas o quién te presta", "Elige el almacén", "Agrega al menos un producto"})

	prestamo := client.WithToken(admin).PostJSON("/api/inventario/prestamos", map[string]any{"tipo": "DADO",
		"contraparte": " Vecino ", "almacenId": almacen, "detalle": []any{map[string]any{"productoId": p.ID, "cantidad": 4}}}).
		AssertOK().AssertJSONPath("numero", "PR-0001").AssertJSONPath("contraparte", "Vecino").
		AssertJSONPath("estado", "PENDIENTE").JSON[prestamoPrueba]()
	igual(t, "total del préstamo", prestamo.Total, "8")
	if stockEn(t, ctx, p.ID, almacen) != "6" {
		t.Errorf("stock tras prestar: %s", stockEn(t, ctx, p.ID, almacen))
	}

	ruta := "/api/inventario/prestamos/" + strconv.FormatInt(prestamo.ID, 10)
	linea := prestamo.Detalle[0].ID
	client.WithToken(admin).PostJSON(ruta+"/devolucion", map[string]any{"almacenId": almacen,
		"detalle": []any{map[string]any{"prestamoDetalleId": linea, "cantidad": 5}}}).
		AssertStatus(400).AssertJSONPath("message", "'Producto PD': quedan 4.0000 KG por devolver, no se puede devolver más que eso.")
	devuelto := client.WithToken(admin).PostJSON(ruta+"/devolucion", map[string]any{"almacenId": almacen,
		"detalle": []any{map[string]any{"prestamoDetalleId": linea, "cantidad": 1}}}).
		AssertOK().AssertJSONPath("estado", "PENDIENTE").JSON[prestamoPrueba]()
	if len(devuelto.Devoluciones) != 1 || devuelto.Devoluciones[0].Numero != "DP-0001" || stockEn(t, ctx, p.ID, almacen) != "7" {
		t.Fatalf("devolución: %+v, stock %s", devuelto.Devoluciones, stockEn(t, ctx, p.ID, almacen))
	}

	client.WithToken(admin).Patch(ruta+"/anular", nil).AssertStatus(400).AssertJSONPath("message",
		"No se puede anular: ya hay una devolución registrada sobre este préstamo. Anula primero esa devolución.")
	client.WithToken(admin).Patch("/api/inventario/prestamos/devoluciones/"+strconv.FormatInt(devuelto.Devoluciones[0].ID, 10)+"/anular", nil).
		AssertOK().AssertJSONPath("tipo", "ANULACION")
	if stockEn(t, ctx, p.ID, almacen) != "6" {
		t.Errorf("stock tras anular la devolución: %s", stockEn(t, ctx, p.ID, almacen))
	}
	client.WithToken(admin).Patch(ruta+"/anular", nil).AssertOK().AssertJSONPath("estado", "ANULADO")
	if stockEn(t, ctx, p.ID, almacen) != "10" {
		t.Errorf("stock tras anular el préstamo: %s", stockEn(t, ctx, p.ID, almacen))
	}
	client.WithToken(admin).Patch(ruta+"/anular", nil).AssertStatus(400).AssertJSONPath("message", "Este préstamo ya está anulado.")
}

func TestPrestamoRecibidoSeDevuelveDeSuPropiaCapa(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	admin := token(t, conUsuario(t, ctx, "Administrador"))
	sinPermiso := token(t, conUsuario(t, ctx, "Vendedor"))
	conMotivosDeTraslado(t, ctx)
	almacen := conAlmacen(t, ctx, "A1")
	p := conProductoConStock(t, ctx, "PR", conUnidad(t, ctx, "KG", "Kilo", true))

	client.WithToken(sinPermiso).GetJSON("/api/inventario/prestamos").AssertStatus(403)
	prestamo := client.WithToken(admin).PostJSON("/api/inventario/prestamos", map[string]any{"tipo": "RECIBIDO",
		"contraparte": "Proveedor", "almacenId": almacen, "detalle": []any{map[string]any{"productoId": p.ID, "cantidad": 4,
			"costoPresentacion": 2.5}}}).AssertOK().JSON[prestamoPrueba]()
	igual(t, "total del préstamo", prestamo.Total, "10")
	if stockEn(t, ctx, p.ID, almacen) != "4" {
		t.Errorf("stock tras recibir: %s", stockEn(t, ctx, p.ID, almacen))
	}

	ruta := "/api/inventario/prestamos/" + strconv.FormatInt(prestamo.ID, 10)
	cuerpo := map[string]any{"almacenId": almacen, "detalle": []any{map[string]any{"prestamoDetalleId": prestamo.Detalle[0].ID, "cantidad": 4}}}
	client.WithToken(admin).PostJSON(ruta+"/devolucion", cuerpo).AssertOK().AssertJSONPath("estado", "DEVUELTO")
	if stockEn(t, ctx, p.ID, almacen) != "0" {
		t.Errorf("stock tras devolver: %s", stockEn(t, ctx, p.ID, almacen))
	}
	client.WithToken(admin).PostJSON(ruta+"/devolucion", cuerpo).AssertStatus(400).
		AssertJSONPath("message", "Este préstamo ya se devolvió por completo.")

	client.WithToken(admin).GetJSON("/api/inventario/prestamos/resumen").AssertOK().
		AssertJSONPath("total", 1).AssertJSONPath("pendientes", 0).AssertJSONPath("devueltos", 1)
	listado := client.WithToken(admin).PostJSON("/api/inventario/prestamos/listar", map[string]any{"pagina": 1, "porPagina": 10,
		"buscar": "prov"}).AssertOK().AssertJSONPath("total", 1).AssertJSONPath("items.0.tieneDevolucion", true).Body
	if !strings.Contains(listado, `"numero":"PR-0001"`) {
		t.Errorf("listado: %s", listado)
	}
}
