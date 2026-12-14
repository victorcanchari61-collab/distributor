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
 * Compras: lo comprado en las fechas (por compra, proveedor, producto, categoría o día), lo que se pagó y lo
 * que se le debe hoy a cada proveedor (con la regla de Cuentas por pagar).
 *
 * Las vistas de lo comprado salen de las líneas: así filtrar por categoría o producto recorta el importe de cada
 * compra a lo de esa categoría, en vez de mostrar la compra entera.
 */

type reporteLineaCompra struct {
	CompraID    int64       `db:"CompraId"`
	Numero      string      `db:"Numero"`
	Fecha       net.Fecha   `db:"Fecha"`
	Proveedor   string      `db:"Proveedor"`
	Comprobante string      `db:"Comprobante"`
	FormaPago   string      `db:"FormaPago"`
	Estado      string      `db:"Estado"`
	ProductoID  int64       `db:"ProductoId"`
	Producto    string      `db:"Producto"`
	Codigo      *string     `db:"Codigo"`
	Categoria   string      `db:"Categoria"`
	Unidad      string      `db:"Unidad"`
	Cantidad    net.Decimal `db:"Cantidad"`
	Importe     net.Decimal `db:"Importe"`
	dia         time.Time
}

type reporteCompraAbierta struct {
	ID        int64       `db:"Id"`
	Numero    string      `db:"Numero"`
	Fecha     net.Fecha   `db:"Fecha"`
	Proveedor string      `db:"Proveedor"`
	Estado    string      `db:"Estado"`
	Total     net.Decimal `db:"Total"`
	Pagado    net.Decimal `db:"Pagado"`
	dia       time.Time
	saldo     net.Decimal
	dias      int
}

type reportePagoCompra struct {
	ID        int64       `db:"Id"`
	Fecha     net.Fecha   `db:"Fecha"`
	Monto     net.Decimal `db:"Monto"`
	Compra    string      `db:"Compra"`
	Proveedor string      `db:"Proveedor"`
	Metodo    string      `db:"Metodo"`
	dia       time.Time
}

func reporteTextoEstadoCompra(estado string) string {
	switch estado {
	case "PENDIENTE":
		return "Por recibir"
	case "RECIBIDA_PARCIAL":
		return "Recibida en parte"
	case "RECIBIDA_TOTAL":
		return "Recibida"
	}
	return estado
}

func reporteTextoFormaCompra(forma string) string {
	if forma == "CREDITO" {
		return "Crédito"
	}
	return "Contado"
}

func reporteCompras(ctx context.Context, d ReporteDatos) (Reporte, error) {
	primero, ultimo, err := reporteRango(d)
	if err != nil {
		return Reporte{}, err
	}
	hoy := zona.Hoy()
	inicio, fin := zona.AUtc(primero), zona.AUtc(ultimo.AddDate(0, 0, 1))
	vistas := []ReporteVista{reporteV("compra", "Por compra"), reporteV("proveedor", "Por proveedor"),
		reporteV("producto", "Por producto"), reporteV("categoria", "Por categoría"), reporteV("dia", "Por día"),
		reporteV("deuda", "Por pagar"), reporteV("pagos", "Pagos")}
	vista := reporteVistaDe(d, vistas)

	lineas, err := db.Select[reporteLineaCompra](ctx, `select c.Id as CompraId, c.Numero, c.Fecha,
			coalesce(pr.Nombre, 'Sin proveedor') as Proveedor,
			concat(c.TipoComprobante, ' ', coalesce(c.SerieComprobante, ''), '-', coalesce(c.NumeroComprobante, '')) as Comprobante,
			c.FormaPago, c.Estado, d.ProductoId, p.Nombre as Producto, p.Codigo,
			coalesce(cat.Nombre, 'Sin categoría') as Categoria, coalesce(um.Codigo, '') as Unidad,
			d.Cantidad, d.Cantidad * d.CostoUnitario as Importe
		from Compras c
		join CompraDetalle d on d.CompraId = c.Id
		join Productos p on p.Id = d.ProductoId
		left join Proveedores pr on pr.Id = c.ProveedorId
		left join Categorias cat on cat.Id = p.CategoriaId
		left join UnidadesMedida um on um.Id = p.UnidadBaseId
		where c.Estado <> 'ANULADA' and c.Fecha >= ? and c.Fecha < ?
		order by c.Id, d.Id`, inicio, fin)
	if err != nil {
		return Reporte{}, err
	}
	for i := range lineas {
		l := &lineas[i]
		l.dia = reporteDiaDe(l.Fecha)
		l.Comprobante = strings.Trim(l.Comprobante, " -")
	}

	// Lo que se debe hoy: la regla de Cuentas por pagar, sea de cuando sea la compra.
	abiertas, err := db.Select[reporteCompraAbierta](ctx, `select * from (
		select c.Id, c.Numero, c.Fecha, coalesce(pr.Nombre, 'Sin proveedor') as Proveedor, c.Estado,
			coalesce((select sum(d.Cantidad * d.CostoUnitario) from CompraDetalle d where d.CompraId = c.Id), 0.0) as Total,
			coalesce((select sum(p.Monto) from CompraPago p where p.CompraId = c.Id and not p.Anulado), 0.0) as Pagado
		from Compras c
		left join Proveedores pr on pr.Id = c.ProveedorId
		where c.Estado <> 'ANULADA' and c.FormaPago = 'CREDITO') x
		where round(x.Total, 2) > x.Pagado order by x.Id`)
	if err != nil {
		return Reporte{}, err
	}
	for i := range abiertas {
		a := &abiertas[i]
		a.dia = reporteDiaDe(a.Fecha)
		a.Total = a.Total.Redondear(2)
		a.saldo = a.Total.Menos(a.Pagado)
		a.dias = max(0, reporteDiasEntre(a.dia, hoy))
	}

	pagos, err := db.Select[reportePagoCompra](ctx, `select p.Id, p.Fecha, p.Monto, c.Numero as Compra,
			coalesce(pr.Nombre, 'Sin proveedor') as Proveedor, coalesce(m.Nombre, 'Otro') as Metodo
		from CompraPago p
		join Compras c on c.Id = p.CompraId
		left join Proveedores pr on pr.Id = c.ProveedorId
		left join MetodosPago m on m.Id = p.MetodoPagoId
		where not p.Anulado and c.Estado <> 'ANULADA' and p.Fecha >= ? and p.Fecha < ?
		order by p.Id`, inicio, fin)
	if err != nil {
		return Reporte{}, err
	}
	for i := range pagos {
		pagos[i].dia = reporteDiaDe(pagos[i].Fecha)
	}

	var proveedores, categorias []string
	var productos, formas, estados [][2]string
	for _, l := range lineas {
		proveedores, categorias = append(proveedores, l.Proveedor), append(categorias, l.Categoria)
		productos = append(productos, [2]string{strconv.FormatInt(l.ProductoID, 10), l.Producto})
		formas = append(formas, [2]string{l.FormaPago, reporteTextoFormaCompra(l.FormaPago)})
		estados = append(estados, [2]string{l.Estado, reporteTextoEstadoCompra(l.Estado)})
	}
	for _, a := range abiertas {
		proveedores = append(proveedores, a.Proveedor)
		estados = append(estados, [2]string{a.Estado, reporteTextoEstadoCompra(a.Estado)})
	}
	filtros := []ReporteFiltro{
		reporteFiltro("proveedor", "Proveedor", proveedores),
		reporteFiltro("categoria", "Categoría", categorias),
		reporteFiltroOpciones("producto", "Producto", productos),
		reporteFiltroOpciones("pago", "Forma de pago", formas),
		reporteFiltroOpciones("estado", "Estado", estados),
	}

	es := func(clave, valor string) bool { f := d.Filtro(clave); return f == "" || f == valor }
	compradas := reporteDonde(lineas, func(l reporteLineaCompra) bool {
		return es("proveedor", l.Proveedor) && es("categoria", l.Categoria) &&
			es("producto", strconv.FormatInt(l.ProductoID, 10)) && es("pago", l.FormaPago) && es("estado", l.Estado)
	})
	deuda := reporteDonde(abiertas, func(a reporteCompraAbierta) bool { return es("proveedor", a.Proveedor) && es("estado", a.Estado) })
	pagado := reporteDonde(pagos, func(p reportePagoCompra) bool { return es("proveedor", p.Proveedor) })

	importeDe := func(l reporteLineaCompra) net.Decimal { return l.Importe }
	compras := func(ls []reporteLineaCompra) int {
		return reporteDistintos(ls, func(l reporteLineaCompra) int64 { return l.CompraID })
	}
	porImporte := func(g reporteGrupo[string, reporteLineaCompra]) net.Decimal { return reporteSuma(g.Items, importeDe) }
	moneda := func(clave, titulo string, suma, destacada bool, ancho float64) ReporteColumna {
		return reporteCol(clave, titulo, reporteColOpc{tipo: TipoMoneda, suma: suma, destacada: destacada, ancho: ancho})
	}
	total := moneda("total", "Total", true, true, 76)
	nCompras := reporteCol("compras", "Compras", reporteColOpc{tipo: TipoEntero, suma: true, ancho: 56})
	fecha := reporteCol("fecha", "Fecha", reporteColOpc{tipo: TipoFecha, ancho: 64})
	numero := reporteCol("numero", "Compra", reporteColOpc{ancho: 70})

	var columnas []ReporteColumna
	var filas []*ReporteFila
	switch vista {
	case "proveedor":
		columnas = []ReporteColumna{reporteCol("nombre", "Proveedor", reporteColOpc{}), nCompras, total}
		grupos := reporteAgrupar(compradas, func(l reporteLineaCompra) string { return l.Proveedor })
		reporteMayorPrimero(grupos, porImporte)
		for _, g := range grupos {
			filas = append(filas, reporteFila(g.Clave, "nombre", g.Clave, "compras", compras(g.Items),
				"total", reporteR2(reporteSuma(g.Items, importeDe))))
		}
	case "producto":
		// Una compra con dos productos cae en dos filas: aquí las compras no se suman.
		columnas = []ReporteColumna{reporteCol("nombre", "Producto", reporteColOpc{apoyo: "detalle"}),
			reporteCol("cantidad", "Cantidad", reporteColOpc{tipo: TipoCantidad, apoyo: "unidad", ancho: 66}),
			reporteCol("compras", "Compras", reporteColOpc{tipo: TipoEntero, ancho: 56}),
			moneda("costoPromedio", "Costo prom.", false, false, 70), total}
		grupos := reporteAgrupar(compradas, func(l reporteLineaCompra) string { return strconv.FormatInt(l.ProductoID, 10) })
		reporteMayorPrimero(grupos, porImporte)
		for _, g := range grupos {
			una := g.Items[0]
			cantidad := reporteSuma(g.Items, func(l reporteLineaCompra) net.Decimal { return l.Cantidad })
			importe := reporteSuma(g.Items, importeDe)
			promedio := net.DeEntero(0)
			if cantidad.Signo() > 0 {
				promedio = reporteR2(compraDividir(importe, cantidad))
			}
			filas = append(filas, reporteFila(g.Clave, "nombre", una.Producto,
				"detalle", gananciaTexto(una.Codigo, "")+" · "+una.Categoria, "cantidad", cantidad, "unidad", una.Unidad,
				"compras", compras(g.Items), "costoPromedio", promedio, "total", reporteR2(importe)))
		}
	case "categoria":
		columnas = []ReporteColumna{reporteCol("nombre", "Categoría", reporteColOpc{}),
			reporteCol("productos", "Productos", reporteColOpc{tipo: TipoEntero, suma: true, ancho: 60}), total}
		grupos := reporteAgrupar(compradas, func(l reporteLineaCompra) string { return l.Categoria })
		reporteMayorPrimero(grupos, porImporte)
		for _, g := range grupos {
			filas = append(filas, reporteFila(g.Clave, "nombre", g.Clave,
				"productos", reporteDistintos(g.Items, func(l reporteLineaCompra) int64 { return l.ProductoID }),
				"total", reporteR2(reporteSuma(g.Items, importeDe))))
		}
	case "dia":
		columnas = []ReporteColumna{reporteCol("fecha", "Fecha", reporteColOpc{tipo: TipoFecha, apoyo: "semana"}), nCompras,
			moneda("contado", "Contado", true, false, 76), moneda("credito", "Crédito", true, false, 76), total}
		grupos := reporteAgrupar(compradas, func(l reporteLineaCompra) time.Time { return l.dia })
		slices.SortStableFunc(grupos, func(a, b reporteGrupo[time.Time, reporteLineaCompra]) int { return a.Clave.Compare(b.Clave) })
		for _, g := range grupos {
			credito := func(l reporteLineaCompra) bool { return l.FormaPago == "CREDITO" }
			filas = append(filas, reporteFila(g.Clave.Format("2006-01-02"), "fecha", reporteDia(g.Clave),
				"semana", reporteDiaSemana(g.Clave), "compras", compras(g.Items),
				"contado", reporteR2(reporteSuma(reporteDonde(g.Items, func(l reporteLineaCompra) bool { return !credito(l) }), importeDe)),
				"credito", reporteR2(reporteSuma(reporteDonde(g.Items, credito), importeDe)),
				"total", reporteR2(reporteSuma(g.Items, importeDe))))
		}
	case "deuda":
		columnas = []ReporteColumna{fecha, numero, reporteCol("proveedor", "Proveedor", reporteColOpc{}),
			reporteCol("dias", "Días", reporteColOpc{tipo: TipoEntero, ancho: 44}),
			moneda("totalCompra", "Total", true, false, 72), moneda("pagado", "Pagado", true, false, 72),
			moneda("saldo", "Saldo", true, true, 74)}
		lista := slices.Clone(deuda)
		slices.SortStableFunc(lista, func(a, b reporteCompraAbierta) int { return b.dias - a.dias })
		for _, a := range lista {
			filas = append(filas, reporteFila(strconv.FormatInt(a.ID, 10), "fecha", reporteDia(a.dia), "numero", a.Numero,
				"proveedor", a.Proveedor, "dias", a.dias, "totalCompra", a.Total, "pagado", reporteR2(a.Pagado),
				"saldo", reporteR2(a.saldo)))
		}
	case "pagos":
		columnas = []ReporteColumna{fecha, numero, reporteCol("proveedor", "Proveedor", reporteColOpc{}),
			reporteCol("metodo", "Método", reporteColOpc{ancho: 100}), moneda("monto", "Monto", true, true, 76)}
		lista := slices.Clone(pagado)
		slices.SortStableFunc(lista, func(a, b reportePagoCompra) int {
			if c := b.dia.Compare(a.dia); c != 0 {
				return c
			}
			return int(b.ID - a.ID)
		})
		for _, p := range lista {
			filas = append(filas, reporteFila(strconv.FormatInt(p.ID, 10), "fecha", reporteDia(p.dia), "numero", p.Compra,
				"proveedor", p.Proveedor, "metodo", p.Metodo, "monto", reporteR2(p.Monto)))
		}
	default:
		columnas = []ReporteColumna{fecha, numero, reporteCol("proveedor", "Proveedor", reporteColOpc{apoyo: "comprobante"}),
			reporteCol("pago", "Pago", reporteColOpc{ancho: 54}), reporteCol("estado", "Estado", reporteColOpc{ancho: 84}), total}
		grupos := reporteAgrupar(compradas, func(l reporteLineaCompra) int64 { return l.CompraID })
		slices.SortStableFunc(grupos, func(a, b reporteGrupo[int64, reporteLineaCompra]) int {
			if c := b.Items[0].dia.Compare(a.Items[0].dia); c != 0 {
				return c
			}
			return int(b.Clave - a.Clave)
		})
		for _, g := range grupos {
			una := g.Items[0]
			filas = append(filas, reporteFila(strconv.FormatInt(g.Clave, 10), "fecha", reporteDia(una.dia), "numero", una.Numero,
				"proveedor", una.Proveedor, "comprobante", una.Comprobante, "pago", reporteTextoFormaCompra(una.FormaPago),
				"estado", reporteTextoEstadoCompra(una.Estado), "total", reporteR2(reporteSuma(g.Items, importeDe))))
		}
	}

	var aviso *string
	switch {
	case vista == "deuda":
		aviso = reporteTexto("Por pagar es lo que se debe hoy, sea de cuando sea la compra: las fechas no lo recortan.")
	case d.Filtro("categoria") != "" || d.Filtro("producto") != "":
		aviso = reporteTexto("Con categoría o producto elegidos, cada compra muestra solo lo de ese filtro.")
	}

	saldoDe := func(a reporteCompraAbierta) net.Decimal { return a.saldo }
	r := Reporte{Titulo: "Reporte de compras", Vista: vista, Vistas: vistas, Columnas: columnas, Filas: filas, Filtros: filtros,
		Resumen: []ReporteResumen{
			reporteResumen("Comprado", reporteSuma(compradas, importeDe), "", "sys",
				reporteTexto(strconv.Itoa(compras(compradas))+" compras")),
			reporteResumen("Pagado", reporteSuma(pagado, func(p reportePagoCompra) net.Decimal { return p.Monto }), "", "success",
				reporteTexto("A proveedores, en las fechas")),
			reporteResumen("Por pagar", reporteSuma(deuda, saldoDe), "", "warning", reporteTexto("Hoy")),
			reporteResumen("Más de 30 días", reporteSuma(reporteDonde(deuda, func(a reporteCompraAbierta) bool { return a.dias > 30 }), saldoDe),
				"", "danger", nil),
		},
		Aviso: aviso}
	reporteConFechas(&r, primero, ultimo)
	return r, nil
}
