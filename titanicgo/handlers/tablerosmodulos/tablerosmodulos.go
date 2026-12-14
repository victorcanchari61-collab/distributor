// Package tablerosmodulos es la parte de DashboardController que lee los módulos fuera de ventas: Maestros, DMS,
// CRM, RR. HH. y Configuración, y los análisis de productos sin ventas, productos con caída y zonas.
package tablerosmodulos

import (
	"context"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/web"

	"app/handlers/problema"
	"app/servicios"
	"app/support/net"
)

var (
	Maestros = conRango(servicios.TableroDeMaestros)
	Visitas  = conRango(servicios.TableroDeVisitas)
	Crm      = conRango(servicios.TableroDeCrm)
	Rrhh     = conRango(servicios.TableroDeRrhh)
	Config   = conRango(servicios.TableroDeConfig)
)

func conRango[T any](calcular func(context.Context, *time.Time, *time.Time) (T, error)) web.Handler {
	return func(r *web.Request) *web.Response {
		desde, hasta, malo := rango(r)
		if malo != nil {
			return malo
		}
		resultado, err := calcular(r, desde, hasta)
		if err != nil {
			return web.Fail(err)
		}
		return web.JSON(resultado)
	}
}

// SinVentas son los productos que no se vendieron en los últimos días (en una zona, si se elige).
func SinVentas(r *web.Request) *web.Response {
	// Un int que no es nullable: si viene vacío, ASP.NET lo rechaza en vez de usar el valor por defecto.
	dias := int64(30)
	if q := r.URL.Query(); q.Has("dias") {
		if q.Get("dias") == "" {
			return problema.ValorVacio("dias")
		}
		n, ok := entero(q.Get("dias"))
		if !ok {
			return problema.ValorInvalido("dias", q.Get("dias"))
		}
		dias = *n
	}
	ids, malo := enteros(r, "mercadoId", "rutaId", "categoriaId")
	if malo != nil {
		return malo
	}
	resultado, err := servicios.ProductosSinVentas(r, int(dias), ids[0], ids[1], ids[2], r.URL.Query().Get("stock"))
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(resultado)
}

// Analisis son los productos con caída de ventas o muchos días sin vender.
func Analisis(r *web.Request) *web.Response {
	desde, hasta, malo := rango(r)
	if malo != nil {
		return malo
	}
	ids, malo := enteros(r, "almacenId", "categoriaId", "marcaId")
	if malo != nil {
		return malo
	}
	incluir := false
	if texto := r.URL.Query().Get("incluirSinStock"); texto != "" {
		switch strings.ToLower(strings.TrimSpace(texto)) {
		case "true":
			incluir = true
		case "false":
		default:
			return problema.ValorInvalido("incluirSinStock", texto)
		}
	}
	q := r.URL.Query()
	resultado, err := servicios.AnalisisProductosCaida(r, servicios.ProductosCaidaConsulta{
		Desde: desde, Hasta: hasta, Comparar: q.Get("comparar"), Medida: q.Get("medida"), Criterio: q.Get("criterio"),
		AlmacenID: ids[0], CategoriaID: ids[1], MarcaID: ids[2], IncluirSinStock: incluir,
	})
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(resultado)
}

// Zonas es cómo le va a cada mercado o ruta frente al tramo anterior.
func Zonas(r *web.Request) *web.Response {
	desde, hasta, malo := rango(r)
	if malo != nil {
		return malo
	}
	resultado, err := servicios.CaidaDeZonas(r, desde, hasta, r.URL.Query().Get("agrupar"), r.URL.Query().Get("comparar"))
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(resultado)
}

func rango(r *web.Request) (*time.Time, *time.Time, *web.Response) {
	desde, ok := fecha(r, "desde")
	if !ok {
		return nil, nil, problema.ValorInvalido("desde", r.URL.Query().Get("desde"))
	}
	hasta, ok := fecha(r, "hasta")
	if !ok {
		return nil, nil, problema.ValorInvalido("hasta", r.URL.Query().Get("hasta"))
	}
	return desde, hasta, nil
}

func enteros(r *web.Request, campos ...string) ([]*int64, *web.Response) {
	valores := make([]*int64, len(campos))
	for i, campo := range campos {
		n, ok := entero(r.URL.Query().Get(campo))
		if !ok {
			return nil, problema.ValorInvalido(campo, r.URL.Query().Get(campo))
		}
		valores[i] = n
	}
	return valores, nil
}

// entero lee un int de ASP.NET: admite espacios alrededor; vacío es nil.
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

// fecha lee ?campo como el DateTime? de ASP.NET: vacío es nil; con zona queda el instante en UTC (y marcado
// como UTC: .NET escribía con "Z" las fechas que salían de él).
func fecha(r *web.Request, campo string) (*time.Time, bool) {
	texto := r.URL.Query().Get(campo)
	if texto == "" {
		return nil, true
	}
	if t, err := time.Parse(time.RFC3339Nano, texto); err == nil {
		utc := t.In(net.Ahora().Location())
		return &utc, true
	}
	var f net.Fecha
	if err := f.UnmarshalText([]byte(texto)); err != nil {
		return nil, false
	}
	return &f.Time, true
}
