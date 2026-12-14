package sesion

import (
	"context"
	"errors"
	"strconv"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"go.laravel.com/web"

	"app/support/errores"
)

// La sesión de un cliente en el portal: la misma llave y emisor que el panel pero OTRA audiencia, así el token
// del panel no sirve en /api/portal y este no sirve en el resto del API (Validar exige la audiencia del panel).
// Tampoco lleva "sub": la auditoría y los permisos leen de ahí al usuario del sistema, y un cliente no lo es.

const (
	claimAcceso  = "portal_acceso"
	claimCliente = "portal_cliente"
	claimVersion = "portal_ver"
)

// PortalDuracion es lo que dura la sesión: el celular la recuerda y casi nunca vuelve a escribir la contraseña.
const PortalDuracion = 90 * 24 * time.Hour

// PortalClaims es lo que el token del portal dice de quién lo usa.
type PortalClaims struct {
	AccesoID  int64
	ClienteID int64
	Version   int64
}

type portalClave struct{}

// Portal exige el token del portal y deja sus datos en el contexto para PortalDe.
var Portal web.Middleware = web.MiddlewareFunc(func(r *web.Request, next web.Next) *web.Response {
	claims, err := validarPortal(r.BearerToken())
	if err != nil {
		return web.Fail(errores.NoAutorizado("Unauthenticated."))
	}
	return next(r.WithContext(context.WithValue(r.Context(), portalClave{}, claims)))
})

// PortalDe devuelve la sesión del portal de la petición; nil fuera de las rutas que pasan por Portal.
func PortalDe(ctx context.Context) *PortalClaims {
	c, _ := ctx.Value(portalClave{}).(*PortalClaims)
	return c
}

// EmitirPortal firma la sesión de un acceso de cliente.
func EmitirPortal(accesoID, clienteID, version int64) (string, error) {
	cfg := configuracion()
	claims := jwt.MapClaims{
		claimAcceso:  strconv.FormatInt(accesoID, 10),
		claimCliente: strconv.FormatInt(clienteID, 10),
		claimVersion: strconv.FormatInt(version, 10),
		"jti":        uuid.NewString(),
		"exp":        time.Now().Add(PortalDuracion).Unix(),
		"iss":        cfg.emisor,
		"aud":        audienciaPortal(cfg),
	}
	return jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(cfg.llave)
}

func validarPortal(texto string) (*PortalClaims, error) {
	if texto == "" {
		return nil, errors.New("sin token")
	}
	cfg := configuracion()
	token, err := jwt.Parse(texto, func(*jwt.Token) (any, error) { return cfg.llave, nil },
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
		jwt.WithIssuer(cfg.emisor), jwt.WithAudience(audienciaPortal(cfg)), jwt.WithExpirationRequired())
	if err != nil {
		return nil, err
	}
	mapa, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return nil, errors.New("token sin datos")
	}
	numero := func(clave string) int64 {
		texto, _ := mapa[clave].(string)
		n, _ := strconv.ParseInt(texto, 10, 64)
		return n
	}
	// Sin acceso o sin versión pasa como token válido: el servicio responde que la sesión ya no sirve.
	return &PortalClaims{AccesoID: numero(claimAcceso), ClienteID: numero(claimCliente), Version: numero(claimVersion)}, nil
}

// audienciaPortal es JWT_AUDIENCE_PORTAL, o la del panel con "-portal" al final.
func audienciaPortal(cfg config) string {
	return valor("JWT_AUDIENCE_PORTAL", cfg.audiencia+"-portal")
}
