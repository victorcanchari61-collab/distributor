package feature_test

import (
	"context"
	"strconv"
	"strings"
	"testing"

	"go.laravel.com/db"

	"app/models"
	"app/servicios"
	"app/support/net"
	"app/tests"
)

// conMotivosDeAjuste siembra, además de los del sistema, un motivo manual de entrada y uno de salida, y el
// de compra anulada que usa la anulación de una recepción.
func conMotivosDeAjuste(t *testing.T, ctx context.Context) {
	t.Helper()
	conMotivosDelSistema(t, ctx)
	for _, m := range []struct {
		id                   int64
		codigo, tipo         string
		delSistema, pideCost bool
	}{{5, "COMPRA_ANULADA", "SALIDA", true, false}, {9, "SOBRANTE", "ENTRADA", false, true}, {10, "FALTANTE", "SALIDA", false, false}} {
		if _, err := db.Exec(ctx, `insert into MotivosMovimiento (Id, Codigo, Nombre, Tipo, DelSistema, PideCosto, Activo, FechaCreacion)
			values (?, ?, ?, ?, ?, ?, 1, utc_timestamp(6))`, m.id, m.codigo, m.codigo, m.tipo, m.delSistema, m.pideCost); err != nil {
			t.Fatal(err)
		}
	}
}

func conProductoConStock(t *testing.T, ctx context.Context, codigo string, unidad int64) models.Producto {
	t.Helper()
	p := models.Producto{Codigo: codigo, Nombre: "Producto " + codigo, UnidadBaseId: unidad, ControlaStock: true,
		StockMinimo: net.D("0"), Activo: true, FechaCreacion: net.Ahora()}
	crear(t, ctx, &p)
	return p
}

type documentoPrueba struct {
	ID         int64  `json:"id"`
	Numero     string `json:"numero"`
	Estado     string `json:"estado"`
	AnuladoPor string `json:"anuladoPor"`
	Detalle    []struct {
		CostoUnitario net.Decimal `json:"costoUnitario"`
		CostoTotal    net.Decimal `json:"costoTotal"`
	} `json:"detalle"`
}

func TestAjusteRepartirFleteSalidaHeredaCostoYAnulacion(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	admin := token(t, conUsuario(t, ctx, "Administrador"))
	conMotivosDeAjuste(t, ctx)
	almacenID := conAlmacen(t, ctx, "A1")
	unidad := conUnidad(t, ctx, "KG", "Kilo", true)
	a := conProductoConStock(t, ctx, "PA", unidad)
	b := conProductoConStock(t, ctx, "PB", unidad)

	client.WithToken(admin).PostJSON("/api/inventario/ajustes", map[string]any{"flete": -1, "detalle": []any{map[string]any{"cantidad": 0}}}).
		AssertStatus(400).AssertJSONPath("errors", []string{"Elige el almacén", "Elige el motivo", "El flete no puede ser negativo",
		"Elige el producto", "La cantidad debe ser mayor que cero"})
	client.WithToken(admin).PostJSON("/api/inventario/ajustes", map[string]any{"almacenId": almacenID, "motivoId": servicios.InvMotivoCompra,
		"detalle": []any{map[string]any{"productoId": a.ID, "cantidad": 1}}}).
		AssertStatus(400).AssertJSONPath("message", "'COMPRA' lo genera un documento del sistema; no se elige en un ajuste.")

	// El flete (6) se reparte según el costo de cada línea: las dos pesan 20, así que cada una carga 3.
	entrada := client.WithToken(admin).PostJSON("/api/inventario/ajustes", map[string]any{"almacenId": almacenID, "motivoId": 9,
		"flete": 6, "observacion": "  conteo  ", "fecha": "2026-01-10T08:00:00", "detalle": []any{
			map[string]any{"productoId": a.ID, "cantidad": 2, "costoPresentacion": 10, "lote": " L1 ", "fechaVencimiento": "2027-01-31T00:00:00"},
			map[string]any{"productoId": b.ID, "cantidad": 4, "costoPresentacion": 5},
		}}).AssertOK().AssertJSONPath("numero", "AJ-0001").AssertJSONPath("observacion", "conteo").AssertJSONPath("total", 46).
		JSON[documentoPrueba]()
	igual(t, "costo unitario A", entrada.Detalle[0].CostoUnitario, "11.5")
	igual(t, "costo total A", entrada.Detalle[0].CostoTotal, "23")
	igual(t, "costo unitario B", entrada.Detalle[1].CostoUnitario, "5.75")
	lote, _ := db.SelectOne[string](ctx, "select Lote from CapasCosto where ProductoId = ?", a.ID)
	if lote != "L1" {
		t.Errorf("lote: %q", lote)
	}

	// La salida no declara costo: lo hereda de la capa que consume.
	salida := client.WithToken(admin).PostJSON("/api/inventario/ajustes", map[string]any{"almacenId": almacenID, "motivoId": 10,
		"detalle": []any{map[string]any{"productoId": a.ID, "cantidad": 1}}}).AssertOK().JSON[documentoPrueba]()
	igual(t, "costo heredado", salida.Detalle[0].CostoUnitario, "11.5")
	client.WithToken(admin).PostJSON("/api/inventario/ajustes", map[string]any{"almacenId": almacenID, "motivoId": 10,
		"detalle": []any{map[string]any{"productoId": a.ID, "cantidad": 5}}}).
		AssertStatus(400).AssertJSONPath("message", "'Producto PA': se pidieron 5 KG y quedan 1.0000.")

	// La entrada ya se usó en parte: no se puede anular sin descuadrar el costo de lo que salió.
	client.WithToken(admin).PatchJSON("/api/inventario/ajustes/"+strconv.FormatInt(entrada.ID, 10)+"/anular", nil).
		AssertStatus(400).AssertJSONPath("message", "No se puede anular: ya se vendió o se usó parte de esta mercadería. "+
		"Registra un ajuste de salida por la diferencia.")

	// Anular la salida devuelve la mercadería a la misma capa; luego sí se puede anular la entrada.
	client.WithToken(admin).PatchJSON("/api/inventario/ajustes/"+strconv.FormatInt(salida.ID, 10)+"/anular", nil).
		AssertOK().AssertJSONPath("numero", "AN-0001").AssertJSONPath("observacion", "Anula AJ-0002")
	if got := disponibles(t, ctx, a.ID); strings.Join(got, ",") != "2" {
		t.Errorf("capas de A tras anular la salida: %v", got)
	}
	client.WithToken(admin).PatchJSON("/api/inventario/ajustes/"+strconv.FormatInt(salida.ID, 10)+"/anular", nil).
		AssertStatus(400).AssertJSONPath("message", "El documento ya está anulado")
	client.WithToken(admin).PatchJSON("/api/inventario/ajustes/"+strconv.FormatInt(entrada.ID, 10)+"/anular", nil).AssertOK()
	if got := disponibles(t, ctx, b.ID); strings.Join(got, ",") != "0" {
		t.Errorf("capas de B tras anular la entrada: %v", got)
	}

	// El listado trae las anulaciones de la familia y dice quién anuló a quién.
	lista := client.WithToken(admin).GetJSON("/api/inventario/ajustes").AssertOK().JSON[[]documentoPrueba]()
	if len(lista) != 4 {
		t.Fatalf("listado: %d documentos", len(lista))
	}
	porNumero := map[string]documentoPrueba{}
	for _, d := range lista {
		porNumero[d.Numero] = d
	}
	if porNumero["AJ-0002"].Estado != "ANULADO" || porNumero["AJ-0002"].AnuladoPor != "AN-0001" {
		t.Errorf("AJ-0002 en el listado: %+v", porNumero["AJ-0002"])
	}
	client.WithToken(admin).GetJSON("/api/inventario/ajustes/99999").AssertStatus(404).AssertJSONPath("message", "No existe el documento 99999")
}

func TestRecepcionParcialSuAnulacionYLaCompraSegunLoRecibido(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	admin := token(t, conUsuario(t, ctx, "Administrador"))
	conMotivosDeAjuste(t, ctx)
	almacenID := conAlmacen(t, ctx, "A1")
	otroAlmacen := conAlmacen(t, ctx, "A2")
	unidad := conUnidad(t, ctx, "KG", "Kilo", true)
	a := conProductoConStock(t, ctx, "PA", unidad)
	b := conProductoConStock(t, ctx, "PB", unidad)
	proveedor := models.Proveedor{Nombre: "Molino", Documento: "20123456789", TipoDoc: "RUC", Activo: true, FechaCreacion: net.Ahora()}
	crear(t, ctx, &proveedor)
	compra := models.Compra{Numero: "CP-0001", ProveedorId: proveedor.ID, Fecha: net.Ahora(), Estado: servicios.EstadoCompraPendiente,
		FechaCreacion: net.Ahora(), FormaPago: "CONTADO", TipoComprobante: "FACTURA"}
	crear(t, ctx, &compra)
	la := models.CompraDetalle{CompraId: compra.ID, ProductoId: a.ID, CantidadPresentacion: net.D("10"), Cantidad: net.D("10"),
		CostoUnitario: net.D("3"), CantidadRecibida: net.D("0")}
	lb := models.CompraDetalle{CompraId: compra.ID, ProductoId: b.ID, CantidadPresentacion: net.D("5"), Cantidad: net.D("5"),
		CostoUnitario: net.D("2"), CantidadRecibida: net.D("0")}
	crear(t, ctx, &la)
	crear(t, ctx, &lb)
	piso := models.UbicacionAlmacen{AlmacenId: almacenID, Tipo: "PISO", Codigo: "P1", Activo: true, FechaCreacion: net.Ahora()}
	ajeno := models.UbicacionAlmacen{AlmacenId: otroAlmacen, Tipo: "PISO", Codigo: "P1", Activo: true, FechaCreacion: net.Ahora()}
	crear(t, ctx, &piso)
	crear(t, ctx, &ajeno)
	recibir := func(lineas ...map[string]any) map[string]any {
		return map[string]any{"compraId": compra.ID, "almacenId": almacenID, "detalle": lineas}
	}
	estado := func() string {
		e, _ := db.SelectOne[string](ctx, "select Estado from Compras where Id = ?", compra.ID)
		return e
	}

	client.WithToken(admin).PostJSON("/api/inventario/recepciones", map[string]any{"detalle": []any{map[string]any{}}}).
		AssertStatus(400).AssertJSONPath("errors", []string{"Elige la compra", "Elige el almacén", "Elige la línea a recibir",
		"La cantidad debe ser mayor que cero"})
	client.WithToken(admin).PostJSON("/api/inventario/recepciones", recibir(map[string]any{"compraDetalleId": la.ID, "cantidad": 1, "ubicacionId": ajeno.ID})).
		AssertStatus(400).AssertJSONPath("message", "Uno de los lugares elegidos no es de este almacén o está desactivado.")
	client.WithToken(admin).PostJSON("/api/inventario/recepciones", recibir(map[string]any{"compraDetalleId": la.ID, "cantidad": 11})).
		AssertStatus(400).AssertJSONPath("message", "'Producto PA': quedan 10.0000 KG por recibir, no se puede recibir más que eso.")

	// Llega una parte de A, y queda puesto en el piso elegido.
	primera := client.WithToken(admin).PostJSON("/api/inventario/recepciones",
		recibir(map[string]any{"compraDetalleId": la.ID, "cantidad": 4, "lote": "R1", "ubicacionId": piso.ID})).
		AssertOK().AssertJSONPath("numero", "RC-0001").AssertJSONPath("compra", "CP-0001").AssertJSONPath("total", 12).
		JSON[documentoPrueba]()
	if estado() != servicios.EstadoCompraRecibidaParcial {
		t.Errorf("estado tras recibir una parte: %s", estado())
	}
	ubicados, _ := db.SelectOne[int](ctx, "select count(*) from ProductosUbicacion where ProductoId = ? and UbicacionId = ?", a.ID, piso.ID)
	if ubicados != 1 {
		t.Errorf("producto ubicado: %d", ubicados)
	}

	// Llega todo lo que faltaba: la compra queda recibida por completo y no admite otra recepción.
	client.WithToken(admin).PostJSON("/api/inventario/recepciones", recibir(
		map[string]any{"compraDetalleId": la.ID, "cantidad": 6}, map[string]any{"compraDetalleId": lb.ID, "cantidad": 5})).AssertOK()
	if estado() != servicios.EstadoCompraRecibidaTotal {
		t.Errorf("estado tras recibir todo: %s", estado())
	}
	client.WithToken(admin).PostJSON("/api/inventario/recepciones", recibir(map[string]any{"compraDetalleId": lb.ID, "cantidad": 1})).
		AssertStatus(400).AssertJSONPath("message", "Esta compra ya se recibió por completo.")

	// Anular la primera recepción: la línea vuelve a deber esas 4 y la compra vuelve a parcial.
	client.WithToken(admin).PatchJSON("/api/inventario/recepciones/"+strconv.FormatInt(primera.ID, 10)+"/anular", nil).
		AssertOK().AssertJSONPath("tipo", "ANULACION").AssertJSONPath("detalle.0.tipo", "SALIDA")
	recibida, _ := db.SelectOne[net.Decimal](ctx, "select CantidadRecibida from CompraDetalle where Id = ?", la.ID)
	igual(t, "recibido de A tras anular", recibida, "6")
	if estado() != servicios.EstadoCompraRecibidaParcial {
		t.Errorf("estado tras anular: %s", estado())
	}
	motivo, _ := db.SelectOne[int64](ctx, "select MotivoId from MovimientosInventario where MovimientoOrigenId is not null")
	if motivo != 5 {
		t.Errorf("motivo del espejo: %d", motivo)
	}
	if got := client.WithToken(admin).GetJSON("/api/inventario/recepciones").AssertOK().JSON[[]documentoPrueba](); len(got) != 3 {
		t.Errorf("listado de recepciones: %d", len(got))
	}
}
