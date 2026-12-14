package servicios

import (
	"context"
	"slices"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/db"

	"app/support/net"
	"app/support/zona"
)

/*
 * Inventario: lo que hay hoy, valorizado a costo, con cuánto dura al ritmo de venta de los últimos 30 días y lo
 * que vence. Es una foto: no lleva fechas.
 *
 * Las mismas reglas del gráfico: stock y valor de las capas de costo disponibles, y el estado (agotado,
 * crítico, atención, sano, sobrestock, sin rotación) por días de cobertura.
 */

var reporteOrdenEstados = []string{"Agotado", "Crítico", "Atención", "Sano", "Sobrestock", "Sin rotación"}

func reporteEstadoStock(stock, venta net.Decimal, dias *net.Decimal) string {
	switch {
	case venta.Signo() <= 0:
		return "Sin rotación"
	case stock.Signo() <= 0:
		return "Agotado"
	case dias.Cmp(net.DeEntero(7).Decimal) < 0:
		return "Crítico"
	case dias.Cmp(net.DeEntero(15).Decimal) < 0:
		return "Atención"
	case dias.Cmp(net.DeEntero(60).Decimal) <= 0:
		return "Sano"
	}
	return "Sobrestock"
}

type reporteCapa struct {
	ID                 int64       `db:"Id"`
	ProductoID         int64       `db:"ProductoId"`
	Almacen            string      `db:"Almacen"`
	CantidadDisponible net.Decimal `db:"CantidadDisponible"`
	CostoUnitario      net.Decimal `db:"CostoUnitario"`
	Lote               *string     `db:"Lote"`
	FechaVencimiento   *net.Fecha  `db:"FechaVencimiento"`
}

func (c reporteCapa) valor() net.Decimal { return c.CantidadDisponible.Por(c.CostoUnitario) }

type reporteProductoStock struct {
	ID        int64   `db:"Id"`
	Nombre    string  `db:"Nombre"`
	Codigo    *string `db:"Codigo"`
	Categoria string  `db:"Categoria"`
	Marca     string  `db:"Marca"`
	Unidad    string  `db:"Unidad"`
	stock     net.Decimal
	valor     net.Decimal
	venta     net.Decimal
	dias      *net.Decimal
	estado    string
}

func reporteInventario(ctx context.Context, d ReporteDatos) (Reporte, error) {
	hoy := zona.Hoy()
	vistas := []ReporteVista{reporteV("producto", "Por producto"), reporteV("almacen", "Por almacén"),
		reporteV("categoria", "Por categoría"), reporteV("estado", "Por estado"), reporteV("lotes", "Lotes y vencimientos")}
	vista := reporteVistaDe(d, vistas)

	capas, err := db.Select[reporteCapa](ctx, `select c.Id, c.ProductoId, coalesce(a.Nombre, 'Sin almacén') as Almacen,
			c.CantidadDisponible, c.CostoUnitario, c.Lote, c.FechaVencimiento
		from CapasCosto c
		join Productos p on p.Id = c.ProductoId
		left join Almacenes a on a.Id = c.AlmacenId
		where c.CantidadDisponible > 0.0 and p.ControlaStock and p.Activo
		order by c.Id`)
	if err != nil {
		return Reporte{}, err
	}

	// El ritmo de venta: lo vendido en los últimos 30 días, por día. Es de todo el negocio, no de un almacén:
	// así lo calcula también el gráfico.
	type vendido struct {
		ProductoID int64       `db:"ProductoId"`
		Cantidad   net.Decimal `db:"Cantidad"`
	}
	vendidos, err := db.Select[vendido](ctx, `select d.ProductoId, sum(d.Cantidad) as Cantidad
		from NotaVentaDetalle d join NotasVenta n on n.Id = d.NotaVentaId
		where not d.Anulado and n.Estado <> 'ANULADA' and n.Fecha >= ?
		group by d.ProductoId`, zona.AUtc(hoy.AddDate(0, 0, -29)))
	if err != nil {
		return Reporte{}, err
	}
	ritmo := map[int64]net.Decimal{}
	for _, v := range vendidos {
		ritmo[v.ProductoID] = compraDividir(v.Cantidad, net.DeEntero(30))
	}

	ids := []int64{}
	for _, c := range capas {
		if !slices.Contains(ids, c.ProductoID) {
			ids = append(ids, c.ProductoID)
		}
	}
	for _, v := range vendidos {
		if !slices.Contains(ids, v.ProductoID) {
			ids = append(ids, v.ProductoID)
		}
	}
	productos := []reporteProductoStock{}
	if len(ids) > 0 {
		productos, err = db.Select[reporteProductoStock](ctx, `select p.Id, p.Nombre, p.Codigo,
				coalesce(cat.Nombre, 'Sin categoría') as Categoria, coalesce(m.Nombre, 'Sin marca') as Marca,
				coalesce(um.Codigo, '') as Unidad
			from Productos p
			left join Categorias cat on cat.Id = p.CategoriaId
			left join Marcas m on m.Id = p.MarcaId
			left join UnidadesMedida um on um.Id = p.UnidadBaseId
			where p.Id in (?) and p.ControlaStock order by p.Id`, db.In(ids))
		if err != nil {
			return Reporte{}, err
		}
	}
	porID := map[int64]reporteProductoStock{}
	for _, p := range productos {
		porID[p.ID] = p
	}

	almacen := d.Filtro("almacen")
	es := func(clave, valor string) bool { f := d.Filtro(clave); return f == "" || f == valor }

	// El almacén recorta las capas; categoría y marca, los productos.
	capasVista := reporteDonde(capas, func(c reporteCapa) bool { return es("almacen", c.Almacen) })

	var filasProducto []reporteProductoStock
	for _, p := range productos {
		suyas := reporteDonde(capasVista, func(c reporteCapa) bool { return c.ProductoID == p.ID })
		p.stock = reporteSuma(suyas, func(c reporteCapa) net.Decimal { return c.CantidadDisponible })
		p.valor = reporteSuma(suyas, reporteCapa.valor)
		p.venta = net.DeEntero(0)
		if v, ok := ritmo[p.ID]; ok {
			p.venta = v
		}
		if p.venta.Signo() > 0 {
			dias := compraDividir(p.stock, p.venta)
			p.dias = &dias
		}
		p.estado = reporteEstadoStock(p.stock, p.venta, p.dias)
		if !(p.stock.Signo() > 0 || (p.venta.Signo() > 0 && almacen == "")) {
			continue
		}
		if es("categoria", p.Categoria) && es("marca", p.Marca) && es("estado", p.estado) {
			filasProducto = append(filasProducto, p)
		}
	}
	deLosProductos := map[int64]bool{}
	for _, f := range filasProducto {
		deLosProductos[f.ID] = true
	}

	var almacenes, categorias, marcas []string
	for _, c := range capas {
		almacenes = append(almacenes, c.Almacen)
	}
	for _, p := range productos {
		categorias, marcas = append(categorias, p.Categoria), append(marcas, p.Marca)
	}
	estados := ReporteFiltro{Clave: "estado", Titulo: "Estado"}
	for _, e := range reporteOrdenEstados {
		estados.Opciones = append(estados.Opciones, ReporteOpcion{Valor: e, Texto: e})
	}
	filtros := []ReporteFiltro{
		reporteFiltro("almacen", "Almacén", almacenes),
		reporteFiltro("categoria", "Categoría", categorias),
		reporteFiltro("marca", "Marca", marcas),
		estados,
	}

	valorDeFila := func(f reporteProductoStock) net.Decimal { return f.valor }
	valorCol := reporteCol("valor", "Valor", reporteColOpc{tipo: TipoMoneda, suma: true, destacada: true, ancho: 80})
	vencimiento := func(c reporteCapa) time.Time {
		f := c.FechaVencimiento.Time
		return time.Date(f.Year(), f.Month(), f.Day(), 0, 0, 0, 0, time.UTC)
	}

	var columnas []ReporteColumna
	var filas []*ReporteFila
	switch vista {
	case "almacen":
		// Un producto puede estar en dos almacenes: aquí los productos no se suman.
		columnas = []ReporteColumna{reporteCol("nombre", "Almacén", reporteColOpc{}),
			reporteCol("productos", "Productos", reporteColOpc{tipo: TipoEntero, ancho: 60}), valorCol}
		grupos := reporteAgrupar(reporteDonde(capasVista, func(c reporteCapa) bool { return deLosProductos[c.ProductoID] }),
			func(c reporteCapa) string { return c.Almacen })
		reporteMayorPrimero(grupos, func(g reporteGrupo[string, reporteCapa]) net.Decimal { return reporteSuma(g.Items, reporteCapa.valor) })
		for _, g := range grupos {
			filas = append(filas, reporteFila(g.Clave, "nombre", g.Clave,
				"productos", reporteDistintos(g.Items, func(c reporteCapa) int64 { return c.ProductoID }),
				"valor", reporteR2(reporteSuma(g.Items, reporteCapa.valor))))
		}
	case "categoria", "estado":
		porEstado := vista == "estado"
		titulo := "Categoría"
		if porEstado {
			titulo = "Estado"
		}
		columnas = []ReporteColumna{reporteCol("nombre", titulo, reporteColOpc{}),
			reporteCol("productos", "Productos", reporteColOpc{tipo: TipoEntero, suma: true, ancho: 60}), valorCol}
		grupos := reporteAgrupar(filasProducto, func(f reporteProductoStock) string {
			if porEstado {
				return f.estado
			}
			return f.Categoria
		})
		if porEstado {
			slices.SortStableFunc(grupos, func(a, b reporteGrupo[string, reporteProductoStock]) int {
				return slices.Index(reporteOrdenEstados, a.Clave) - slices.Index(reporteOrdenEstados, b.Clave)
			})
		} else {
			reporteMayorPrimero(grupos, func(g reporteGrupo[string, reporteProductoStock]) net.Decimal {
				return reporteSuma(g.Items, valorDeFila)
			})
		}
		for _, g := range grupos {
			filas = append(filas, reporteFila(g.Clave, "nombre", g.Clave, "productos", len(g.Items),
				"valor", reporteR2(reporteSuma(g.Items, valorDeFila))))
		}
	case "lotes":
		columnas = []ReporteColumna{reporteCol("nombre", "Producto", reporteColOpc{apoyo: "lote"}),
			reporteCol("almacen", "Almacén", reporteColOpc{}),
			reporteCol("vence", "Vence", reporteColOpc{tipo: TipoFecha, ancho: 64}),
			reporteCol("dias", "Días", reporteColOpc{tipo: TipoEntero, ancho: 44}),
			reporteCol("stock", "Stock", reporteColOpc{tipo: TipoCantidad, apoyo: "unidad", ancho: 64}), valorCol}
		lotes := reporteDonde(capasVista, func(c reporteCapa) bool { return c.FechaVencimiento != nil && deLosProductos[c.ProductoID] })
		slices.SortStableFunc(lotes, func(a, b reporteCapa) int { return a.FechaVencimiento.Compare(b.FechaVencimiento.Time) })
		for _, c := range lotes {
			p := porID[c.ProductoID]
			vence := vencimiento(c)
			lote := "Sin lote"
			if c.Lote != nil && strings.TrimSpace(*c.Lote) != "" {
				lote = "Lote " + *c.Lote
			}
			filas = append(filas, reporteFila(strconv.FormatInt(c.ID, 10), "nombre", p.Nombre, "lote", lote,
				"almacen", c.Almacen, "vence", reporteDia(vence), "dias", reporteDiasEntre(hoy, vence),
				"stock", c.CantidadDisponible, "unidad", p.Unidad, "valor", reporteR2(c.valor())))
		}
	default:
		columnas = []ReporteColumna{reporteCol("nombre", "Producto", reporteColOpc{apoyo: "detalle"}),
			reporteCol("stock", "Stock", reporteColOpc{tipo: TipoCantidad, apoyo: "unidad", ancho: 64}),
			reporteCol("costo", "Costo prom.", reporteColOpc{tipo: TipoMoneda, ancho: 70}), valorCol,
			reporteCol("ventaDiaria", "Venta/día", reporteColOpc{tipo: TipoCantidad, ancho: 60}),
			reporteCol("cobertura", "Días que dura", reporteColOpc{tipo: TipoCantidad, ancho: 66}),
			reporteCol("estado", "Estado", reporteColOpc{ancho: 74})}
		lista := slices.Clone(filasProducto)
		slices.SortStableFunc(lista, func(a, b reporteProductoStock) int {
			if c := slices.Index(reporteOrdenEstados, a.estado) - slices.Index(reporteOrdenEstados, b.estado); c != 0 {
				return c
			}
			switch {
			case a.dias == nil && b.dias != nil:
				return 1
			case a.dias != nil && b.dias == nil:
				return -1
			case a.dias != nil && b.dias != nil:
				if c := a.dias.Cmp(b.dias.Decimal); c != 0 {
					return c
				}
			}
			return reporteOrden.CompareString(a.Nombre, b.Nombre)
		})
		for _, f := range lista {
			costo := net.DeEntero(0)
			if f.stock.Signo() > 0 {
				costo = reporteR2(compraDividir(f.valor, f.stock))
			}
			var cobertura any
			if f.dias != nil {
				cobertura = f.dias.Redondear(1)
			}
			filas = append(filas, reporteFila(strconv.FormatInt(f.ID, 10), "nombre", f.Nombre,
				"detalle", gananciaTexto(f.Codigo, "")+" · "+f.Categoria, "stock", f.stock.Redondear(3), "unidad", f.Unidad,
				"costo", costo, "valor", reporteR2(f.valor), "ventaDiaria", f.venta.Redondear(2), "cobertura", cobertura,
				"estado", f.estado))
		}
	}

	porVencer := reporteSuma(reporteDonde(capasVista, func(c reporteCapa) bool {
		return c.FechaVencimiento != nil && deLosProductos[c.ProductoID] && vencimiento(c).Sub(hoy) <= 90*24*time.Hour
	}), reporteCapa.valor)

	r := Reporte{Titulo: "Reporte de inventario", Vista: vista, Vistas: vistas, Columnas: columnas, Filas: filas, Filtros: filtros,
		Resumen: []ReporteResumen{
			reporteResumen("Valor del inventario", reporteSuma(filasProducto, valorDeFila), "", "sys", nil),
			reporteResumen("Productos con stock", net.DeEntero(int64(reporteCuenta(filasProducto,
				func(f reporteProductoStock) bool { return f.stock.Signo() > 0 }))), TipoEntero, "", nil),
			reporteResumen("Por agotarse", net.DeEntero(int64(reporteCuenta(filasProducto,
				func(f reporteProductoStock) bool { return f.estado == "Agotado" || f.estado == "Crítico" }))), TipoEntero, "danger", nil),
			reporteResumen("Vence en 90 días", porVencer, "", "warning", reporteTexto("Valorizado a costo")),
		},
		Nota: reporteTexto("Días que dura: stock entre lo vendido por día en los últimos 30 días. " +
			"Estado: agotado, crítico (menos de 7 días), atención (menos de 15), sano (hasta 60), sobrestock (más) o sin rotación (no se vendió)."),
	}
	if almacen != "" {
		r.Aviso = reporteTexto("Con un almacén elegido, el stock es solo el de ese almacén; el ritmo de venta es el de todo el negocio.")
	}
	return r, nil
}
