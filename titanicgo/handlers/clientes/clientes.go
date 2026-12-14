// Package clientes es ClienteController: el padrón de clientes de Maestros y sus selectores.
package clientes

import (
	"net/http"
	"strconv"

	"go.laravel.com/web"

	"app/servicios"
)

// Index son todos, sin paginar: lo usan los buscadores de cliente de otras pantallas.
func Index(r *web.Request) *web.Response {
	lista, err := servicios.Clientes(r, r.URL.Query().Get("para"))
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(lista)
}

func Show(r *web.Request) *web.Response {
	c, err := servicios.Cliente(r, id(r))
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(c)
}

func Store(r *web.Request) *web.Response {
	var d servicios.ClienteDatos
	if err := r.BindInto(&d); err != nil {
		return web.Fail(err)
	}
	c, err := servicios.CrearCliente(r, d)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(c).WithStatus(http.StatusCreated).WithHeader("Location", "/api/Cliente/"+strconv.FormatInt(c.ID, 10))
}

func Update(r *web.Request) *web.Response {
	var d servicios.ClienteDatos
	if err := r.BindInto(&d); err != nil {
		return web.Fail(err)
	}
	c, err := servicios.EditarCliente(r, id(r), d)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(c)
}

func Destroy(r *web.Request) *web.Response {
	if err := servicios.EliminarCliente(r, id(r)); err != nil {
		return web.Fail(err)
	}
	return web.NoContent()
}

func id(r *web.Request) int64 {
	n, _ := strconv.ParseInt(r.PathValue("id"), 10, 64)
	return n
}
