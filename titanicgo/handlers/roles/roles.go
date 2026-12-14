// Package roles es RolController: los roles y su matriz de accesos.
package roles

import (
	"net/http"
	"strconv"

	"go.laravel.com/web"

	"app/servicios"
)

func Index(r *web.Request) *web.Response {
	lista, err := servicios.Roles(r)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(lista)
}

func Show(r *web.Request) *web.Response {
	rol, err := servicios.Rol(r, id(r))
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(rol)
}

func Store(r *web.Request) *web.Response {
	var d servicios.RolDatos
	if err := r.BindInto(&d); err != nil {
		return web.Fail(err)
	}
	rol, err := servicios.CrearRol(r, d)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(rol).WithStatus(http.StatusCreated).WithHeader("Location", "/api/Rol/"+strconv.FormatInt(rol.ID, 10))
}

func Update(r *web.Request) *web.Response {
	var d servicios.RolDatos
	if err := r.BindInto(&d); err != nil {
		return web.Fail(err)
	}
	rol, err := servicios.EditarRol(r, id(r), d)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(rol)
}

// Permisos es PUT /api/rol/{id}/permisos: reemplaza la matriz completa del rol.
func Permisos(r *web.Request) *web.Response {
	var d servicios.RolPermisosDatos
	if err := r.BindInto(&d); err != nil {
		return web.Fail(err)
	}
	rol, err := servicios.GuardarPermisosRol(r, id(r), d)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(rol)
}

func Destroy(r *web.Request) *web.Response {
	if err := servicios.EliminarRol(r, id(r)); err != nil {
		return web.Fail(err)
	}
	return web.NoContent()
}

func id(r *web.Request) int64 {
	n, _ := strconv.ParseInt(r.PathValue("id"), 10, 64)
	return n
}
