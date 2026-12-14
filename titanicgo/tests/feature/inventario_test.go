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

// conMotivosDelSistema siembra los motivos que el motor busca por su Id fijo.
func conMotivosDelSistema(t *testing.T, ctx context.Context) {
	t.Helper()
	for _, m := range []struct {
		id           int64
		codigo, tipo string
	}{{1, "CARGA_INICIAL", "ENTRADA"}, {2, "COMPRA", "ENTRADA"}, {3, "VENTA", "SALIDA"}, {6, "DEV_PROVEEDOR", "SALIDA"},
		{11, "MERMA", "SALIDA"}, {18, "DEV_CLIENTE", "ENTRADA"}} {
		if _, err := db.Exec(ctx, `insert into MotivosMovimiento (Id, Codigo, Nombre, Tipo, DelSistema, PideCosto, Activo, FechaCreacion)
			values (?, ?, ?, ?, 1, ?, 1, utc_timestamp(6))`, m.id, m.codigo, m.codigo, m.tipo, m.tipo == "ENTRADA"); err != nil {
			t.Fatal(err)
		}
	}
}

// conEntrada registra una entrada con su capa, como lo haría un ajuste o una recepción.
func conEntrada(t *testing.T, ctx context.Context, doc *models.DocumentoInventario, productoID int64, cantidad, costo string,
	fecha time.Time, compraDetalleID *int64) models.MovimientoInventario {
	t.Helper()
	if doc.ID == 0 {
		if err := servicios.InventarioCrearDocumento(ctx, doc); err != nil {
			t.Fatal(err)
		}
	}
	m := models.MovimientoInventario{DocumentoId: doc.ID, ProductoId: productoID, AlmacenId: doc.AlmacenId,
		MotivoId: doc.MotivoId, Tipo: servicios.InvEntrada, CantidadPresentacion: net.D(cantidad), Cantidad: net.D(cantidad),
		CostoUnitario: net.D(costo), CostoTotal: net.D(cantidad).Por(net.D(costo)), Fecha: net.Fecha{Time: fecha},
		CompraDetalleId: compraDetalleID}
	if err := servicios.InventarioCrearMovimiento(ctx, &m); err != nil {
		t.Fatal(err)
	}
	if _, err := servicios.InventarioEntrada(ctx, &m, servicios.EntradaCapa{Origen: servicios.InvOrigenAjuste}); err != nil {
		t.Fatal(err)
	}
	return m
}

func disponibles(t *testing.T, ctx context.Context, productoID int64) []string {
	t.Helper()
	capas, err := db.Select[net.Decimal](ctx, "select CantidadDisponible from CapasCosto where ProductoId = ? order by Fecha, Id", productoID)
	if err != nil {
		t.Fatal(err)
	}
	texto := make([]string, len(capas))
	for i, c := range capas {
		texto[i] = sinCeros(c)
	}
	return texto
}

// sinCeros quita los ceros de la escala para comparar cantidades: 5.0000 → 5.
func sinCeros(d net.Decimal) string {
	s := d.String()
	if strings.Contains(s, ".") {
		s = strings.TrimRight(strings.TrimRight(s, "0"), ".")
	}
	return s
}

func igual(t *testing.T, que string, obtenido net.Decimal, esperado string) {
	t.Helper()
	if obtenido.Cmp(net.D(esperado).Decimal) != 0 {
		t.Errorf("%s: %s, se esperaba %s", que, obtenido, esperado)
	}
}

func TestInventarioVentaConsumeFIFOYLasDevolucionesReponenSuCosto(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	admin := token(t, conUsuario(t, ctx, "Administrador"))
	conMotivosDelSistema(t, ctx)
	almacenID := conAlmacen(t, ctx, "A1")
	producto := models.Producto{Codigo: "P1", Nombre: "Aceite", UnidadBaseId: conUnidad(t, ctx, "KG", "Kilo", true),
		ControlaStock: true, StockMinimo: net.D("8"), Activo: true, FechaCreacion: net.Ahora()}
	crear(t, ctx, &producto)
	ahora := time.Now().UTC()

	carga := models.DocumentoInventario{Tipo: servicios.InvAjuste, AlmacenId: almacenID, MotivoId: servicios.InvMotivoCargaInicial,
		Fecha: net.Fecha{Time: ahora.AddDate(0, 0, -3)}}
	conEntrada(t, ctx, &carga, producto.ID, "10", "2", ahora.AddDate(0, 0, -3), nil)
	conEntrada(t, ctx, &carga, producto.ID, "10", "3", ahora.AddDate(0, 0, -2), nil)
	if carga.Numero != "AJ-0001" {
		t.Errorf("número del ajuste: %s", carga.Numero)
	}

	// La venta se lleva lo más antiguo primero: 10 a 2 y 5 a 3. La línea anulada no sale.
	cliente := conCliente(t, ctx, "12345678", "Cliente", true)
	nota := models.NotaVenta{Numero: "NV-1", ClienteId: cliente.ID, AlmacenId: almacenID, Fecha: net.Fecha{Time: ahora.AddDate(0, 0, -1)},
		Estado: "CONFIRMADA", FormaPago: "CONTADO", FechaCreacion: net.Ahora()}
	crear(t, ctx, &nota)
	linea := models.NotaVentaDetalle{NotaVentaId: nota.ID, ProductoId: producto.ID, CantidadPresentacion: net.D("15"),
		Cantidad: net.D("15"), PrecioUnitario: net.D("4"), PrecioPresentacion: net.D("4")}
	anulada := models.NotaVentaDetalle{NotaVentaId: nota.ID, ProductoId: producto.ID, CantidadPresentacion: net.D("100"),
		Cantidad: net.D("100"), PrecioUnitario: net.D("4"), PrecioPresentacion: net.D("4"), Anulado: true}
	crear(t, ctx, &linea)
	crear(t, ctx, &anulada)

	salida, err := servicios.InventarioSalidaVenta(ctx, nota, []models.NotaVentaDetalle{linea, anulada}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if salida.Numero != "SV-0001" || salida.Lineas != 1 || len(salida.Detalle) != 1 {
		t.Fatalf("salida: %+v", salida)
	}
	igual(t, "costo total de la venta", salida.Detalle[0].CostoTotal, "35")
	igual(t, "costo unitario de la venta", salida.Detalle[0].CostoUnitario, "2.3333")
	if got := disponibles(t, ctx, producto.ID); strings.Join(got, ",") != "0,5" {
		t.Errorf("capas después de vender: %v", got)
	}
	consumos, _ := db.SelectOne[int](ctx, "select count(*) from ConsumosCapa")
	if consumos != 2 {
		t.Errorf("consumos: %d", consumos)
	}

	// Lo que no alcanza no sale, y no deja nada a medias: el savepoint se deshace entero.
	otra := nota
	otra.ID, otra.Numero = 0, "NV-2"
	crear(t, ctx, &otra)
	mucho := models.NotaVentaDetalle{NotaVentaId: otra.ID, ProductoId: producto.ID, CantidadPresentacion: net.D("6"),
		Cantidad: net.D("6"), PrecioUnitario: net.D("4"), PrecioPresentacion: net.D("4")}
	crear(t, ctx, &mucho)
	if _, err := servicios.InventarioSalidaVenta(ctx, otra, []models.NotaVentaDetalle{mucho}, nil); err == nil ||
		err.Error() != "'Aceite': se pidieron 6.0000 KG y quedan 5.0000." {
		t.Errorf("sin stock: %v", err)
	}
	documentos, _ := db.SelectOne[int](ctx, "select count(*) from DocumentosInventario")
	if documentos != 2 {
		t.Errorf("documentos tras el fallo: %d", documentos)
	}

	// Devolver 5 los reparte como salieron (10 y 5 de 15): 3.3333 a 2 y 1.6667 a 3.
	dev := models.Devolucion{Numero: "DV-1", NotaVentaId: nota.ID, AlmacenId: almacenID}
	repuesta, err := servicios.InventarioDevolucionCliente(ctx, dev, []servicios.LineaDevolucionCliente{{
		Detalle: models.DevolucionDetalle{CantidadPresentacion: net.D("5"), Cantidad: net.D("5"), ReingresaStock: true}, Venta: &linea}}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if repuesta.Numero != "DC-0001" || *repuesta.Observacion != "Devolución DV-1" {
		t.Errorf("devolución: %+v", repuesta)
	}
	igual(t, "costo de lo devuelto", repuesta.Detalle[0].CostoTotal, "11.6667")
	if got := disponibles(t, ctx, producto.ID); strings.Join(got, ",") != "3.3333,6.6667" {
		t.Errorf("capas después de la devolución: %v", got)
	}

	// Lo dañado entra y sale como merma: el stock no cambia, pero queda el registro.
	danado, err := servicios.InventarioDevolucionCliente(ctx, dev, []servicios.LineaDevolucionCliente{{
		Detalle: models.DevolucionDetalle{CantidadPresentacion: net.D("1"), Cantidad: net.D("1")}, Venta: &linea}}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if danado.Lineas != 2 || danado.Detalle[1].Tipo != servicios.InvSalida {
		t.Errorf("devolución dañada: %+v", danado.Detalle)
	}
	if _, err := servicios.InventarioDevolucionCliente(ctx, dev, []servicios.LineaDevolucionCliente{{}}, nil); err == nil ||
		err.Error() != "La línea devuelta no tiene su línea de venta." {
		t.Errorf("línea sin venta: %v", err)
	}
	if _, err := servicios.InventarioRecojo(ctx, models.RecojoVenta{NotaVentaId: nota.ID}, "", nil); err == nil ||
		err.Error() != "El recojo todavía no tiene almacén: hay que verificarlo primero." {
		t.Errorf("recojo sin almacén: %v", err)
	}

	// Stock y kardex por HTTP: el saldo es el acumulado del libro y la reserva no lo mueve.
	pid := strconv.FormatInt(producto.ID, 10)
	alm := strconv.FormatInt(almacenID, 10)
	client.WithToken(admin).GetJSON("/api/inventario/stock/"+pid+"?almacenId="+alm).AssertOK().
		AssertJSONPath("stock", 10).AssertJSONPath("costoActual", 2).AssertJSONPath("bajoMinimo", false).
		AssertJSONPath("capas.0.cantidadDisponible", 3).AssertJSONPath("capas.1.cantidadDisponible", 7)
	client.WithToken(admin).GetJSON("/api/inventario/stock/resumen").AssertOK().AssertJSONPath("conStock", 1)
	client.WithToken(admin).PostJSON("/api/inventario/kardex/listar?almacenId="+alm, map[string]any{"pagina": 1, "porPagina": 3}).
		AssertOK().AssertJSONPath("total", 6).
		AssertJSONPath("items.0.tipo", "SALIDA").AssertJSONPath("items.0.motivo", "MERMA").AssertJSONPath("items.0.saldo", 10).
		AssertJSONPath("items.1.saldoAnterior", 10).AssertJSONPath("items.1.saldo", 11).AssertJSONPath("items.2.saldo", 10)
	client.WithToken(admin).PostJSON("/api/inventario/kardex/listar", map[string]any{"pagina": 1, "porPagina": 3, "sentido": "asc"}).
		AssertOK().AssertJSONPath("items.0.saldoAnterior", 0).AssertJSONPath("items.0.saldo", 10).
		AssertJSONPath("items.0.valorizado", 20)
	client.WithToken(admin).PostJSON("/api/inventario/documentos/listar?familia=AJUSTE", map[string]any{}).
		AssertOK().AssertJSONPath("total", 1).AssertJSONPath("items.0.total", 50).AssertJSONPath("items.0.lineas", 2)
}

func TestInventarioDevolucionAlProveedorSaleDeLoQueEntroPorEsaCompra(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	conMotivosDelSistema(t, ctx)
	almacenID := conAlmacen(t, ctx, "A1")
	producto := models.Producto{Codigo: "P1", Nombre: "Arroz", UnidadBaseId: conUnidad(t, ctx, "KG", "Kilo", true),
		ControlaStock: true, StockMinimo: net.D("0"), Activo: true, FechaCreacion: net.Ahora()}
	crear(t, ctx, &producto)
	proveedor := models.Proveedor{Nombre: "Molino", Documento: "20123456789", TipoDoc: "RUC", Activo: true, FechaCreacion: net.Ahora()}
	crear(t, ctx, &proveedor)
	compra := models.Compra{Numero: "CP-0001", ProveedorId: proveedor.ID, Fecha: net.Ahora(), Estado: "RECIBIDA_TOTAL",
		FechaCreacion: net.Ahora(), FormaPago: "CONTADO", TipoComprobante: "FACTURA"}
	crear(t, ctx, &compra)
	detalle := models.CompraDetalle{CompraId: compra.ID, ProductoId: producto.ID, CantidadPresentacion: net.D("4"),
		Cantidad: net.D("4"), CostoUnitario: net.D("5"), CantidadRecibida: net.D("4")}
	crear(t, ctx, &detalle)
	ahora := time.Now().UTC()

	carga := models.DocumentoInventario{Tipo: servicios.InvAjuste, AlmacenId: almacenID, MotivoId: servicios.InvMotivoCargaInicial,
		Fecha: net.Fecha{Time: ahora.AddDate(0, 0, -5)}}
	conEntrada(t, ctx, &carga, producto.ID, "10", "1", ahora.AddDate(0, 0, -5), nil)
	recepcion := models.DocumentoInventario{Tipo: servicios.InvRecepcion, AlmacenId: almacenID, MotivoId: servicios.InvMotivoCompra,
		Fecha: net.Ahora(), CompraId: &compra.ID}
	conEntrada(t, ctx, &recepcion, producto.ID, "4", "5", ahora, &detalle.ID)

	// Aunque la carga inicial es más antigua, se devuelve primero lo que entró por esta compra, a su costo.
	doc, err := servicios.InventarioDevolucionProveedor(ctx, "DVP-1", compra, almacenID,
		[]servicios.LineaDevolucionProveedor{{Detalle: detalle, Cantidad: net.D("5")}}, net.Ahora(), nil)
	if err != nil {
		t.Fatal(err)
	}
	if doc.Numero != "SP-0001" || *doc.Observacion != "Devolución DVP-1 de la compra CP-0001" {
		t.Errorf("documento: %+v", doc)
	}
	mov, err := db.SelectOne[models.MovimientoInventario](ctx, "select * from MovimientosInventario where DocumentoId = ?", doc.ID)
	if err != nil {
		t.Fatal(err)
	}
	igual(t, "costo devuelto", mov.CostoTotal, "21")
	igual(t, "costo unitario devuelto", mov.CostoUnitario, "4.2")
	if mov.CompraDetalleId != nil {
		t.Error("la devolución no debe quedar enlazada a la línea de compra")
	}
	if got := disponibles(t, ctx, producto.ID); strings.Join(got, ",") != "9,0" {
		t.Errorf("capas después de devolver: %v", got)
	}

	if _, err := servicios.InventarioDevolucionProveedor(ctx, "DVP-2", compra, almacenID,
		[]servicios.LineaDevolucionProveedor{{Detalle: detalle, Cantidad: net.D("50")}}, net.Ahora(), nil); err == nil ||
		err.Error() != "'Arroz': se quieren devolver 50 KG y en Almacén A1 quedan 9.0000." {
		t.Errorf("sin stock: %v", err)
	}
	if _, err := db.Exec(ctx, "update Almacenes set Activo = 0 where Id = ?", almacenID); err != nil {
		t.Fatal(err)
	}
	if _, err := servicios.InventarioDevolucionProveedor(ctx, "DVP-3", compra, almacenID, nil, net.Ahora(), nil); err == nil ||
		err.Error() != "El almacén está desactivado" {
		t.Errorf("almacén inactivo: %v", err)
	}
}

func TestInventarioAlmacenesYMotivosCuidanSusReglas(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	admin := client.WithToken(token(t, conUsuario(t, ctx, "Administrador")))

	// El primero es el principal aunque no lo pida; marcar otro le quita la marca.
	primero := admin.PostJSON("/api/almacen", map[string]any{"codigo": " a1 ", "nombre": "Central", "tipo": "tienda"}).
		AssertStatus(201).AssertJSONPath("codigo", "A1").AssertJSONPath("tipoEtiqueta", "Tienda").
		AssertJSONPath("esPrincipal", true).JSON[struct {
		ID int64 `json:"id"`
	}]()
	segundo := admin.PostJSON("/api/almacen", map[string]any{"codigo": "A2", "nombre": "Otro", "esPrincipal": true}).
		AssertStatus(201).AssertJSONPath("tipo", "ALMACEN").AssertJSONPath("esPrincipal", true).JSON[struct {
		ID int64 `json:"id"`
	}]()
	admin.GetJSON("/api/almacen/"+strconv.FormatInt(primero.ID, 10)).AssertOK().AssertJSONPath("esPrincipal", false)
	admin.PostJSON("/api/almacen", map[string]any{"codigo": "a2", "nombre": "Dup"}).
		AssertStatus(409).AssertJSONPath("message", "Ya existe un almacén con ese código")
	admin.PutJSON("/api/almacen/"+strconv.FormatInt(segundo.ID, 10), map[string]any{"codigo": "A2", "nombre": "Otro"}).
		AssertStatus(400).AssertJSONPath("message", "Marca otro almacén como principal; este dejará de serlo automáticamente")
	admin.Delete("/api/almacen/"+strconv.FormatInt(segundo.ID, 10)).
		AssertStatus(400).AssertJSONPath("message", "El almacén principal no se elimina")
	admin.Delete("/api/almacen/" + strconv.FormatInt(primero.ID, 10)).AssertStatus(204)
	admin.GetJSON("/api/almacen/opciones").AssertOK().AssertJSONPath("0.codigo", "A2")

	conMotivosDelSistema(t, ctx)
	creado := admin.PostJSON("/api/motivo", map[string]any{"codigo": "regalo", "nombre": "Regalo", "tipo": "SALIDA"}).
		AssertOK().AssertJSONPath("codigo", "REGALO").AssertJSONPath("pideCosto", false).JSON[struct {
		ID int64 `json:"id"`
	}]()
	admin.PutJSON("/api/motivo/3", map[string]any{"codigo": "VENTA", "nombre": "Venta", "tipo": "SALIDA"}).
		AssertStatus(400).AssertJSONPath("message", "Los motivos del sistema no se modifican: los usa cada documento que mueve stock.")
	admin.PostJSON("/api/motivo", map[string]any{"codigo": "X", "nombre": "X", "tipo": "otro"}).
		AssertStatus(400).AssertJSONPath("errors.0", "El tipo debe ser ENTRADA o SALIDA")
	admin.Delete("/api/motivo/" + strconv.FormatInt(creado.ID, 10)).AssertStatus(204)
}
