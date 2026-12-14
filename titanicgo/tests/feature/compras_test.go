package feature_test

import (
	"context"
	"strconv"
	"testing"

	"go.laravel.com/db"

	"app/models"
	"app/servicios"
	"app/support/net"
	"app/tests"
)

type compraPrueba struct {
	ID          int64       `json:"id"`
	Numero      string      `json:"numero"`
	Estado      string      `json:"estado"`
	Total       net.Decimal `json:"total"`
	TotalPagado net.Decimal `json:"totalPagado"`
	Pagos       []struct {
		ID      int64 `json:"id"`
		Anulado bool  `json:"anulado"`
	} `json:"pagos"`
}

// conProductoComprable es un producto con stock y sin presentaciones: se compra en su unidad base.
func conProductoComprable(t *testing.T, ctx context.Context) (proveedor, producto int64) {
	t.Helper()
	p := models.Proveedor{Nombre: "Molino", Documento: "20123456789", TipoDoc: "RUC", Activo: true, FechaCreacion: net.Ahora()}
	crear(t, ctx, &p)
	return p.ID, conProductoConStock(t, ctx, "P1", conUnidad(t, ctx, "KG", "Kilo", true)).ID
}

func conCuenta(t *testing.T, ctx context.Context, nombre, naturaleza, saldo string, responsable *int64) int64 {
	t.Helper()
	c := models.CuentaFinanciera{Nombre: nombre, Naturaleza: naturaleza, SaldoActual: net.D(saldo), Activo: true,
		FechaCreacion: net.Ahora(), UsuarioResponsableId: responsable}
	crear(t, ctx, &c)
	return c.ID
}

func conMetodo(t *testing.T, ctx context.Context, nombre, tipo string, cuenta *int64) int64 {
	t.Helper()
	m := models.MetodoPago{Nombre: nombre, Tipo: tipo, Activo: true, CuentaFinancieraId: cuenta}
	crear(t, ctx, &m)
	return m.ID
}

func saldoDe(t *testing.T, ctx context.Context, cuenta int64) string {
	t.Helper()
	s, err := db.SelectOne[net.Decimal](ctx, "select SaldoActual from CuentasFinancieras where Id = ?", cuenta)
	if err != nil {
		t.Fatal(err)
	}
	return s.Redondear(2).Round(2).String()
}

func TestOrdenCompraSeEditaConfirmaYAnula(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	proveedor, producto := conProductoComprable(t, ctx)
	admin := token(t, conUsuario(t, ctx, "Administrador"))
	linea := func(cantidad int) []map[string]any {
		return []map[string]any{{"productoId": producto, "cantidad": cantidad, "costoPresentacion": 10}}
	}

	orden := client.WithToken(admin).PostJSON("/api/ordencompra", map[string]any{"proveedorId": proveedor,
		"observacion": "  urgente  ", "detalle": linea(2)}).AssertStatus(201).
		AssertJSONPath("numero", "OC-0001").AssertJSONPath("estado", "PENDIENTE").
		AssertJSONPath("observacion", "urgente").AssertJSONPath("total", 20).JSON[compraPrueba]()
	ruta := "/api/ordencompra/" + strconv.FormatInt(orden.ID, 10)

	client.WithToken(admin).PutJSON(ruta, map[string]any{"proveedorId": proveedor, "detalle": linea(3)}).AssertOK().
		AssertJSONPath("total", 30).AssertJSONCount("detalle", 1)
	client.WithToken(admin).PatchJSON(ruta+"/confirmar", nil).AssertOK().AssertJSONPath("estado", "CONFIRMADA")
	client.WithToken(admin).PatchJSON(ruta+"/confirmar", nil).AssertStatus(400).
		AssertJSONPath("message", "Esta orden ya fue confirmada o anulada.")
	client.WithToken(admin).PutJSON(ruta, map[string]any{"proveedorId": proveedor, "detalle": linea(1)}).AssertStatus(400).
		AssertJSONPath("message", "Solo se puede editar una orden Pendiente. Si el proveedor ya la confirmó, anúlala y crea una nueva.")

	// Confirmar crea la compra con las mismas líneas, lista para recibir.
	client.WithToken(admin).GetJSON("/api/compra").AssertJSONCount("", 1).
		AssertJSONPath("0.numero", "CP-0001").AssertJSONPath("0.ordenCompraNumero", "OC-0001").
		AssertJSONPath("0.tipoComprobante", "FACTURA").AssertJSONPath("0.formaPago", "CONTADO").
		AssertJSONPath("0.total", 30).AssertJSONPath("0.detalle.0.cantidadPendiente", 3)

	otra := client.WithToken(admin).PostJSON("/api/ordencompra", map[string]any{"proveedorId": proveedor, "detalle": linea(1)}).
		AssertStatus(201).AssertJSONPath("numero", "OC-0002").JSON[compraPrueba]()
	client.WithToken(admin).PatchJSON("/api/ordencompra/"+strconv.FormatInt(otra.ID, 10)+"/anular", nil).AssertStatus(204)
	client.WithToken(admin).GetJSON("/api/ordencompra/resumen").AssertJSONPath("total", 2).
		AssertJSONPath("pendientes", 0).AssertJSONPath("confirmadas", 1)

	client.WithToken(admin).PostJSON("/api/ordencompra", map[string]any{"detalle": []map[string]any{{"productoId": 0}}}).
		AssertStatus(400).AssertJSONPath("errors", []string{"Elige el proveedor", "Elige el producto",
		"La cantidad debe ser mayor que cero", "Indica el costo pactado con el proveedor"})
}

func TestCompraConPagosSacaLaPlataYAnularLaDevuelve(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	proveedor, producto := conProductoComprable(t, ctx)
	usuario := conUsuario(t, ctx, "Administrador")
	admin := token(t, usuario)
	banco := conCuenta(t, ctx, "BCP", servicios.CuentaNaturalezaBanco, "100", nil)
	caja := conCuenta(t, ctx, "Caja admin", servicios.CuentaNaturalezaCaja, "50", &usuario.ID)
	transferencia := conMetodo(t, ctx, "Transferencia", servicios.MetodoTransferencia, &banco)
	efectivo := conMetodo(t, ctx, "Efectivo", servicios.MetodoEfectivo, nil)

	compra := client.WithToken(admin).PostJSON("/api/compra", map[string]any{"proveedorId": proveedor, "formaPago": "CREDITO",
		"pagos":   []map[string]any{{"metodoPagoId": transferencia, "monto": 20}},
		"detalle": []map[string]any{{"productoId": producto, "cantidad": 4, "costoPresentacion": 10}},
	}).AssertStatus(201).AssertJSONPath("numero", "CP-0001").AssertJSONPath("totalPagado", 20).JSON[compraPrueba]()
	if got := saldoDe(t, ctx, banco); got != "80.00" {
		t.Fatalf("banco = %s, quiere 80.00", got)
	}
	ruta := "/api/compra/" + strconv.FormatInt(compra.ID, 10)
	client.WithToken(admin).GetJSON("/api/compra/cuentasporpagar/resumen").AssertJSONPath("cuentas", 1).
		AssertJSONPath("totalPendiente", 20)

	abono := client.WithToken(admin).PostJSON(ruta+"/pagos", map[string]any{"metodoPagoId": efectivo, "monto": 10}).AssertOK().
		AssertJSONPath("totalPagado", 30).JSON[compraPrueba]()
	pago := strconv.FormatInt(abono.Pagos[1].ID, 10)
	if got := saldoDe(t, ctx, caja); got != "40.00" {
		t.Fatalf("caja = %s, quiere 40.00", got)
	}
	client.WithToken(admin).PostJSON(ruta+"/pagos", map[string]any{"metodoPagoId": efectivo, "monto": 11}).AssertStatus(400).
		AssertJSONPath("message", "El abono (S/ 11) supera el saldo pendiente (S/ 10.00).")
	client.WithToken(admin).PutJSON(ruta+"/pagos/"+pago, map[string]any{"metodoPagoId": efectivo, "monto": 5}).AssertOK().
		AssertJSONPath("totalPagado", 25)
	if got := saldoDe(t, ctx, caja); got != "45.00" {
		t.Fatalf("caja tras editar = %s, quiere 45.00", got)
	}
	client.WithToken(admin).DeleteJSON(ruta+"/pagos/"+pago).AssertOK().AssertJSONPath("pagos.1.anulado", true)
	if got := saldoDe(t, ctx, caja); got != "50.00" {
		t.Fatalf("caja tras anular el pago = %s, quiere 50.00", got)
	}

	client.WithToken(admin).PatchJSON(ruta+"/anular", nil).AssertStatus(204)
	client.WithToken(admin).PatchJSON(ruta+"/anular", nil).AssertStatus(400).AssertJSONPath("message", "Esta compra ya está anulada.")
	if got := saldoDe(t, ctx, banco); got != "100.00" {
		t.Fatalf("banco tras anular = %s, quiere 100.00", got)
	}
	reversas, err := db.SelectOne[int](ctx, "select count(*) from MovimientosCuenta where DocumentoOrigen = 'REVERSION' and MovimientoOrigenId is not null")
	if err != nil || reversas != 3 {
		t.Fatalf("reversas enlazadas = %d (%v), quiere 3", reversas, err)
	}

	// Sin saldo no se paga, y no queda nada a medias: ni la compra ni el pago.
	client.WithToken(admin).PostJSON("/api/compra", map[string]any{"proveedorId": proveedor,
		"pagos":   []map[string]any{{"metodoPagoId": transferencia, "monto": 150}},
		"detalle": []map[string]any{{"productoId": producto, "cantidad": 20, "costoPresentacion": 10}},
	}).AssertStatus(400).AssertJSONPath("message", "BCP tiene S/ 100.00: no alcanza para pagar S/ 150.00")
	compras, err := db.SelectOne[int](ctx, "select count(*) from Compras")
	if err != nil || compras != 1 {
		t.Fatalf("compras = %d (%v), quiere 1", compras, err)
	}
}

func TestCompraSeVeDesdeRecepcionesSinVerElDetalle(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	recibe := token(t, conUsuario(t, ctx, "Almacenero", [2]string{"compras.recepciones", "crear"}))
	client.WithToken(recibe).GetJSON("/api/compra").AssertOK()
	client.WithToken(recibe).GetJSON("/api/compra/1").AssertStatus(403)
	client.WithToken(recibe).GetJSON("/api/compra/cuentasporpagar").AssertStatus(403)
}

func TestCuentaPostearReversarYEtiquetaDelMetodo(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	b := models.Banco{Nombre: "BCP", Activo: true, FechaCreacion: net.Ahora()}
	crear(t, ctx, &b)
	numero := "191-123"
	c := models.CuentaFinanciera{Nombre: "Corriente", Naturaleza: servicios.CuentaNaturalezaBanco, NumeroCuenta: &numero,
		SaldoActual: net.D("10"), Activo: true, FechaCreacion: net.Ahora(), BancoId: &b.ID}
	crear(t, ctx, &c)

	if _, err := servicios.CuentaPostear(ctx, servicios.CuentaAsiento{CuentaID: c.ID, Tipo: servicios.CuentaIngreso,
		Monto: net.D("0"), DocumentoOrigen: servicios.CuentaOrigenSaldoInicial}); err == nil {
		t.Fatal("postear cero debería fallar")
	}
	m, err := servicios.CuentaPostear(ctx, servicios.CuentaAsiento{CuentaID: c.ID, Tipo: servicios.CuentaEgreso,
		Monto: net.D("4"), DocumentoOrigen: servicios.CuentaOrigenMovimientoOperativo})
	if err != nil || m.SaldoResultante.Cmp(net.D("6").Decimal) != 0 {
		t.Fatalf("egreso: saldo %s (%v), quiere 6", m.SaldoResultante, err)
	}
	r, err := servicios.CuentaReversar(ctx, m.ID, nil)
	if err != nil || r.Tipo != servicios.CuentaIngreso || r.MovimientoOrigenId == nil || *r.MovimientoOrigenId != m.ID {
		t.Fatalf("reversa = %+v (%v)", r, err)
	}
	if err := servicios.CuentaExigirSaldo(ctx, c.ID, net.D("10.001")); err != nil {
		t.Fatalf("10.001 se redondea a 10.00 y alcanza: %v", err)
	}
	if _, err := servicios.CuentaExigirBoveda(ctx); err == nil {
		t.Fatal("sin Bóveda debería fallar")
	}

	metodo := conMetodo(t, ctx, "Transferencia", servicios.MetodoTransferencia, &c.ID)
	got, err := servicios.FinanzasMetodoPago(ctx, metodo)
	if err != nil || got.Etiqueta != "BCP · Corriente · 191-123" || got.Usos != 0 {
		t.Fatalf("método = %+v (%v)", got, err)
	}
}
