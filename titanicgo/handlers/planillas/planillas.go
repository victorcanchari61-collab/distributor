// Package planillas es PlanillaController: la planilla semanal de RR. HH. y sus papeles.
package planillas

import (
	"strconv"
	"time"

	"go.laravel.com/web"

	"app/handlers/pdf"
	"app/handlers/problema"
	"app/servicios"
	"app/support/net"
)

// Semana es la planilla vigente de la semana de ?fecha; 204 si todavía no se armó.
func Semana(r *web.Request) *web.Response {
	var fecha time.Time
	if texto := r.URL.Query().Get("fecha"); texto != "" {
		var f net.Fecha
		if err := f.UnmarshalText([]byte(texto)); err != nil {
			return problema.ValorInvalido("fecha", texto)
		}
		fecha = f.Time
	}
	p, err := servicios.PlanillaSemana(r, fecha)
	if err != nil {
		return web.Fail(err)
	}
	if p == nil {
		return web.NoContent()
	}
	return web.JSON(p)
}

func Index(r *web.Request) *web.Response {
	return responder(servicios.PlanillaHistorial(r))
}

// Cuentas son las cuentas activas de las que puede salir el pago.
func Cuentas(r *web.Request) *web.Response {
	return responder(servicios.PlanillaCuentas(r))
}

func Generar(r *web.Request) *web.Response {
	var d servicios.GenerarPlanillaDatos
	if err := r.BindInto(&d); err != nil {
		return web.Fail(err)
	}
	return responder(servicios.GenerarPlanilla(r, d))
}

func Ajustar(r *web.Request) *web.Response {
	var d servicios.AjustePlanillaDatos
	if err := r.BindInto(&d); err != nil {
		return web.Fail(err)
	}
	return responder(servicios.AjustarPlanilla(r, entero(r, "detalleId"), d))
}

func Pagar(r *web.Request) *web.Response {
	var d servicios.PagarPlanillaDatos
	if err := r.BindInto(&d); err != nil {
		return web.Fail(err)
	}
	return responder(servicios.PagarPlanilla(r, entero(r, "id"), d))
}

func Anular(r *web.Request) *web.Response {
	return responder(servicios.AnularPlanilla(r, entero(r, "id")))
}

// Boletas son las boletas de pago de la planilla; con ?empleadoId, solo la de esa persona.
func Boletas(r *web.Request) *web.Response {
	empleadoID, ok := problema.Entero(r, "empleadoId")
	if !ok {
		return problema.ValorInvalido("empleadoId", r.URL.Query().Get("empleadoId"))
	}
	a, err := servicios.PdfBoletasPlanilla(r, entero(r, "id"), empleadoID)
	if err != nil {
		return web.Fail(err)
	}
	return pdf.Archivo(a)
}

// Hoja es la planilla de la semana en una hoja, para firmar el pago.
func Hoja(r *web.Request) *web.Response {
	a, err := servicios.PdfPlanilla(r, entero(r, "id"))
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

func entero(r *web.Request, campo string) int64 {
	n, _ := strconv.ParseInt(r.PathValue(campo), 10, 64)
	return n
}
