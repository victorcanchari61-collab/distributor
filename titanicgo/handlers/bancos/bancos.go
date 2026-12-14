// Package bancos es BancoController: el catálogo de bancos del que cuelgan las cuentas bancarias.
package bancos

import (
	"strconv"

	"go.laravel.com/web"

	"app/servicios"
)

func Index(r *web.Request) *web.Response {
	lista, err := servicios.Bancos(r)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(lista)
}

func Store(r *web.Request) *web.Response {
	var d servicios.BancoDatos
	if err := r.BindInto(&d); err != nil {
		return web.Fail(err)
	}
	b, err := servicios.CrearBanco(r, d)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(b)
}

func Update(r *web.Request) *web.Response {
	var d servicios.BancoDatos
	if err := r.BindInto(&d); err != nil {
		return web.Fail(err)
	}
	id, _ := strconv.ParseInt(r.PathValue("id"), 10, 64)
	b, err := servicios.EditarBanco(r, id, d)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(b)
}
