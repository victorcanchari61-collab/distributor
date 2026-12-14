// Package categorizacion es CategorizacionController: la categoría de los clientes (Socio, Distribuidor...)
// según lo que compraron en el ciclo anterior.
package categorizacion

import (
	"go.laravel.com/web"

	"app/servicios"
)

func Show(r *web.Request) *web.Response {
	c, err := servicios.Categorizacion(r)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(c)
}

func Update(r *web.Request) *web.Response {
	var d servicios.CategorizacionDatos
	if err := r.BindInto(&d); err != nil {
		return web.Fail(err)
	}
	c, err := servicios.GuardarCategorizacion(r, d)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(c)
}

// Calcular es "Calcular ahora": la categoría de todos los clientes con lo guardado.
func Calcular(r *web.Request) *web.Response {
	c, err := servicios.CalcularCategorizacion(r)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(c)
}

func Clientes(r *web.Request) *web.Response {
	lista, err := servicios.ClientesCategorizados(r)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(lista)
}
