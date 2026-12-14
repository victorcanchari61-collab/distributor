// Package perfil es PerfilController: la cuenta de quien tiene la sesión abierta. Va aparte de usuarios
// porque allí todo cuelga de config.usuarios, que un vendedor no tiene; aquí cada uno edita lo suyo. El id
// sale del token, nunca del cuerpo ni de la URL.
package perfil

import (
	"go.laravel.com/web"

	"app/models"
	"app/servicios"
	"app/support/errores"
)

func Show(r *web.Request) *web.Response {
	id, err := usuarioID(r)
	if err != nil {
		return web.Fail(err)
	}
	u, err := servicios.Perfil(r, id)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(u)
}

func Update(r *web.Request) *web.Response {
	id, err := usuarioID(r)
	if err != nil {
		return web.Fail(err)
	}
	var d servicios.PerfilDatos
	if err := r.BindInto(&d); err != nil {
		return web.Fail(err)
	}
	u, err := servicios.EditarPerfil(r, id, d)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(u)
}

// Password es PUT /api/perfil/password.
func Password(r *web.Request) *web.Response {
	id, err := usuarioID(r)
	if err != nil {
		return web.Fail(err)
	}
	var d servicios.CambioPassword
	if err := r.BindInto(&d); err != nil {
		return web.Fail(err)
	}
	if err := servicios.CambiarPassword(r, id, d); err != nil {
		return web.Fail(err)
	}
	return web.NoContent()
}

func usuarioID(r *web.Request) (int64, error) {
	u := models.UsuarioActual(r)
	if u == nil {
		return 0, errores.NoAutorizado("Sesión inválida")
	}
	return u.ID, nil
}
