package clientes

import (
	"go.laravel.com/web"

	"app/servicios"
)

// Portal dice si el cliente puede entrar al portal de cotizaciones, y desde cuándo.
func Portal(r *web.Request) *web.Response {
	estado, err := servicios.EstadoPortalCliente(r, id(r))
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(estado)
}

// InvitarPortal le manda (o le vuelve a mandar) el enlace para crear su usuario y contraseña.
func InvitarPortal(r *web.Request) *web.Response {
	invitacion, err := servicios.InvitarPortalCliente(r, r.Request, id(r))
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(invitacion)
}

func PortalActivo(r *web.Request) *web.Response {
	var d struct {
		Activo bool `json:"activo"`
	}
	if err := r.BindInto(&d); err != nil {
		return web.Fail(err)
	}
	estado, err := servicios.CambiarAccesoPortalCliente(r, id(r), d.Activo)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(estado)
}
