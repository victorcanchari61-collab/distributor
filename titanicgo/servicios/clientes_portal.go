package servicios

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"net/http"
	"os"
	"regexp"
	"strings"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/support/errores"
	"app/support/net"
	"app/tiemporeal"
)

// Acceso de un cliente al portal de cotizaciones, visto desde el panel (PortalAccesoService en .NET).

// clienteVigenciaInvitacion da tiempo a que el cliente vea el enlace, sin dejarlo abierto para siempre.
const clienteVigenciaInvitacion = 7 * 24 * time.Hour

type ClienteAccesoPortal struct {
	Estado          string     `json:"estado"`
	Usuario         *string    `json:"usuario"`
	FechaInvitacion *net.Fecha `json:"fechaInvitacion"`
	InvitadoPor     *string    `json:"invitadoPor"`
	InvitacionVence *net.Fecha `json:"invitacionVence"`
	FechaActivacion *net.Fecha `json:"fechaActivacion"`
	UltimoIngreso   *net.Fecha `json:"ultimoIngreso"`
	Telefono        *string    `json:"telefono"`
}

type ClienteInvitacionPortal struct {
	Enlace             string              `json:"enlace"`
	Vence              net.Fecha           `json:"vence"`
	EnviadoPorWhatsApp bool                `json:"enviadoPorWhatsApp"`
	MotivoNoEnviado    *string             `json:"motivoNoEnviado"`
	Acceso             ClienteAccesoPortal `json:"acceso"`
}

// ClienteWhatsApp manda un mensaje de WhatsApp. Mientras el envío no exista en Go, avisa que no salió y el
// panel deja copiar el enlace a mano.
var ClienteWhatsApp = func(ctx context.Context, telefono, mensaje string) (bool, string) {
	return false, "El envío por WhatsApp todavía no está disponible en el servidor."
}

// EstadoPortalCliente dice si el cliente puede entrar al portal de cotizaciones, y desde cuándo.
func EstadoPortalCliente(ctx context.Context, clienteID int64) (ClienteAccesoPortal, error) {
	c, err := clientePortalOError(ctx, clienteID)
	if err != nil {
		return ClienteAccesoPortal{}, err
	}
	acceso, err := clienteAcceso(ctx, clienteID)
	if err != nil {
		return ClienteAccesoPortal{}, err
	}
	return clienteEstadoPortal(ctx, acceso, c)
}

// InvitarPortalCliente le manda (o le vuelve a mandar) el enlace para crear su usuario y contraseña.
func InvitarPortalCliente(ctx context.Context, r *http.Request, clienteID int64) (ClienteInvitacionPortal, error) {
	c, err := clientePortalOError(ctx, clienteID)
	if err != nil {
		return ClienteInvitacionPortal{}, err
	}
	if err := clienteExigirAlcance(ctx, c, "Solo puedes dar acceso a los clientes de tus rutas"); err != nil {
		return ClienteInvitacionPortal{}, err
	}
	if !c.Activo {
		return ClienteInvitacionPortal{}, errores.Invalido("El cliente está desactivado: actívalo antes de invitarlo.")
	}

	acceso, err := clienteAcceso(ctx, clienteID)
	if err != nil {
		return ClienteInvitacionPortal{}, err
	}
	nuevo := acceso == nil
	if nuevo {
		acceso = &models.AccesoCliente{ClienteId: clienteID, VersionSesion: 1, FechaCreacion: net.Ahora()}
	}

	token := clienteNuevoToken()
	hash, tipo := clienteHash(token), clienteTokenInvitacion
	ahora := net.Ahora()
	vence := net.Fecha{Time: ahora.Add(clienteVigenciaInvitacion)}
	acceso.TokenHash, acceso.TokenTipo, acceso.TokenExpira = &hash, &tipo, &vence
	acceso.FechaInvitacion = &ahora
	acceso.InvitadoPorId = nil
	if u := models.UsuarioActual(ctx); u != nil {
		acceso.InvitadoPorId = &u.ID
	}
	acceso.Activo = true

	if nuevo {
		err = model.Create(ctx, acceso)
	} else {
		err = model.Save(ctx, acceso)
	}
	if err != nil {
		return ClienteInvitacionPortal{}, err
	}

	enlace := clienteEnlacePortal(r, "activar", token)
	empresa, err := clienteNombreEmpresa(ctx)
	if err != nil {
		return ClienteInvitacionPortal{}, err
	}
	mensaje := "Hola, " + c.Nombre + ". " + empresa + " te invita a mandar tus cotizaciones desde tu celular.\n\n" +
		"Crea tu usuario y contraseña aquí (el enlace vence en 7 días):\n" + enlace
	enviado, motivo := clienteEnviarWhatsApp(ctx, c.Telefono, mensaje)
	// Quien tenga abierta la ficha del cliente en otro equipo ve que ya está invitado.
	tiemporeal.Avisar("clientes", "portal", map[string]int64{"clienteId": clienteID})

	estado, err := clienteEstadoPortal(ctx, acceso, c)
	if err != nil {
		return ClienteInvitacionPortal{}, err
	}
	resp := ClienteInvitacionPortal{Enlace: enlace, Vence: vence, EnviadoPorWhatsApp: enviado, Acceso: estado}
	if !enviado {
		resp.MotivoNoEnviado = &motivo
	}
	return resp, nil
}

// CambiarAccesoPortalCliente enciende o apaga el acceso. Apagarlo cierra las sesiones abiertas: el token lleva
// la versión y deja de coincidir.
func CambiarAccesoPortalCliente(ctx context.Context, clienteID int64, activo bool) (ClienteAccesoPortal, error) {
	c, err := clientePortalOError(ctx, clienteID)
	if err != nil {
		return ClienteAccesoPortal{}, err
	}
	if err := clienteExigirAlcance(ctx, c, "Solo puedes dar acceso a los clientes de tus rutas"); err != nil {
		return ClienteAccesoPortal{}, err
	}
	acceso, err := clienteAcceso(ctx, clienteID)
	if err != nil {
		return ClienteAccesoPortal{}, err
	}
	if acceso == nil {
		return ClienteAccesoPortal{}, errores.Invalido("Este cliente todavía no tiene acceso al portal: invítalo primero.")
	}

	if acceso.Activo != activo {
		acceso.Activo = activo
		if !activo {
			acceso.VersionSesion++
			acceso.TokenHash, acceso.TokenTipo, acceso.TokenExpira = nil, nil, nil
		}
		if err := model.Save(ctx, acceso); err != nil {
			return ClienteAccesoPortal{}, err
		}
		tiemporeal.Avisar("clientes", "portal", map[string]int64{"clienteId": clienteID})
	}
	return clienteEstadoPortal(ctx, acceso, c)
}

func clientePortalOError(ctx context.Context, id int64) (models.Cliente, error) {
	lista, err := db.Select[models.Cliente](ctx, "select * from Clientes where Id = ?", id)
	if err != nil {
		return models.Cliente{}, err
	}
	if len(lista) == 0 {
		return models.Cliente{}, errores.NoEncontrado("No existe el cliente %d", id)
	}
	return lista[0], nil
}

func clienteAcceso(ctx context.Context, clienteID int64) (*models.AccesoCliente, error) {
	lista, err := db.Select[models.AccesoCliente](ctx, "select * from AccesosCliente where ClienteId = ? limit 1", clienteID)
	if err != nil || len(lista) == 0 {
		return nil, err
	}
	return &lista[0], nil
}

func clienteEstadoPortal(ctx context.Context, acceso *models.AccesoCliente, c models.Cliente) (ClienteAccesoPortal, error) {
	telefono := clienteTelefonoWhatsApp(c.Telefono)
	if acceso == nil {
		return ClienteAccesoPortal{Estado: "SIN_INVITAR", Telefono: telefono}, nil
	}

	estado := "ACTIVO"
	switch {
	case !acceso.Activo:
		estado = "DESACTIVADO"
	case acceso.PasswordHash == nil:
		estado = "INVITADO"
	}
	r := ClienteAccesoPortal{Estado: estado, Usuario: acceso.Usuario, FechaInvitacion: acceso.FechaInvitacion,
		FechaActivacion: acceso.FechaActivacion, UltimoIngreso: acceso.UltimoIngreso, Telefono: telefono}
	if acceso.TokenTipo != nil && *acceso.TokenTipo == clienteTokenInvitacion && acceso.TokenExpira != nil &&
		acceso.TokenExpira.After(time.Now()) {
		r.InvitacionVence = acceso.TokenExpira
	}
	if acceso.InvitadoPorId != nil {
		nombres, err := db.Select[string](ctx, "select Nombre from Usuarios where Id = ?", *acceso.InvitadoPorId)
		if err != nil {
			return r, err
		}
		if len(nombres) > 0 {
			r.InvitadoPor = &nombres[0]
		}
	}
	return r, nil
}

func clienteEnviarWhatsApp(ctx context.Context, telefono *string, mensaje string) (bool, string) {
	numero := clienteTelefonoWhatsApp(telefono)
	if numero == nil {
		return false, "El cliente no tiene un teléfono válido en su ficha."
	}
	return ClienteWhatsApp(ctx, *numero, mensaje)
}

// clienteEnlacePortal es la dirección pública del portal: la configurada (WHATSAPP_URL_PUBLICA, la misma de los
// enlaces de comprobantes, o PORTAL_URL_PUBLICA); si no hay, la de la página desde donde se pidió, que es la que
// el cliente puede abrir.
func clienteEnlacePortal(r *http.Request, accion, token string) string {
	base := strings.TrimRight(os.Getenv("WHATSAPP_URL_PUBLICA"), "/")
	if base == "" {
		base = strings.TrimRight(os.Getenv("PORTAL_URL_PUBLICA"), "/")
	}
	if base == "" && r != nil {
		if origen := r.Header.Get("Origin"); origen != "" {
			base = strings.TrimRight(origen, "/")
		} else {
			esquema := "http"
			if r.TLS != nil {
				esquema = "https"
			}
			base = esquema + "://" + r.Host
		}
	}
	return base + "/portal/" + accion + "/" + token
}

func clienteNombreEmpresa(ctx context.Context) (string, error) {
	empresas, err := db.Select[models.Empresa](ctx, "select * from Empresas where Activa = 1 limit 1")
	if err != nil {
		return "", err
	}
	if len(empresas) == 0 {
		return "Tu distribuidora", nil
	}
	if empresas[0].NombreComercial != "" {
		return empresas[0].NombreComercial, nil
	}
	return empresas[0].RazonSocial, nil
}

func clienteNuevoToken() string {
	b := make([]byte, 32)
	_, _ = rand.Read(b)
	return base64.RawURLEncoding.EncodeToString(b)
}

func clienteHash(token string) string {
	suma := sha256.Sum256([]byte(token))
	return hex.EncodeToString(suma[:])
}

var clienteNoDigitos = regexp.MustCompile(`\D`)

// clienteTelefonoWhatsApp es el teléfono en dígitos (puede traer el 51 delante); nulo si no alcanza.
func clienteTelefonoWhatsApp(telefono *string) *string {
	if telefono == nil {
		return nil
	}
	limpio := clienteNoDigitos.ReplaceAllString(*telefono, "")
	if len(limpio) < 9 {
		return nil
	}
	return &limpio
}
