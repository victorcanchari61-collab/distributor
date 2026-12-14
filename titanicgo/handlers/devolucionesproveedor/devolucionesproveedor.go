// Package devolucionesproveedor es DevolucionProveedorController: lo que se le devuelve a un proveedor de una
// compra, y el saldo a favor que eso deja.
package devolucionesproveedor

import (
	"net/http"
	"strconv"

	"go.laravel.com/web"

	"app/handlers/problema"
	"app/servicios"
)

func Index(r *web.Request) *web.Response {
	compraID, ok := problema.Entero(r, "compraId")
	if !ok {
		return problema.ValorInvalido("compraId", r.URL.Query().Get("compraId"))
	}
	return responder(servicios.DevolucionesProveedor(r, compraID))
}

func Show(r *web.Request) *web.Response {
	return responder(servicios.DevolucionProveedor(r, idDe(r, "id")))
}

func Store(r *web.Request) *web.Response {
	var d servicios.DevolucionProveedorDatos
	if err := r.BindInto(&d); err != nil {
		return web.Fail(err)
	}
	creada, err := servicios.CrearDevolucionProveedor(r, d)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(creada).WithStatus(http.StatusCreated).
		WithHeader("Location", "/api/devolucion-proveedor/"+strconv.FormatInt(creada.ID, 10))
}

func Anular(r *web.Request) *web.Response {
	return responder(servicios.AnularDevolucionProveedor(r, idDe(r, "id")))
}

// Saldos son los proveedores que deben devolver plata. También lo mira Cuentas por pagar.
func Saldos(r *web.Request) *web.Response {
	return responder(servicios.SaldosFavorProveedores(r))
}

// Saldo es el de un proveedor: lo pide quien paga una compra, para ofrecer usarlo.
func Saldo(r *web.Request) *web.Response {
	proveedorID := idDe(r, "proveedorId")
	saldo, err := servicios.SaldoFavorProveedor(r, proveedorID)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(servicios.SaldoDeProveedor{ProveedorID: proveedorID, Saldo: saldo})
}

func Movimientos(r *web.Request) *web.Response {
	return responder(servicios.MovimientosSaldoProveedor(r, idDe(r, "proveedorId")))
}

// Cobrar registra que el proveedor devolvió plata del saldo a favor: entra a una caja o banco.
func Cobrar(r *web.Request) *web.Response {
	var d servicios.CobroSaldoProveedorDatos
	if err := r.BindInto(&d); err != nil {
		return web.Fail(err)
	}
	return responder(servicios.CobrarSaldoProveedor(r, idDe(r, "proveedorId"), d))
}

// AnularCobro deshace un cobro registrado por error: la plata sale de la cuenta y vuelve al saldo.
func AnularCobro(r *web.Request) *web.Response {
	if err := servicios.AnularCobroSaldoProveedor(r, idDe(r, "movimientoId")); err != nil {
		return web.Fail(err)
	}
	return web.NoContent()
}

// AplicarSaldo paga (en parte o todo) una compra con el saldo a favor que se tiene con su proveedor.
func AplicarSaldo(r *web.Request) *web.Response {
	var d servicios.AplicarSaldoProveedorDatos
	if err := r.BindInto(&d); err != nil {
		return web.Fail(err)
	}
	return responder(servicios.AplicarSaldoProveedor(r, idDe(r, "compraId"), d))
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
