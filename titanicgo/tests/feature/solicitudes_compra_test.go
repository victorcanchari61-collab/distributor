package feature_test

import (
	"strconv"
	"testing"

	"go.laravel.com/db"

	"app/models"
	"app/servicios"
	"app/support/net"
	"app/tests"
)

type solicitudPrueba struct {
	ID      int64  `json:"id"`
	Numero  string `json:"numero"`
	Estado  string `json:"estado"`
	Lineas  int    `json:"lineas"`
	Detalle []struct {
		Factor   net.Decimal `json:"factor"`
		Cantidad net.Decimal `json:"cantidad"`
	} `json:"detalle"`
}

func TestSolicitudCompraDelBorradorAlRechazo(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	almacen := conAlmacen(t, ctx, "A1")
	producto := conProductoConStock(t, ctx, "P1", conUnidad(t, ctx, "KG", "Kilo", true))
	saco := models.ProductoPresentacion{ProductoId: producto.ID, UnidadId: producto.UnidadBaseId, Nombre: "Saco 50 kg",
		Factor: net.D("50.0000"), EsCompra: true, Activo: true}
	crear(t, ctx, &saco)

	pide := token(t, conUsuario(t, ctx, "Almacenero",
		[2]string{"compras.solicitudes", "ver"}, [2]string{"compras.solicitudes", "crear"},
		[2]string{"compras.solicitudes", "editar"}, [2]string{"compras.solicitudes", "anular"}))
	admin := token(t, conUsuario(t, ctx, "Administrador"))

	borrador := client.WithToken(pide).PostJSON("/api/solicitudcompra", map[string]any{
		"almacenId": almacen, "urgencia": " urgente ",
		"detalle": []map[string]any{{"productoId": producto.ID, "presentacionId": saco.ID, "cantidad": 2}},
	}).AssertStatus(201).AssertJSONPath("numero", "SC-0001").AssertJSONPath("estado", "BORRADOR").
		AssertJSONPath("urgencia", "URGENTE").JSON[solicitudPrueba]()
	if got := borrador.Detalle[0].Factor.String(); got != "50" {
		t.Fatalf("factor = %s, quiere 50", got)
	}
	if got := borrador.Detalle[0].Cantidad.String(); got != "100.0000" {
		t.Fatalf("cantidad = %s, quiere 100.0000", got)
	}
	ruta := "/api/solicitudcompra/" + strconv.FormatInt(borrador.ID, 10)

	// Un borrador es de quien lo escribe: ni el administrador lo ve hasta que se envía.
	client.WithToken(admin).GetJSON(ruta).AssertStatus(404)
	client.WithToken(admin).GetJSON("/api/solicitudcompra").AssertJSONCount("", 0)
	client.WithToken(admin).PostJSON(ruta+"/rechazar", map[string]string{"motivo": "no"}).AssertStatus(404)

	client.WithToken(pide).PostJSON(ruta+"/enviar", nil).AssertOK().AssertJSONPath("estado", "PENDIENTE")
	client.WithToken(pide).PostJSON(ruta+"/enviar", nil).AssertStatus(400).
		AssertJSONPath("message", "La SC-0001 ya no es un borrador: está pendiente.")
	client.WithToken(admin).GetJSON("/api/solicitudcompra").AssertJSONCount("", 1)

	// Rechazar es de quien atiende (confirmar), no de quien pide.
	client.WithToken(pide).PostJSON(ruta+"/rechazar", map[string]string{"motivo": "x"}).AssertStatus(403)
	client.WithToken(admin).PostJSON(ruta+"/rechazar", map[string]string{"motivo": "  "}).AssertStatus(400).
		AssertJSONPath("errors.0", "Escribe por qué se rechaza")
	client.WithToken(admin).PostJSON(ruta+"/rechazar", map[string]string{"motivo": " sin presupuesto "}).AssertOK().
		AssertJSONPath("estado", "RECHAZADA").AssertJSONPath("motivoRechazo", "sin presupuesto")
	client.WithToken(pide).DeleteJSON(ruta).AssertStatus(400).
		AssertJSONPath("message", "Solo se puede anular una solicitud en borrador o pendiente. La SC-0001 está rechazada.")

	// La siguiente sigue la numeración, y una pendiente se corrige y se anula.
	otra := client.WithToken(pide).PostJSON("/api/solicitudcompra", map[string]any{
		"almacenId": almacen, "enviar": true, "detalle": []map[string]any{{"productoId": producto.ID, "cantidad": 3}},
	}).AssertStatus(201).AssertJSONPath("numero", "SC-0002").AssertJSONPath("estado", "PENDIENTE").JSON[solicitudPrueba]()
	rutaOtra := "/api/solicitudcompra/" + strconv.FormatInt(otra.ID, 10)
	client.WithToken(pide).PutJSON(rutaOtra, map[string]any{
		"almacenId": almacen, "detalle": []map[string]any{{"productoId": producto.ID, "cantidad": 1}, {"productoId": producto.ID, "cantidad": 2}},
	}).AssertOK().AssertJSONPath("lineas", 2).AssertJSONCount("detalle", 2)
	client.WithToken(pide).DeleteJSON(rutaOtra).AssertStatus(204)
	client.WithToken(pide).GetJSON(rutaOtra).AssertJSONPath("estado", "ANULADA")

	lineas, err := db.SelectOne[int](ctx, "select count(*) from SolicitudCompraDetalle where SolicitudCompraId = ?", otra.ID)
	if err != nil || lineas != 2 {
		t.Fatalf("líneas guardadas = %d (%v), quiere 2: se reemplazan enteras", lineas, err)
	}
}

func TestSolicitudCompraValidaLoQueSePide(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	admin := token(t, conUsuario(t, ctx, "Administrador"))
	almacen := conAlmacen(t, ctx, "A1")
	inactivo := conProductoConStock(t, ctx, "P9", conUnidad(t, ctx, "KG", "Kilo", true))
	if _, err := db.Exec(ctx, "update Productos set Activo = 0 where Id = ?", inactivo.ID); err != nil {
		t.Fatal(err)
	}

	client.WithToken(admin).PostJSON("/api/solicitudcompra", map[string]any{"urgencia": "rapido",
		"detalle": []map[string]any{{"productoId": 0, "cantidad": 0}}}).AssertStatus(400).
		AssertJSONPath("errors", []string{"Elige el almacén para el que se pide", "La urgencia es NORMAL o URGENTE",
			"Elige el producto", "La cantidad tiene que ser mayor que cero"})
	client.WithToken(admin).PostJSON("/api/solicitudcompra", map[string]any{"almacenId": 999,
		"detalle": []map[string]any{{"productoId": inactivo.ID, "cantidad": 1}}}).AssertStatus(400).
		AssertJSONPath("message", "El almacén indicado no existe")
	client.WithToken(admin).PostJSON("/api/solicitudcompra", map[string]any{"almacenId": almacen,
		"detalle": []map[string]any{{"productoId": inactivo.ID, "cantidad": 1}}}).AssertStatus(400).
		AssertJSONPath("message", "'Producto P9' está desactivado: no se puede pedir.")
}

func TestSolicitudCompraAtendibleYAtendidaParaLaOrden(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	almacen := conAlmacen(t, ctx, "A1")
	s := models.SolicitudCompra{Numero: "SC-0001", AlmacenId: almacen, Urgencia: "NORMAL", Estado: "PENDIENTE",
		Fecha: net.Ahora(), FechaCreacion: net.Ahora()}
	crear(t, ctx, &s)

	if err := servicios.SolicitudCompraExigirAtendible(ctx, s.ID); err != nil {
		t.Fatalf("pendiente debería ser atendible: %v", err)
	}
	if err := servicios.SolicitudCompraMarcarAtendida(ctx, s.ID); err != nil {
		t.Fatal(err)
	}
	estado, _ := db.SelectOne[string](ctx, "select Estado from SolicitudesCompra where Id = ?", s.ID)
	if estado != "ATENDIDA" {
		t.Fatalf("estado = %s, quiere ATENDIDA", estado)
	}
	// Atendida también vale: de una misma solicitud salen varias órdenes, una por proveedor.
	if err := servicios.SolicitudCompraExigirAtendible(ctx, s.ID); err != nil {
		t.Fatalf("atendida debería seguir atendible: %v", err)
	}
	if _, err := db.Exec(ctx, "update SolicitudesCompra set Estado = 'RECHAZADA' where Id = ?", s.ID); err != nil {
		t.Fatal(err)
	}
	if err := servicios.SolicitudCompraExigirAtendible(ctx, s.ID); err == nil ||
		err.Error() != "La solicitud SC-0001 está rechazada: ya no se puede hacer una orden con ella." {
		t.Fatalf("rechazada: %v", err)
	}
	if err := servicios.SolicitudCompraExigirAtendible(ctx, 999); err == nil || err.Error() != "No existe la solicitud de compra 999" {
		t.Fatalf("inexistente: %v", err)
	}
}
