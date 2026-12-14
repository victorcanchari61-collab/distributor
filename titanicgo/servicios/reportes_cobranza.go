package servicios

import (
	"context"
	"math"
	"slices"
	"strconv"
	"time"

	"go.laravel.com/db"

	"app/support/net"
	"app/support/zona"
)

/*
 * Cobranza: lo que se debe (hoy, con la regla de Cuentas por cobrar) y lo que se cobró en las fechas elegidas.
 * Las fechas solo filtran los cobros: la deuda es la de hoy, se haya vendido cuando se haya vendido.
 */

// reporteTramos son los tramos de antigüedad, los mismos del gráfico.
var reporteTramos = []struct {
	nombre string
	hasta  int
}{{"0–7 días", 7}, {"8–15 días", 15}, {"16–30 días", 30}, {"31–60 días", 60}, {"Más de 60", math.MaxInt}}

func reporteTramoDe(dias int) string {
	for _, t := range reporteTramos {
		if dias <= t.hasta {
			return t.nombre
		}
	}
	return ""
}

type reporteDeuda struct {
	ID      int64       `db:"Id"`
	Numero  string      `db:"Numero"`
	Fecha   net.Fecha   `db:"Fecha"`
	Cliente string      `db:"Cliente"`
	Ruta    string      `db:"Ruta"`
	Total   net.Decimal `db:"Total"`
	Pagado  net.Decimal `db:"Pagado"`
	dia     time.Time
	saldo   net.Decimal
	dias    int
	tramo   string
}

type reporteCobro struct {
	ID       int64       `db:"Id"`
	Fecha    net.Fecha   `db:"Fecha"`
	Monto    net.Decimal `db:"Monto"`
	Nota     string      `db:"Nota"`
	Cliente  string      `db:"Cliente"`
	Ruta     string      `db:"Ruta"`
	Metodo   string      `db:"Metodo"`
	Cobrador string      `db:"Cobrador"`
	dia      time.Time
}

func reporteCobranza(ctx context.Context, d ReporteDatos) (Reporte, error) {
	primero, ultimo, err := reporteRango(d)
	if err != nil {
		return Reporte{}, err
	}
	hoy := zona.Hoy()
	vistas := []ReporteVista{reporteV("deuda_nota", "Deuda por nota"), reporteV("deuda_cliente", "Deuda por cliente"),
		reporteV("deuda_ruta", "Deuda por ruta"), reporteV("cobros", "Cobros"), reporteV("cobros_metodo", "Cobros por método"),
		reporteV("cobros_cobrador", "Cobros por cobrador")}
	vista := reporteVistaDe(d, vistas)

	todas, err := db.Select[reporteDeuda](ctx, `select * from (
		select n.Id, n.Numero, n.Fecha, coalesce(c.Nombre, 'Sin cliente') as Cliente,
			case when c.Id is not null and r.Id is not null then r.Nombre else 'Sin ruta' end as Ruta,
			coalesce((select sum(d.Cantidad * d.PrecioUnitario) from NotaVentaDetalle d
				where d.NotaVentaId = n.Id and not d.Anulado), 0.0) as Total,
			coalesce((select sum(p.Monto) from PagoVenta p where p.NotaVentaId = n.Id and not p.Anulado), 0.0) as Pagado
		from NotasVenta n
		left join Clientes c on c.Id = n.ClienteId
		left join Rutas r on r.Id = c.RutaId
		where n.Estado = 'CONFIRMADA' and n.FormaPago = 'CREDITO') x
		where x.Total > x.Pagado order by x.Id`)
	if err != nil {
		return Reporte{}, err
	}
	for i := range todas {
		a := &todas[i]
		a.dia = reporteDiaDe(a.Fecha)
		a.dias = max(0, reporteDiasEntre(a.dia, hoy))
		a.saldo = a.Total.Menos(a.Pagado)
		a.tramo = reporteTramoDe(a.dias)
	}

	cobros, err := db.Select[reporteCobro](ctx, `select p.Id, p.Fecha, p.Monto, n.Numero as Nota,
			coalesce(c.Nombre, 'Sin cliente') as Cliente,
			case when c.Id is not null and r.Id is not null then r.Nombre else 'Sin ruta' end as Ruta,
			coalesce(m.Nombre, 'Otro') as Metodo, coalesce(u.Nombre, 'Sin usuario') as Cobrador
		from PagoVenta p
		join NotasVenta n on n.Id = p.NotaVentaId
		left join Clientes c on c.Id = n.ClienteId
		left join Rutas r on r.Id = c.RutaId
		left join MetodosPago m on m.Id = p.MetodoPagoId
		left join Usuarios u on u.Id = p.UsuarioId
		where not p.Anulado and n.Estado = 'CONFIRMADA' and p.Fecha >= ? and p.Fecha < ?
		order by p.Id`, zona.AUtc(primero), zona.AUtc(ultimo.AddDate(0, 0, 1)))
	if err != nil {
		return Reporte{}, err
	}
	for i := range cobros {
		cobros[i].dia = reporteDiaDe(cobros[i].Fecha)
	}

	var clientes, rutas, metodos, cobradores []string
	for _, a := range todas {
		clientes, rutas = append(clientes, a.Cliente), append(rutas, a.Ruta)
	}
	for _, c := range cobros {
		clientes, rutas = append(clientes, c.Cliente), append(rutas, c.Ruta)
		metodos, cobradores = append(metodos, c.Metodo), append(cobradores, c.Cobrador)
	}
	// Los tramos van en su orden (de reciente a vencido), no por nombre.
	tramos := ReporteFiltro{Clave: "antiguedad", Titulo: "Antigüedad"}
	for _, t := range reporteTramos {
		tramos.Opciones = append(tramos.Opciones, ReporteOpcion{Valor: t.nombre, Texto: t.nombre})
	}
	filtros := []ReporteFiltro{
		reporteFiltro("cliente", "Cliente", clientes),
		reporteFiltro("ruta", "Ruta", rutas),
		tramos,
		reporteFiltro("metodo", "Método de pago", metodos),
		reporteFiltro("cobrador", "Cobrador", cobradores),
	}

	es := func(clave, valor string) bool { f := d.Filtro(clave); return f == "" || f == valor }
	deuda := reporteDonde(todas, func(a reporteDeuda) bool {
		return es("cliente", a.Cliente) && es("ruta", a.Ruta) && es("antiguedad", a.tramo)
	})
	cobrado := reporteDonde(cobros, func(c reporteCobro) bool {
		return es("cliente", c.Cliente) && es("ruta", c.Ruta) && es("metodo", c.Metodo) && es("cobrador", c.Cobrador)
	})

	saldoDe := func(a reporteDeuda) net.Decimal { return a.saldo }
	montoDe := func(c reporteCobro) net.Decimal { return c.Monto }
	saldo := reporteCol("saldo", "Saldo", reporteColOpc{tipo: TipoMoneda, suma: true, destacada: true, ancho: 74})
	monto := reporteCol("monto", "Monto", reporteColOpc{tipo: TipoMoneda, suma: true, destacada: true, ancho: 74})
	entero := func(clave, titulo string, suma bool, ancho float64) ReporteColumna {
		return reporteCol(clave, titulo, reporteColOpc{tipo: TipoEntero, suma: suma, ancho: ancho})
	}

	var columnas []ReporteColumna
	var filas []*ReporteFila
	switch vista {
	case "deuda_cliente", "deuda_ruta":
		porCliente := vista == "deuda_cliente"
		grupos := reporteAgrupar(deuda, func(a reporteDeuda) string {
			if porCliente {
				return a.Cliente
			}
			return a.Ruta
		})
		reporteMayorPrimero(grupos, func(g reporteGrupo[string, reporteDeuda]) net.Decimal { return reporteSuma(g.Items, saldoDe) })
		if porCliente {
			columnas = []ReporteColumna{reporteCol("nombre", "Cliente", reporteColOpc{apoyo: "ruta"}), entero("notas", "Notas", true, 50),
				entero("dias", "Días (la más vieja)", false, 80), saldo}
		} else {
			columnas = []ReporteColumna{reporteCol("nombre", "Ruta", reporteColOpc{}), entero("clientes", "Clientes", true, 60),
				entero("notas", "Notas", true, 50), saldo}
		}
		for _, g := range grupos {
			total := reporteR2(reporteSuma(g.Items, saldoDe))
			if porCliente {
				dias := 0
				for _, a := range g.Items {
					dias = max(dias, a.dias)
				}
				filas = append(filas, reporteFila(g.Clave, "nombre", g.Clave, "ruta", g.Items[0].Ruta, "notas", len(g.Items),
					"dias", dias, "saldo", total))
			} else {
				filas = append(filas, reporteFila(g.Clave, "nombre", g.Clave,
					"clientes", reporteDistintos(g.Items, func(a reporteDeuda) string { return a.Cliente }),
					"notas", len(g.Items), "saldo", total))
			}
		}
	case "cobros":
		columnas = []ReporteColumna{reporteCol("fecha", "Fecha", reporteColOpc{tipo: TipoFecha, ancho: 64}),
			reporteCol("nota", "Nota", reporteColOpc{ancho: 66}), reporteCol("cliente", "Cliente", reporteColOpc{apoyo: "ruta"}),
			reporteCol("metodo", "Método", reporteColOpc{ancho: 90}), reporteCol("cobrador", "Cobrador", reporteColOpc{}), monto}
		lista := slices.Clone(cobrado)
		slices.SortStableFunc(lista, func(a, b reporteCobro) int {
			if c := b.dia.Compare(a.dia); c != 0 {
				return c
			}
			return int(b.ID - a.ID)
		})
		for _, c := range lista {
			filas = append(filas, reporteFila(strconv.FormatInt(c.ID, 10), "fecha", reporteDia(c.dia), "nota", c.Nota,
				"cliente", c.Cliente, "ruta", c.Ruta, "metodo", c.Metodo, "cobrador", c.Cobrador, "monto", reporteR2(c.Monto)))
		}
	case "cobros_metodo", "cobros_cobrador":
		porMetodo := vista == "cobros_metodo"
		titulo := "Cobrador"
		if porMetodo {
			titulo = "Método"
		}
		columnas = []ReporteColumna{reporteCol("nombre", titulo, reporteColOpc{}), entero("cobros", "Cobros", true, 60), monto}
		grupos := reporteAgrupar(cobrado, func(c reporteCobro) string {
			if porMetodo {
				return c.Metodo
			}
			return c.Cobrador
		})
		reporteMayorPrimero(grupos, func(g reporteGrupo[string, reporteCobro]) net.Decimal { return reporteSuma(g.Items, montoDe) })
		for _, g := range grupos {
			filas = append(filas, reporteFila(g.Clave, "nombre", g.Clave, "cobros", len(g.Items),
				"monto", reporteR2(reporteSuma(g.Items, montoDe))))
		}
	default:
		columnas = []ReporteColumna{reporteCol("fecha", "Fecha", reporteColOpc{tipo: TipoFecha, ancho: 64}),
			reporteCol("nota", "Nota", reporteColOpc{ancho: 66}), reporteCol("cliente", "Cliente", reporteColOpc{apoyo: "ruta"}),
			entero("dias", "Días", false, 44),
			reporteCol("total", "Total", reporteColOpc{tipo: TipoMoneda, suma: true, ancho: 70}),
			reporteCol("pagado", "Pagado", reporteColOpc{tipo: TipoMoneda, suma: true, ancho: 70}), saldo}
		lista := slices.Clone(deuda)
		slices.SortStableFunc(lista, func(a, b reporteDeuda) int { return b.dias - a.dias })
		for _, a := range lista {
			filas = append(filas, reporteFila(strconv.FormatInt(a.ID, 10), "fecha", reporteDia(a.dia), "nota", a.Numero,
				"cliente", a.Cliente, "ruta", a.Ruta, "dias", a.dias, "total", reporteR2(a.Total), "pagado", reporteR2(a.Pagado),
				"saldo", reporteR2(a.saldo)))
		}
	}

	porCobrar := reporteSuma(deuda, saldoDe)
	vieja := reporteSuma(reporteDonde(deuda, func(a reporteDeuda) bool { return a.dias > 30 }), saldoDe)
	tonoVieja := "success"
	if vieja.Signo() > 0 {
		tonoVieja = "danger"
	}
	r := Reporte{Titulo: "Reporte de cobranza", Vista: vista, Vistas: vistas, Columnas: columnas, Filas: filas, Filtros: filtros,
		Resumen: []ReporteResumen{
			reporteResumen("Por cobrar", porCobrar, "", "warning", reporteTexto(strconv.Itoa(len(deuda))+" notas · "+
				strconv.Itoa(reporteDistintos(deuda, func(a reporteDeuda) string { return a.Cliente }))+" clientes")),
			reporteResumen("Más de 30 días", vieja, "", tonoVieja, nil),
			reporteResumen("Cobrado", reporteSuma(cobrado, montoDe), "", "success", reporteTexto("En las fechas elegidas")),
			reporteResumen("Cobros", net.DeEntero(int64(len(cobrado))), TipoEntero, "neutral", nil),
		}}
	reporteConFechas(&r, primero, ultimo)
	return r, nil
}
