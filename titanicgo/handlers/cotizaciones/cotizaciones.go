// Package cotizaciones es CotizacionController: las cotizaciones del portal, vistas y descartadas desde el panel.
package cotizaciones

import (
	"strconv"

	"go.laravel.com/web"

	"app/handlers/problema"
	"app/servicios"
)

func Index(r *web.Request) *web.Response {
	clienteID, ok := problema.Entero(r, "clienteId")
	if !ok {
		return problema.ValorInvalido("clienteId", r.URL.Query().Get("clienteId"))
	}
	lista, err := servicios.Cotizaciones(r, r.URL.Query().Get("estado"), clienteID)
	return responder(lista, err)
}

func Show(r *web.Request) *web.Response {
	c, err := servicios.Cotizacion(r, id(r))
	return responder(c, err)
}

// Descartar cierra una cotización en espera sin atenderla.
func Descartar(r *web.Request) *web.Response {
	var d servicios.CotizacionDescarte
	if err := r.BindInto(&d); err != nil {
		return web.Fail(err)
	}
	c, err := servicios.DescartarCotizacion(r, id(r), d)
	return responder(c, err)
}

func responder(valor any, err error) *web.Response {
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(valor)
}

func id(r *web.Request) int64 {
	n, _ := strconv.ParseInt(r.PathValue("id"), 10, 64)
	return n
}
