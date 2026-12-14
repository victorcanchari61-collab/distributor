// Package visitas es VisitaController: a quién toca visitar cada día.
package visitas

import (
	"strconv"
	"strings"
	"time"

	"go.laravel.com/web"

	"app/handlers/problema"
	"app/servicios"
	"app/support/net"
)

// Index son las visitas del rango. Sin nada, hoy; con ?dia (LUNES… DOMINGO o SEMANA), los de ese día en la semana
// de ?desde (o la de hoy); con ?desde solo, ese día; con ?desde y ?hasta, el rango.
func Index(r *web.Request) *web.Response {
	f, res := filtro(r)
	if res != nil {
		return res
	}
	return responder(servicios.Visitas(r, f))
}

func Resumen(r *web.Request) *web.Response {
	f, res := filtro(r)
	if res != nil {
		return res
	}
	return responder(servicios.ResumenVisitas(r, f))
}

// Rutas son las que quien pide puede elegir para filtrar.
func Rutas(r *web.Request) *web.Response {
	rutas, err := servicios.VisitaRutas(r)
	if rutas == nil {
		rutas = []servicios.VisitaRuta{}
	}
	return responder(rutas, err)
}

// Dias son los días válidos, para que la pantalla no tenga su propia copia.
func Dias(r *web.Request) *web.Response {
	return web.JSON(servicios.VisitaDias)
}

func filtro(r *web.Request) (servicios.VisitaFiltro, *web.Response) {
	q := r.URL.Query()
	f := servicios.VisitaFiltro{Dia: q.Get("dia")}
	var ok bool
	if f.Desde, ok = fecha(q.Get("desde")); !ok {
		return f, problema.ValorInvalido("desde", q.Get("desde"))
	}
	if f.Hasta, ok = fecha(q.Get("hasta")); !ok {
		return f, problema.ValorInvalido("hasta", q.Get("hasta"))
	}
	if f.RutaID, ok = entero(q.Get("rutaId")); !ok {
		return f, problema.ValorInvalido("rutaId", q.Get("rutaId"))
	}
	if f.VendedorID, ok = entero(q.Get("vendedorId")); !ok {
		return f, problema.ValorInvalido("vendedorId", q.Get("vendedorId"))
	}
	return f, nil
}

// fecha lee un DateTime? de la consulta como ASP.NET: vacío es nil; con zona, el instante en UTC.
func fecha(texto string) (*servicios.VisitaFecha, bool) {
	if strings.TrimSpace(texto) == "" {
		return nil, true
	}
	if t, err := time.Parse(time.RFC3339Nano, texto); err == nil {
		f := servicios.VisitaDiaDe(t, true)
		return &f, true
	}
	var n net.Fecha
	if err := n.UnmarshalText([]byte(texto)); err != nil {
		return nil, false
	}
	f := servicios.VisitaDiaDe(n.Time, false)
	return &f, true
}

// entero lee un int? de la consulta como ASP.NET: admite espacios alrededor; vacío es nil.
func entero(texto string) (*int64, bool) {
	if texto == "" {
		return nil, true
	}
	n, err := strconv.ParseInt(strings.TrimSpace(texto), 10, 32)
	if err != nil {
		return nil, false
	}
	return &n, true
}

func responder[T any](valor T, err error) *web.Response {
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(valor)
}
