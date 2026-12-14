package feature_test

import (
	"context"
	"strings"
	"sync"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/models"
	"app/servicios"
	"app/support/net"
	"app/tests"
	"app/whatsapp"
)

// whatsAppFalso hace de whatsmeow en las pruebas: nada sale a WhatsApp.
type whatsAppFalso struct {
	mu        sync.Mutex
	vinculada bool
	oyente    whatsapp.Oyente
	enviados  []string
}

func (f *whatsAppFalso) Vinculada() bool { f.mu.Lock(); defer f.mu.Unlock(); return f.vinculada }
func (f *whatsAppFalso) Conectar(o whatsapp.Oyente) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.oyente = o
	return nil
}
func (f *whatsAppFalso) ExisteEnWhatsApp(_ context.Context, numero string) (string, bool, error) {
	return numero + "@s.whatsapp.net", true, nil
}
func (f *whatsAppFalso) Enviar(_ context.Context, jid, texto string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.enviados = append(f.enviados, jid+"|"+texto)
	return nil
}
func (f *whatsAppFalso) Desvincular(context.Context) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.vinculada = false
	return nil
}
func (f *whatsAppFalso) Desconectar() {}
func (f *whatsAppFalso) ultimo() whatsapp.Oyente {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.oyente
}
func (f *whatsAppFalso) mensajes() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]string(nil), f.enviados...)
}

func conWhatsAppFalso(t *testing.T, vinculada bool) *whatsAppFalso {
	t.Helper()
	f := &whatsAppFalso{vinculada: vinculada}
	t.Cleanup(whatsapp.Usar(whatsapp.Nuevo(func() (whatsapp.Conexion, error) { return f, nil }, 0, time.Second)))
	return f
}

func TestWhatsAppEstadoMuestraElQRComoImagenConLasClavesDeNET(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	admin := token(t, conUsuario(t, ctx, "Administrador"))
	f := conWhatsAppFalso(t, false)

	client.WithToken(admin).GetJSON("/api/whatsapp/estado").AssertOK().AssertJSONPath("estado", "desconectado")
	f.ultimo().QR("2@codigo-de-prueba")

	r := client.WithToken(admin).GetJSON("/api/whatsapp/estado").AssertOK().
		AssertJSONPath("estado", "esperando-qr").AssertJSONPath("enCola", 0).
		AssertJSONPath("error", nil).AssertJSONPath("faltaToken", false).
		AssertJSONPathWhere("qrImagen", func(s string) bool { return strings.HasPrefix(s, "data:image/png;base64,") })
	if !strings.HasPrefix(r.Body, `{"estado":`) || !strings.Contains(r.Body, `"enCola":0,"qrImagen":"data:`) ||
		!strings.HasSuffix(r.Body, `"error":null,"faltaToken":false}`) {
		t.Fatalf("orden de claves distinto a .NET: %.80s…", r.Body)
	}
}

func TestWhatsAppPidePermisosDeEmpresa(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	conWhatsAppFalso(t, true)
	lector := token(t, conUsuario(t, ctx, "Lector", [2]string{"config.empresa", "ver"}))
	sinNada := token(t, conUsuario(t, ctx, "Vendedor"))

	client.WithToken(sinNada).GetJSON("/api/whatsapp/estado").AssertStatus(403).
		AssertJSONPath("submodulo", "config.empresa").AssertJSONPath("accion", "ver")
	client.WithToken(lector).GetJSON("/api/whatsapp/estado").AssertOK()
	client.WithToken(lector).PostJSON("/api/whatsapp/desvincular", nil).AssertStatus(403).
		AssertJSONPath("accion", "editar")
}

func TestWhatsAppDesvincularPideOtroQR(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	admin := token(t, conUsuario(t, ctx, "Administrador"))
	f := conWhatsAppFalso(t, true)
	client.WithToken(admin).GetJSON("/api/whatsapp/estado").AssertOK()
	f.ultimo().Conectado()
	client.WithToken(admin).GetJSON("/api/whatsapp/estado").AssertJSONPath("estado", "conectado")

	client.WithToken(admin).PostJSON("/api/whatsapp/desvincular", nil).AssertOK().
		AssertExactJSON(map[string]any{"mensaje": "Sesión cerrada. Escanea el QR nuevo con el celular de la empresa."})
	if f.Vinculada() {
		t.Fatal("la sesión sigue vinculada")
	}
	f.ultimo().QR("2@nuevo")
	client.WithToken(admin).GetJSON("/api/whatsapp/estado").AssertJSONPath("estado", "esperando-qr")
}

func TestWhatsAppDesvincularSinSesionEs502(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	admin := token(t, conUsuario(t, ctx, "Administrador"))
	t.Cleanup(whatsapp.Usar(whatsapp.Nuevo(func() (whatsapp.Conexion, error) { return nil, context.Canceled }, 0, time.Second)))

	client.WithToken(admin).GetJSON("/api/whatsapp/estado").AssertOK().AssertJSONPath("estado", "sin-servicio")
	client.WithToken(admin).PostJSON("/api/whatsapp/desvincular", nil).AssertStatus(502).
		AssertExactJSON(map[string]any{"statusCode": 502,
			"message": "No se pudo desvincular: revisa que el servicio de WhatsApp esté corriendo."})
}

func conComprobanteAceptado(t *testing.T, ctx context.Context, clienteID *int64, entorno string) models.ComprobanteElectronico {
	t.Helper()
	total := net.Decimal{Decimal: numeric.MustParse("118.5")}
	c := models.ComprobanteElectronico{Tipo: servicios.CpeBoleta, Serie: "B001", Numero: 42, FechaEmision: net.Ahora(),
		ClienteId: clienteID, ClienteTipoDoc: "1", ClienteDocumento: "12345678", ClienteNombre: " Ana Pérez ", Moneda: "PEN",
		Total: total, DetalleJson: "[]", Estado: servicios.CpeAceptado, Entorno: entorno, FechaCreacion: net.Ahora(),
		TokenPublico: "tok-" + entorno}
	if err := model.Create(ctx, &c); err != nil {
		t.Fatal(err)
	}
	return c
}

func TestWhatsAppComprobanteSeEncolaYQuedaAnotado(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	t.Setenv("WHATSAPP_URL_PUBLICA", "https://sistema.prueba.test/")
	f := conWhatsAppFalso(t, true)
	if err := model.Create(ctx, &models.Empresa{Ruc: "20000000001", RazonSocial: "Razón SAC", NombreComercial: "Titanic",
		Activa: true, FechaCreacion: net.Ahora()}); err != nil {
		t.Fatal(err)
	}
	cliente := conCliente(t, ctx, "12345678", "Ana Pérez", true)
	tel := "+51 987-654-321"
	if _, err := db.Exec(ctx, "update Clientes set Telefono = ? where Id = ?", tel, cliente.ID); err != nil {
		t.Fatal(err)
	}
	c := conComprobanteAceptado(t, ctx, &cliente.ID, "beta")

	enviado, motivo, err := servicios.WhatsAppEnviarComprobante(ctx, c.ID, nil)
	if err != nil || !enviado || motivo != "" {
		t.Fatalf("enviado %v, motivo %q, err %v", enviado, motivo, err)
	}
	guardado, _ := db.Select[models.ComprobanteElectronico](ctx, "select * from ComprobantesElectronicos where Id = ?", c.ID)
	g := guardado[0]
	if g.WhatsAppEstado == nil || *g.WhatsAppEstado != "ENCOLADO" || *g.WhatsAppTelefono != "51987654321" ||
		g.WhatsAppEnviadoEn == nil || g.WhatsAppError != nil {
		t.Fatalf("anotado %+v %+v %+v", g.WhatsAppEstado, g.WhatsAppTelefono, g.WhatsAppError)
	}

	f.ultimo().Conectado()
	deadline := time.Now().Add(2 * time.Second)
	for len(f.mensajes()) == 0 && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	m := f.mensajes()
	quiere := "51987654321@s.whatsapp.net|🧪 PRUEBA — sin validez tributaria\nHola Ana Pérez 👋\nTe enviamos tu boleta B001-00000042 por S/ 118.50.\n\n" +
		"Descárgala aquí:\nhttps://sistema.prueba.test/api/publico/comprobante/tok-beta\n\nGracias por tu compra. — Titanic"
	if len(m) != 1 || m[0] != quiere {
		t.Fatalf("mensajes %q", m)
	}
}

func TestWhatsAppComprobanteSinTelefonoOSinVincular(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	conWhatsAppFalso(t, false)
	if err := model.Create(ctx, &models.Empresa{Ruc: "20000000001", RazonSocial: "Razón SAC", NombreComercial: "Titanic",
		Activa: true, FechaCreacion: net.Ahora()}); err != nil {
		t.Fatal(err)
	}
	c := conComprobanteAceptado(t, ctx, nil, "produccion")

	enviado, motivo, err := servicios.WhatsAppEnviarComprobante(ctx, c.ID, nil)
	if err != nil || enviado || motivo != "El cliente no tiene teléfono: escríbelo para enviarlo" {
		t.Fatalf("enviado %v, motivo %q, err %v", enviado, motivo, err)
	}
	tel := "987654321"
	enviado, motivo, err = servicios.WhatsAppEnviarComprobante(ctx, c.ID, &tel)
	if err != nil || enviado || !strings.Contains(motivo, "no está vinculado") {
		t.Fatalf("enviado %v, motivo %q, err %v", enviado, motivo, err)
	}
	estados, _ := db.Select[string](ctx, "select WhatsAppEstado from ComprobantesElectronicos where Id = ?", c.ID)
	if estados[0] != "ERROR" {
		t.Fatalf("estado %q", estados[0])
	}
	if _, _, err := servicios.WhatsAppEnviarComprobante(ctx, c.ID+1000, nil); err == nil {
		t.Fatal("un comprobante que no existe no falló")
	}
}

func TestWhatsAppInvitacionDelPortalUsaLaSesion(t *testing.T) {
	tests.New(t)
	conWhatsAppFalso(t, false)
	enviado, motivo := servicios.ClienteWhatsApp(context.Background(), "987654321", "hola")
	if enviado || !strings.Contains(motivo, "no está vinculado") {
		t.Fatalf("enviado %v, motivo %q", enviado, motivo)
	}
}
