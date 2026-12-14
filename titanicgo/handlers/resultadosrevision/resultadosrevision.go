// Package resultadosrevision es ResultadoRevisionController: lo que encontró el encargado al contar lo que volvió.
package resultadosrevision

import (
	"encoding/json"
	"strconv"

	"go.laravel.com/web"

	"app/handlers/novedades"
	"app/servicios"
)

func Index(r *web.Request) *web.Response {
	lista, err := servicios.ResultadosRevision(r)
	return responder(lista, err)
}

// Opciones son los activos, para elegir uno al revisar una novedad.
func Opciones(r *web.Request) *web.Response {
	lista, err := servicios.ResultadosRevisionOpciones(r)
	return responder(lista, err)
}

func Store(r *web.Request) *web.Response {
	d, res := datos(r)
	if res != nil {
		return res
	}
	m, err := servicios.CrearResultadoRevision(r, d)
	return responder(m, err)
}

func Update(r *web.Request) *web.Response {
	d, res := datos(r)
	if res != nil {
		return res
	}
	id, _ := strconv.ParseInt(r.PathValue("id"), 10, 64)
	m, err := servicios.EditarResultadoRevision(r, id, d)
	return responder(m, err)
}

// cuerpo es ResultadoRevisionRequest: Nombre es un texto no anulable en .NET, así que un null explícito lo rechaza
// el model binding.
type cuerpo struct {
	Nombre      json.RawMessage `json:"nombre"`
	Descripcion *string         `json:"descripcion"`
	VolvioTodo  bool            `json:"volvioTodo"`
	Activo      bool            `json:"activo"`
}

func datos(r *web.Request) (servicios.ResultadoRevisionDatos, *web.Response) {
	c := cuerpo{Activo: true}
	if err := r.BindInto(&c); err != nil {
		return servicios.ResultadoRevisionDatos{}, web.Fail(err)
	}
	nombre, nulo, err := novedades.Texto(c.Nombre)
	if err != nil {
		return servicios.ResultadoRevisionDatos{}, web.Fail(err)
	}
	if nulo {
		return servicios.ResultadoRevisionDatos{}, novedades.Requerido("Nombre")
	}
	return servicios.ResultadoRevisionDatos{Nombre: nombre, Descripcion: c.Descripcion,
		VolvioTodo: c.VolvioTodo, Activo: c.Activo}, nil
}

func responder(valor any, err error) *web.Response {
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(valor)
}
