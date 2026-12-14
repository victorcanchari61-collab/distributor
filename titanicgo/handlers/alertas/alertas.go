// Package alertas es AlertasController: lo que conviene que alguien mire, calculado al vuelo.
package alertas

import (
	"go.laravel.com/web"

	"app/servicios"
)

func Index(r *web.Request) *web.Response {
	lista, err := servicios.Alertas(r)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(lista)
}
