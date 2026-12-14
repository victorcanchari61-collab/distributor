package servicios

import (
	"context"
	"log/slog"
	"net/http"
	"regexp"
	"strings"
	"sync"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/sesion"
	"app/support/errores"
	"app/support/net"
	"app/tiemporeal"
)

// El portal de clientes visto por el cliente (PortalAccesoService en .NET): abrir el enlace de invitación o de
// recuperación, activarlo, entrar, pedir otra contraseña y cambiar su usuario o su contraseña. Lo del panel
// (invitar, encender y apagar) está en clientes_portal.go.

const clienteTokenRecuperacion = "RECUPERACION"

const (
	// La recuperación es corta: la pidió él mismo, la va a usar enseguida.
	portalVigenciaRecuperacion = time.Hour
	// Intentos fallidos de entrar antes de hacer esperar, por usuario: frena a quien prueba contraseñas.
	portalMaximoIntentos  = 8
	portalVentanaIntentos = 15 * time.Minute
	// Entre dos pedidos de "olvidé mi contraseña" de la misma cuenta: que no se use para llenar su WhatsApp.
	portalPausaOlvide = 2 * time.Minute
)

type PortalEnlace struct {
	Tipo            string  `json:"tipo"`
	Cliente         string  `json:"cliente"`
	UsuarioSugerido *string `json:"usuarioSugerido"`
	Usuario         *string `json:"usuario"`
	Empresa         string  `json:"empresa"`
}

type PortalCliente struct {
	Nombre           string     `json:"nombre"`
	Documento        string     `json:"documento"`
	Usuario          string     `json:"usuario"`
	Vendedor         *string    `json:"vendedor"`
	TelefonoVendedor *string    `json:"telefonoVendedor"`
	Empresa          string     `json:"empresa"`
	TelefonoEmpresa  *string    `json:"telefonoEmpresa"`
	Telefono         *string    `json:"telefono"`
	Direccion        *string    `json:"direccion"`
	UltimoIngreso    *net.Fecha `json:"ultimoIngreso"`
}

type PortalSesion struct {
	Token   string        `json:"token"`
	Cliente PortalCliente `json:"cliente"`
}

type PortalActivar struct {
	Token     string `json:"token"`
	Documento string `json:"documento"`
	Usuario   string `json:"usuario"`
	Password  string `json:"password"`
}

type PortalRestablecer struct {
	Token    string `json:"token"`
	Password string `json:"password"`
}

type PortalLogin struct {
	Usuario  string `json:"usuario"`
	Password string `json:"password"`
}

type PortalOlvide struct {
	Usuario string `json:"usuario"`
}

type PortalCambiarUsuario struct {
	Usuario        string `json:"usuario"`
	PasswordActual string `json:"passwordActual"`
}

type PortalCambiarPassword struct {
	PasswordActual string `json:"passwordActual"`
	PasswordNueva  string `json:"passwordNueva"`
}

// portalAcceso es el acceso con su cliente, como lo cargaba .NET con Include.
type portalAcceso struct {
	models.AccesoCliente
	cliente models.Cliente
}

// ============================================================ Sin sesión

func PortalVerEnlace(ctx context.Context, token string) (PortalEnlace, error) {
	a, err := portalAccesoDeEnlace(ctx, token, "")
	if err != nil {
		return PortalEnlace{}, err
	}
	empresa, err := clienteNombreEmpresa(ctx)
	if err != nil {
		return PortalEnlace{}, err
	}
	r := PortalEnlace{Tipo: *a.TokenTipo, Cliente: a.cliente.Nombre, Empresa: empresa}
	switch *a.TokenTipo {
	case clienteTokenInvitacion:
		sugerido := a.cliente.Documento
		if a.Usuario != nil {
			sugerido = *a.Usuario
		}
		r.UsuarioSugerido = &sugerido
	case clienteTokenRecuperacion:
		r.Usuario = a.Usuario
	}
	return r, nil
}

// PortalActivarCuenta crea el usuario y la contraseña con el enlace de invitación.
func PortalActivarCuenta(ctx context.Context, d PortalActivar) (PortalSesion, error) {
	a, err := portalAccesoDeEnlace(ctx, d.Token, clienteTokenInvitacion)
	if err != nil {
		return PortalSesion{}, err
	}

	// El documento confirma que quien abrió el enlace es el cliente y no alguien a quien se lo reenviaron.
	documento := clienteNoDigitos.ReplaceAllString(d.Documento, "")
	alterno := ""
	if a.cliente.DocumentoAlterno != nil {
		alterno = *a.cliente.DocumentoAlterno
	}
	if documento == "" || (documento != a.cliente.Documento && documento != alterno) {
		return PortalSesion{}, errores.Invalido("Ese DNI o RUC no es el de este cliente. Revisa el número.")
	}

	usuario := portalLimpiarUsuario(d.Usuario)
	if err := portalExigirUsuarioValido(usuario); err != nil {
		return PortalSesion{}, err
	}
	if tomado, err := portalUsuarioTomado(ctx, usuario, a.ID); err != nil {
		return PortalSesion{}, err
	} else if tomado {
		return PortalSesion{}, errores.Conflicto("Ese usuario ya lo usa otra persona. Prueba con otro.")
	}
	if err := portalExigirPasswordValida(d.Password); err != nil {
		return PortalSesion{}, err
	}

	hash, err := sesion.Cifrar(d.Password)
	if err != nil {
		return PortalSesion{}, err
	}
	a.Usuario, a.PasswordHash = &usuario, &hash
	if a.FechaActivacion == nil {
		ahora := net.Ahora()
		a.FechaActivacion = &ahora
	}
	a.Activo = true
	// Si ya tenía cuenta y lo reinvitaron, los celulares donde estaba dejan de entrar con lo de antes.
	a.VersionSesion++
	s, err := portalIniciarSesion(ctx, a, true)
	if err != nil {
		return s, err
	}
	// El cliente ya creó su cuenta: en el panel deja de figurar como "invitado".
	tiemporeal.Avisar("clientes", "portal", portalAvisoCliente{ClienteID: a.ClienteId})
	return s, nil
}

type portalAvisoCliente struct {
	ClienteID int64 `json:"clienteId"`
}

// PortalRestablecerPassword pone otra contraseña con el enlace de recuperación.
func PortalRestablecerPassword(ctx context.Context, d PortalRestablecer) (PortalSesion, error) {
	a, err := portalAccesoDeEnlace(ctx, d.Token, clienteTokenRecuperacion)
	if err != nil {
		return PortalSesion{}, err
	}
	if err := portalExigirPasswordValida(d.Password); err != nil {
		return PortalSesion{}, err
	}
	hash, err := sesion.Cifrar(d.Password)
	if err != nil {
		return PortalSesion{}, err
	}
	a.PasswordHash = &hash
	// Cambiar la contraseña cierra las otras sesiones: si alguien más la sabía, ya no entra.
	a.VersionSesion++
	return portalIniciarSesion(ctx, a, true)
}

func PortalEntrar(ctx context.Context, d PortalLogin) (PortalSesion, error) {
	identificador := portalLimpiarUsuario(d.Usuario)
	if identificador == "" || d.Password == "" {
		return PortalSesion{}, errores.Invalido("Escribe tu usuario y tu contraseña.")
	}

	clave := "portal-login:" + identificador
	intentos, _ := portalMemoria.leer(clave)
	if intentos >= portalMaximoIntentos {
		return PortalSesion{}, errores.Invalido("Demasiados intentos. Espera unos minutos o pide una contraseña nueva.")
	}

	a, err := portalAccesoPorIdentificador(ctx, identificador)
	if err != nil {
		return PortalSesion{}, err
	}
	if a == nil || a.PasswordHash == nil || !sesion.Coincide(*a.PasswordHash, d.Password) {
		portalMemoria.poner(clave, intentos+1, portalVentanaIntentos)
		return PortalSesion{}, errores.NoAutorizado("Usuario o contraseña incorrectos.")
	}
	if !a.Activo || !a.cliente.Activo {
		return PortalSesion{}, errores.NoAutorizado("Tu acceso está desactivado. Habla con tu vendedor.")
	}

	portalMemoria.quitar(clave)
	return portalIniciarSesion(ctx, a, false)
}

// PortalOlvidar manda por WhatsApp un enlace para crear otra contraseña. Calla si la cuenta no existe, para que
// no sirva para averiguar quién es cliente.
func PortalOlvidar(ctx context.Context, r *http.Request, d PortalOlvide) error {
	identificador := portalLimpiarUsuario(d.Usuario)
	if identificador == "" {
		return errores.Invalido("Escribe tu usuario o tu DNI/RUC.")
	}

	a, err := portalAccesoPorIdentificador(ctx, identificador)
	if err != nil || a == nil || !a.Activo || !a.cliente.Activo {
		return err
	}

	// Una sola vez cada dos minutos por cuenta. En silencio, como cuando no existe.
	pausa := "portal-olvide:" + a.Clave()
	if _, ok := portalMemoria.leer(pausa); ok {
		return nil
	}
	portalMemoria.poner(pausa, 1, portalPausaOlvide)

	token := clienteNuevoToken()
	hash, tipo := clienteHash(token), clienteTokenRecuperacion
	vence := net.Fecha{Time: net.Ahora().Add(portalVigenciaRecuperacion)}
	a.TokenHash, a.TokenTipo, a.TokenExpira = &hash, &tipo, &vence
	if err := model.Save(ctx, &a.AccesoCliente); err != nil {
		return err
	}

	usuario := ""
	if a.Usuario != nil {
		usuario = *a.Usuario
	}
	mensaje := "Hola, " + a.cliente.Nombre + ". Para crear una contraseña nueva entra aquí (vence en 1 hora):\n" +
		clienteEnlacePortal(r, "restablecer", token) + "\n\n" +
		"Tu usuario es: " + usuario + "\nSi no lo pediste, ignora este mensaje."
	if enviado, motivo := clienteEnviarWhatsApp(ctx, a.cliente.Telefono, mensaje); !enviado {
		slog.WarnContext(ctx, "Portal: no salió la recuperación", "acceso", a.ID, "motivo", motivo)
	}
	return nil
}

// ============================================================ Con sesión

// portalAccesoActual es el acceso de la sesión del portal, si sigue valiendo: apagarlo o cambiar la contraseña
// sube la versión y las sesiones viejas dejan de coincidir.
func portalAccesoActual(ctx context.Context) (*portalAcceso, error) {
	claims := sesion.PortalDe(ctx)
	if claims == nil || claims.AccesoID == 0 {
		return nil, errores.NoAutorizado("Inicia sesión para continuar.")
	}
	a, err := portalAccesoDonde(ctx, "a.Id = ?", claims.AccesoID)
	if err != nil {
		return nil, err
	}
	if a == nil || !a.Activo || a.VersionSesion != claims.Version || !a.cliente.Activo {
		return nil, errores.NoAutorizado("Tu sesión ya no es válida. Vuelve a entrar.")
	}
	return a, nil
}

func PortalYo(ctx context.Context) (PortalCliente, error) {
	a, err := portalAccesoActual(ctx)
	if err != nil {
		return PortalCliente{}, err
	}
	return portalClienteDe(ctx, a)
}

// PortalCambiarUsuarioDe pone otro usuario (con la contraseña actual) y devuelve la sesión con el usuario nuevo.
func PortalCambiarUsuarioDe(ctx context.Context, d PortalCambiarUsuario) (PortalSesion, error) {
	a, err := portalAccesoActual(ctx)
	if err != nil {
		return PortalSesion{}, err
	}
	if err := portalExigirPasswordActual(a, d.PasswordActual); err != nil {
		return PortalSesion{}, err
	}
	usuario := portalLimpiarUsuario(d.Usuario)
	if err := portalExigirUsuarioValido(usuario); err != nil {
		return PortalSesion{}, err
	}
	if a.Usuario == nil || usuario != *a.Usuario {
		if tomado, err := portalUsuarioTomado(ctx, usuario, a.ID); err != nil {
			return PortalSesion{}, err
		} else if tomado {
			return PortalSesion{}, errores.Conflicto("Ese usuario ya lo usa otra persona. Prueba con otro.")
		}
		a.Usuario = &usuario
		if err := model.Save(ctx, &a.AccesoCliente); err != nil {
			return PortalSesion{}, err
		}
	}
	return portalSesionDe(ctx, a)
}

// PortalCambiarPasswordDe pone otra contraseña (con la actual). Los demás celulares tienen que volver a entrar;
// este recibe su sesión nueva en la respuesta.
func PortalCambiarPasswordDe(ctx context.Context, d PortalCambiarPassword) (PortalSesion, error) {
	a, err := portalAccesoActual(ctx)
	if err != nil {
		return PortalSesion{}, err
	}
	if err := portalExigirPasswordActual(a, d.PasswordActual); err != nil {
		return PortalSesion{}, err
	}
	if err := portalExigirPasswordValida(d.PasswordNueva); err != nil {
		return PortalSesion{}, err
	}
	hash, err := sesion.Cifrar(d.PasswordNueva)
	if err != nil {
		return PortalSesion{}, err
	}
	a.PasswordHash = &hash
	a.VersionSesion++
	// Un enlace de recuperación pendiente ya no hace falta.
	if a.TokenTipo != nil && *a.TokenTipo == clienteTokenRecuperacion {
		a.TokenHash, a.TokenTipo, a.TokenExpira = nil, nil, nil
	}
	if err := model.Save(ctx, &a.AccesoCliente); err != nil {
		return PortalSesion{}, err
	}
	return portalSesionDe(ctx, a)
}

// ============================================================== Apoyo

// portalExigirPasswordActual responde 400 y no 401: un 401 haría que el portal cierre la sesión por una
// contraseña mal escrita.
func portalExigirPasswordActual(a *portalAcceso, password string) error {
	if password == "" || a.PasswordHash == nil || !sesion.Coincide(*a.PasswordHash, password) {
		return errores.Invalido("La contraseña actual no es correcta.")
	}
	return nil
}

func portalIniciarSesion(ctx context.Context, a *portalAcceso, usarToken bool) (PortalSesion, error) {
	// El enlace ya sirvió: no se puede volver a usar.
	if usarToken {
		a.TokenHash, a.TokenTipo, a.TokenExpira = nil, nil, nil
	}
	ahora := net.Ahora()
	a.UltimoIngreso = &ahora
	if err := model.Save(ctx, &a.AccesoCliente); err != nil {
		return PortalSesion{}, err
	}
	// .NET responde con la entidad que tiene en memoria: la fecha recién puesta lleva su "Z".
	a.UltimoIngreso = &ahora
	return portalSesionDe(ctx, a)
}

func portalSesionDe(ctx context.Context, a *portalAcceso) (PortalSesion, error) {
	token, err := sesion.EmitirPortal(a.ID, a.ClienteId, a.VersionSesion)
	if err != nil {
		return PortalSesion{}, err
	}
	cliente, err := portalClienteDe(ctx, a)
	if err != nil {
		return PortalSesion{}, err
	}
	return PortalSesion{Token: token, Cliente: cliente}, nil
}

func portalClienteDe(ctx context.Context, a *portalAcceso) (PortalCliente, error) {
	c := a.cliente
	vendedores, err := portalVendedoresDeRuta(ctx, c.RutaId)
	if err != nil {
		return PortalCliente{}, err
	}
	empresas, err := db.Select[models.Empresa](ctx, "select * from Empresas where Activa = 1 limit 1")
	if err != nil {
		return PortalCliente{}, err
	}

	r := PortalCliente{Nombre: c.Nombre, Documento: c.Documento, Empresa: "Tu distribuidora",
		Telefono: portalRecortado(c.Telefono), Direccion: portalRecortado(c.Direccion), UltimoIngreso: a.UltimoIngreso}
	if a.Usuario != nil {
		r.Usuario = *a.Usuario
	}
	if len(vendedores) > 0 {
		nombres := make([]string, 0, len(vendedores))
		for _, v := range vendedores {
			nombres = append(nombres, v.Nombre)
		}
		todos := strings.Join(nombres, ", ")
		r.Vendedor = &todos
		for _, v := range vendedores {
			if t := portalRecortado(v.Telefono); t != nil {
				r.TelefonoVendedor = t
				break
			}
		}
	}
	if len(empresas) > 0 {
		e := empresas[0]
		r.Empresa = e.RazonSocial
		if e.NombreComercial != "" {
			r.Empresa = e.NombreComercial
		}
		r.TelefonoEmpresa = portalRecortado(e.Telefono)
	}
	return r, nil
}

// portalVendedoresDeRuta son quienes atienden la ruta del cliente (el cliente ya no guarda vendedor propio).
func portalVendedoresDeRuta(ctx context.Context, rutaID *int64) ([]models.Usuario, error) {
	if rutaID == nil {
		return nil, nil
	}
	return db.Select[models.Usuario](ctx, `select u.* from UsuarioRutas ur join Usuarios u on u.Id = ur.UsuarioId
		where ur.RutaId = ? and u.Activo = 1 order by u.Nombre`, *rutaID)
}

func portalAccesoDeEnlace(ctx context.Context, token, tipo string) (*portalAcceso, error) {
	var a *portalAcceso
	if strings.TrimSpace(token) != "" {
		var err error
		if a, err = portalAccesoDonde(ctx, "a.TokenHash = ?", clienteHash(strings.TrimSpace(token))); err != nil {
			return nil, err
		}
	}
	if a == nil || a.TokenTipo == nil || (tipo != "" && *a.TokenTipo != tipo) {
		return nil, errores.NoEncontrado("Este enlace ya no sirve: se usó o se pidió otro más nuevo.")
	}
	if a.TokenExpira == nil || a.TokenExpira.Before(time.Now()) {
		if *a.TokenTipo == clienteTokenInvitacion {
			return nil, errores.Invalido("Esta invitación venció. Pídele a tu vendedor que te mande otra.")
		}
		return nil, errores.Invalido("Este enlace venció. Pide otro desde «Olvidé mi contraseña».")
	}
	if !a.Activo || !a.cliente.Activo {
		return nil, errores.Invalido("Tu acceso está desactivado. Habla con tu vendedor.")
	}
	return a, nil
}

// portalAccesoPorIdentificador busca por usuario y, si no, por el DNI o RUC del cliente: es lo que nunca olvida.
func portalAccesoPorIdentificador(ctx context.Context, identificador string) (*portalAcceso, error) {
	a, err := portalAccesoDonde(ctx, "a.Usuario = ?", identificador)
	if err != nil || a != nil {
		return a, err
	}
	return portalAccesoDonde(ctx, "a.Usuario is not null and (c.Documento = ? or c.DocumentoAlterno = ?)",
		identificador, identificador)
}

func portalAccesoDonde(ctx context.Context, where string, args ...any) (*portalAcceso, error) {
	accesos, err := db.Select[models.AccesoCliente](ctx, "select a.* from AccesosCliente a join Clientes c on c.Id = a.ClienteId where "+
		where+" limit 1", args...)
	if err != nil || len(accesos) == 0 {
		return nil, err
	}
	cliente, err := clientePortalOError(ctx, accesos[0].ClienteId)
	if err != nil {
		return nil, err
	}
	return &portalAcceso{AccesoCliente: accesos[0], cliente: cliente}, nil
}

func portalUsuarioTomado(ctx context.Context, usuario string, excluir int64) (bool, error) {
	n, err := db.Select[int64](ctx, "select count(*) from AccesosCliente where Usuario = ? and Id <> ?", usuario, excluir)
	return err == nil && len(n) > 0 && n[0] > 0, err
}

func portalLimpiarUsuario(usuario string) string { return strings.ToLower(strings.TrimSpace(usuario)) }

var portalUsuarioValido = regexp.MustCompile(`^[a-z0-9._-]{4,30}$`)

func portalExigirUsuarioValido(usuario string) error {
	if !portalUsuarioValido.MatchString(usuario) {
		return errores.Invalido("El usuario debe tener de 4 a 30 caracteres: letras, números, punto, guion o guion bajo (sin espacios).")
	}
	return nil
}

func portalExigirPasswordValida(password string) error {
	if password == "" || largoNet(password) < 6 {
		return errores.Invalido("La contraseña debe tener al menos 6 caracteres.")
	}
	if largoNet(password) > 100 {
		return errores.Invalido("La contraseña es demasiado larga.")
	}
	return nil
}

func portalRecortado(s *string) *string {
	if s == nil || strings.TrimSpace(*s) == "" {
		return nil
	}
	t := strings.TrimSpace(*s)
	return &t
}

// portalMemoria guarda en memoria los intentos de entrar y las pausas de recuperación, con su vencimiento
// (el IMemoryCache de .NET).
var portalMemoria = &memoriaPortal{datos: map[string]valorPortal{}}

type valorPortal struct {
	n      int
	vencer time.Time
}

type memoriaPortal struct {
	mu    sync.Mutex
	datos map[string]valorPortal
}

func (m *memoriaPortal) leer(clave string) (int, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	v, ok := m.datos[clave]
	if !ok || time.Now().After(v.vencer) {
		delete(m.datos, clave)
		return 0, false
	}
	return v.n, true
}

func (m *memoriaPortal) poner(clave string, n int, dura time.Duration) {
	m.mu.Lock()
	defer m.mu.Unlock()
	ahora := time.Now()
	for k, v := range m.datos {
		if ahora.After(v.vencer) {
			delete(m.datos, k)
		}
	}
	m.datos[clave] = valorPortal{n: n, vencer: ahora.Add(dura)}
}

func (m *memoriaPortal) quitar(clave string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.datos, clave)
}
