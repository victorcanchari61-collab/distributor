// Package portal es PortalController: el portal de clientes. Sin sesión: abrir el enlace de invitación o de
// recuperación, activarlo, entrar y pedir otra contraseña. Con la sesión del portal: su perfil, el catálogo con
// sus precios, sus favoritos y sus cotizaciones.
package portal

import (
	"strconv"

	"go.laravel.com/web"

	"app/servicios"
)

// ------------------------------------------------------------ Sin sesión

func Enlace(r *web.Request) *web.Response {
	return responder(servicios.PortalVerEnlace(r, r.PathValue("token")))
}

func Activar(r *web.Request) *web.Response {
	var d servicios.PortalActivar
	if err := r.BindInto(&d); err != nil {
		return web.Fail(err)
	}
	return responder(servicios.PortalActivarCuenta(r, d))
}

func Restablecer(r *web.Request) *web.Response {
	var d servicios.PortalRestablecer
	if err := r.BindInto(&d); err != nil {
		return web.Fail(err)
	}
	return responder(servicios.PortalRestablecerPassword(r, d))
}

func Login(r *web.Request) *web.Response {
	var d servicios.PortalLogin
	if err := r.BindInto(&d); err != nil {
		return web.Fail(err)
	}
	return responder(servicios.PortalEntrar(r, d))
}

type mensaje struct {
	Message string `json:"message"`
}

func Olvide(r *web.Request) *web.Response {
	var d servicios.PortalOlvide
	if err := r.BindInto(&d); err != nil {
		return web.Fail(err)
	}
	if err := servicios.PortalOlvidar(r, r.Request, d); err != nil {
		return web.Fail(err)
	}
	// Siempre lo mismo, exista o no la cuenta: no sirve para averiguar quién es cliente.
	return web.JSON(mensaje{"Si tu cuenta existe, te llegará un WhatsApp con el enlace para crear una contraseña nueva."})
}

// ------------------------------------------------------------ Con sesión

func Yo(r *web.Request) *web.Response {
	return responder(servicios.PortalYo(r))
}

func CambiarUsuario(r *web.Request) *web.Response {
	var d servicios.PortalCambiarUsuario
	if err := r.BindInto(&d); err != nil {
		return web.Fail(err)
	}
	return responder(servicios.PortalCambiarUsuarioDe(r, d))
}

func CambiarPassword(r *web.Request) *web.Response {
	var d servicios.PortalCambiarPassword
	if err := r.BindInto(&d); err != nil {
		return web.Fail(err)
	}
	return responder(servicios.PortalCambiarPasswordDe(r, d))
}

func Catalogo(r *web.Request) *web.Response {
	return responder(servicios.PortalCatalogo(r))
}

func Cotizaciones(r *web.Request) *web.Response {
	return responder(servicios.PortalMisCotizaciones(r))
}

func Favoritos(r *web.Request) *web.Response {
	return responder(servicios.PortalFavoritos(r))
}

func MarcarFavorito(r *web.Request) *web.Response {
	return responder(servicios.PortalMarcarFavorito(r, numero(r, "presentacionId"), true))
}

func QuitarFavorito(r *web.Request) *web.Response {
	return responder(servicios.PortalMarcarFavorito(r, numero(r, "presentacionId"), false))
}

func CrearCotizacion(r *web.Request) *web.Response {
	var d servicios.PortalCotizacionNueva
	if err := r.BindInto(&d); err != nil {
		return web.Fail(err)
	}
	return responder(servicios.PortalCrearCotizacion(r, d))
}

func CancelarCotizacion(r *web.Request) *web.Response {
	return responder(servicios.PortalCancelarCotizacion(r, numero(r, "id")))
}

func responder[T any](valor T, err error) *web.Response {
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(valor)
}

func numero(r *web.Request, nombre string) int64 {
	n, _ := strconv.ParseInt(r.PathValue(nombre), 10, 64)
	return n
}
