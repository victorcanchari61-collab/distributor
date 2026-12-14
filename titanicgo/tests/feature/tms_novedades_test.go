package feature_test

import (
	"context"
	"net/url"
	"strconv"
	"testing"

	"app/models"
	"app/servicios"
	"app/support/net"
	"app/support/zona"
	"app/tests"
)

// conNovedad es lo que no se entregó de una línea: se pidieron 10 y se entregaron 6.
func conNovedad(t *testing.T, ctx context.Context, sufijo string, motivoID int64) (novedad, pedido int64) {
	t.Helper()
	nota, _, producto, _ := conVentaConStock(t, ctx, sufijo)
	p := models.Pedido{Numero: "PD-NV" + sufijo, ClienteId: nota.ClienteId, Fecha: net.Ahora(), Estado: servicios.PedidoConfirmado,
		CondicionPago: "CONTADO", FechaCreacion: net.Ahora()}
	crear(t, ctx, &p)
	n := models.NovedadEntrega{Tipo: servicios.NovedadTipoLinea, PedidoId: p.ID, NotaVentaId: &nota.ID, ProductoId: producto,
		CantidadPedida: net.D("10"), CantidadEntregada: net.D("6"), Importe: net.D("12.50"), MotivoId: motivoID,
		Fecha: net.Ahora(), Estado: servicios.NovedadPendiente}
	crear(t, ctx, &n)
	return n.ID, p.ID
}

func TestCatalogosDeNovedadesComoDotNet(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	admin := token(t, conUsuario(t, ctx, "Administrador"))

	client.WithToken(admin).PostJSON("/api/motivonovedad", map[string]any{"nombre": "   "}).
		AssertStatus(400).AssertJSONPath("message", "Ponle un nombre al motivo")
	client.WithToken(admin).PostJSON("/api/motivonovedad", map[string]any{"nombre": nil}).
		AssertStatus(400).AssertJSONPath("errors.Nombre.0", "The Nombre field is required.")
	client.WithToken(admin).PostJSON("/api/motivonovedad", map[string]any{"nombre": " Cliente cerrado ", "descripcion": "  "}).
		AssertOK().AssertJSONPath("nombre", "Cliente cerrado").AssertJSONPath("descripcion", nil).
		AssertJSONPath("regresaAlAlmacen", true).AssertJSONPath("activo", true).AssertJSONPath("usos", 0)
	client.WithToken(admin).PostJSON("/api/motivonovedad", map[string]any{"nombre": "Cliente cerrado"}).
		AssertStatus(409).AssertJSONPath("message", "Ya existe un motivo con ese nombre")
	client.WithToken(admin).PutJSON("/api/motivonovedad/999", map[string]any{"nombre": "x"}).
		AssertStatus(404).AssertJSONPath("message", "Motivo no encontrado")

	completa := client.WithToken(admin).PostJSON("/api/resultadorevision", map[string]any{"nombre": "Volvió completa", "volvioTodo": true}).
		AssertOK().AssertJSONPath("volvioTodo", true).JSON[struct {
		ID int64 `json:"id"`
	}]()
	client.WithToken(admin).PostJSON("/api/resultadorevision", map[string]any{"nombre": "Faltó algo", "activo": false}).
		AssertOK().AssertJSONPath("activo", false)
	client.WithToken(admin).Get("/api/resultadorevision/opciones").AssertOK().AssertJSONCount("", 1).
		AssertJSONPath("0.id", completa.ID)
	client.WithToken(admin).Get("/api/resultadorevision").AssertOK().AssertJSONCount("", 2).
		AssertJSONPath("1.nombre", "Faltó algo")
}

func TestNovedadSeRevisaSeReabreYSeImprime(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	admin := token(t, conUsuario(t, ctx, "Administrador"))
	conEmpresaActiva(t, ctx)

	// Los dos resultados sembrados (1 y 2): con ellos se traduce el estado que manda el APK viejo.
	client.WithToken(admin).PostJSON("/api/resultadorevision", map[string]any{"nombre": "Volvió completa", "volvioTodo": true}).
		AssertOK().AssertJSONPath("id", 1)
	client.WithToken(admin).PostJSON("/api/resultadorevision", map[string]any{"nombre": "Faltó algo"}).
		AssertOK().AssertJSONPath("id", 2)
	motivo := models.MotivoNovedad{Nombre: "Producto dañado", RegresaAlAlmacen: true, Activo: true, FechaCreacion: net.Ahora()}
	crear(t, ctx, &motivo)
	id, _ := conNovedad(t, ctx, "1", motivo.ID)
	ruta := "/api/novedad/" + strconv.FormatInt(id, 10)

	client.WithToken(admin).PostJSON("/api/novedad/listar", map[string]any{}).AssertOK().
		AssertJSONPath("total", 1).AssertJSONPath("items.0.cantidadNoEntregada", 4).AssertJSONPath("items.0.factor", 1).
		AssertJSONPath("items.0.motivo", "Producto dañado")
	client.WithToken(admin).Get("/api/novedad/resumen").AssertOK().
		AssertJSONPath("porRevisar", 1).AssertJSONPath("importe", 12.5)
	client.WithToken(admin).Get("/api/motivonovedad").AssertOK().AssertJSONPath("0.usos", 1)

	client.WithToken(admin).PatchJSON(ruta+"/verificar", map[string]any{}).
		AssertStatus(400).AssertJSONPath("message", "Elige el resultado de la revisión.")
	client.WithToken(admin).PatchJSON(ruta+"/verificar", map[string]any{"estado": nil}).
		AssertStatus(400).AssertJSONPath("errors.Estado.0", "The Estado field is required.")
	client.WithToken(admin).PatchJSON(ruta+"/verificar", map[string]any{"resultadoId": 2, "cantidadRegresada": 4}).
		AssertStatus(400)
	client.WithToken(admin).PatchJSON(ruta+"/verificar", map[string]any{"resultadoId": 2, "cantidadRegresada": 1.5, "observacion": " roto "}).
		AssertOK().AssertJSONPath("estado", servicios.NovedadFaltante).AssertJSONPath("cantidadRegresada", 1.5).
		AssertJSONPath("resultado", "Faltó algo").AssertJSONPath("observacionVerificacion", "roto").
		AssertJSONPath("verificadoPor", "Administrador")
	client.WithToken(admin).PatchJSON(ruta+"/verificar", map[string]any{"resultadoId": 1}).
		AssertStatus(400).AssertJSONPath("message", "Esta novedad ya se revisó. Ábrela de nuevo si quieres corregirla.")
	// Con revisiones hechas, el resultado ya no puede cambiar si volvió todo.
	client.WithToken(admin).PutJSON("/api/resultadorevision/2", map[string]any{"nombre": "Faltó algo", "volvioTodo": true}).
		AssertStatus(400)

	client.WithToken(admin).PatchJSON(ruta+"/reabrir", nil).AssertOK().
		AssertJSONPath("estado", servicios.NovedadPendiente).AssertJSONPath("verificadoEn", nil)
	client.WithToken(admin).PatchJSON(ruta+"/reabrir", nil).
		AssertStatus(400).AssertJSONPath("message", "Solo se puede reabrir una novedad ya revisada.")
	client.WithToken(admin).PatchJSON(ruta+"/verificar", map[string]any{"estado": servicios.NovedadRecibida}).
		AssertOK().AssertJSONPath("estado", servicios.NovedadRecibida).AssertJSONPath("cantidadRegresada", 4).
		AssertJSONPath("resultadoId", 1)

	consulta := url.QueryEscape(`{"filtros":[{"columna":"estado","valor":"RECIBIDA"}]}`)
	res := client.WithToken(admin).Get("/api/novedad/pdf?consulta=" + consulta)
	assertPdf(t, res.Status, res.Header, res.Body, "novedades-"+zona.Hoy().Format("2006-01-02")+".pdf",
		"REPORTE DE NOVEDADES", "FILTRADO: Estado Recibida", "Producto dañado", "Recibida", "S/ 12.50")
	client.WithToken(admin).Get("/api/novedad/pdf?consulta=nojson").
		AssertStatus(400).AssertJSONPath("message", "Los filtros del reporte no se entienden.")
}

func TestNovedadesPidenSusPermisos(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	vendedor := token(t, conUsuario(t, ctx, "Vendedor", [2]string{"fact.notaventa", "ver"}, [2]string{"tms.novedades", "ver"}))

	client.WithToken(vendedor).Get("/api/motivonovedad/opciones").AssertOK()
	client.WithToken(vendedor).Get("/api/motivonovedad").AssertStatus(403).
		AssertJSONPath("submodulo", "tms.motivos").AssertJSONPath("accion", "ver")
	client.WithToken(vendedor).PostJSON("/api/novedad/listar", map[string]any{}).AssertOK()
	client.WithToken(vendedor).PatchJSON("/api/novedad/1/verificar", map[string]any{}).AssertStatus(403).
		AssertJSONPath("accion", "confirmar")
	client.WithToken(vendedor).Get("/api/resultadorevision/opciones").AssertStatus(403)
	client.WithToken(vendedor).Get("/api/novedad/pdf").AssertStatus(403).AssertJSONPath("accion", "exportar")
}
