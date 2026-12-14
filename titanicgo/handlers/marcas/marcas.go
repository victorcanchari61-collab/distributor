// Package marcas es MarcaController: las marcas de productos.
package marcas

import (
	"net/http"
	"strconv"

	"go.laravel.com/web"

	"app/servicios"
)

func Index(r *web.Request) *web.Response {
	return responder(servicios.Marcas(r))
}

func Show(r *web.Request) *web.Response {
	return responder(servicios.Marca(r, id(r)))
}

func Store(r *web.Request) *web.Response {
	var d servicios.MarcaDatos
	if err := r.BindInto(&d); err != nil {
		return web.Fail(err)
	}
	c, err := servicios.CrearMarca(r, d)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(c).WithStatus(http.StatusCreated).WithHeader("Location", "/api/Marca/"+strconv.FormatInt(c.ID, 10))
}

func Update(r *web.Request) *web.Response {
	var d servicios.MarcaDatos
	if err := r.BindInto(&d); err != nil {
		return web.Fail(err)
	}
	return responder(servicios.EditarMarca(r, id(r), d))
}

func Destroy(r *web.Request) *web.Response {
	if err := servicios.EliminarMarca(r, id(r)); err != nil {
		return web.Fail(err)
	}
	return web.NoContent()
}

func responder[T any](valor T, err error) *web.Response {
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(valor)
}

func id(r *web.Request) int64 {
	n, _ := strconv.ParseInt(r.PathValue("id"), 10, 64)
	return n
}
