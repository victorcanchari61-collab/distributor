// Package mercados es MercadoController: los puntos de entrega de TMS.
package mercados

import (
	"net/http"
	"strconv"

	"go.laravel.com/web"

	"app/servicios"
)

func Index(r *web.Request) *web.Response {
	lista, err := servicios.Mercados(r)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(lista)
}

func Show(r *web.Request) *web.Response {
	m, err := servicios.Mercado(r, id(r))
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(m)
}

func Store(r *web.Request) *web.Response {
	var d servicios.MercadoDatos
	if err := r.BindInto(&d); err != nil {
		return web.Fail(err)
	}
	m, err := servicios.CrearMercado(r, d)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(m).WithStatus(http.StatusCreated).WithHeader("Location", "/api/Mercado/"+strconv.FormatInt(m.ID, 10))
}

func Update(r *web.Request) *web.Response {
	var d servicios.MercadoDatos
	if err := r.BindInto(&d); err != nil {
		return web.Fail(err)
	}
	m, err := servicios.EditarMercado(r, id(r), d)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(m)
}

func id(r *web.Request) int64 {
	n, _ := strconv.ParseInt(r.PathValue("id"), 10, 64)
	return n
}
