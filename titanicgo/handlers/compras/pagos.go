package compras

import (
	"go.laravel.com/web"

	"app/servicios"
)

func RegistrarPago(r *web.Request) *web.Response {
	var d servicios.PagoCompraDatos
	if err := r.BindInto(&d); err != nil {
		return web.Fail(err)
	}
	return responder(servicios.RegistrarPagoCompra(r, idDe(r, "id"), d))
}

func EditarPago(r *web.Request) *web.Response {
	var d servicios.PagoCompraDatos
	if err := r.BindInto(&d); err != nil {
		return web.Fail(err)
	}
	return responder(servicios.EditarPagoCompra(r, idDe(r, "id"), idDe(r, "pagoId"), d))
}

// AnularPago responde la compra con el pago ya anulado (DELETE en la ruta, como en .NET).
func AnularPago(r *web.Request) *web.Response {
	return responder(servicios.AnularPagoCompra(r, idDe(r, "id"), idDe(r, "pagoId")))
}

func CuentasPorPagar(r *web.Request) *web.Response {
	return responder(servicios.CuentasPorPagar(r))
}

func ListarCuentasPorPagar(r *web.Request) *web.Response {
	c := servicios.NuevaConsultaTabla()
	if err := r.BindInto(&c); err != nil {
		return web.Fail(err)
	}
	return responder(servicios.ListarCuentasPorPagar(r, c))
}

func ResumenCuentasPorPagar(r *web.Request) *web.Response {
	return responder(servicios.ResumenCuentasPorPagar(r))
}
