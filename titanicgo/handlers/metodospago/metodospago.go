// Package metodospago es MetodoPagoController: con qué se cobra y se paga, y a qué cuenta va la plata.
package metodospago

import (
	"net/http"
	"strconv"

	"go.laravel.com/web"

	"app/servicios"
)

func Index(r *web.Request) *web.Response {
	lista, err := servicios.MetodosPago(r)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(lista)
}

// Opciones son los activos, para elegir al cobrar o pagar.
func Opciones(r *web.Request) *web.Response {
	lista, err := servicios.MetodosPagoOpciones(r)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(lista)
}

func Show(r *web.Request) *web.Response {
	m, err := servicios.FinanzasMetodoPago(r, id(r))
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(m)
}

func Store(r *web.Request) *web.Response {
	var d servicios.MetodoPagoDatos
	if err := r.BindInto(&d); err != nil {
		return web.Fail(err)
	}
	m, err := servicios.CrearMetodoPago(r, d)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(m).WithStatus(http.StatusCreated).WithHeader("Location", "/api/MetodoPago/"+strconv.FormatInt(m.ID, 10))
}

func Update(r *web.Request) *web.Response {
	var d servicios.MetodoPagoDatos
	if err := r.BindInto(&d); err != nil {
		return web.Fail(err)
	}
	m, err := servicios.EditarMetodoPago(r, id(r), d)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(m)
}

func Destroy(r *web.Request) *web.Response {
	if err := servicios.EliminarMetodoPago(r, id(r)); err != nil {
		return web.Fail(err)
	}
	return web.NoContent()
}

func id(r *web.Request) int64 {
	n, _ := strconv.ParseInt(r.PathValue("id"), 10, 64)
	return n
}
