// Package empleados es EmpleadoController: la ficha de cada persona que trabaja en el negocio.
package empleados

import (
	"net/http"
	"strconv"

	"go.laravel.com/web"

	"app/handlers/pdf"
	"app/servicios"
)

func Index(r *web.Request) *web.Response { return responder(servicios.Empleados(r)) }

// Opciones es la lista corta para enlazar un usuario con su ficha.
func Opciones(r *web.Request) *web.Response { return responder(servicios.EmpleadoOpciones(r)) }

func Show(r *web.Request) *web.Response { return responder(servicios.Empleado(r, id(r))) }

func Store(r *web.Request) *web.Response {
	var d servicios.EmpleadoDatos
	if err := r.BindInto(&d); err != nil {
		return web.Fail(err)
	}
	e, err := servicios.CrearEmpleado(r, d)
	if err != nil {
		return web.Fail(err)
	}
	esquema := "http"
	if r.TLS != nil {
		esquema = "https"
	}
	return web.JSON(e).WithStatus(http.StatusCreated).
		WithHeader("Location", esquema+"://"+r.Host+"/api/empleado/"+strconv.FormatInt(e.ID, 10))
}

func Update(r *web.Request) *web.Response {
	var d servicios.EmpleadoDatos
	if err := r.BindInto(&d); err != nil {
		return web.Fail(err)
	}
	return responder(servicios.EditarEmpleado(r, id(r), d))
}

func Activar(r *web.Request) *web.Response {
	return responder(servicios.CambiarEstadoEmpleado(r, id(r), true))
}

func Desactivar(r *web.Request) *web.Response {
	return responder(servicios.CambiarEstadoEmpleado(r, id(r), false))
}

func Destroy(r *web.Request) *web.Response {
	if err := servicios.EliminarEmpleado(r, id(r)); err != nil {
		return web.Fail(err)
	}
	return web.NoContent()
}

// Pdf es el padrón de empleados en papel.
func Pdf(r *web.Request) *web.Response {
	a, err := servicios.PdfEmpleados(r)
	if err != nil {
		return web.Fail(err)
	}
	return pdf.Archivo(a)
}

func responder[T any](valor T, err error) *web.Response {
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(valor)
}

func id(r *web.Request) int64 {
	n, _ := strconv.ParseInt(r.PathValue("id"), 10, 64)
	return n
}
