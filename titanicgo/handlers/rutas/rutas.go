// Package rutas es RutaController: las rutas de reparto.
package rutas

import (
	"net/http"
	"strconv"

	"go.laravel.com/web"

	"app/servicios"
)

func Index(r *web.Request) *web.Response {
	return responder(servicios.Rutas(r))
}

func Show(r *web.Request) *web.Response {
	return responder(servicios.Ruta(r, id(r)))
}

func Store(r *web.Request) *web.Response {
	var d servicios.RutaDatos
	if err := r.BindInto(&d); err != nil {
		return web.Fail(err)
	}
	ruta, err := servicios.CrearRuta(r, d)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(ruta).WithStatus(http.StatusCreated).WithHeader("Location", "/api/Ruta/"+strconv.FormatInt(ruta.ID, 10))
}

func Update(r *web.Request) *web.Response {
	var d servicios.RutaDatos
	if err := r.BindInto(&d); err != nil {
		return web.Fail(err)
	}
	return responder(servicios.EditarRuta(r, id(r), d))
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
