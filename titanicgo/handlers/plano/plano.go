// Package plano es PlanoController: el plano de cada piso de un almacén, con sus pasillos y escaleras.
package plano

import (
	"strconv"

	"go.laravel.com/web"

	"app/servicios"
)

func Show(r *web.Request) *web.Response {
	return responder(servicios.Plano(r, entero(r, "almacenId")))
}

// Posicionar es PUT /ubicacion/{id}/plano: dibuja un lugar en el plano, o lo saca.
func Posicionar(r *web.Request) *web.Response {
	var d servicios.PlanoPosicion
	if err := r.BindInto(&d); err != nil {
		return web.Fail(err)
	}
	return responder(servicios.PosicionarLugar(r, entero(r, "id"), d))
}

func StoreElemento(r *web.Request) *web.Response {
	var d servicios.PlanoElementoDatos
	if err := r.BindInto(&d); err != nil {
		return web.Fail(err)
	}
	return responder(servicios.CrearElementoPlano(r, entero(r, "almacenId"), d))
}

func UpdateElemento(r *web.Request) *web.Response {
	var d servicios.PlanoElementoDatos
	if err := r.BindInto(&d); err != nil {
		return web.Fail(err)
	}
	return responder(servicios.EditarElementoPlano(r, entero(r, "id"), d))
}

func DestroyElemento(r *web.Request) *web.Response {
	if err := servicios.EliminarElementoPlano(r, entero(r, "id")); err != nil {
		return web.Fail(err)
	}
	return web.NoContent()
}

func responder[T any](v T, err error) *web.Response {
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(v)
}

func entero(r *web.Request, nombre string) int64 {
	n, _ := strconv.ParseInt(r.PathValue(nombre), 10, 64)
	return n
}
