// Package ubigeo es UbigeoController: departamentos, provincias y distritos del Perú, solo lectura.
package ubigeo

import (
	"go.laravel.com/web"

	"app/handlers/problema"
	"app/servicios"
)

func Departamentos(r *web.Request) *web.Response {
	return responder(servicios.Departamentos(r))
}

func Provincias(r *web.Request) *web.Response {
	id, ok := problema.Entero(r, "departamentoId")
	if !ok {
		return problema.ValorInvalido("departamentoId", r.URL.Query().Get("departamentoId"))
	}
	return responder(servicios.Provincias(r, id))
}

func Distritos(r *web.Request) *web.Response {
	id, ok := problema.Entero(r, "provinciaId")
	if !ok {
		return problema.ValorInvalido("provinciaId", r.URL.Query().Get("provinciaId"))
	}
	return responder(servicios.Distritos(r, id))
}

func responder[T any](valor T, err error) *web.Response {
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(valor)
}
