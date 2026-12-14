// Package cuentasfinancieras es CuentaFinancieraController: la Bóveda, las cajas de vendedores y repartidores y las
// cuentas bancarias, que son todas la misma tabla.
package cuentasfinancieras

import (
	"strconv"
	"time"

	"go.laravel.com/web"

	"app/handlers/problema"
	"app/servicios"
)

func Index(r *web.Request) *web.Response {
	return responder(servicios.CuentasFinancieras(r))
}

func Show(r *web.Request) *web.Response {
	return responder(servicios.CuentaFinancieraDetalle(r, id(r, "id")))
}

// Movimientos es el libro de la cuenta entre dos días (30 por defecto).
func Movimientos(r *web.Request) *web.Response {
	desde, ok := fecha(r, "desde")
	if !ok {
		return problema.ValorInvalido("desde", r.URL.Query().Get("desde"))
	}
	hasta, ok := fecha(r, "hasta")
	if !ok {
		return problema.ValorInvalido("hasta", r.URL.Query().Get("hasta"))
	}
	return responder(servicios.MovimientosDeCuenta(r, id(r, "id"), desde, hasta))
}

func Store(r *web.Request) *web.Response {
	var d servicios.CuentaFinancieraDatos
	if err := r.BindInto(&d); err != nil {
		return web.Fail(err)
	}
	return responder(servicios.CrearCuentaFinanciera(r, d))
}

func Update(r *web.Request) *web.Response {
	var d servicios.CuentaFinancieraDatos
	if err := r.BindInto(&d); err != nil {
		return web.Fail(err)
	}
	return responder(servicios.EditarCuentaFinanciera(r, id(r, "id"), d))
}

// Boveda crea la caja de la empresa, la única sin responsable.
func Boveda(r *web.Request) *web.Response {
	var d servicios.CrearBovedaDatos
	if err := r.BindInto(&d); err != nil {
		return web.Fail(err)
	}
	return responder(servicios.CrearBoveda(r, d))
}

// Transferir mueve plata entre cuentas propias: un depósito, el sencillo, un retiro.
func Transferir(r *web.Request) *web.Response {
	var d servicios.TransferenciaCuentasDatos
	if err := r.BindInto(&d); err != nil {
		return web.Fail(err)
	}
	salidaID, err := servicios.TransferirEntreCuentas(r, d)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(struct {
		SalidaID int64 `json:"salidaId"`
	}{salidaID})
}

// AnularTransferencia la devuelve entera, dada cualquiera de sus dos mitades.
func AnularTransferencia(r *web.Request) *web.Response {
	if err := servicios.AnularTransferencia(r, id(r, "movimientoId")); err != nil {
		return web.Fail(err)
	}
	return web.NoContent()
}

func responder[T any](valor T, err error) *web.Response {
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(valor)
}

func id(r *web.Request, campo string) int64 {
	n, _ := strconv.ParseInt(r.PathValue(campo), 10, 64)
	return n
}

func fecha(r *web.Request, campo string) (*time.Time, bool) {
	texto := r.URL.Query().Get(campo)
	if texto == "" {
		return nil, true
	}
	t, ok := servicios.InventarioFecha(texto)
	return &t, ok
}
