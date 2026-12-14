// Package motivosnovedad es MotivoNovedadController: por qué no se entregó algo, los motivos que crea el dueño.
package motivosnovedad

import (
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

// cuerpo es el request de .NET: un bool que no viene conserva el valor por defecto de su propiedad.
type cuerpo struct {
	Nombre           string  `json:"nombre"`
	Descripcion      *string `json:"descripcion"`
	RegresaAlAlmacen *bool   `json:"regresaAlAlmacen"`
	Activo           *bool   `json:"activo"`
}

func datos(r *web.Request) (servicios.MotivoNovedadDatos, *web.Response) {
	if novedades.NuloEn(r, "nombre") {
		return servicios.MotivoNovedadDatos{}, novedades.Requerido("Nombre")
	}
	var c cuerpo
	if err := r.BindInto(&c); err != nil {
		return servicios.MotivoNovedadDatos{}, web.Fail(err)
	}
	return servicios.MotivoNovedadDatos{Nombre: c.Nombre, Descripcion: c.Descripcion, RegresaAlAlmacen: siFalta(c.RegresaAlAlmacen, true), Activo: siFalta(c.Activo, true)}, nil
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
