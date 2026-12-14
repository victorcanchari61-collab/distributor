// Package consulta busca RUC y DNI en línea (ConsultaController).
package consulta

import (
	"go.laravel.com/web"

	"app/servicios"
)

func Ruc(r *web.Request) *web.Response {
	datos, err := servicios.ConsultarRuc(r, r.PathValue("ruc"))
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(datos)
}

func Dni(r *web.Request) *web.Response {
	datos, err := servicios.ConsultarDni(r, r.PathValue("dni"))
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(datos)
}
