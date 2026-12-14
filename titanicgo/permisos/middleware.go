package permisos

import (
	"net/http"
	"strings"

	"go.laravel.com/web"

	"app/models"
)

// Exige es el [Permiso("submodulo", Accion.X)] de .NET. Si entra por un permiso de un solo uso, lo gasta
// solo si la operación termina bien: quien choca con un error de validación no pierde el permiso por algo
// que nunca llegó a hacer.
func Exige(submodulo, accion string) web.Middleware { return exige{submodulo, accion} }

// Alguno deja entrar con cualquiera de las claves "submodulo:accion". Es para lecturas que varias pantallas
// necesitan de otro módulo, y no gasta permisos de un solo uso.
func Alguno(claves ...string) web.Middleware { return alguno(claves) }

type exige struct{ submodulo, accion string }

func (m exige) Handle(r *web.Request, next web.Next) *web.Response {
	u := models.UsuarioActual(r)
	if u == nil {
		return web.Abort(http.StatusUnauthorized)
	}

	v, err := Resolver(r, u.ID, m.submodulo, m.accion)
	if err != nil {
		return web.Fail(err)
	}
	if !v.Permitido {
		mensaje, err := FueraDeHorario(r, u.ID, m.submodulo, m.accion)
		if err != nil {
			return web.Fail(err)
		}
		return rechazo(mensaje, m.submodulo, m.accion)
	}

	res := next(r)
	if v.UnicoID != 0 && res.Cause() == nil && res.Status < http.StatusBadRequest {
		if err := Consumir(r, v.UnicoID); err != nil {
			return web.Fail(err)
		}
	}
	return res
}

type alguno []string

func (m alguno) Handle(r *web.Request, next web.Next) *web.Response {
	u := models.UsuarioActual(r)
	if u == nil {
		return web.Abort(http.StatusUnauthorized)
	}

	for _, clave := range m {
		submodulo, accion := partir(clave)
		ok, err := Puede(r, u.ID, submodulo, accion)
		if err != nil {
			return web.Fail(err)
		}
		if ok {
			return next(r)
		}
	}
	// Se pide el primero, el natural para esa consulta: así el panel ofrece solicitar algo concreto.
	submodulo, accion := partir(m[0])
	return rechazo("", submodulo, accion)
}

// rechazo lleva qué se pidió, no solo que se negó: con eso el panel abre el modal para solicitarle ese
// permiso exacto a un administrador.
func rechazo(mensaje, submodulo, accion string) *web.Response {
	if mensaje == "" {
		mensaje = "No tienes permiso para esta acción."
	}
	return web.JSON(struct {
		StatusCode int    `json:"statusCode"`
		Message    string `json:"message"`
		Submodulo  string `json:"submodulo"`
		Accion     string `json:"accion"`
	}{http.StatusForbidden, mensaje, submodulo, accion}).WithStatus(http.StatusForbidden)
}

func partir(clave string) (string, string) {
	i := strings.LastIndex(clave, ":")
	return clave[:i], clave[i+1:]
}
