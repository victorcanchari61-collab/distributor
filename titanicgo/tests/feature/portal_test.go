package feature_test

import (
	"context"
	"strconv"
	"strings"
	"sync"
	"testing"

	"go.laravel.com/db"

	"app/models"
	"app/servicios"
	"app/support/net"
	"app/tests"
)

// mensajesPortal guarda lo que el portal habría mandado por WhatsApp: en las pruebas nada sale.
type mensajesPortal struct {
	mu    sync.Mutex
	lista []string
}

func (m *mensajesPortal) guardar(telefono, texto string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.lista = append(m.lista, telefono+"|"+texto)
}

func (m *mensajesPortal) todos() []string {
	m.mu.Lock()
	defer m.mu.Unlock()
	return append([]string(nil), m.lista...)
}

func conWhatsAppDelPortal(t *testing.T) *mensajesPortal {
	t.Helper()
	m := &mensajesPortal{}
	antesCliente, antesTexto := servicios.ClienteWhatsApp, servicios.WhatsAppEnviarTexto
	servicios.ClienteWhatsApp = func(_ context.Context, telefono, texto string) (bool, string) {
		m.guardar(telefono, texto)
		return true, ""
	}
	servicios.WhatsAppEnviarTexto = func(_ context.Context, telefono, texto string) (bool, string, error) {
		m.guardar(telefono, texto)
		return true, "", nil
	}
	t.Cleanup(func() { servicios.ClienteWhatsApp, servicios.WhatsAppEnviarTexto = antesCliente, antesTexto })
	return m
}

// conCatalogoDePortal arma un producto que se vende en una presentación con su precio y un escalón por volumen, en
// una lista que no es la predeterminada.
func conCatalogoDePortal(t *testing.T, ctx context.Context) (lista, presentacion int64) {
	t.Helper()
	unidad := conUnidad(t, ctx, "BOL", "Bolsa", true)
	p := models.Producto{Codigo: "ARZ1", Nombre: "Arroz extra", UnidadBaseId: unidad, StockMinimo: net.D("0"),
		Activo: true, FechaCreacion: net.Ahora()}
	crear(t, ctx, &p)
	pr := models.ProductoPresentacion{ProductoId: p.ID, UnidadId: unidad, Nombre: "Bolsa 5 kg", Factor: net.D("1"),
		EsVenta: true, Activo: true}
	crear(t, ctx, &pr)
	oculta := models.ProductoPresentacion{ProductoId: p.ID, UnidadId: unidad, Nombre: "Saco compra", Factor: net.D("10"),
		EsCompra: true, Activo: true}
	crear(t, ctx, &oculta)
	l := models.ListaPrecio{Nombre: "Mayorista", Activo: true, FechaCreacion: net.Ahora()}
	crear(t, ctx, &l)
	for _, precio := range []models.PrecioProducto{
		{ListaPrecioId: l.ID, PresentacionId: pr.ID, Precio: net.D("10"), CantidadMinima: net.D("1"), Activo: true},
		{ListaPrecioId: l.ID, PresentacionId: pr.ID, Precio: net.D("8"), CantidadMinima: net.D("5"), Activo: true},
	} {
		precio.FechaActualizacion = net.Ahora()
		crear(t, ctx, &precio)
	}
	return l.ID, pr.ID
}

type sesionPortal struct {
	Token   string `json:"token"`
	Cliente struct {
		Usuario  string  `json:"usuario"`
		Vendedor *string `json:"vendedor"`
	} `json:"cliente"`
}

func enlaceDe(t *testing.T, mensajes []string, accion string) string {
	t.Helper()
	for i := len(mensajes) - 1; i >= 0; i-- {
		if _, resto, ok := strings.Cut(mensajes[i], "/portal/"+accion+"/"); ok {
			token, _, _ := strings.Cut(resto, "\n")
			return token
		}
	}
	t.Fatalf("no hay enlace de %s en %v", accion, mensajes)
	return ""
}

func TestPortalInvitacionActivacionYSesionPropia(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	whatsApp := conWhatsAppDelPortal(t)
	usuarioAdmin := conUsuario(t, ctx, "Administrador")
	admin := token(t, usuarioAdmin)
	lista, _ := conCatalogoDePortal(t, ctx)

	ruta := conRuta(t, ctx, "Ruta Sur")
	telefono := "987654321"
	cliente := models.Cliente{Documento: "12345678", TipoDoc: "DNI", Nombre: "Bodega Lucía", Telefono: &telefono,
		Activo: true, RutaId: &ruta.ID, ListaPrecioId: &lista, FechaCreacion: net.Ahora()}
	crear(t, ctx, &cliente)
	base := "/api/cliente/" + strconv.FormatInt(cliente.ID, 10) + "/portal"

	client.WithToken(admin).PostJSON(base+"/invitar", nil).AssertOK().AssertJSONPath("enviadoPorWhatsApp", true)
	invitacion := enlaceDe(t, whatsApp.todos(), "activar")

	client.GetJSON("/api/portal/enlace/"+invitacion).AssertOK().
		AssertJSONPath("tipo", "INVITACION").AssertJSONPath("cliente", "Bodega Lucía").
		AssertJSONPath("usuarioSugerido", "12345678").AssertJSONPath("usuario", nil)
	client.GetJSON("/api/portal/enlace/otro").AssertStatus(404).
		AssertJSONPath("message", "Este enlace ya no sirve: se usó o se pidió otro más nuevo.")

	activar := map[string]any{"token": invitacion, "documento": "87654321", "usuario": "Lucia.B", "password": "secreta1"}
	client.PostJSON("/api/portal/activar", activar).AssertStatus(400).
		AssertJSONPath("message", "Ese DNI o RUC no es el de este cliente. Revisa el número.")
	activar["documento"], activar["usuario"] = "12.345.678", "no vale"
	client.PostJSON("/api/portal/activar", activar).AssertStatus(400)
	activar["usuario"], activar["password"] = "Lucia.B", "corta"
	client.PostJSON("/api/portal/activar", activar).AssertStatus(400).
		AssertJSONPath("message", "La contraseña debe tener al menos 6 caracteres.")
	activar["password"] = "secreta1"
	sesion := client.PostJSON("/api/portal/activar", activar).AssertOK().
		AssertJSONPath("cliente.usuario", "lucia.b").AssertJSONPath("cliente.nombre", "Bodega Lucía").JSON[sesionPortal]()
	client.GetJSON("/api/portal/enlace/" + invitacion).AssertStatus(404)
	client.WithToken(admin).GetJSON(base).AssertOK().AssertJSONPath("estado", "ACTIVO").AssertJSONPath("usuario", "lucia.b")

	// Cada sesión sirve solo en lo suyo.
	client.WithToken(admin).GetJSON("/api/portal/yo").AssertStatus(401)
	client.GetJSON("/api/portal/yo").AssertStatus(401)
	client.WithToken(sesion.Token).GetJSON("/api/cliente").AssertStatus(401)
	client.WithToken(sesion.Token).GetJSON("/api/portal/yo").AssertOK().
		AssertJSONPath("documento", "12345678").AssertJSONPath("telefono", "987654321").AssertJSONPath("vendedor", nil)

	client.PostJSON("/api/portal/login", map[string]string{"usuario": "lucia.b", "password": "otra-clave"}).
		AssertStatus(401).AssertJSONPath("message", "Usuario o contraseña incorrectos.")
	client.PostJSON("/api/portal/login", map[string]string{"usuario": "", "password": ""}).
		AssertStatus(400).AssertJSONPath("message", "Escribe tu usuario y tu contraseña.")
	// Con su DNI también entra.
	otra := client.PostJSON("/api/portal/login", map[string]string{"usuario": " 12345678 ", "password": "secreta1"}).
		AssertOK().JSON[sesionPortal]()

	client.WithToken(otra.Token).PutJSON("/api/portal/perfil/password",
		map[string]string{"passwordActual": "mal", "passwordNueva": "nueva-clave"}).
		AssertStatus(400).AssertJSONPath("message", "La contraseña actual no es correcta.")
	nueva := client.WithToken(otra.Token).PutJSON("/api/portal/perfil/password",
		map[string]string{"passwordActual": "secreta1", "passwordNueva": "nueva-clave"}).AssertOK().JSON[sesionPortal]()
	// Las demás sesiones se cierran; la de la respuesta sigue.
	client.WithToken(sesion.Token).GetJSON("/api/portal/yo").AssertStatus(401).
		AssertJSONPath("message", "Tu sesión ya no es válida. Vuelve a entrar.")
	client.WithToken(nueva.Token).GetJSON("/api/portal/yo").AssertOK()

	client.WithToken(nueva.Token).PutJSON("/api/portal/perfil/usuario",
		map[string]string{"usuario": "bodega.lucia", "passwordActual": "nueva-clave"}).AssertOK().
		AssertJSONPath("cliente.usuario", "bodega.lucia")

	// Olvidé mi contraseña: el enlace llega por WhatsApp y abre una sesión nueva.
	client.PostJSON("/api/portal/olvide", map[string]string{"usuario": "nadie"}).AssertOK().
		AssertJSONPath("message", "Si tu cuenta existe, te llegará un WhatsApp con el enlace para crear una contraseña nueva.")
	client.PostJSON("/api/portal/olvide", map[string]string{"usuario": "bodega.lucia"}).AssertOK()
	recuperacion := enlaceDe(t, whatsApp.todos(), "restablecer")
	client.GetJSON("/api/portal/enlace/"+recuperacion).AssertOK().
		AssertJSONPath("tipo", "RECUPERACION").AssertJSONPath("usuario", "bodega.lucia").AssertJSONPath("usuarioSugerido", nil)
	repuesta := client.PostJSON("/api/portal/restablecer", map[string]string{"token": recuperacion, "password": "tercera"}).
		AssertOK().JSON[sesionPortal]()
	client.WithToken(nueva.Token).GetJSON("/api/portal/yo").AssertStatus(401)

	// Apagado desde el panel, la sesión deja de servir.
	client.WithToken(admin).PatchJSON(base+"/activo", map[string]bool{"activo": false}).AssertOK().
		AssertJSONPath("estado", "DESACTIVADO")
	client.WithToken(repuesta.Token).GetJSON("/api/portal/yo").AssertStatus(401)
	client.PostJSON("/api/portal/login", map[string]string{"usuario": "bodega.lucia", "password": "tercera"}).
		AssertStatus(401).AssertJSONPath("message", "Tu acceso está desactivado. Habla con tu vendedor.")

	cambios, err := db.Select[int64](ctx, "select count(*) from Auditoria where Entidad = 'AccesoCliente' and UsuarioId is null")
	if err != nil {
		t.Fatal(err)
	}
	if cambios[0] == 0 {
		t.Fatal("los cambios del cliente en el portal no quedaron en la auditoría")
	}
}

func TestPortalCatalogoFavoritosYCotizaciones(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	whatsApp := conWhatsAppDelPortal(t)
	admin := token(t, conUsuario(t, ctx, "Administrador"))
	lista, presentacion := conCatalogoDePortal(t, ctx)

	ruta := conRuta(t, ctx, "Ruta Este")
	vendedor := conUsuario(t, ctx, "Vendedor")
	celular := "51 999 888 777"
	if _, err := db.Exec(ctx, "update Usuarios set Telefono = ? where Id = ?", celular, vendedor.ID); err != nil {
		t.Fatal(err)
	}
	conRutaACargo(t, ctx, vendedor.ID, ruta.ID)
	cliente := models.Cliente{Documento: "20123456789", TipoDoc: "RUC", Nombre: "Minimarket Sol", Activo: true,
		RutaId: &ruta.ID, ListaPrecioId: &lista, FechaCreacion: net.Ahora()}
	crear(t, ctx, &cliente)

	client.WithToken(admin).PostJSON("/api/cliente/"+strconv.FormatInt(cliente.ID, 10)+"/portal/invitar", nil).AssertOK().
		AssertJSONPath("enviadoPorWhatsApp", false).
		AssertJSONPath("motivoNoEnviado", "El cliente no tiene un teléfono válido en su ficha.")
	enlace := client.WithToken(admin).PostJSON("/api/cliente/"+strconv.FormatInt(cliente.ID, 10)+"/portal/invitar", nil).
		AssertOK().JSON[struct {
		Enlace string `json:"enlace"`
	}]()
	_, invitacion, _ := strings.Cut(enlace.Enlace, "/portal/activar/")
	client.PostJSON("/api/portal/activar", map[string]string{"token": invitacion, "documento": "20123456789",
		"usuario": "sol", "password": "secreta1"}).AssertStatus(400)
	sesion := client.PostJSON("/api/portal/activar", map[string]string{"token": invitacion, "documento": "20123456789",
		"usuario": "minisol", "password": "secreta1"}).AssertOK().
		AssertJSONPath("cliente.vendedor", "Vendedor").AssertJSONPath("cliente.telefonoVendedor", celular).
		JSON[sesionPortal]()
	cli := client.WithToken(sesion.Token)

	cli.GetJSON("/api/portal/catalogo").AssertOK().
		AssertJSONCount("listas", 0).AssertJSONPath("listaId", lista).
		AssertJSONCount("productos", 1).AssertJSONPath("productos.0.codigo", "ARZ1").
		AssertJSONCount("productos.0.presentaciones", 1).
		AssertJSONPath("productos.0.presentaciones.0.id", presentacion).
		AssertJSONPath("productos.0.presentaciones.0.precio", 10).
		AssertJSONPath("productos.0.presentaciones.0.escalones.0.cantidadMinima", 5)

	favorito := "/api/portal/favoritos/" + strconv.FormatInt(presentacion, 10)
	cli.PutJSON(favorito, nil).AssertOK().AssertJSONPath("0", presentacion)
	cli.PutJSON(favorito, nil).AssertOK().AssertJSONCount("", 1)
	cli.GetJSON("/api/portal/favoritos").AssertOK().AssertJSONCount("", 1)
	cli.DeleteJSON(favorito).AssertOK().AssertJSONCount("", 0)
	cli.PutJSON("/api/portal/favoritos/999999", nil).AssertStatus(404).
		AssertJSONPath("message", "Esa presentación no está en el catálogo.")
	cli.DeleteJSON("/api/portal/favoritos/999999").AssertOK().AssertJSONCount("", 0)

	cli.PostJSON("/api/portal/cotizaciones", map[string]any{"detalle": []map[string]any{}}).AssertStatus(400).
		AssertJSONPath("message", "Agrega al menos un producto a tu cotización.")
	cli.PostJSON("/api/portal/cotizaciones", map[string]any{"detalle": []map[string]any{{"presentacionId": 999999, "cantidad": 1}}}).
		AssertStatus(400)
	// Dos líneas del mismo producto se juntan y la cantidad alcanza el precio por volumen.
	creada := cli.PostJSON("/api/portal/cotizaciones", map[string]any{"nota": "  Para el lunes ", "detalle": []map[string]any{
		{"presentacionId": presentacion, "cantidad": 3}, {"presentacionId": presentacion, "cantidad": 3}}}).AssertOK().
		AssertJSONPath("numero", "CT-0001").AssertJSONPath("estado", servicios.CotizacionEnEspera).
		AssertJSONPath("nota", "Para el lunes").AssertJSONPath("vendedorId", vendedor.ID).
		AssertJSONCount("detalle", 1).AssertJSONPath("detalle.0.cantidad", 6).
		AssertJSONPath("detalle.0.precioPresentacion", 8).AssertJSONPath("total", 48).
		JSON[struct {
		ID    int64  `json:"id"`
		Fecha string `json:"fecha"`
	}]()
	if !strings.HasSuffix(creada.Fecha, "Z") {
		t.Fatalf("la fecha recién puesta va con Z: %s", creada.Fecha)
	}
	avisos := whatsApp.todos()
	if len(avisos) != 1 || !strings.HasPrefix(avisos[0], "51999888777|Nueva cotización CT-0001 de Minimarket Sol: 1 producto, S/ 48.00.\nNota: Para el lunes") {
		t.Fatalf("aviso al vendedor = %q", avisos)
	}

	cli.GetJSON("/api/portal/cotizaciones").AssertOK().AssertJSONCount("", 1).AssertJSONPath("0.cliente", "Minimarket Sol")
	cancelar := "/api/portal/cotizaciones/" + strconv.FormatInt(creada.ID, 10) + "/cancelar"
	cli.PatchJSON(cancelar, nil).AssertOK().AssertJSONPath("estado", servicios.CotizacionCancelada)
	cli.PatchJSON(cancelar, nil).AssertStatus(400).
		AssertJSONPath("message", "Solo se puede cancelar una cotización que sigue en espera.")
	cli.PatchJSON("/api/portal/cotizaciones/999999/cancelar", nil).AssertStatus(404).
		AssertJSONPath("message", "No encontramos esa cotización.")
}
