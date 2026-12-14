// Package motivosnovedad es MotivoNovedadController: por qué no se entregó algo, los motivos que crea el dueño.
package motivosnovedad

import (
	"encoding/json"
	"strconv"

	"go.laravel.com/web"

	"app/handlers/novedades"
	"app/servicios"
)

func Index(r *web.Request) *web.Response {
	lista, err := servicios.MotivosNovedad(r)
	return responder(lista, err)
}

// Opciones son los activos, para elegir uno al entregar un pedido.
func Opciones(r *web.Request) *web.Response {
	lista, err := servicios.MotivosNovedadOpciones(r)
	return responder(lista, err)
}

func Store(r *web.Request) *web.Response {
	d, res := datos(r)
	if res != nil {
		return res
	}
	m, err := servicios.CrearMotivoNovedad(r, d)
	return responder(m, err)
}

func Update(r *web.Request) *web.Response {
	d, res := datos(r)
	if res != nil {
		return res
	}
	id, _ := strconv.ParseInt(r.PathValue("id"), 10, 64)
	m, err := servicios.EditarMotivoNovedad(r, id, d)
	return responder(m, err)
}

// cuerpo es MotivoNovedadRequest: Nombre es un texto no anulable en .NET, así que un null explícito lo rechaza
// el model binding.
type cuerpo struct {
	Nombre           json.RawMessage `json:"nombre"`
	Descripcion      *string         `json:"descripcion"`
	RegresaAlAlmacen bool            `json:"regresaAlAlmacen"`
	Activo           bool            `json:"activo"`
}

func datos(r *web.Request) (servicios.MotivoNovedadDatos, *web.Response) {
	c := cuerpo{RegresaAlAlmacen: true, Activo: true}
	if err := r.BindInto(&c); err != nil {
		return servicios.MotivoNovedadDatos{}, web.Fail(err)
	}
	nombre, nulo, err := novedades.Texto(c.Nombre)
	if err != nil {
		return servicios.MotivoNovedadDatos{}, web.Fail(err)
	}
	if nulo {
		return servicios.MotivoNovedadDatos{}, novedades.Requerido("Nombre")
	}
	return servicios.MotivoNovedadDatos{Nombre: nombre, Descripcion: c.Descripcion,
		RegresaAlAlmacen: c.RegresaAlAlmacen, Activo: c.Activo}, nil
}

func responder(valor any, err error) *web.Response {
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(valor)
}
