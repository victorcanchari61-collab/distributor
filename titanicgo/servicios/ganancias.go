package servicios

// Cuánto se ganó con cada producto (GananciaService en .NET).
//
//   - Importe: lo que valen las líneas de las notas de venta vigentes. Una devolución aprobada ya bajó la
//     línea; un recojo se resta como una línea negativa del producto recogido.
//   - Costo: el costo real que dejaron las salidas (la salida suma, la devolución que repuso stock resta).
//   - Ganancia: el importe SIN el IGV de las líneas afectas, menos el costo: el IGV es del fisco.
//
// Las líneas salen de una sola consulta (gananciaLineasSQL) que comparten esta pantalla, el estado de
// resultados y, más adelante, el dashboard: así todas dicen la misma ganancia.

import (
	"context"
	"slices"
	"strings"
	"time"

	"go.laravel.com/db"
	"golang.org/x/text/collate"
	"golang.org/x/text/language"

	"app/models"
	"app/permisos"
	"app/support/errores"
	"app/support/net"
	"app/support/zona"
)

const gananciaMaximoDias = 366

var gananciaTasaMasIgv = net.D("1.18")

type GananciaProducto struct {
	ProductoID  int64        `json:"productoId"`
	Codigo      string       `json:"codigo"`
	Producto    string       `json:"producto"`
	Categoria   string       `json:"categoria"`
	Marca       string       `json:"marca"`
	Cantidad    net.Decimal  `json:"cantidad"`
	UnidadBase  string       `json:"unidadBase"`
	Ventas      int          `json:"ventas"`
	Notas       []string     `json:"notas"`
	Vendedores  []string     `json:"vendedores"`
	UltimaVenta net.Fecha    `json:"ultimaVenta"`
	Importe     net.Decimal  `json:"importe"`
	Costo       net.Decimal  `json:"costo"`
	Ganancia    net.Decimal  `json:"ganancia"`
	Margen      *net.Decimal `json:"margen"`
	SinCosto    bool         `json:"sinCosto"`
}

type GananciaResumen struct {
	Desde          net.Fecha    `json:"desde"`
	Hasta          net.Fecha    `json:"hasta"`
	SoloPropio     bool         `json:"soloPropio"`
	Ventas         int          `json:"ventas"`
	Productos      int          `json:"productos"`
	Importe        net.Decimal  `json:"importe"`
	Costo          net.Decimal  `json:"costo"`
	Ganancia       net.Decimal  `json:"ganancia"`
	Margen         *net.Decimal `json:"margen"`
	LineasSinCosto int          `json:"lineasSinCosto"`
}

type GananciaOpciones struct {
	Vendedores []string `json:"vendedores"`
	Categorias []string `json:"categorias"`
	Marcas     []string `json:"marcas"`
	Productos  []string `json:"productos"`
	Ventas     []string `json:"ventas"`
}

// GananciaPagina hereda de PaginaResponse en .NET: sus propiedades propias se escriben antes que las de la
// página.
type GananciaPagina struct {
	Resumen   GananciaResumen    `json:"resumen"`
	Opciones  GananciaOpciones   `json:"opciones"`
	Items     []GananciaProducto `json:"items"`
	Total     int                `json:"total"`
	Pagina    int                `json:"pagina"`
	PorPagina int                `json:"porPagina"`
}

// GananciaTotales son las sumas de lo vendido en un rango (TotalesVenta en .NET).
type GananciaTotales struct {
	Importe        net.Decimal
	ImporteAfecto  net.Decimal
	Costo          net.Decimal
	Ventas         int
	LineasSinCosto int
}

// ValorVenta es lo vendido sin el IGV de las líneas afectas.
func (t GananciaTotales) ValorVenta() net.Decimal {
	return gananciaValorVenta(t.Importe, t.ImporteAfecto)
}

func Ganancias(ctx context.Context, consulta ConsultaTabla) (GananciaPagina, error) {
	// El día se cuenta como en la calle: un pedido de las 8 de la noche es de ESE día aunque en UTC ya sea
	// el siguiente.
	var desdeFiltro, hastaFiltro *time.Time
	if f := consulta.Filtro("fecha"); f != nil {
		desdeFiltro, hastaFiltro = gananciaDia(f.Valor), gananciaDia(f.ValorHasta)
	}
	ultimo := zona.Hoy()
	if hastaFiltro != nil {
		ultimo = *hastaFiltro
	}
	primero := time.Date(ultimo.Year(), ultimo.Month(), 1, 0, 0, 0, 0, time.UTC)
	if desdeFiltro != nil {
		primero = *desdeFiltro
	}
	if err := gananciaRangoValido(primero, ultimo); err != nil {
		return GananciaPagina{}, err
	}

	base, soloPropio, err := gananciaNotasDelRango(ctx, zona.AUtc(primero), zona.AUtc(ultimo.AddDate(0, 0, 1)), true)
	if err != nil {
		return GananciaPagina{}, err
	}

	// Lo que hay para elegir se arma ANTES de filtrar: si al elegir un vendedor las demás opciones se
	// encogieran, no habría cómo cambiarlo.
	var opciones GananciaOpciones
	for _, o := range []struct {
		columna string
		destino *[]string
	}{{"Vendedor", &opciones.Vendedores}, {"Categoria", &opciones.Categorias}, {"Marca", &opciones.Marcas},
		{"Producto", &opciones.Productos}, {"Venta", &opciones.Ventas}} {
		valores, err := db.Select[string](ctx, "select distinct "+o.columna+" from ("+base.sql+") l", base.args...)
		if err != nil {
			return GananciaPagina{}, err
		}
		*o.destino = gananciaDistintos(valores)
	}

	filtradas := gananciaFiltrar(base, consulta)

	type grupo struct {
		ProductoID     int64       `db:"ProductoId"`
		Codigo         *string     `db:"Codigo"`
		Producto       *string     `db:"Producto"`
		Categoria      *string     `db:"Categoria"`
		Marca          *string     `db:"Marca"`
		UnidadBase     *string     `db:"UnidadBase"`
		Cantidad       net.Decimal `db:"Cantidad"`
		Importe        net.Decimal `db:"Importe"`
		ImporteAfecto  net.Decimal `db:"ImporteAfecto"`
		Costo          net.Decimal `db:"Costo"`
		Ventas         int         `db:"Ventas"`
		UltimaVenta    net.Fecha   `db:"UltimaVenta"`
		LineasSinCosto int         `db:"LineasSinCosto"`
	}
	grupos, err := db.Select[grupo](ctx, `select l.ProductoId, max(l.Codigo) as Codigo, max(l.Producto) as Producto,
		max(l.Categoria) as Categoria, max(l.Marca) as Marca, max(l.UnidadBase) as UnidadBase,
		coalesce(sum(l.Cantidad), 0) as Cantidad, coalesce(sum(l.Importe), 0) as Importe,
		coalesce(sum(case when l.AfectoIgv then l.Importe else 0.0 end), 0) as ImporteAfecto,
		coalesce(sum(l.Costo), 0) as Costo, count(distinct l.NotaVentaId) as Ventas, max(l.Fecha) as UltimaVenta,
		coalesce(sum(case when l.Importe > 0.0 and l.Costo <= 0.0 then 1 else 0 end), 0) as LineasSinCosto
		from (`+filtradas.sql+`) l group by l.ProductoId`, filtradas.args...)
	if err != nil {
		return GananciaPagina{}, err
	}

	productos := make([]GananciaProducto, len(grupos))
	totalImporte, totalValor, totalCosto := net.DeEntero(0), net.DeEntero(0), net.DeEntero(0)
	lineasSinCosto := 0
	for i, g := range grupos {
		valorVenta := gananciaValorVenta(g.Importe, g.ImporteAfecto)
		redondeado := valorVenta.Redondear(2)
		costo := g.Costo.Redondear(2)
		ganancia := redondeado.Menos(costo)
		productos[i] = GananciaProducto{ProductoID: g.ProductoID, Codigo: gananciaTexto(g.Codigo, ""),
			Producto: gananciaTexto(g.Producto, ""), Categoria: gananciaTexto(g.Categoria, gananciaSinCategoria),
			Marca: gananciaTexto(g.Marca, gananciaSinMarca), Cantidad: g.Cantidad,
			UnidadBase: gananciaTexto(g.UnidadBase, ""), Ventas: g.Ventas, Notas: []string{}, Vendedores: []string{},
			UltimaVenta: gananciaDiaDe(g.UltimaVenta), Importe: g.Importe.Redondear(2), Costo: costo,
			Ganancia: ganancia, Margen: gananciaMargen(redondeado, ganancia), SinCosto: g.LineasSinCosto > 0}
		totalImporte = totalImporte.Mas(g.Importe)
		totalValor = totalValor.Mas(valorVenta)
		totalCosto = totalCosto.Mas(g.Costo)
		lineasSinCosto += g.LineasSinCosto
	}
	totalImporte, totalValor, totalCosto = totalImporte.Redondear(2), totalValor.Redondear(2), totalCosto.Redondear(2)

	ventas, err := db.SelectOne[int](ctx, "select count(distinct l.NotaVentaId) from ("+filtradas.sql+") l", filtradas.args...)
	if err != nil {
		return GananciaPagina{}, err
	}
	resumen := GananciaResumen{Desde: net.Fecha{Time: primero}, Hasta: net.Fecha{Time: ultimo}, SoloPropio: soloPropio,
		Ventas: ventas, Productos: len(productos), Importe: totalImporte, Costo: totalCosto,
		Ganancia: totalValor.Menos(totalCosto), Margen: gananciaMargen(totalValor, totalValor.Menos(totalCosto)),
		LineasSinCosto: lineasSinCosto}

	// Ordenar y paginar sobre los productos (unos cientos), no sobre las líneas.
	gananciaOrdenar(productos, consulta)
	desde := min(consulta.Desplazamiento(), len(productos))
	hasta := min(desde+consulta.PorPaginaSegura(), len(productos))
	pagina := productos[desde:hasta]

	if len(pagina) > 0 {
		ids := make([]int64, len(pagina))
		for i, p := range pagina {
			ids[i] = p.ProductoID
		}
		type salida struct {
			ProductoID int64     `db:"ProductoId"`
			Venta      string    `db:"Venta"`
			Fecha      net.Fecha `db:"Fecha"`
			Vendedor   string    `db:"Vendedor"`
		}
		args := append(slices.Clone(filtradas.args), db.In(ids))
		salidas, err := db.Select[salida](ctx, "select distinct l.ProductoId, l.Venta, l.Fecha, l.Vendedor from ("+
			filtradas.sql+") l where l.ProductoId in (?)", args...)
		if err != nil {
			return GananciaPagina{}, err
		}
		for i := range pagina {
			var suyas []salida
			for _, s := range salidas {
				if s.ProductoID == pagina[i].ProductoID {
					suyas = append(suyas, s)
				}
			}
			slices.SortStableFunc(suyas, func(a, b salida) int { return a.Fecha.Compare(b.Fecha.Time) })
			vendedores := make([]string, 0, len(suyas))
			for _, s := range suyas {
				if !slices.Contains(pagina[i].Notas, s.Venta) {
					pagina[i].Notas = append(pagina[i].Notas, s.Venta)
				}
				vendedores = append(vendedores, s.Vendedor)
			}
			pagina[i].Vendedores = gananciaDistintos(vendedores)
		}
	}

	return GananciaPagina{Items: pagina, Total: len(productos), Pagina: consulta.PaginaSegura(),
		PorPagina: consulta.PorPaginaSegura(), Resumen: resumen, Opciones: opciones}, nil
}

// GananciaTotalesDelRango suma lo vendido entre dos instantes UTC, sin recortar por alcance (lo usa el
// estado de resultados, que es del negocio entero).
func GananciaTotalesDelRango(ctx context.Context, inicioUtc, finUtc time.Time) (GananciaTotales, error) {
	base, _, err := gananciaNotasDelRango(ctx, inicioUtc, finUtc, false)
	if err != nil {
		return GananciaTotales{}, err
	}
	type fila struct {
		Importe        net.Decimal `db:"Importe"`
		ImporteAfecto  net.Decimal `db:"ImporteAfecto"`
		Costo          net.Decimal `db:"Costo"`
		Ventas         int         `db:"Ventas"`
		LineasSinCosto int         `db:"LineasSinCosto"`
	}
	t, err := db.SelectOne[fila](ctx, `select coalesce(sum(l.Importe), 0) as Importe,
		coalesce(sum(case when l.AfectoIgv then l.Importe else 0.0 end), 0) as ImporteAfecto,
		coalesce(sum(l.Costo), 0) as Costo, count(distinct l.NotaVentaId) as Ventas,
		count(case when l.Importe > 0.0 and l.Costo <= 0.0 then 1 end) as LineasSinCosto
		from (`+base.sql+`) l`, base.args...)
	if err != nil {
		return GananciaTotales{}, err
	}
	return GananciaTotales{Importe: t.Importe, ImporteAfecto: t.ImporteAfecto, Costo: t.Costo, Ventas: t.Ventas,
		LineasSinCosto: t.LineasSinCosto}, nil
}

// ------------------------------------------------------------------ Auxiliares

const (
	gananciaSinVendedor  = "Sin asignar"
	gananciaSinCategoria = "Sin categoría"
	gananciaSinMarca     = "Sin marca"
	gananciaSinCliente   = "Sin cliente"
	gananciaSinRuta      = "Sin ruta"
)

// gananciaConsulta es un SQL de líneas vendidas con sus argumentos, para envolverlo en otras consultas.
type gananciaConsulta struct {
	sql  string
	args []any
}

// gananciaNotasDelRango arma las líneas vendidas de las notas vigentes del rango: lo vendido con su costo
// y lo recogido en negativo, recortado al alcance de quien pregunta (si conAlcance y hay usuario).
func gananciaNotasDelRango(ctx context.Context, inicioUtc, finUtc time.Time, conAlcance bool) (gananciaConsulta, bool, error) {
	notas := "n.Estado <> 'ANULADA' and n.Fecha >= ? and n.Fecha < ?"
	args := []any{inicioUtc, finUtc}
	soloPropio := false

	if u := models.UsuarioActual(ctx); conAlcance && u != nil {
		alcance, err := permisos.Alcance(ctx, u.ID, "finanzas.ganancias")
		if err != nil {
			return gananciaConsulta{}, false, err
		}
		if alcance != permisos.AlcanceTodos {
			soloPropio = true
			if alcance == permisos.AlcancePropios {
				notas += " and n.UsuarioId = ?"
				args = append(args, u.ID)
			} else {
				rutas, err := clienteRutasDe(ctx, u.ID)
				if err != nil {
					return gananciaConsulta{}, false, err
				}
				if len(rutas) == 0 {
					notas += " and n.UsuarioId = ?"
					args = append(args, u.ID)
				} else {
					notas += " and (n.UsuarioId = ? or cl.RutaId in (?))"
					args = append(args, u.ID, db.In(rutas))
				}
			}
		}
	}

	comunes := `n.Numero as Venta, n.Fecha, coalesce(u.Nombre, '` + gananciaSinVendedor + `') as Vendedor,
		p.Codigo, p.Nombre as Producto, coalesce(cat.Nombre, '` + gananciaSinCategoria + `') as Categoria,
		coalesce(mar.Nombre, '` + gananciaSinMarca + `') as Marca, coalesce(um.Codigo, '') as UnidadBase`
	finales := `coalesce(cl.Nombre, '` + gananciaSinCliente + `') as Cliente,
		coalesce(r.Nombre, '` + gananciaSinRuta + `') as Ruta, n.FormaPago`
	uniones := `join NotasVenta n on n.Id = x.NotaVentaId
		join Productos p on p.Id = x.ProductoId
		left join Usuarios u on u.Id = n.UsuarioId
		left join Categorias cat on cat.Id = p.CategoriaId
		left join Marcas mar on mar.Id = p.MarcaId
		left join UnidadesMedida um on um.Id = p.UnidadBaseId
		left join Clientes cl on cl.Id = n.ClienteId
		left join Rutas r on r.Id = cl.RutaId`

	sql := `select x.NotaVentaId, ` + comunes + `, x.ProductoId,
		case when x.Anulado then 0.0 else x.Cantidad end as Cantidad,
		case when x.Anulado then 0.0 else x.CantidadPresentacion * x.PrecioPresentacion end as Importe,
		x.AfectoIgv,
		coalesce((select sum(case when mi.Tipo = 'SALIDA' then mi.CostoTotal else -mi.CostoTotal end)
			from MovimientosInventario mi where mi.NotaVentaDetalleId = x.Id), 0.0) as Costo, ` + finales + `
		from NotaVentaDetalle x ` + uniones + ` where ` + notas + `
		union all
		select x.NotaVentaId, ` + comunes + `, x.ProductoId, -x.Cantidad as Cantidad, -x.Importe as Importe,
		p.AfectoIgv,
		-coalesce((select sum(case when mi.Tipo = 'ENTRADA' then mi.CostoTotal else -mi.CostoTotal end)
			from MovimientosInventario mi where mi.RecojoVentaId = x.Id), 0.0) as Costo, ` + finales + `
		from RecojosVenta x ` + uniones + ` where x.Estado <> 'ANULADO' and ` + notas
	return gananciaConsulta{sql: sql, args: append(slices.Clone(args), args...)}, soloPropio, nil
}

// gananciaFiltrar aplica los filtros del panel y el buscador sobre las líneas.
func gananciaFiltrar(base gananciaConsulta, consulta ConsultaTabla) gananciaConsulta {
	var condiciones []string
	args := slices.Clone(base.args)
	for _, f := range []struct{ filtro, columna string }{{"vendedor", "Vendedor"}, {"categoria", "Categoria"},
		{"marca", "Marca"}, {"venta", "Venta"}, {"producto", "Producto"}} {
		if v := consulta.ValorDe(f.filtro); v != "" {
			condiciones = append(condiciones, "l."+f.columna+" = ?")
			args = append(args, v)
		}
	}
	if buscado := consulta.TextoBuscado(); buscado != "" {
		texto := Like(buscado)
		condiciones = append(condiciones, "(l.Producto like ? or l.Codigo like ? or l.Categoria like ? or l.Marca like ?)")
		args = append(args, texto, texto, texto, texto)
	}
	if len(condiciones) == 0 {
		return base
	}
	return gananciaConsulta{sql: "select * from (" + base.sql + ") l where " + strings.Join(condiciones, " and "), args: args}
}

func gananciaValorVenta(importe, importeAfecto net.Decimal) net.Decimal {
	return compraDividir(importeAfecto, gananciaTasaMasIgv).Mas(importe.Menos(importeAfecto))
}

// gananciaMargen es la ganancia sobre lo vendido, en %; nil si no hubo importe.
func gananciaMargen(importe, ganancia net.Decimal) *net.Decimal {
	if importe.Signo() <= 0 {
		return nil
	}
	m := compraDividir(ganancia, importe).Por(net.DeEntero(100)).Redondear(1)
	return &m
}

// gananciaRangoValido: un año basta para comparar; más es pedir el sistema entero de golpe.
func gananciaRangoValido(primero, ultimo time.Time) error {
	if primero.After(ultimo) {
		return errores.Invalido("El \"desde\" no puede ser después del \"hasta\".")
	}
	if ultimo.Sub(primero) >= gananciaMaximoDias*24*time.Hour {
		return errores.Invalido("Elige un rango de hasta %d días.", gananciaMaximoDias)
	}
	return nil
}

// gananciaDia es un día como lo manda el panel de filtros (yyyy-MM-dd); nil si no se entiende.
func gananciaDia(valor *string) *time.Time {
	if valor == nil {
		return nil
	}
	var f net.Fecha
	if err := f.UnmarshalText([]byte(strings.TrimSpace(*valor))); err != nil || f.IsZero() {
		return nil
	}
	d := time.Date(f.Year(), f.Month(), f.Day(), 0, 0, 0, 0, time.UTC)
	return &d
}

// gananciaDiaDe es el día (en Perú) de un instante UTC, a medianoche.
func gananciaDiaDe(f net.Fecha) net.Fecha {
	l := zona.ALocal(f.Time)
	return net.Fecha{Time: time.Date(l.Year(), l.Month(), l.Day(), 0, 0, 0, 0, time.UTC)}
}

func gananciaTexto(s *string, siNulo string) string {
	if s == nil {
		return siNulo
	}
	return *s
}

// gananciaDistintos quita repetidos y ordena sin distinguir mayúsculas (OrdinalIgnoreCase).
func gananciaDistintos(valores []string) []string {
	lista := []string{}
	for _, v := range valores {
		if !slices.Contains(lista, v) {
			lista = append(lista, v)
		}
	}
	slices.SortStableFunc(lista, gananciaSinMayusculas)
	return lista
}

func gananciaSinMayusculas(a, b string) int {
	return strings.Compare(strings.ToUpper(a), strings.ToUpper(b))
}

// gananciaOrdenar: sin orden elegido, lo que más ganancia deja va primero; los empates, por producto.
func gananciaOrdenar(productos []GananciaProducto, consulta ConsultaTabla) {
	orden := consulta.Columna()
	desc := consulta.Descendente()
	cultura := collate.New(language.Spanish)
	decimales := func(f func(GananciaProducto) net.Decimal) func(a, b GananciaProducto) int {
		return func(a, b GananciaProducto) int { return f(a).Cmp(f(b).Decimal) }
	}
	textos := func(f func(GananciaProducto) string) func(a, b GananciaProducto) int {
		return func(a, b GananciaProducto) int {
			return cultura.CompareString(strings.ToLower(f(a)), strings.ToLower(f(b)))
		}
	}
	var clave func(a, b GananciaProducto) int
	switch orden {
	case "":
		desc = true
		clave = decimales(func(p GananciaProducto) net.Decimal { return p.Ganancia })
	case "producto":
		clave = textos(func(p GananciaProducto) string { return p.Producto })
	case "categoria":
		clave = textos(func(p GananciaProducto) string { return p.Categoria })
	case "marca":
		clave = textos(func(p GananciaProducto) string { return p.Marca })
	case "cantidad":
		clave = decimales(func(p GananciaProducto) net.Decimal { return p.Cantidad })
	case "ventas", "venta":
		clave = func(a, b GananciaProducto) int { return a.Ventas - b.Ventas }
	case "fecha":
		clave = func(a, b GananciaProducto) int { return a.UltimaVenta.Compare(b.UltimaVenta.Time) }
	case "importe":
		clave = decimales(func(p GananciaProducto) net.Decimal { return p.Importe })
	case "costo":
		clave = decimales(func(p GananciaProducto) net.Decimal { return p.Costo })
	case "margen":
		clave = func(a, b GananciaProducto) int {
			switch {
			case a.Margen == nil && b.Margen == nil:
				return 0
			case a.Margen == nil:
				return -1
			case b.Margen == nil:
				return 1
			}
			return a.Margen.Cmp(b.Margen.Decimal)
		}
	default:
		clave = decimales(func(p GananciaProducto) net.Decimal { return p.Ganancia })
	}
	slices.SortStableFunc(productos, func(a, b GananciaProducto) int {
		c := clave(a, b)
		if desc {
			c = -c
		}
		if c != 0 {
			return c
		}
		return gananciaSinMayusculas(a.Producto, b.Producto)
	})
}
