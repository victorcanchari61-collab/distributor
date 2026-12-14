package feature_test

import (
	"strconv"
	"testing"

	"go.laravel.com/db"

	"app/servicios"
	"app/tests"
)

type despachoPrueba struct {
	ID      int64  `json:"id"`
	Numero  string `json:"numero"`
	Estado  string `json:"estado"`
	Pedidos int    `json:"pedidos"`
}

func TestDespachoSeArmaEditaImprimeYAnula(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	usuario := conUsuario(t, ctx, "Administrador")
	api := client.WithToken(token(t, usuario))
	conEmpresaActiva(t, ctx)
	_, producto, cliente, _, _ := conTiendaParaVender(t, ctx, "D", usuario.ID)
	ruta := conRuta(t, ctx, "7")
	otra := conRuta(t, ctx, "12")
	if _, err := db.Exec(ctx, "update Clientes set RutaId = ?, DiaVisita = 'LUNES' where Id = ?", ruta.ID, cliente); err != nil {
		t.Fatal(err)
	}
	tipo := api.PostJSON("/api/tipovehiculo", map[string]any{"nombre": "Camión"}).AssertStatus(201).JSON[flotaCreado]()
	conductor := api.PostJSON("/api/conductor", map[string]any{"nombre": "Pedro", "documento": "555"}).
		AssertStatus(201).JSON[flotaCreado]()
	vehiculo := api.PostJSON("/api/vehiculo", map[string]any{"placa": "XYZ987", "tipoVehiculoId": tipo.ID}).
		AssertStatus(201).JSON[flotaCreado]()
	pedido := func(cantidad int) int64 {
		return api.PostJSON("/api/pedido", map[string]any{"clienteId": cliente,
			"detalle": []map[string]any{{"productoId": producto, "cantidad": cantidad, "precioUnitario": 5}}}).
			AssertStatus(201).JSON[ventaPrueba]().ID
	}
	primero, segundo := pedido(2), pedido(3)

	disponibles := "/api/despacho/disponibles?rutaIds=" + strconv.FormatInt(ruta.ID, 10)
	api.Get(disponibles).AssertOK().AssertJSONCount("", 2).AssertJSONPath("0.total", 10).AssertJSONPath("0.lineas", 1)
	api.Get(disponibles + "&diaVisita=martes").AssertOK().AssertJSONCount("", 0)

	datos := func(rutas []int64, pedidos ...int64) map[string]any {
		return map[string]any{"rutaIds": rutas, "vehiculoId": vehiculo.ID, "conductorId": conductor.ID,
			"diaVisita": " lunes ", "observacion": "  sale temprano ", "pedidoIds": pedidos}
	}
	api.PostJSON("/api/despacho", map[string]any{"rutaIds": []int64{}, "vehiculoId": vehiculo.ID}).
		AssertStatus(400).AssertJSONPath("message", "Elige al menos una ruta")
	api.PostJSON("/api/despacho", map[string]any{"rutaIds": []int64{ruta.ID}, "diaVisita": "feriado"}).
		AssertStatus(400).AssertJSONPath("message", "'feriado' no es un día de visita")
	api.PostJSON("/api/despacho", map[string]any{"rutaIds": []int64{ruta.ID}, "vehiculoId": vehiculo.ID}).
		AssertStatus(400).AssertJSONPath("message", "Elige el conductor")

	despacho := api.PostJSON("/api/despacho", datos([]int64{ruta.ID}, primero)).AssertStatus(201).
		AssertJSONPath("numero", "DP-0001").AssertJSONPath("estado", servicios.DespachoArmado).
		AssertJSONPath("diaVisita", "LUNES").AssertJSONPath("observacion", "sale temprano").
		AssertJSONPath("ruta", "7").AssertJSONPath("vehiculo", "XYZ987").AssertJSONPath("pedidos", 1).
		AssertJSONPath("total", 10).JSON[despachoPrueba]()
	// El pedido ya cargado no está disponible para otro camión.
	api.PostJSON("/api/despacho", datos([]int64{ruta.ID}, primero)).AssertStatus(400).
		AssertJSONPath("message", "Alguno de los pedidos ya no está disponible: puede que otro despacho lo haya tomado.")

	url := "/api/despacho/" + strconv.FormatInt(despacho.ID, 10)
	api.Get(url).AssertOK().AssertJSONPath("numero", "DP-0001")
	api.PutJSON(url, datos([]int64{otra.ID, ruta.ID}, primero, segundo)).AssertOK().
		AssertJSONPath("ruta", "7 · 12").AssertJSONPath("rutaId", otra.ID).AssertJSONPath("pedidos", 2).
		AssertJSONPath("total", 25).AssertJSONPath("detalle.0.numero", "PD-0001")
	api.Get(url+"/carga/opciones").AssertOK().AssertJSONPath("mercados.0.nombre", "Sin mercado").
		AssertJSONPath("mercados.0.pedidos", 2).AssertJSONCount("cortes", 4)
	api.Get("/api/despacho/resumen").AssertOK().AssertJSONPath("armados", 1).AssertJSONPath("pedidosEnRuta", 2)

	for _, papel := range []string{"/pdf", "/pdf/clientes", "/pdf/carga?porMercado=true", "/pdf/carga?corte=1"} {
		api.Get(url+papel).AssertOK().AssertHeader("Content-Type", "application/pdf")
	}
	api.Get(url + "/pdf/carga?corte=2").AssertOK().
		AssertHeader("Content-Disposition", "attachment; filename=carga-DP-0001-corte2.pdf; filename*=UTF-8''carga-DP-0001-corte2.pdf")

	api.PatchJSON(url+"/anular", nil).AssertOK().AssertJSONPath("estado", servicios.DespachoAnulado)
	api.PatchJSON(url+"/anular", nil).AssertStatus(400).AssertJSONPath("message", "Este despacho ya está anulado.")
	api.PutJSON(url, datos([]int64{ruta.ID})).AssertStatus(400).AssertJSONPath("message", "Este despacho está anulado.")
	api.Get(disponibles).AssertOK().AssertJSONCount("", 2)
	api.Get("/api/despacho/999999").AssertStatus(404).AssertJSONPath("message", "No existe el despacho 999999")
}

func TestDespachoPideSusPermisos(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	soloVer := client.WithToken(token(t, conUsuario(t, ctx, "Mirón", [2]string{"tms.despachos", "ver"})))
	soloVer.Get("/api/despacho").AssertOK()
	soloVer.PostJSON("/api/despacho", map[string]any{}).AssertStatus(403).AssertJSONPath("submodulo", "tms.despachos")
	soloVer.Get("/api/despacho/1/pdf").AssertStatus(403)
	client.WithToken(token(t, conUsuario(t, ctx, "Ajeno"))).Get("/api/despacho/resumen").AssertStatus(403)
}
