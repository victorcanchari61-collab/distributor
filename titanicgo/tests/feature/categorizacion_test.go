package feature_test

import (
	"context"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/servicios"
	"app/support/net"
	"app/support/zona"
	"app/tests"
)

// conCategorizacion siembra lo que en .NET dejaba la migración: el ciclo y las seis categorías.
func conCategorizacion(t *testing.T, ctx context.Context, ciclo string) {
	t.Helper()
	if _, err := db.Exec(ctx, "insert into ConfiguracionCategorizacion (Ciclo, ActualizadoEn) values (?, utc_timestamp(6))", ciclo); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		codigo, nombre, color string
		desde                 int
	}{
		{"A", "Socio", "sky", 250000}, {"B", "Distribuidor", "emerald", 35000}, {"C", "Mayorista", "amber", 20000},
		{"D", "Minorista", "orange", 5000}, {"E", "Emprendedor", "violet", 1000}, {"F", "Inactivo", "slate", 0},
	} {
		if _, err := db.Exec(ctx, "insert into CategoriasCliente (Codigo, Nombre, Color, Desde) values (?, ?, ?, ?)",
			c.codigo, c.nombre, c.color, c.desde); err != nil {
			t.Fatal(err)
		}
	}
}

func conCliente(t *testing.T, ctx context.Context, documento, nombre string, activo bool) models.Cliente {
	t.Helper()
	c := models.Cliente{Documento: documento, TipoDoc: "DNI", Nombre: nombre, Activo: activo, FechaCreacion: net.Ahora()}
	if err := model.Create(ctx, &c); err != nil {
		t.Fatal(err)
	}
	return c
}

// conVenta registra una venta confirmada de ese importe, a mitad del mes pasado (el que evalúa el ciclo mensual).
func conVenta(t *testing.T, ctx context.Context, clienteID int64, importe int) {
	t.Helper()
	hoy := zona.Hoy()
	fecha := zona.AUtc(time.Date(hoy.Year(), hoy.Month(), 1, 0, 0, 0, 0, time.UTC).AddDate(0, -1, 14))
	pasos := []struct {
		sql  string
		args []any
	}{
		{"insert into UnidadesMedida (Codigo, Nombre, Tipo, Fraccionable, Activo, DelSistema, FechaCreacion) values ('UND', 'Unidad', 'CONTEO', 0, 1, 1, utc_timestamp(6))", nil},
		{"insert into Productos (Codigo, Nombre, UnidadBaseId, ControlaStock, StockMinimo, Activo, FechaCreacion) values ('P1', 'Aceite', last_insert_id(), 1, 0, 1, utc_timestamp(6))", nil},
		{"insert into Almacenes (Codigo, Nombre, EsPrincipal, Activo, FechaCreacion) values ('ALM', 'Central', 1, 1, utc_timestamp(6))", nil},
		{"insert into NotasVenta (Numero, ClienteId, AlmacenId, Fecha, Estado, FormaPago, FechaCreacion) values ('NV-1', ?, last_insert_id(), ?, 'CONFIRMADA', 'CONTADO', utc_timestamp(6))", []any{clienteID, fecha}},
		{`insert into NotaVentaDetalle (NotaVentaId, ProductoId, CantidadPresentacion, Cantidad, PrecioUnitario, Anulado, PrecioPresentacion, AfectoIgv)
			values (last_insert_id(), (select Id from Productos where Codigo = 'P1'), 1, 1, ?, 0, ?, 1)`, []any{importe, importe}},
	}
	for _, p := range pasos {
		if _, err := db.Exec(ctx, p.sql, p.args...); err != nil {
			t.Fatal(err)
		}
	}
}

func TestCategorizacionCalculaReemplazaYCompleta(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	admin := token(t, conUsuario(t, ctx, "Administrador"))
	conCategorizacion(t, ctx, "MENSUAL")
	grande := conCliente(t, ctx, "11111111", "Grande", true)
	conCliente(t, ctx, "22222222", "Sin compras", true)
	conCliente(t, ctx, "33333333", "Inactivo", false)
	conVenta(t, ctx, grande.ID, 40000)

	client.WithToken(admin).GetJSON("/api/crm/categorizacion").AssertOK().
		AssertJSONPath("vigente", nil).AssertJSONPath("categorias.0.hasta", nil).AssertJSONPath("categorias.1.hasta", 249999)

	client.WithToken(admin).PostJSON("/api/crm/categorizacion/calcular", nil).AssertOK().
		AssertJSONPath("vigente.clientes", 2).AssertJSONPath("vigente.automatico", false).
		AssertJSONPath("categorias.1.clientes", 1).AssertJSONPath("categorias.5.clientes", 1)
	client.WithToken(admin).GetJSON("/api/crm/categorizacion/clientes").AssertOK().AssertJSONCount("", 2).
		AssertJSONPath("0.nombre", "Grande").AssertJSONPath("0.categoria", "B").AssertJSONPath("0.monto", 40000).
		AssertJSONPath("0.movimiento", "").AssertJSONPath("1.categoria", "F")

	// Calcular de nuevo en el mismo ciclo reemplaza al cálculo anterior.
	client.WithToken(admin).PostJSON("/api/crm/categorizacion/calcular", nil).AssertOK()
	if n, _ := db.SelectOne[int](ctx, "select count(*) from CalculosCategorizacion"); n != 1 {
		t.Fatalf("cálculos = %d, quería 1", n)
	}
	acciones, _ := db.Select[string](ctx, "select Accion from Auditoria where Entidad = 'CalculoCategorizacion' order by Id")
	if len(acciones) != 3 || acciones[1] != "ELIMINADO" {
		t.Fatalf("auditoría = %v", acciones)
	}

	// El que llega después recibe su categoría sin esperar al próximo ciclo.
	conCliente(t, ctx, "44444444", "Nuevo", true)
	if n, err := servicios.CompletarSinCategoria(ctx, nil); err != nil || n != 1 {
		t.Fatalf("completados = %d, %v", n, err)
	}
	if recalculo, err := servicios.CalcularCategorizacionSiCorresponde(ctx); err != nil || recalculo {
		t.Fatalf("recalculó = %v, %v (el ciclo ya estaba calculado)", recalculo, err)
	}
	client.WithToken(admin).GetJSON("/api/crm/categorizacion").AssertJSONPath("vigente.clientes", 3)
}

func TestCategorizacionSeGuardaYValida(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	admin := token(t, conUsuario(t, ctx, "Administrador"))
	conCategorizacion(t, ctx, "MENSUAL")
	conCliente(t, ctx, "11111111", "Uno", true)

	categorias := []map[string]any{
		{"codigo": "A", "nombre": " Socio ", "color": "sky", "desde": 300000},
		{"codigo": "B", "nombre": "Distribuidor", "color": "emerald", "desde": 35000},
		{"codigo": "C", "nombre": "Mayorista", "color": "amber", "desde": 20000},
		{"codigo": "D", "nombre": "Minorista", "color": "orange", "desde": 5000},
		{"codigo": "E", "nombre": "Emprendedor", "color": "violet", "desde": 1000},
		{"codigo": "F", "nombre": "Inactivo", "color": "slate", "desde": 0},
	}
	client.WithToken(admin).PutJSON("/api/crm/categorizacion", map[string]any{"ciclo": "MENSUAL", "categorias": categorias}).
		AssertOK().AssertJSONPath("recalculado", false).AssertJSONPath("categorias.0.nombre", "Socio").
		AssertJSONPath("vigente", nil)

	// Cambiar el ciclo recalcula en el acto.
	client.WithToken(admin).PutJSON("/api/crm/categorizacion", map[string]any{"ciclo": "TRIMESTRAL", "categorias": categorias}).
		AssertOK().AssertJSONPath("recalculado", true).AssertJSONPath("vigente.ciclo", "TRIMESTRAL")

	categorias[5]["desde"] = 10
	client.WithToken(admin).PutJSON("/api/crm/categorizacion", map[string]any{"ciclo": "MENSUAL", "categorias": categorias}).
		AssertStatus(400).AssertJSONPath("message", "La última categoría tiene que empezar en cero")
	client.WithToken(admin).PutJSON("/api/crm/categorizacion", map[string]any{"ciclo": "SEMANAL", "categorias": categorias[:5]}).
		AssertStatus(400).AssertJSONPath("errors.0", "El ciclo tiene que ser mensual, trimestral, cuatrimestral o anual")
}

func TestCategorizacionLaVeQuienVeClientesPeroNoLaCambia(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	conCategorizacion(t, ctx, "MENSUAL")
	vendedor := token(t, conUsuario(t, ctx, "Vendedor", [2]string{"maestros.clientes", "ver"}))

	client.WithToken(vendedor).GetJSON("/api/crm/categorizacion").AssertOK()
	client.WithToken(vendedor).GetJSON("/api/crm/categorizacion/clientes").AssertStatus(403)
	client.WithToken(vendedor).PostJSON("/api/crm/categorizacion/calcular", nil).
		AssertStatus(403).AssertJSONPath("submodulo", "crm.categorizacion").AssertJSONPath("accion", "editar")
}

func TestAlertasDeAccesoSoloParaQuienResuelve(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	admin := conUsuario(t, ctx, "Administrador")
	vendedor := conUsuario(t, ctx, "Vendedor", [2]string{"maestros.clientes", "ver"})
	if _, err := db.Exec(ctx, `insert into SolicitudesPermiso (UsuarioId, Submodulo, Accion, Motivo, Estado, FechaSolicitud)
		values (?, 'fact.notaventa', 'anular', '  ', 0, utc_timestamp(6))`, vendedor.ID); err != nil {
		t.Fatal(err)
	}

	client.WithToken(token(t, admin)).GetJSON("/api/alertas").AssertOK().AssertJSONCount("", 1).
		AssertJSONPath("0.tipo", "SOLICITUD_ACCESO").AssertJSONPath("0.titulo", "Pide acceso: Vendedor").
		AssertJSONPath("0.detalle", "fact.notaventa · anular").AssertJSONPath("0.ruta", "config.accesos")
	client.WithToken(token(t, vendedor)).GetJSON("/api/alertas").AssertOK().AssertJSONCount("", 0)
	client.GetJSON("/api/alertas").AssertStatus(401)
}
