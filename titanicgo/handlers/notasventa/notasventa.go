// Package notasventa es NotaVentaController: las ventas, sus cobros, sus recojos y las cuentas por cobrar.
package notasventa

import (
	"net/http"
	"strconv"

	"go.laravel.com/web"

	"app/servicios"
)

func Index(r *web.Request) *web.Response {
	return responder(servicios.NotasVenta(r, r.URL.Query().Get("estado")))
}

func Show(r *web.Request) *web.Response {
	return responder(servicios.NotaVenta(r, idDe(r, "id")))
}

func Listar(r *web.Request) *web.Response {
	c := servicios.NuevaConsultaTabla()
	if err := r.BindInto(&c); err != nil {
		return web.Fail(err)
	}
	return responder(servicios.ListarNotasVenta(r, c))
}

func Resumen(r *web.Request) *web.Response {
	return responder(servicios.ResumenDeNotasVenta(r))
}

func Opciones(r *web.Request) *web.Response {
	return responder(servicios.OpcionesNotasVenta(r))
}

func Historial(r *web.Request) *web.Response {
	return responder(servicios.HistorialNotaVenta(r, idDe(r, "id")))
}

func ListarCuentasPorCobrar(r *web.Request) *web.Response {
	c := servicios.NuevaConsultaTabla()
	if err := r.BindInto(&c); err != nil {
		return web.Fail(err)
	}
	return responder(servicios.ListarCuentasPorCobrar(r, c))
}

func ResumenCuentasPorCobrar(r *web.Request) *web.Response {
	return responder(servicios.ResumenCuentasPorCobrar(r))
}

func OpcionesCuentasPorCobrar(r *web.Request) *web.Response {
	return responder(servicios.OpcionesCuentasPorCobrar(r))
}

func CuentasPorCobrar(r *web.Request) *web.Response {
	return responder(servicios.CuentasPorCobrar(r))
}

func Store(r *web.Request) *web.Response {
	var d servicios.NotaVentaDatos
	if err := r.BindInto(&d); err != nil {
		return web.Fail(err)
	}
	nota, err := servicios.CrearNotaVenta(r, d, false)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(nota).WithStatus(http.StatusCreated).WithHeader("Location", "/api/NotaVenta/"+strconv.FormatInt(nota.ID, 10))
}

func Update(r *web.Request) *web.Response {
	var d servicios.NotaVentaDatos
	if err := r.BindInto(&d); err != nil {
		return web.Fail(err)
	}
	return responder(servicios.EditarNotaVenta(r, idDe(r, "id"), d))
}

func Anular(r *web.Request) *web.Response {
	if err := servicios.AnularNotaVenta(r, idDe(r, "id")); err != nil {
		return web.Fail(err)
	}
	return web.NoContent()
}

func RecojosPendientes(r *web.Request) *web.Response {
	return responder(servicios.RecojosPendientes(r))
}

func VerificarRecojo(r *web.Request) *web.Response {
	var d servicios.VerificarRecojoDatos
	if err := r.BindInto(&d); err != nil {
		return web.Fail(err)
	}
	return responder(servicios.VerificarRecojo(r, idDe(r, "id"), d))
}

func RegistrarPago(r *web.Request) *web.Response {
	var d servicios.PagoVentaDatos
	if err := r.BindInto(&d); err != nil {
		return web.Fail(err)
	}
	return responder(servicios.RegistrarPagoVenta(r, idDe(r, "id"), d))
}

func EditarPago(r *web.Request) *web.Response {
	var d servicios.PagoVentaDatos
	if err := r.BindInto(&d); err != nil {
		return web.Fail(err)
	}
	return responder(servicios.EditarPagoVenta(r, idDe(r, "id"), idDe(r, "pagoId"), d))
}

func AnularPago(r *web.Request) *web.Response {
	return responder(servicios.AnularPagoVenta(r, idDe(r, "id"), idDe(r, "pagoId")))
}

func responder[T any](valor T, err error) *web.Response {
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(valor)
}

func idDe(r *web.Request, nombre string) int64 {
	n, _ := strconv.ParseInt(r.PathValue(nombre), 10, 64)
	return n
}
