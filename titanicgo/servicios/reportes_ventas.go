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
 * Ventas y Rentabilidad: las mismas líneas vendidas de Mis ganancias —con su costo y los recojos restados—.
 * Ventas mira lo cobrado (con IGV); Rentabilidad, lo que deja (sin IGV) y se ordena por ganancia.
 */

// reporteLinea es una línea vendida (LineaGanancia en .NET).
type reporteLinea struct {
	NotaVentaID int64       `db:"NotaVentaId"`
	Venta       string      `db:"Venta"`
	Fecha       net.Fecha   `db:"Fecha"`
	Vendedor    string      `db:"Vendedor"`
	ProductoID  int64       `db:"ProductoId"`
	Codigo      *string     `db:"Codigo"`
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
	valorVenta  net.Decimal
	dia         time.Time
}

func reporteLineasVendidas(ctx context.Context, d ReporteDatos, rentabilidad bool) (Reporte, error) {
	primero, ultimo, err := reporteRango(d)
	if err != nil {
		return Reporte{}, err
	}
	vistas := []ReporteVista{reporteV("producto", "Producto"), reporteV("nota", "Nota de venta"), reporteV("dia", "Día"),
		reporteV("categoria", "Categoría"), reporteV("cliente", "Cliente"), reporteV("vendedor", "Vendedor"), reporteV("ruta", "Ruta")}
	if rentabilidad {
		vistas = []ReporteVista{reporteV("producto", "Producto"), reporteV("categoria", "Categoría"), reporteV("marca", "Marca"),
			reporteV("vendedor", "Vendedor"), reporteV("cliente", "Cliente"), reporteV("ruta", "Ruta"), reporteV("dia", "Día")}
	}
	vista := reporteVistaDe(d, vistas)

	base, soloPropio, err := gananciaNotasDelRango(ctx, zona.AUtc(primero), zona.AUtc(ultimo.AddDate(0, 0, 1)), true)
	if err != nil {
		return Reporte{}, err
	}
	lineas, err := db.Select[reporteLinea](ctx, base.sql, base.args...)
	if err != nil {
		return Reporte{}, err
	}
	for i := range lineas {
		l := &lineas[i]
		l.valorVenta = l.Importe
		if l.AfectoIgv {
			l.valorVenta = compraDividir(l.Importe, gananciaTasaMasIgv)
		}
		l.dia = reporteDiaDe(l.Fecha)
	}

	// Las opciones salen de todo el rango, antes de filtrar: elegir un cliente no vacía la lista de categorías, y
	// nunca se ofrece algo que no se vendió en esas fechas.
	campo := func(f func(reporteLinea) string) []string {
		valores := make([]string, len(lineas))
		for i, l := range lineas {
			valores[i] = f(l)
		}
		return valores
	}
	par := func(f func(reporteLinea) [2]string) [][2]string {
		valores := make([][2]string, len(lineas))
		for i, l := range lineas {
			valores[i] = f(l)
		}
		return valores
	}
	filtros := []ReporteFiltro{
		reporteFiltro("categoria", "Categoría", campo(func(l reporteLinea) string { return l.Categoria })),
		reporteFiltro("marca", "Marca", campo(func(l reporteLinea) string { return l.Marca })),
		reporteFiltroOpciones("producto", "Producto", par(func(l reporteLinea) [2]string {
			return [2]string{strconv.FormatInt(l.ProductoID, 10), l.Producto}
		})),
		reporteFiltro("cliente", "Cliente", campo(func(l reporteLinea) string { return l.Cliente })),
		reporteFiltro("vendedor", "Vendedor", campo(func(l reporteLinea) string { return l.Vendedor })),
		reporteFiltro("ruta", "Ruta", campo(func(l reporteLinea) string { return l.Ruta })),
		reporteFiltroOpciones("pago", "Forma de pago", par(func(l reporteLinea) [2]string {
			return [2]string{l.FormaPago, reporteTextoForma(l.FormaPago)}
		})),
	}

	es := func(clave, valor string) bool { f := d.Filtro(clave); return f == "" || f == valor }
	filtradas := reporteDonde(lineas, func(l reporteLinea) bool {
		return es("categoria", l.Categoria) && es("marca", l.Marca) && es("producto", strconv.FormatInt(l.ProductoID, 10)) &&
			es("cliente", l.Cliente) && es("vendedor", l.Vendedor) && es("ruta", l.Ruta) && es("pago", l.FormaPago)
	})

	grupos := reporteAgrupar(filtradas, func(l reporteLinea) string {
		switch vista {
		case "nota":
			return strconv.FormatInt(l.NotaVentaID, 10)
		case "dia":
			return l.dia.Format("2006-01-02")
		case "categoria":
			return l.Categoria
		case "marca":
			return l.Marca
		case "cliente":
			return l.Cliente
		case "vendedor":
			return l.Vendedor
		case "ruta":
			return l.Ruta
		}
		return strconv.FormatInt(l.ProductoID, 10)
	})

	valorDe := func(l reporteLinea) net.Decimal { return l.valorVenta }
	costoDe := func(l reporteLinea) net.Decimal { return l.Costo }
	notas := func(ls []reporteLinea) int {
		return reporteDistintos(ls, func(l reporteLinea) int64 { return l.NotaVentaID })
	}

	filas := make([]*ReporteFila, 0, len(grupos))
	for _, g := range grupos {
		una := g.Items[0]
		valor := reporteSuma(g.Items, valorDe)
		costo := reporteSuma(g.Items, costoDe)
		fila := reporteFila(g.Clave,
			"ventas", notas(g.Items),
			"importe", reporteR2(reporteSuma(g.Items, func(l reporteLinea) net.Decimal { return l.Importe })),
			"valorVenta", reporteR2(valor),
			"costo", reporteR2(costo),
			"ganancia", reporteR2(valor.Menos(costo)),
			"margen", reportePct(valor.Menos(costo), valor))
		switch vista {
		case "nota":
			fila.Poner("fecha", reporteDia(una.dia))
			fila.Poner("nombre", una.Venta)
			fila.Poner("cliente", una.Cliente)
			fila.Poner("ruta", una.Ruta)
			fila.Poner("vendedor", una.Vendedor)
			fila.Poner("pago", reporteTextoForma(una.FormaPago))
		case "dia":
			fila.Poner("fecha", reporteDia(una.dia))
			fila.Poner("semana", reporteDiaSemana(una.dia))
		case "producto":
			fila.Poner("nombre", una.Producto)
			fila.Poner("detalle", gananciaTexto(una.Codigo, "")+" · "+una.Categoria)
			fila.Poner("cantidad", reporteSuma(g.Items, func(l reporteLinea) net.Decimal { return l.Cantidad }))
			fila.Poner("unidad", una.UnidadBase)
		case "cliente":
			fila.Poner("nombre", una.Cliente)
			fila.Poner("detalle", una.Ruta)
		default:
			fila.Poner("nombre", g.Clave)
		}
		filas = append(filas, fila)
	}

	fecha := func(f *ReporteFila) time.Time { v, _ := f.Valor("fecha"); return v.(net.Fecha).Time }
	monto := func(clave string) func(*ReporteFila) net.Decimal {
		return func(f *ReporteFila) net.Decimal { v, _ := f.Valor(clave); return v.(net.Decimal) }
	}
	switch {
	case vista == "nota":
		slices.SortStableFunc(filas, func(a, b *ReporteFila) int {
			if c := fecha(b).Compare(fecha(a)); c != 0 {
				return c
			}
			na, _ := a.Valor("nombre")
			nb, _ := b.Valor("nombre")
			return strings.Compare(nb.(string), na.(string))
		})
	case vista == "dia":
		slices.SortStableFunc(filas, func(a, b *ReporteFila) int { return fecha(a).Compare(fecha(b)) })
	case rentabilidad:
		reporteMayorPrimero(filas, monto("ganancia"))
	default:
		reporteMayorPrimero(filas, monto("importe"))
	}

	// Las ventas solo se suman donde cada nota cae en una sola fila: en "por producto" una nota con tres
	// productos se contaría tres veces.
	ventasSuman := vista == "nota" || vista == "dia" || vista == "cliente" || vista == "vendedor" || vista == "ruta"
	ventas := reporteCol("ventas", "Ventas", reporteColOpc{tipo: TipoEntero, suma: ventasSuman, ancho: 50})

	var propias []ReporteColumna
	switch vista {
	case "nota":
		propias = []ReporteColumna{
			reporteCol("fecha", "Fecha", reporteColOpc{tipo: TipoFecha, ancho: 64}),
			reporteCol("nombre", "Nota", reporteColOpc{ancho: 66}),
			reporteCol("cliente", "Cliente", reporteColOpc{apoyo: "ruta"}),
			reporteCol("vendedor", "Vendedor", reporteColOpc{}),
			reporteCol("pago", "Pago", reporteColOpc{ancho: 54}),
		}
	case "dia":
		propias = []ReporteColumna{reporteCol("fecha", "Fecha", reporteColOpc{tipo: TipoFecha, apoyo: "semana"}), ventas}
	case "producto":
		propias = []ReporteColumna{
			reporteCol("nombre", "Producto", reporteColOpc{apoyo: "detalle"}),
			reporteCol("cantidad", "Cantidad", reporteColOpc{tipo: TipoCantidad, apoyo: "unidad", ancho: 64}),
			ventas,
		}
	default:
		titulo := ""
		for _, v := range vistas {
			if v.ID == vista {
				titulo = v.Texto
			}
		}
		apoyo := ""
		if vista == "cliente" {
			apoyo = "detalle"
		}
		propias = []ReporteColumna{reporteCol("nombre", titulo, reporteColOpc{apoyo: apoyo}), ventas}
	}

	moneda := func(clave, titulo string, destacada bool, ancho float64) ReporteColumna {
		return reporteCol(clave, titulo, reporteColOpc{tipo: TipoMoneda, suma: true, destacada: destacada, ancho: ancho})
	}
	montos := []ReporteColumna{moneda("importe", "Importe", false, 70)}
	if rentabilidad {
		montos = []ReporteColumna{moneda("valorVenta", "Vendido sin IGV", false, 74)}
	}
	montos = append(montos, moneda("costo", "Costo", false, 70), moneda("ganancia", "Ganancia", true, 70), reporteColMargen())

	valorTotal := reporteSuma(filtradas, valorDe)
	costoTotal := reporteSuma(filtradas, costoDe)
	gananciaTotal := valorTotal.Menos(costoTotal)
	margen := reportePct(gananciaTotal, valorTotal)
	tonoGanancia := "success"
	if gananciaTotal.Signo() < 0 {
		tonoGanancia = "danger"
	}

	r := Reporte{Titulo: "Reporte de ventas", Vista: vista, Vistas: vistas, Columnas: append(propias, montos...),
		Filas: filas, Filtros: filtros}
	reporteConFechas(&r, primero, ultimo)
	if rentabilidad {
		r.Titulo = "Reporte de rentabilidad"
		valorMargen := net.DeEntero(0)
		if m, ok := margen.(net.Decimal); ok {
			valorMargen = m
		}
		tonoMargen := "neutral"
		if gananciaTotal.Signo() < 0 {
			tonoMargen = "danger"
		}
		r.Resumen = []ReporteResumen{
			reporteResumen("Vendido sin IGV", valorTotal, "", "sys", nil),
			reporteResumen("Costo", costoTotal, "", "warning", nil),
			reporteResumen("Ganancia", gananciaTotal, "", tonoGanancia, nil),
			reporteResumen("Margen", valorMargen, TipoPorcentaje, tonoMargen, nil),
		}
	} else {
		var notaMargen *string
		if m, ok := margen.(net.Decimal); ok {
			notaMargen = reporteTexto("Margen " + reporteUnDecimal(m) + "%")
		}
		r.Resumen = []ReporteResumen{
			reporteResumen("Ventas", net.DeEntero(int64(notas(filtradas))), TipoEntero, "sys", nil),
			reporteResumen("Importe", reporteSuma(filtradas, func(l reporteLinea) net.Decimal { return l.Importe }), "", "",
				reporteTexto("Lo cobrado, con IGV")),
			reporteResumen("Costo", costoTotal, "", "warning", nil),
			reporteResumen("Ganancia", gananciaTotal, "", tonoGanancia, notaMargen),
		}
	}
	if soloPropio {
		r.Aviso = reporteTexto("Solo ves las ventas que te tocan: el reporte no es de todo el negocio.")
	}
	r.Nota = reporteTexto("Ganancia: lo vendido sin IGV menos el costo de la mercadería, como en Mis ganancias. " +
		"Margen: ganancia sobre lo vendido sin IGV.")
	return r, nil
}

// reporteUnDecimal es ToString("0.0"): un decimal, redondeando lejos del cero.
func reporteUnDecimal(v net.Decimal) string {
	t := v.Round(1).String()
	if !strings.Contains(t, ".") {
		t += ".0"
	}
	return t
}
