// Package estadoresultados es EstadoResultadosController: si el negocio gana, en un rango de fechas.
package estadoresultados

import (
	"time"

	"go.laravel.com/web"

	"app/handlers/problema"
	"app/servicios"
	"app/support/net"
	"app/support/zona"
)

func Show(r *web.Request) *web.Response {
	desde, ok := fecha(r, "desde")
	if !ok {
		return problema.ValorInvalido("desde", r.URL.Query().Get("desde"))
	}
	hasta, ok := fecha(r, "hasta")
	if !ok {
		return problema.ValorInvalido("hasta", r.URL.Query().Get("hasta"))
	}
	estado, err := servicios.CalcularEstadoResultados(r, desde, hasta)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(estado)
}

// fecha lee ?campo como el DateTime? de .NET: vacío es nil; con zona se pasa a la hora de Perú.
func fecha(r *web.Request, campo string) (*time.Time, bool) {
	texto := r.URL.Query().Get(campo)
	if texto == "" {
		return nil, true
	}
	if t, err := time.Parse(time.RFC3339Nano, texto); err == nil {
		local := zona.ALocal(t)
		return &local, true
	}
	var f net.Fecha
	if err := f.UnmarshalText([]byte(texto)); err != nil {
		return nil, false
	}
	return &f.Time, true
}
