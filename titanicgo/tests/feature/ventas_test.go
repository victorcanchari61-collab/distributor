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

type ventaPrueba struct {
	ID          int64       `json:"id"`
	Numero      string      `json:"numero"`
	Estado      string      `json:"estado"`
	NotaVentaID *int64      `json:"notaVentaId"`
	Total       net.Decimal `json:"total"`
	TotalPagado net.Decimal `json:"totalPagado"`
	Detalle     []struct {
		ID int64 `json:"id"`
	} `json:"detalle"`
	Pagos []struct {
		ID int64 `json:"id"`
	} `json:"pagos"`
}

// conTiendaParaVender deja 10 KG a costo 2 en un almacén nuevo, un cliente, la caja del usuario y el método efectivo.
func conTiendaParaVender(t *testing.T, ctx context.Context, sufijo string, usuarioID int64) (almacen, producto, cliente, caja, efectivo int64) {
	t.Helper()
	conMotivosDelSistema(t, ctx)
	if _, err := db.Exec(ctx, `insert into MotivosMovimiento (Id, Codigo, Nombre, Tipo, DelSistema, PideCosto, Activo, FechaCreacion)
		values (?, 'VENTA_ANULADA', 'Venta anulada', 'ENTRADA', 1, 0, 1, utc_timestamp(6))`, servicios.InvMotivoVentaAnulada); err != nil {
		t.Fatal(err)
	}
	almacen = conAlmacen(t, ctx, "VT"+sufijo)
	p := conProductoConStock(t, ctx, "VT"+sufijo, conUnidad(t, ctx, "KV"+sufijo, "Kilo venta "+sufijo, true))
	ahora := time.Now().UTC()
	carga := models.DocumentoInventario{Tipo: servicios.InvAjuste, AlmacenId: almacen, MotivoId: servicios.InvMotivoCargaInicial,
		Fecha: net.Fecha{Time: ahora.AddDate(0, 0, -1)}}
	conEntrada(t, ctx, &carga, p.ID, "10", "2", ahora.AddDate(0, 0, -1), nil)
	c := conCliente(t, ctx, "7"+padID(p.ID), "Cliente venta "+sufijo, true)
	caja = conCuenta(t, ctx, "Caja venta "+sufijo, servicios.CuentaNaturalezaCaja, "0", &usuarioID)
	efectivo = conMetodo(t, ctx, "Efectivo venta "+sufijo, servicios.MetodoEfectivo, nil)
	return almacen, p.ID, c.ID, caja, efectivo
}

func TestPedidoSeConfirmaEnVentaYAnularLaDevuelveTodo(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	usuario := conUsuario(t, ctx, "Administrador")
	admin := token(t, usuario)
	almacen, producto, cliente, caja, efectivo := conTiendaParaVender(t, ctx, "P", usuario.ID)
	linea := func(id *int64, cantidad int) []map[string]any {
		return []map[string]any{{"id": id, "productoId": producto, "cantidad": cantidad, "precioUnitario": 5}}
	}

	pedido := client.WithToken(admin).PostJSON("/api/pedido", map[string]any{"clienteId": cliente, "detalle": linea(nil, 2)}).
		AssertStatus(201).AssertJSONPath("numero", "PD-0001").AssertJSONPath("estado", servicios.PedidoPendiente).JSON[ventaPrueba]()
	ruta := "/api/pedido/" + strconv.FormatInt(pedido.ID, 10)
	client.WithToken(admin).PutJSON(ruta, map[string]any{"clienteId": cliente, "detalle": linea(&pedido.Detalle[0].ID, 3)}).AssertOK().
		AssertJSONCount("detalle", 1).AssertJSONPath("detalle.0.cantidad", 3)

	client.WithToken(admin).PatchJSON(ruta+"/confirmar", map[string]any{"almacenId": almacen,
		"pagos": []map[string]any{{"metodoPagoId": efectivo, "monto": 15}}}).AssertOK().
		AssertJSONPath("numero", "NV-0001").AssertJSONPath("formaPago", "CONTADO").AssertJSONPath("total", 15)
	if got := stockEn(t, ctx, producto, almacen); got != "7" {
		t.Fatalf("stock tras vender = %s, quiere 7", got)
	}
	if got := saldoDe(t, ctx, caja); got != "15.00" {
		t.Fatalf("caja tras cobrar = %s, quiere 15.00", got)
	}
	client.WithToken(admin).PutJSON(ruta, map[string]any{"clienteId": cliente, "detalle": linea(nil, 1)}).AssertStatus(400).
		AssertJSONPath("message", "Solo se puede editar un pedido Pendiente. Si ya se despachó, anúlalo y crea uno nuevo.")
	client.WithToken(admin).PatchJSON(ruta+"/anular", nil).AssertStatus(400).
		AssertJSONPath("message", "Solo se puede anular un pedido Pendiente. Uno confirmado ya generó su venta: anula esa.")

	nota := client.WithToken(admin).Get(ruta).AssertOK().JSON[ventaPrueba]()
	client.WithToken(admin).PatchJSON("/api/notaventa/"+strconv.FormatInt(*nota.NotaVentaID, 10)+"/anular", nil).AssertStatus(204)
	if got := stockEn(t, ctx, producto, almacen); got != "10" {
		t.Fatalf("stock tras anular = %s, quiere 10", got)
	}
	if got := saldoDe(t, ctx, caja); got != "0.00" {
		t.Fatalf("caja tras anular = %s, quiere 0.00", got)
	}
	// La venta anulada reabre el pedido: se puede volver a despachar o anular.
	client.WithToken(admin).Get(ruta).AssertOK().AssertJSONPath("estado", servicios.PedidoPendiente)
	client.WithToken(admin).PatchJSON(ruta+"/anular", nil).AssertStatus(204)
	client.WithToken(admin).Get(ruta).AssertOK().AssertJSONPath("estado", servicios.PedidoAnulado)
}

func TestNotaVentaCreditoSeCobraYQuedaEnCuentasPorCobrar(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	usuario := conUsuario(t, ctx, "Administrador")
	admin := token(t, usuario)
	almacen, producto, cliente, caja, efectivo := conTiendaParaVender(t, ctx, "N", usuario.ID)

	client.WithToken(admin).PostJSON("/api/notaventa", map[string]any{"clienteId": cliente, "almacenId": almacen,
		"formaPago": "CREDITO", "detalle": []map[string]any{{"productoId": producto, "cantidad": 11, "precioUnitario": 5}}}).
		AssertStatus(400)
	nota := client.WithToken(admin).PostJSON("/api/notaventa", map[string]any{"clienteId": cliente, "almacenId": almacen,
		"formaPago": "CREDITO", "detalle": []map[string]any{{"productoId": producto, "cantidad": 4, "precioUnitario": 5}}}).
		AssertStatus(201).AssertJSONPath("total", 20).AssertJSONPath("totalPagado", 0).JSON[ventaPrueba]()
	ruta := "/api/notaventa/" + strconv.FormatInt(nota.ID, 10)
	if got := stockEn(t, ctx, producto, almacen); got != "6" {
		t.Fatalf("stock tras vender = %s, quiere 6", got)
	}

	cobrada := client.WithToken(admin).PostJSON(ruta+"/pagos", map[string]any{"metodoPagoId": efectivo, "monto": 5}).AssertOK().
		AssertJSONPath("totalPagado", 5).JSON[ventaPrueba]()
	pago := ruta + "/pagos/" + strconv.FormatInt(cobrada.Pagos[0].ID, 10)
	client.WithToken(admin).PostJSON(ruta+"/pagos", map[string]any{"metodoPagoId": efectivo, "monto": 16}).AssertStatus(400)
	client.WithToken(admin).PutJSON(pago, map[string]any{"metodoPagoId": efectivo, "monto": 8}).AssertOK().AssertJSONPath("totalPagado", 8)
	if got := saldoDe(t, ctx, caja); got != "8.00" {
		t.Fatalf("caja tras editar el pago = %s, quiere 8.00", got)
	}
	client.WithToken(admin).Get("/api/notaventa/cuentasporcobrar/resumen").AssertOK().
		AssertJSONPath("cuentas", 1).AssertJSONPath("totalPendiente", 12)

	client.WithToken(admin).Delete(pago).AssertOK().AssertJSONPath("totalPagado", 0)
	if got := saldoDe(t, ctx, caja); got != "0.00" {
		t.Fatalf("caja tras anular el pago = %s, quiere 0.00", got)
	}
	client.WithToken(admin).PatchJSON(ruta+"/anular", nil).AssertStatus(204)
	client.WithToken(admin).PatchJSON(ruta+"/anular", nil).AssertStatus(400)
	if got := stockEn(t, ctx, producto, almacen); got != "10" {
		t.Fatalf("stock tras anular = %s, quiere 10", got)
	}
	client.WithToken(admin).Get("/api/notaventa/cuentasporcobrar").AssertOK().AssertJSONCount("", 0)
}

func TestVendedorConAlcancePropiosSoloVeSusVentas(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	usuario := conUsuario(t, ctx, "Administrador")
	admin := token(t, usuario)
	almacen, producto, cliente, _, _ := conTiendaParaVender(t, ctx, "A", usuario.ID)
	vendedor := conUsuario(t, ctx, "Vendedor", [2]string{"fact.notaventa", "ver"})
	if _, err := db.Exec(ctx, "insert into RolAlcances (RolId, Submodulo, Alcance) values (?, 'fact.notaventa', 'propios')", vendedor.RolId); err != nil {
		t.Fatal(err)
	}

	nota := client.WithToken(admin).PostJSON("/api/notaventa", map[string]any{"clienteId": cliente, "almacenId": almacen,
		"formaPago": "CREDITO", "detalle": []map[string]any{{"productoId": producto, "cantidad": 1, "precioUnitario": 5}}}).AssertStatus(201).JSON[ventaPrueba]()

	ajeno := token(t, vendedor)
	client.WithToken(ajeno).Get("/api/notaventa").AssertOK().AssertJSONCount("", 0)
	client.WithToken(ajeno).Get("/api/notaventa/"+strconv.FormatInt(nota.ID, 10)).AssertStatus(404).
		AssertJSONPath("message", "No existe la nota de venta "+strconv.FormatInt(nota.ID, 10))
	client.WithToken(ajeno).PostJSON("/api/notaventa", map[string]any{}).AssertStatus(403)
	client.WithToken(admin).Get("/api/notaventa").AssertOK().AssertJSONCount("", 1)
}
