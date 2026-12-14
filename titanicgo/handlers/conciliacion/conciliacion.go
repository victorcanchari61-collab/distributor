// Package conciliacion es ConciliacionBancariaController: el extracto del banco contra el libro, a una fecha.
package conciliacion

import (
	"strconv"

	"go.laravel.com/web"

	"app/servicios"
)

func Index(r *web.Request) *web.Response {
	lista, err := servicios.Conciliaciones(r, entero(r, "cuentaFinancieraId"))
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(lista)
}

func Store(r *web.Request) *web.Response {
	var d servicios.ConciliacionDatos
	if err := r.BindInto(&d); err != nil {
		return web.Fail(err)
	}
	c, err := servicios.CrearConciliacion(r, d)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(c)
}

func Conciliar(r *web.Request) *web.Response {
	c, err := servicios.MarcarConciliada(r, entero(r, "id"))
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(c)
}

func entero(r *web.Request, campo string) int64 {
	n, _ := strconv.ParseInt(r.PathValue(campo), 10, 64)
	return n
}
