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

// conVentaConStock deja 20 KG en stock y una venta confirmada de 10 KG (en 2 sacos de 5) que ya salió del almacén.
func conVentaConStock(t *testing.T, ctx context.Context, sufijo string) (nota models.NotaVenta, linea models.NotaVentaDetalle, producto, almacen int64) {
	t.Helper()
	conMotivosDelSistema(t, ctx)
	almacen = conAlmacen(t, ctx, "DV"+sufijo)
	p := conProductoConStock(t, ctx, "DV"+sufijo, conUnidad(t, ctx, "KG"+sufijo, "Kilo "+sufijo, true))
	ahora := time.Now().UTC()
	carga := models.DocumentoInventario{Tipo: servicios.InvAjuste, AlmacenId: almacen, MotivoId: servicios.InvMotivoCargaInicial,
		Fecha: net.Fecha{Time: ahora.AddDate(0, 0, -2)}}
	conEntrada(t, ctx, &carga, p.ID, "20", "2", ahora.AddDate(0, 0, -2), nil)

	cliente := conCliente(t, ctx, "4"+padID(p.ID), "Cliente devolución "+sufijo, true)
	nota = models.NotaVenta{Numero: "NV-DV" + sufijo, ClienteId: cliente.ID, AlmacenId: almacen,
		Fecha: net.Fecha{Time: ahora.AddDate(0, 0, -1)}, Estado: "CONFIRMADA", FormaPago: "CONTADO", FechaCreacion: net.Ahora()}
	crear(t, ctx, &nota)
	linea = models.NotaVentaDetalle{NotaVentaId: nota.ID, ProductoId: p.ID, CantidadPresentacion: net.D("2"),
		Cantidad: net.D("10"), PrecioUnitario: net.D("3"), PrecioPresentacion: net.D("15")}
	crear(t, ctx, &linea)
	if _, err := servicios.InventarioSalidaVenta(ctx, nota, []models.NotaVentaDetalle{linea}, nil); err != nil {
		t.Fatal(err)
	}
	return nota, linea, p.ID, almacen
}

func TestDevolucionClienteAprobadaReingresaYBajaLaVenta(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	admin := token(t, conUsuario(t, ctx, "Administrador"))
	nota, linea, producto, almacen := conVentaConStock(t, ctx, "A")
	notaID := strconv.FormatInt(nota.ID, 10)

	// De los 2 sacos vendidos, 1 se devuelve; pedir 3 no se puede.
	if _, err := servicios.CrearDevolucionCliente(ctx, servicios.DevolucionDatos{NotaVentaID: nota.ID,
		Detalle: []servicios.DevolucionLineaDatos{{NotaVentaDetalleID: linea.ID, Cantidad: net.D("3")}}}); err == nil ||
		err.Error() != "De esa línea solo quedan 2 por devolver." {
		t.Fatalf("devolver de más: %v", err)
	}
	motivo := "  Llegó roto  "
	creada, err := servicios.CrearDevolucionCliente(ctx, servicios.DevolucionDatos{NotaVentaID: nota.ID, Motivo: &motivo,
		Detalle: []servicios.DevolucionLineaDatos{{NotaVentaDetalleID: linea.ID, Cantidad: net.D("1")}}})
	if err != nil {
		t.Fatal(err)
	}
	if creada.Estado != servicios.DevolucionSolicitada || *creada.Motivo != "Llegó roto" {
		t.Fatalf("creada: %+v", creada)
	}
	igual(t, "total de la devolución", creada.Total, "15")
	id := strconv.FormatInt(creada.ID, 10)

	// La solicitud pendiente ya reserva lo suyo.
	client.WithToken(admin).GetJSON("/api/devolucion/devolvible/"+notaID).AssertOK().
		AssertJSONPath("0.vendida", 2).AssertJSONPath("0.devuelta", 1).AssertJSONPath("0.disponible", 1).
		AssertJSONPath("0.precioUnitario", 15)
	client.WithToken(admin).GetJSON("/api/devolucion/resumen").AssertOK().
		AssertJSONPath("total", 1).AssertJSONPath("solicitadas", 1).AssertJSONPath("importe", 0)

	client.WithToken(admin).PatchJSON("/api/devolucion/"+id+"/aprobar", nil).AssertOK().
		AssertJSONPath("estado", servicios.DevolucionAprobada).AssertJSONPath("aprobadoPor", "Administrador").
		AssertJSONPath("detalle.0.cantidad", 5)
	client.WithToken(admin).PatchJSON("/api/devolucion/"+id+"/aprobar", nil).
		AssertStatus(400).AssertJSONPath("message", "Esta devolución ya fue aprobada.")

	// Entraron 5 KG (quedan 15) y la venta se quedó con 1 saco.
	if got := stockEn(t, ctx, producto, almacen); got != "15" {
		t.Errorf("stock tras aprobar: %s", got)
	}
	venta, _ := db.SelectOne[models.NotaVentaDetalle](ctx, "select * from NotaVentaDetalle where Id = ?", linea.ID)
	igual(t, "cantidad de la venta", venta.Cantidad, "5")
	igual(t, "sacos de la venta", venta.CantidadPresentacion, "1")
	client.WithToken(admin).GetJSON("/api/devolucion/devolvible/"+notaID).AssertOK().AssertJSONPath("0.disponible", 1)
	client.WithToken(admin).GetJSON("/api/devolucion?desde=2000-01-01").AssertOK().AssertJSONCount("", 1)
	client.WithToken(admin).GetJSON("/api/devolucion/resumen").AssertOK().AssertJSONPath("aprobadas", 1).
		AssertJSONPath("importe", 15)
}

func TestDevolucionClienteSeRechazaConMotivo(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	admin := token(t, conUsuario(t, ctx, "Administrador"))
	nota, linea, producto, almacen := conVentaConStock(t, ctx, "R")
	creada, err := servicios.CrearDevolucionCliente(ctx, servicios.DevolucionDatos{NotaVentaID: nota.ID,
		Detalle: []servicios.DevolucionLineaDatos{{NotaVentaDetalleID: linea.ID, Cantidad: net.D("2")}}})
	if err != nil {
		t.Fatal(err)
	}
	id := strconv.FormatInt(creada.ID, 10)

	client.WithToken(admin).PatchJSON("/api/devolucion/"+id+"/rechazar", map[string]any{"motivo": "  "}).
		AssertStatus(400).AssertJSONPath("message", "Di por qué se rechaza: sin motivo nadie puede explicarlo después.")
	client.WithToken(admin).PatchJSON("/api/devolucion/"+id+"/rechazar", map[string]any{"motivo": " No es nuestro "}).AssertOK().
		AssertJSONPath("estado", servicios.DevolucionRechazada).AssertJSONPath("motivoRechazo", "No es nuestro")
	client.WithToken(admin).PatchJSON("/api/devolucion/"+id+"/aprobar", nil).
		AssertStatus(400).AssertJSONPath("message", "Esta devolución ya fue rechazada.")
	client.WithToken(admin).GetJSON("/api/devolucion/999999").AssertStatus(404).
		AssertJSONPath("message", "No existe la devolución 999999")
	if got := stockEn(t, ctx, producto, almacen); got != "10" {
		t.Errorf("rechazar no mueve stock: %s", got)
	}
}

func TestCotizacionSeDescartaYRespetaLasRutasDelVendedor(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	admin := token(t, conUsuario(t, ctx, "Administrador"))
	vendedor := conUsuario(t, ctx, "Vendedor cotizaciones", [2]string{"fact.cotizaciones", "ver"})
	if _, err := db.Exec(ctx, `insert into UsuarioAlcances (UsuarioId, Submodulo, Alcance, ConcedidoEn)
		values (?, 'fact.pedidos', 'misclientes', utc_timestamp(6))`, vendedor.ID); err != nil {
		t.Fatal(err)
	}
	ruta := conRuta(t, ctx, "Ruta cotizaciones")
	cliente := conCliente(t, ctx, "70001111", "Bodega cotización", true)
	producto := conProductoConStock(t, ctx, "CT1", conUnidad(t, ctx, "UNDCT", "Unidad CT", true))
	if _, err := db.Exec(ctx, `insert into ProductoPresentaciones (ProductoId, UnidadId, Nombre, Factor, EsCompra, EsVenta,
		PredeterminadaVenta, PredeterminadaCompra, Activo) values (?, ?, 'Caja x12', 12, 0, 1, 1, 0, 1)`,
		producto.ID, producto.UnidadBaseId); err != nil {
		t.Fatal(err)
	}
	presentacion, _ := db.SelectOne[int64](ctx, "select Id from ProductoPresentaciones where ProductoId = ?", producto.ID)
	cot := models.Cotizacion{Numero: "CT-T1", ClienteId: cliente.ID, Fecha: net.Ahora(), Estado: servicios.CotizacionEnEspera,
		Total: net.D("24")}
	crear(t, ctx, &cot)
	crear(t, ctx, &models.CotizacionDetalle{CotizacionId: cot.ID, ProductoId: producto.ID, PresentacionId: presentacion,
		Cantidad: net.D("2"), PrecioPresentacion: net.D("12"), Subtotal: net.D("24")})
	id := strconv.FormatInt(cot.ID, 10)

	client.WithToken(admin).GetJSON("/api/cotizacion?estado=EN_ESPERA").AssertOK().AssertJSONCount("", 1).
		AssertJSONPath("0.cliente", "Bodega cotización").AssertJSONPath("0.detalle.0.presentacion", "Caja x12").
		AssertJSONPath("0.detalle.0.factor", 12)

	// El cliente no es de sus rutas ni la cotización le llegó a él: para el vendedor no existe.
	vt := token(t, vendedor)
	client.WithToken(vt).GetJSON("/api/cotizacion").AssertOK().AssertJSONCount("", 0)
	client.WithToken(vt).GetJSON("/api/cotizacion/"+id).AssertStatus(404).
		AssertJSONPath("message", "No existe la cotización "+id)
	if _, err := db.Exec(ctx, "update Clientes set RutaId = ? where Id = ?", ruta.ID, cliente.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(ctx, "insert into UsuarioRutas (UsuarioId, RutaId) values (?, ?)", vendedor.ID, ruta.ID); err != nil {
		t.Fatal(err)
	}
	client.WithToken(vt).GetJSON("/api/cotizacion/"+id).AssertOK().AssertJSONPath("ruta", "Ruta cotizaciones")
	client.WithToken(vt).PatchJSON("/api/cotizacion/"+id+"/descartar", map[string]any{"motivo": "x"}).AssertStatus(403)

	client.WithToken(admin).PatchJSON("/api/cotizacion/"+id+"/descartar", map[string]any{"motivo": "   "}).
		AssertStatus(400).AssertJSONPath("message", "Escribe por qué no se atiende: lo verá el cliente.")
	largo := make([]byte, 251)
	for i := range largo {
		largo[i] = 'a'
	}
	client.WithToken(admin).PatchJSON("/api/cotizacion/"+id+"/descartar", map[string]any{"motivo": string(largo)}).
		AssertStatus(400).AssertJSONPath("message", "El motivo puede tener hasta 250 caracteres.")
	client.WithToken(admin).PatchJSON("/api/cotizacion/"+id+"/descartar", map[string]any{"motivo": " Sin stock "}).AssertOK().
		AssertJSONPath("estado", servicios.CotizacionDescartada).AssertJSONPath("motivoDescarte", "Sin stock").
		AssertJSONPath("cerradaPor", "Administrador")
	client.WithToken(admin).PatchJSON("/api/cotizacion/"+id+"/descartar", map[string]any{"motivo": "otra vez"}).
		AssertStatus(400).AssertJSONPath("message", "Solo se puede descartar una cotización en espera.")
}

func TestDeudaAnteriorSeImportaCobraYAnulaElCobro(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	admin := token(t, conUsuario(t, ctx, "Administrador"))
	ruta := conRuta(t, ctx, "Ruta deudas")
	banco := conCuenta(t, ctx, "Banco deudas", "BANCO", "100", nil)
	metodo := conMetodo(t, ctx, "Transferencia deudas", "TRANSFERENCIA", &banco)

	deuda := func(tipo string, origen int, total float64, pagos ...map[string]any) map[string]any {
		return map[string]any{"tipo": tipo, "origenId": origen, "documento": " F001-" + strconv.Itoa(origen) + " ",
			"nombre": "", "fecha": "2024-09-20T10:30:00", "total": total, "rutaAnterior": ruta.Nombre,
			"detalle": []map[string]any{{"producto": "Arroz", "cantidad": 2, "precio": 25, "subtotal": 50}},
			"pagos":   append([]map[string]any{}, pagos...)}
	}
	lote := map[string]any{"deudas": []map[string]any{
		deuda("cobrar", 9001, 50, map[string]any{"fecha": "2024-09-21T00:00:00", "monto": 10, "metodo": "Yape"}),
		deuda("COBRAR", 9001, 50),
		deuda("PAGAR", 9002, 80),
		deuda("COBRAR", 9003, 30, map[string]any{"fecha": "2024-09-21T00:00:00", "monto": 30}),
		deuda("OTRO", 9004, 30),
	}}
	client.WithToken(admin).PostJSON("/api/deuda-anterior/importar", lote).AssertOK().
		AssertJSONPath("creadas", 2).AssertJSONPath("yaEstaban", 1).AssertJSONPath("omitidas", 2).
		AssertJSONPath("rutasActualizadas", 0)
	client.WithToken(admin).PostJSON("/api/deuda-anterior/importar", lote).AssertOK().
		AssertJSONPath("creadas", 0).AssertJSONPath("yaEstaban", 3)

	client.WithToken(admin).GetJSON("/api/deuda-anterior").AssertStatus(400).
		AssertJSONPath("errors.tipo.0", "The tipo field is required.")
	client.WithToken(admin).GetJSON("/api/deuda-anterior?tipo=nada").AssertStatus(400).
		AssertJSONPath("message", "Elige COBRAR o PAGAR.")
	lista := client.WithToken(admin).GetJSON("/api/deuda-anterior?tipo=cobrar").AssertOK().AssertJSONCount("", 1).
		AssertJSONPath("0.documento", "F001-9001").AssertJSONPath("0.nombre", "Sin nombre").
		AssertJSONPath("0.saldo", 40).AssertJSONPath("0.ruta", "Ruta deudas").AssertJSONPath("0.fecha", "2024-09-20T00:00:00").
		JSON[[]struct {
		ID int64 `json:"id"`
	}]()
	id := strconv.FormatInt(lista[0].ID, 10)

	client.WithToken(admin).PostJSON("/api/deuda-anterior/"+id+"/pagos", map[string]any{"metodoPagoId": metodo, "monto": 41}).
		AssertStatus(400).AssertJSONPath("message", "Solo falta S/ 40.00: no se puede registrar más que eso.")
	client.WithToken(admin).PostJSON("/api/deuda-anterior/"+id+"/pagos", map[string]any{"metodoPagoId": metodo, "monto": 0}).
		AssertStatus(400).AssertJSONPath("message", "El monto tiene que ser mayor que cero.")
	ficha := client.WithToken(admin).PostJSON("/api/deuda-anterior/"+id+"/pagos",
		map[string]any{"metodoPagoId": metodo, "monto": 15.5, "nota": " a cuenta "}).AssertOK().
		AssertJSONPath("saldo", 24.5).AssertJSONPath("pagos.1.nota", "a cuenta").AssertJSONPath("pagos.1.usuario", "Administrador").
		JSON[struct {
		Pagos []struct {
			ID int64 `json:"id"`
		} `json:"pagos"`
	}]()
	if got := saldoDe(t, ctx, banco); got != "115.5" && got != "115.50" {
		t.Errorf("saldo del banco tras cobrar: %s", got)
	}
	client.WithToken(admin).GetJSON("/api/deuda-anterior/resumen").AssertOK().
		AssertJSONPath("porCobrar", 24.5).AssertJSONPath("cobrado", 15.5).AssertJSONPath("soloMisRutas", false)

	historial := strconv.FormatInt(ficha.Pagos[0].ID, 10)
	cobro := strconv.FormatInt(ficha.Pagos[1].ID, 10)
	client.WithToken(admin).PostJSON("/api/deuda-anterior/pagos/"+historial+"/anular", nil).
		AssertStatus(400).AssertJSONPath("message", "Los pagos del sistema anterior son historial: no se anulan aquí.")
	client.WithToken(admin).PostJSON("/api/deuda-anterior/pagos/"+cobro+"/anular", nil).AssertOK().
		AssertJSONPath("saldo", 40).AssertJSONPath("pagos.1.anulado", true)
	client.WithToken(admin).PostJSON("/api/deuda-anterior/pagos/"+cobro+"/anular", nil).
		AssertStatus(409).AssertJSONPath("message", "Ese pago ya está anulado.")
	if got := saldoDe(t, ctx, banco); got != "100" && got != "100.00" {
		t.Errorf("saldo del banco tras anular: %s", got)
	}

	// Un vendedor con "mis clientes" solo ve las de cobrar de sus rutas.
	vendedor := conUsuario(t, ctx, "Vendedor deudas", [2]string{"finanzas.deudasanteriores", "ver"})
	if _, err := db.Exec(ctx, `insert into UsuarioAlcances (UsuarioId, Submodulo, Alcance, ConcedidoEn)
		values (?, 'finanzas.deudasanteriores', 'misclientes', utc_timestamp(6))`, vendedor.ID); err != nil {
		t.Fatal(err)
	}
	vt := token(t, vendedor)
	client.WithToken(vt).GetJSON("/api/deuda-anterior?tipo=COBRAR").AssertOK().AssertJSONCount("", 0)
	client.WithToken(vt).GetJSON("/api/deuda-anterior/"+id).AssertStatus(404).
		AssertJSONPath("message", "Esa deuda no existe o no es de tus rutas.")
	client.WithToken(vt).GetJSON("/api/deuda-anterior/resumen").AssertOK().AssertJSONPath("soloMisRutas", true)
}
