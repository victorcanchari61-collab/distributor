// Package unidades es UnidadMedidaController: las unidades de medida.
package unidades

import (
	"net/http"
	"strconv"

	"go.laravel.com/web"

	"app/servicios"
)

func Index(r *web.Request) *web.Response {
	return responder(servicios.Unidades(r))
}

func Show(r *web.Request) *web.Response {
	return responder(servicios.Unidad(r, id(r)))
}

func Store(r *web.Request) *web.Response {
	var d servicios.UnidadDatos
	if err := r.BindInto(&d); err != nil {
		return web.Fail(err)
	}
	c, err := servicios.CrearUnidad(r, d)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(c).WithStatus(http.StatusCreated).WithHeader("Location", "/api/unidad/"+strconv.FormatInt(c.ID, 10))
}

func Update(r *web.Request) *web.Response {
	var d servicios.UnidadDatos
	if err := r.BindInto(&d); err != nil {
		return web.Fail(err)
	}
	return responder(servicios.EditarUnidad(r, id(r), d))
}

func Destroy(r *web.Request) *web.Response {
	if err := servicios.EliminarUnidad(r, id(r)); err != nil {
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
