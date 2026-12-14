// Package adelantos es AdelantoController: adelantos y préstamos al trabajador, que se descuentan en la planilla.
package adelantos

import (
	"strconv"

	"go.laravel.com/web"

	"app/handlers/pdf"
	"app/servicios"
)

func Index(r *web.Request) *web.Response {
	return responder(servicios.Adelantos(r))
}

func Resumen(r *web.Request) *web.Response {
	return responder(servicios.ResumenDeAdelantos(r))
}

// Empleados son los activos con su sueldo y lo que deben, sin pedir permiso de Empleados.
func Empleados(r *web.Request) *web.Response {
	return responder(servicios.AdelantoEmpleados(r))
}

// Cuentas son las mismas de las que paga la planilla, sin pedir permiso de Finanzas.
func Cuentas(r *web.Request) *web.Response {
	return responder(servicios.PlanillaCuentas(r))
}

func Show(r *web.Request) *web.Response {
	return responder(servicios.Adelanto(r, id(r)))
}

func Store(r *web.Request) *web.Response {
	var d servicios.AdelantoDatos
	if err := r.BindInto(&d); err != nil {
		return web.Fail(err)
	}
	return responder(servicios.CrearAdelanto(r, d))
}

// Plan cambia desde qué semana y de a cuánto se descuenta lo que falta.
func Plan(r *web.Request) *web.Response {
	var d servicios.PlanAdelantoDatos
	if err := r.BindInto(&d); err != nil {
		return web.Fail(err)
	}
	return responder(servicios.CambiarPlanAdelanto(r, id(r), d))
}

func Anular(r *web.Request) *web.Response {
	return responder(servicios.AnularAdelanto(r, id(r)))
}

// Pdf son los adelantos vigentes y descontados, con lo descontado en cada planilla.
func Pdf(r *web.Request) *web.Response {
	a, err := servicios.PdfAdelantos(r)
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
