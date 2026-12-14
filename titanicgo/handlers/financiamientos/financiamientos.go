// Package financiamientos es FinanciamientoController: los préstamos que recibió el negocio.
package financiamientos

import (
	"strconv"

	"go.laravel.com/web"

	"app/servicios"
)

func Index(r *web.Request) *web.Response {
	return responder(servicios.Financiamientos(r))
}

func Show(r *web.Request) *web.Response {
	return responder(servicios.Financiamiento(r, entero(r, "id")))
}

// Cuentas son las cuentas activas donde puede entrar o de donde puede salir la plata.
func Cuentas(r *web.Request) *web.Response {
	return responder(servicios.FinanciamientoCuentas(r))
}

func Store(r *web.Request) *web.Response {
	var d servicios.FinanciamientoDatos
	if err := r.BindInto(&d); err != nil {
		return web.Fail(err)
	}
	return responder(servicios.CrearFinanciamiento(r, d))
}

func Anular(r *web.Request) *web.Response {
	return responder(servicios.AnularFinanciamiento(r, entero(r, "id")))
}

func Pagar(r *web.Request) *web.Response {
	var d servicios.PagoFinanciamientoDatos
	if err := r.BindInto(&d); err != nil {
		return web.Fail(err)
	}
	return responder(servicios.RegistrarPagoFinanciamiento(r, entero(r, "id"), d))
}

func AnularPago(r *web.Request) *web.Response {
	return responder(servicios.AnularPagoFinanciamiento(r, entero(r, "id"), entero(r, "pagoId")))
}

func responder[T any](valor T, err error) *web.Response {
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(valor)
}

func entero(r *web.Request, campo string) int64 {
	n, _ := strconv.ParseInt(r.PathValue(campo), 10, 64)
	return n
}
