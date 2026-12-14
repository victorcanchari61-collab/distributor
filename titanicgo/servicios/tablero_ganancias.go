package servicios

import (
	"context"
	"sort"
	"time"

	"go.laravel.com/db"

	"app/support/net"
	"app/support/zona"
)

type TableroDiaGanancia struct {
	Fecha    net.Fecha    `json:"fecha"`
	Importe  net.Decimal  `json:"importe"`
	Ganancia net.Decimal  `json:"ganancia"`
	Margen   *net.Decimal `json:"margen"`
}

// TableroProductoGanancia es un producto en la matriz margen × volumen.
type TableroProductoGanancia struct {
	Nombre    string       `json:"nombre"`
	Categoria string       `json:"categoria"`
	Importe   net.Decimal  `json:"importe"`
	Ganancia  net.Decimal  `json:"ganancia"`
	Margen    *net.Decimal `json:"margen"`
}

type TableroGanancias struct {
	Desde            net.Fecha                 `json:"desde"`
	Hasta            net.Fecha                 `json:"hasta"`
	SoloPropio       bool                      `json:"soloPropio"`
	Importe          net.Decimal               `json:"importe"`
	Costo            net.Decimal               `json:"costo"`
	Ganancia         net.Decimal               `json:"ganancia"`
	Margen           *net.Decimal              `json:"margen"`
	GananciaAnterior net.Decimal               `json:"gananciaAnterior"`
	MargenAnterior   *net.Decimal              `json:"margenAnterior"`
	Serie            []TableroDiaGanancia      `json:"serie"`
	Productos        []TableroProductoGanancia `json:"productos"`
	PorCategoria     []TableroItem             `json:"porCategoria"`
	LineasSinCosto   int                       `json:"lineasSinCosto"`
}

// TableroLineaGanancia es una línea vendida con su costo (LineaGanancia de .NET), recortada al alcance de
// "finanzas.ganancias" de quien pregunta.
type TableroLineaGanancia struct {
	NotaVentaID int64       `db:"NotaVentaId"`
	Venta       string      `db:"Venta"`
	Fecha       time.Time   `db:"Fecha"`
	Vendedor    string      `db:"Vendedor"`
	ProductoID  int64       `db:"ProductoId"`
	Codigo      string      `db:"Codigo"`
	Producto    string      `db:"Producto"`
	Categoria   string      `db:"Categoria"`
	Marca       string      `db:"Marca"`
	UnidadBase  string      `db:"UnidadBase"`
	Cantidad    net.Decimal `db:"Cantidad"`
	Importe     net.Decimal `db:"Importe"`
	AfectoIgv   bool        `db:"AfectoIgv"`
	Costo       net.Decimal `db:"Costo"`
	Cliente     string      `db:"Cliente"`
	Ruta        string      `db:"Ruta"`
	FormaPago   string      `db:"FormaPago"`
}

// ValorVenta es lo vendido SIN el IGV: la ganancia real es esto menos el costo. El IGV no es ingreso, es
// plata que se cobra para pasársela al fisco.
func (l TableroLineaGanancia) ValorVenta() net.Decimal {
	if l.AfectoIgv {
		return compraDividir(l.Importe, gananciaTasaMasIgv)
	}
	return l.Importe
}

// TableroLineasGanancia es GananciaService.LineasAsync: las líneas de las notas vigentes entre dos instantes
// UTC y si quien pregunta solo ve lo suyo.
func TableroLineasGanancia(ctx context.Context, inicioUtc, finUtc time.Time) ([]TableroLineaGanancia, bool, error) {
	base, soloPropio, err := gananciaNotasDelRango(ctx, inicioUtc, finUtc, true)
	if err != nil {
		return nil, false, err
	}
	lineas, err := db.Select[TableroLineaGanancia](ctx, "select * from ("+base.sql+") l", base.args...)
	return lineas, soloPropio, err
}

func TableroDeGanancias(ctx context.Context, desde, hasta *time.Time) (TableroGanancias, error) {
	periodo, err := TableroRango(desde, hasta)
	if err != nil {
		return TableroGanancias{}, err
	}
	primero, ultimo := periodo.Primero, periodo.Ultimo
	dias := tableroDias(primero, ultimo) + 1
	primeroAnt := primero.AddDate(0, 0, -dias)

	todas, soloPropio, err := TableroLineasGanancia(ctx, zona.AUtc(primeroAnt), zona.AUtc(ultimo.AddDate(0, 0, 1)))
	if err != nil {
		return TableroGanancias{}, err
	}
	var lineas, previas []TableroLineaGanancia
	for _, l := range todas {
		if TableroDiaDe(l.Fecha).Before(primero) {
			previas = append(previas, l)
		} else {
			lineas = append(lineas, l)
		}
	}

	importe := func(l TableroLineaGanancia) net.Decimal { return l.Importe }
	costo := func(l TableroLineaGanancia) net.Decimal { return l.Costo }
	valor := func(l TableroLineaGanancia) net.Decimal { return l.ValorVenta() }

	// La ganancia sale del valor de venta SIN el IGV, no del importe cobrado. El Importe que se muestra sigue
	// siendo lo cobrado de verdad: solo la ganancia y el margen se corrigen.
	valorVenta := tableroSumar(lineas, valor)
	costoTotal := tableroSumar(lineas, costo)
	valorVentaAnt := tableroSumar(previas, valor)
	gananciaAnt := valorVentaAnt.Menos(tableroSumar(previas, costo))

	type delDia struct{ importe, valor, costo net.Decimal }
	porDia := map[time.Time]delDia{}
	for _, g := range tableroAgrupar(lineas, func(l TableroLineaGanancia) time.Time { return TableroDiaDe(l.Fecha) }) {
		porDia[g.clave] = delDia{tableroSumar(g.filas, importe), tableroSumar(g.filas, valor), tableroSumar(g.filas, costo)}
	}

	r := TableroGanancias{
		Desde:            periodo.Desde(),
		Hasta:            periodo.Hasta(),
		SoloPropio:       soloPropio,
		Importe:          tableroR2(tableroSumar(lineas, importe)),
		Costo:            tableroR2(costoTotal),
		Ganancia:         tableroR2(valorVenta.Menos(costoTotal)),
		Margen:           tableroMargen(valorVenta, valorVenta.Menos(costoTotal)),
		GananciaAnterior: tableroR2(gananciaAnt),
		MargenAnterior:   tableroMargen(valorVentaAnt, gananciaAnt),
		Serie:            make([]TableroDiaGanancia, dias),
		Productos:        []TableroProductoGanancia{},
		PorCategoria:     []TableroItem{},
	}
	for _, l := range lineas {
		if l.Importe.Signo() > 0 && l.Costo.Signo() <= 0 {
			r.LineasSinCosto++
		}
	}

	for i := range r.Serie {
		dia := primero.AddDate(0, 0, i)
		v, ok := porDia[dia]
		if !ok {
			v = delDia{tableroCero(), tableroCero(), tableroCero()}
		}
		r.Serie[i] = TableroDiaGanancia{Fecha: periodo.Fecha(dia), Importe: tableroR2(v.importe),
			Ganancia: tableroR2(v.valor.Menos(v.costo)), Margen: tableroMargen(v.valor, v.valor.Menos(v.costo))}
	}

	// Todos los productos con venta: la matriz margen × volumen los necesita a todos para poder marcar cuáles
	// están fuera de lugar.
	for _, g := range tableroAgrupar(lineas, func(l TableroLineaGanancia) int64 { return l.ProductoID }) {
		val := tableroSumar(g.filas, valor)
		gan := val.Menos(tableroSumar(g.filas, costo))
		p := TableroProductoGanancia{Nombre: g.filas[0].Producto, Categoria: g.filas[0].Categoria,
			Importe: tableroR2(tableroSumar(g.filas, importe)), Ganancia: tableroR2(gan), Margen: tableroMargen(val, gan)}
		if p.Importe.Signo() > 0 {
			r.Productos = append(r.Productos, p)
		}
	}
	sort.SliceStable(r.Productos, func(a, b int) bool { return r.Productos[a].Importe.Cmp(r.Productos[b].Importe.Decimal) > 0 })
	r.Productos = tableroPrimeros(r.Productos, 60)

	for _, g := range tableroAgrupar(lineas, func(l TableroLineaGanancia) string { return l.Categoria }) {
		r.PorCategoria = append(r.PorCategoria, TableroItem{Nombre: g.clave,
			Valor: tableroR2(tableroSumar(g.filas, func(l TableroLineaGanancia) net.Decimal { return l.Importe.Menos(l.Costo) }))})
	}
	tableroOrdenarItems(r.PorCategoria)
	return r, nil
}
