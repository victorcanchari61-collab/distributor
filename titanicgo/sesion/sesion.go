// Package sesion firma y lee los JWT con la misma llave, emisor y audiencia que .NET: un token emitido por
// uno vale en el otro, así el panel no nota de qué backend sale cada respuesta mientras dura la migración.
package sesion

import (
	"errors"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"go.laravel.com/auth"
	"go.laravel.com/web"

	"app/models"
)

// Los nombres largos son los que escribe JwtSecurityTokenHandler de .NET para ClaimTypes.Name y Role.
const (
	claimNombre = "http://schemas.xmlsoap.org/ws/2005/05/identity/claims/name"
	claimRol    = "http://schemas.microsoft.com/ws/2008/06/identity/claims/role"
)

// Autenticado exige un token válido (el [Authorize] de .NET).
var Autenticado = auth.Via(usuarioDelToken)

// Emitir firma el token de inicio de sesión con los roles del usuario (solo para mostrarlos: los permisos se
// leen de la base en cada petición).
func Emitir(u models.Usuario, roles []string) (string, error) {
	cfg := configuracion()
	claims := jwt.MapClaims{
		"sub":       strconv.FormatInt(u.ID, 10),
		"jti":       uuid.NewString(),
		claimNombre: u.Nombre,
		"exp":       time.Now().Add(cfg.vigencia).Unix(),
		"iss":       cfg.emisor,
		"aud":       cfg.audiencia,
	}
	switch len(roles) {
	case 0:
		claims[claimRol] = ""
	case 1:
		claims[claimRol] = roles[0]
	default:
		claims[claimRol] = roles
	}
	return jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(cfg.llave)
}

// EmitirServicio firma un token corto para que este servidor se conecte al hub de .NET (relevo de avisos).
func EmitirServicio() (string, error) {
	cfg := configuracion()
	return jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"sub": "0",
		"jti": uuid.NewString(),
		"exp": time.Now().Add(cfg.vigencia).Unix(),
		"iss": cfg.emisor,
		"aud": cfg.audiencia,
	}).SignedString(cfg.llave)
}

func usuarioDelToken(r *web.Request) (*models.Usuario, error) {
	texto := r.BearerToken()
	// El navegador no puede mandar Authorization al abrir un WebSocket: SignalR lo manda por query string.
	if texto == "" && strings.HasPrefix(r.URL.Path, "/hubs/") {
		texto = r.URL.Query().Get("access_token")
	}
	if texto == "" {
		return nil, nil
	}

	id, err := Validar(texto)
	if err != nil {
		return nil, nil
	}
	return &models.Usuario{ID: id}, nil
}

// Validar comprueba firma, emisor, audiencia y vencimiento, y devuelve el Id del usuario.
func Validar(texto string) (int64, error) {
	cfg := configuracion()
	token, err := jwt.Parse(texto, func(*jwt.Token) (any, error) { return cfg.llave, nil },
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
		jwt.WithIssuer(cfg.emisor), jwt.WithAudience(cfg.audiencia), jwt.WithExpirationRequired())
	if err != nil {
		return 0, err
	}
	sub, err := token.Claims.GetSubject()
	if err != nil {
		return 0, err
	}
	id, err := strconv.ParseInt(sub, 10, 64)
	if err != nil || id <= 0 {
		return 0, errors.New("token sin usuario")
	}
	return id, nil
}

type config struct {
	llave             []byte
	emisor, audiencia string
	vigencia          time.Duration
}

func configuracion() config {
	minutos, err := strconv.Atoi(os.Getenv("JWT_EXPIRE_MINUTES"))
	if err != nil || minutos <= 0 {
		minutos = 120
	}
	return config{
		llave:     []byte(os.Getenv("JWT_KEY")),
		emisor:    valor("JWT_ISSUER", "DistributorApi"),
		audiencia: valor("JWT_AUDIENCE", "DistributorClient"),
		vigencia:  time.Duration(minutos) * time.Minute,
	}
}

func valor(nombre, defecto string) string {
	if v := os.Getenv(nombre); v != "" {
		return v
	}
	return defecto
}
