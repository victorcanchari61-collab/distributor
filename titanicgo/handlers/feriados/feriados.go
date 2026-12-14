// Package feriados es FeriadoController: los días no laborables del negocio.
package feriados

import (
	"strconv"

	"go.laravel.com/web"

	"app/servicios"
)

func Index(r *web.Request) *web.Response { return responder(servicios.Feriados(r)) }

func Store(r *web.Request) *web.Response {
	var d servicios.FeriadoDatos
	if err := r.BindInto(&d); err != nil {
		return web.Fail(err)
	}
	return responder(servicios.CrearFeriado(r, d))
}

func Update(r *web.Request) *web.Response {
	var d servicios.FeriadoDatos
	if err := r.BindInto(&d); err != nil {
		return web.Fail(err)
	}
	return responder(servicios.EditarFeriado(r, id(r), d))
}

func Destroy(r *web.Request) *web.Response {
	if err := servicios.EliminarFeriado(r, id(r)); err != nil {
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
