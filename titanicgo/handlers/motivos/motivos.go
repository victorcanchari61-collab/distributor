// Package motivos es MotivoController: por qué entra o sale mercadería en un ajuste.
package motivos

import (
	"strconv"

	"go.laravel.com/web"

	"app/servicios"
)

func Index(r *web.Request) *web.Response {
	lista, err := servicios.Motivos(r)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(lista)
}

// Store responde 200, no 201: así lo hacía .NET y el front no espera otra cosa.
func Store(r *web.Request) *web.Response {
	var d servicios.MotivoDatos
	if err := r.BindInto(&d); err != nil {
		return web.Fail(err)
	}
	m, err := servicios.CrearMotivo(r, d)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(m)
}

func Update(r *web.Request) *web.Response {
	var d servicios.MotivoDatos
	if err := r.BindInto(&d); err != nil {
		return web.Fail(err)
	}
	m, err := servicios.EditarMotivo(r, id(r), d)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(m)
}

func Destroy(r *web.Request) *web.Response {
	if err := servicios.EliminarMotivo(r, id(r)); err != nil {
		return web.Fail(err)
	}
	return web.NoContent()
}

func id(r *web.Request) int64 {
	n, _ := strconv.ParseInt(r.PathValue("id"), 10, 64)
	return n
}
