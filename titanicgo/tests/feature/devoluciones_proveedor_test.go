package feature_test

import (
	"context"
	"strconv"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"

	"app/servicios"
	"app/tests"
)

type compraConLineas struct {
	ID      int64 `json:"id"`
	Detalle []struct {
		ID int64 `json:"id"`
	} `json:"detalle"`
}

type devolucionPrueba struct {
	ID int64 `json:"id"`
}

// conCompraRecibida es una compra de 4 a S/ 10 ya pagada entera, de la que llegaron 3 al almacén.
func conCompraRecibida(t *testing.T, client *laraveltest.Client, admin string, proveedor, producto, almacen, metodo int64) (compra, linea int64) {
	t.Helper()
	c := client.WithToken(admin).PostJSON("/api/compra", map[string]any{"proveedorId": proveedor, "formaPago": "CREDITO",
		"pagos":   []map[string]any{{"metodoPagoId": metodo, "monto": 40}},
		"detalle": []map[string]any{{"productoId": producto, "cantidad": 4, "costoPresentacion": 10}},
	}).AssertStatus(201).JSON[compraConLineas]()
	client.WithToken(admin).PostJSON("/api/inventario/recepciones", map[string]any{"compraId": c.ID, "almacenId": almacen,
		"detalle": []map[string]any{{"compraDetalleId": c.Detalle[0].ID, "cantidad": 3}}}).AssertOK()
	return c.ID, c.Detalle[0].ID
}

func saldoProveedor(t *testing.T, ctx context.Context, proveedor int64) string {
	t.Helper()
	s, err := servicios.SaldoFavorProveedor(ctx, proveedor)
	if err != nil {
		t.Fatal(err)
	}
	return s.String()
}

func TestDevolucionConDescuentoDejaSaldoAFavorQueSeCobraYSeAplica(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	conMotivosDelSistema(t, ctx)
	proveedor, producto := conProductoComprable(t, ctx)
	almacen := conAlmacen(t, ctx, "A1")
	admin := token(t, conUsuario(t, ctx, "Administrador"))
	banco := conCuenta(t, ctx, "BCP", servicios.CuentaNaturalezaBanco, "100", nil)
	transferencia := conMetodo(t, ctx, "Transferencia", servicios.MetodoTransferencia, &banco)
	compra, linea := conCompraRecibida(t, client, admin, proveedor, producto, almacen, transferencia)
	l := func(cantidad int, origen, resolucion string) map[string]any {
		return map[string]any{"compraDetalleId": linea, "cantidad": cantidad, "origen": origen, "resolucion": resolucion}
	}

	client.WithToken(admin).PostJSON("/api/devolucion-proveedor", map[string]any{"compraId": compra, "motivo": " ",
		"detalle": []map[string]any{l(1, "RECIBIDO", "DESCUENTO")}}).AssertStatus(400).
		AssertJSONPath("errors.0", "Indica por qué se devuelve").
		AssertJSONPath("errors.1", "Elige de qué almacén sale lo que ya había llegado")
	client.WithToken(admin).PostJSON("/api/devolucion-proveedor", map[string]any{"compraId": compra, "motivo": "Roto",
		"almacenId": almacen, "detalle": []map[string]any{l(4, "RECIBIDO", "DESCUENTO")}}).AssertStatus(400).
		AssertJSONPath("message", "'Producto P1': llegaron 3 KG, no se puede devolver más que eso.")

	// Ya estaba pagada: lo descontado (2 que llegaron y 1 que no llegará) queda a favor.
	dev := client.WithToken(admin).PostJSON("/api/devolucion-proveedor", map[string]any{"compraId": compra,
		"motivo": "  Roto  ", "almacenId": almacen,
		"detalle": []map[string]any{l(2, "RECIBIDO", "DESCUENTO"), l(1, "PENDIENTE", "DESCUENTO")}}).AssertStatus(201).
		AssertJSONPath("numero", "DVP-0001").AssertJSONPath("motivo", "Roto").AssertJSONPath("montoDescuento", 30).
		AssertJSONPath("saldoFavorGenerado", 30).AssertJSONPath("documentoInventario", "SP-0001").
		JSON[devolucionPrueba]()
	if got := stockEn(t, ctx, producto, almacen); got != "1" {
		t.Fatalf("stock tras devolver = %s, quiere 1", got)
	}
	client.WithToken(admin).GetJSON("/api/compra/"+strconv.FormatInt(compra, 10)).AssertJSONPath("total", 10).
		AssertJSONPath("estado", "RECIBIDA_TOTAL")
	client.WithToken(admin).GetJSON("/api/devolucion-proveedor/saldos").AssertJSONCount("", 1).
		AssertJSONPath("0.saldo", 30).AssertJSONPath("0.totalGenerado", 30)

	ruta := "/api/devolucion-proveedor/saldos/" + strconv.FormatInt(proveedor, 10)
	client.WithToken(admin).PostJSON(ruta+"/cobrar", map[string]any{"monto": 31, "metodoPagoId": transferencia}).
		AssertStatus(400).AssertJSONPath("message", "El proveedor debe S/ 30.00: no se puede registrar que devolvió más que eso.")
	cobro := client.WithToken(admin).PostJSON(ruta+"/cobrar", map[string]any{"monto": 5, "metodoPagoId": transferencia}).
		AssertOK().AssertJSONPath("tipo", "COBRADO").AssertJSONPath("metodoPago", "Transferencia").JSON[devolucionPrueba]()
	if got := saldoDe(t, ctx, banco); got != "65.00" {
		t.Fatalf("banco tras cobrar = %s, quiere 65.00", got)
	}
	client.WithToken(admin).GetJSON(ruta).AssertJSONPath("saldo", 25)

	// Con parte del saldo ya cobrada, la devolución no se puede anular.
	anular := "/api/devolucion-proveedor/" + strconv.FormatInt(dev.ID, 10) + "/anular"
	client.WithToken(admin).PatchJSON(anular, nil).AssertStatus(400).AssertJSONPath("message",
		"Ya se cobró o se usó parte del saldo a favor que dio esta devolución: anula primero ese cobro o ese pago.")

	movimiento := "/api/devolucion-proveedor/saldos/movimientos/" + strconv.FormatInt(cobro.ID, 10)
	client.WithToken(admin).DeleteJSON(movimiento).AssertStatus(204)
	client.WithToken(admin).DeleteJSON(movimiento).AssertStatus(400).AssertJSONPath("message", "Este cobro ya está anulado.")
	if got := saldoDe(t, ctx, banco); got != "60.00" {
		t.Fatalf("banco tras anular el cobro = %s, quiere 60.00", got)
	}

	// Otra compra se paga con el saldo, sin tocar el banco.
	otra := client.WithToken(admin).PostJSON("/api/compra", map[string]any{"proveedorId": proveedor, "formaPago": "CREDITO",
		"detalle": []map[string]any{{"productoId": producto, "cantidad": 2, "costoPresentacion": 10}}}).AssertStatus(201).
		JSON[compraConLineas]()
	aplicar := "/api/compra/" + strconv.FormatInt(otra.ID, 10) + "/saldo-favor"
	client.WithToken(admin).PostJSON(aplicar, map[string]any{"monto": 25}).AssertStatus(400).
		AssertJSONPath("message", "A esta compra le faltan S/ 20.00: no se puede aplicar más que eso.")
	client.WithToken(admin).PostJSON(aplicar, map[string]any{"monto": 20}).AssertOK().AssertJSONPath("totalPagado", 20)
	if got := saldoProveedor(t, ctx, proveedor); got != "10.00" {
		t.Fatalf("saldo tras aplicar = %s, quiere 10.00", got)
	}
	client.WithToken(admin).GetJSON(ruta+"/movimientos").AssertJSONCount("", 3).AssertJSONPath("0.tipo", "APLICADO")
}

func TestDevolucionConReposicionSeAnulaYDevuelveElStock(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	conMotivosDelSistema(t, ctx)
	proveedor, producto := conProductoComprable(t, ctx)
	almacen := conAlmacen(t, ctx, "A1")
	admin := token(t, conUsuario(t, ctx, "Administrador"))
	banco := conCuenta(t, ctx, "BCP", servicios.CuentaNaturalezaBanco, "100", nil)
	transferencia := conMetodo(t, ctx, "Transferencia", servicios.MetodoTransferencia, &banco)
	compra, linea := conCompraRecibida(t, client, admin, proveedor, producto, almacen, transferencia)

	dev := client.WithToken(admin).PostJSON("/api/devolucion-proveedor", map[string]any{"compraId": compra, "motivo": "Vencido",
		"almacenId": almacen, "detalle": []map[string]any{{"compraDetalleId": linea, "cantidad": 2, "origen": "RECIBIDO",
			"resolucion": "REPOSICION"}}}).AssertStatus(201).AssertJSONPath("saldoFavorGenerado", 0).
		AssertJSONPath("montoReposicion", 20).AssertJSONPath("detalle.0.cantidadPorReponer", 2).JSON[devolucionPrueba]()
	client.WithToken(admin).GetJSON("/api/compra/"+strconv.FormatInt(compra, 10)).AssertJSONPath("estado", "RECIBIDA_PARCIAL").
		AssertJSONPath("detalle.0.cantidadRecibida", 1)
	client.WithToken(admin).GetJSON("/api/devolucion-proveedor?compraId="+strconv.FormatInt(compra, 10)).AssertJSONCount("", 1).
		AssertJSONPath("0.montoPorReponer", 20)

	anular := "/api/devolucion-proveedor/" + strconv.FormatInt(dev.ID, 10) + "/anular"
	client.WithToken(admin).PatchJSON(anular, nil).AssertOK().AssertJSONPath("estado", "ANULADA").
		AssertJSONPath("montoPorReponer", 0).AssertJSONPath("detalle.0.cantidadPorReponer", 0)
	client.WithToken(admin).PatchJSON(anular, nil).AssertStatus(400).AssertJSONPath("message", "Esta devolución ya está anulada.")
	if got := stockEn(t, ctx, producto, almacen); got != "3" {
		t.Fatalf("stock tras anular = %s, quiere 3", got)
	}
	recibida, err := db.SelectOne[string](ctx, "select CantidadRecibida from CompraDetalle where Id = ?", linea)
	if err != nil || recibida != "3.0000" {
		t.Fatalf("recibida = %s (%v), quiere 3.0000", recibida, err)
	}
	client.WithToken(admin).GetJSON("/api/devolucion-proveedor/saldos/"+strconv.FormatInt(proveedor, 10)).
		AssertJSONPath("saldo", 0)
}

func TestSaldosAFavorExigenPermiso(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	pagar := token(t, conUsuario(t, ctx, "Tesorero", [2]string{"finanzas.pagar", "ver"}))
	cobra := token(t, conUsuario(t, ctx, "Comprador", [2]string{"compras.compras", "cobrar"}))

	client.WithToken(pagar).GetJSON("/api/devolucion-proveedor/saldos").AssertOK()
	client.WithToken(pagar).GetJSON("/api/devolucion-proveedor").AssertStatus(403).
		AssertJSONPath("submodulo", "compras.devoluciones").AssertJSONPath("accion", "ver")
	client.WithToken(cobra).GetJSON("/api/devolucion-proveedor/saldos/1").AssertOK().AssertJSONPath("saldo", 0)
	client.WithToken(cobra).GetJSON("/api/devolucion-proveedor/saldos/1/movimientos").AssertStatus(403)
	client.WithToken(cobra).PostJSON("/api/devolucion-proveedor/saldos/1/cobrar", map[string]any{}).AssertStatus(403)
}
