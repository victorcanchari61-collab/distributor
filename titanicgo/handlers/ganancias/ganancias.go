// Package ganancias es GananciaController: cuánto se ganó con cada producto vendido.
package ganancias

import (
	"go.laravel.com/web"

	"app/servicios"
)

// Listar es una página de productos con su ganancia y los totales de todo lo filtrado. Sin fechas, lo que
// va del mes; lo que se ve lo recorta el alcance de quien pregunta.
func Listar(r *web.Request) *web.Response {
	c := servicios.NuevaConsultaTabla()
	if err := r.BindInto(&c); err != nil {
		return web.Fail(err)
	}
	pagina, err := servicios.Ganancias(r, c)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(pagina)
}
