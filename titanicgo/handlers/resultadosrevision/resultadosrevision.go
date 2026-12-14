// Package resultadosrevision es ResultadoRevisionController: lo que encontró el encargado al contar lo que volvió.
package resultadosrevision

import (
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

// cuerpo es el request de .NET: un bool que no viene conserva el valor por defecto de su propiedad.
type cuerpo struct {
	Nombre      string  `json:"nombre"`
	Descripcion *string `json:"descripcion"`
	VolvioTodo  *bool   `json:"volvioTodo"`
	Activo      *bool   `json:"activo"`
}

func datos(r *web.Request) (servicios.ResultadoRevisionDatos, *web.Response) {
	if novedades.NuloEn(r, "nombre") {
		return servicios.ResultadoRevisionDatos{}, novedades.Requerido("Nombre")
	}
	var c cuerpo
	if err := r.BindInto(&c); err != nil {
		return servicios.ResultadoRevisionDatos{}, web.Fail(err)
	}
	return servicios.ResultadoRevisionDatos{Nombre: c.Nombre, Descripcion: c.Descripcion, VolvioTodo: siFalta(c.VolvioTodo, false), Activo: siFalta(c.Activo, true)}, nil
}

func siFalta(v *bool, porDefecto bool) bool {
	if v == nil {
		return porDefecto
	}
	return *v
}

func responder(valor any, err error) *web.Response {
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(valor)
}
