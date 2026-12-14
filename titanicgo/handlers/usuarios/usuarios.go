// Package usuarios es UsuarioController: las cuentas del sistema, desde Configuración.
package usuarios

import (
	"net/http"
	"strconv"

	"go.laravel.com/web"

	"app/servicios"
)

func Index(r *web.Request) *web.Response {
	lista, err := servicios.Usuarios(r)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(lista)
}

func Show(r *web.Request) *web.Response {
	u, err := servicios.Usuario(r, id(r))
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(u)
}

func Store(r *web.Request) *web.Response {
	var d servicios.UsuarioDatos
	if err := r.BindInto(&d); err != nil {
		return web.Fail(err)
	}
	u, err := servicios.CrearUsuario(r, d)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(u).WithStatus(http.StatusCreated).WithHeader("Location", "/api/Usuario/"+strconv.FormatInt(u.ID, 10))
}

func Update(r *web.Request) *web.Response {
	var d servicios.UsuarioDatos
	if err := r.BindInto(&d); err != nil {
		return web.Fail(err)
	}
	u, err := servicios.EditarUsuario(r, id(r), d)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(u)
}

func id(r *web.Request) int64 {
	n, _ := strconv.ParseInt(r.PathValue("id"), 10, 64)
	return n
}
