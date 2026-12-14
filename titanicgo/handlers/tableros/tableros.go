// Package tableros son los tableros de Ventas, Rentabilidad, Cobranza, Compras, Inventario y Reparto
// (DashboardController en .NET).
package tableros

import (
	"context"
	"time"

	"go.laravel.com/web"

	"app/handlers/problema"
	"app/servicios"
	"app/support/net"
)

var (
	Ventas    = conRango(servicios.TableroDeVentas)
	Ganancias = conRango(servicios.TableroDeGanancias)
	Cobranza  = conRango(servicios.TableroDeCobranza)
	Compras   = conRango(servicios.TableroDeCompras)
	Reparto   = conRango(servicios.TableroDeReparto)
)

func Inventario(r *web.Request) *web.Response {
	tablero, err := servicios.TableroDeInventario(r)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(tablero)
}

// conRango es un tablero de ?desde&hasta: las fechas que no se entienden responden 400, como el model
// binding de ASP.NET.
func conRango[T any](calcular func(context.Context, *time.Time, *time.Time) (T, error)) web.Handler {
	return func(r *web.Request) *web.Response {
		desde, ok := fecha(r, "desde")
		if !ok {
			return problema.ValorInvalido("desde", r.URL.Query().Get("desde"))
		}
		hasta, ok := fecha(r, "hasta")
		if !ok {
			return problema.ValorInvalido("hasta", r.URL.Query().Get("hasta"))
		}
		tablero, err := calcular(r, desde, hasta)
		if err != nil {
			return web.Fail(err)
		}
		return web.JSON(tablero)
	}
}

// fecha lee ?campo como el DateTime? de .NET: vacío es nil; con zona, ASP.NET la pasaba a UTC y así sale
// en la respuesta (con "Z").
func fecha(r *web.Request, campo string) (*time.Time, bool) {
	texto := r.URL.Query().Get(campo)
	if texto == "" {
		return nil, true
	}
	if t, err := time.Parse(time.RFC3339Nano, texto); err == nil {
		utc := servicios.TableroFechaConZona(t)
		return &utc, true
	}
	var f net.Fecha
	if err := f.UnmarshalText([]byte(texto)); err != nil {
		return nil, false
	}
	return &f.Time, true
}
