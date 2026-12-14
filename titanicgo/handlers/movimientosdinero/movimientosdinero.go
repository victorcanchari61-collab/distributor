// Package movimientosdinero es MovimientoDineroController: el kardex del dinero de las cajas y los bancos.
package movimientosdinero

import (
	"time"

	"go.laravel.com/web"

	"app/handlers/problema"
	"app/servicios"
)

// Index son los movimientos entre dos días, de todas las cuentas o de una (?cuentaId).
func Index(r *web.Request) *web.Response {
	q := r.URL.Query()
	// desde y hasta no son opcionales en .NET: si faltan valen DateTime.MinValue, como el cero de time.Time.
	var desde, hasta time.Time
	var ok bool
	if texto := q.Get("desde"); texto != "" {
		if desde, ok = servicios.InventarioFecha(texto); !ok {
			return problema.ValorInvalido("desde", texto)
		}
	}
	if texto := q.Get("hasta"); texto != "" {
		if hasta, ok = servicios.InventarioFecha(texto); !ok {
			return problema.ValorInvalido("hasta", texto)
		}
	}
	cuentaID, ok := problema.Entero(r, "cuentaId")
	if !ok {
		return problema.ValorInvalido("cuentaId", q.Get("cuentaId"))
	}
	lista, err := servicios.MovimientosDinero(r, desde, hasta, cuentaID)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(lista)
}

// Cuentas son las cuentas activas, para elegir a dónde o de dónde va la plata.
func Cuentas(r *web.Request) *web.Response {
	lista, err := servicios.CuentasDestino(r)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(lista)
}
