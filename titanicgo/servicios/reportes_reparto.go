package servicios

import (
	"context"
	"slices"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/db"

	"app/models"
	"app/permisos"
	"app/support/net"
	"app/support/zona"
)

/*
 * Pedidos y reparto: los pedidos tomados en las fechas (por pedido, ruta, vendedor, cliente o día) y las
 * novedades de entrega —lo que no llegó y por qué—.
 *
 * Con el mismo alcance que el gráfico: quien solo ve lo suyo, ve sus pedidos; y las novedades solo salen si
 * tiene permiso de verlas.
 */

type reportePedido struct {
	ID       int64       `db:"Id"`
	Numero   string      `db:"Numero"`
	Fecha    net.Fecha   `db:"Fecha"`
	Estado   string      `db:"Estado"`
	Cliente  string      `db:"Cliente"`
	Ruta     string      `db:"Ruta"`
	Vendedor string      `db:"Vendedor"`
	Total    net.Decimal `db:"Total"`
	Venta    *string     `db:"Venta"`
	dia      time.Time
}

type reporteNovedad struct {
	ID       int64       `db:"Id"`
	Fecha    net.Fecha   `db:"Fecha"`
	Pedido   string      `db:"Pedido"`
	Venta    *string     `db:"Venta"`
	Cliente  string      `db:"Cliente"`
	Ruta     string      `db:"Ruta"`
	Vendedor string      `db:"Vendedor"`
	Producto string      `db:"Producto"`
	Motivo   string      `db:"Motivo"`
	Importe  net.Decimal `db:"Importe"`
	Estado   string      `db:"Estado"`
	dia      time.Time
}

func reporteTextoEstadoPedido(estado string) string {
	switch estado {
	case "PENDIENTE":
		return "Pendiente"
	case "CONFIRMADO":
		return "Convertido"
	case "ANULADO":
		return "Anulado"
	}
	return estado
}

func reporteTextoNovedad(estado string) string {
	switch estado {
	case "PENDIENTE":
		return "Por revisar"
	case "RECIBIDA":
		return "Recibida"
	case "FALTANTE":
		return "Faltante"
	case "SIN_RETORNO":
		return "Sin retorno"
	}
	return estado
}

func reporteReparto(ctx context.Context, d ReporteDatos) (Reporte, error) {
	primero, ultimo, err := reporteRango(d)
	if err != nil {
		return Reporte{}, err
	}
	inicio, fin := zona.AUtc(primero), zona.AUtc(ultimo.AddDate(0, 0, 1))

	condicion := "p.Fecha >= ? and p.Fecha < ?"
	args := []any{inicio, fin}
	restringido, veNovedades := false, false
	if u := models.UsuarioActual(ctx); u != nil {
		alcance, err := permisos.Alcance(ctx, u.ID, "fact.pedidos")
		if err != nil {
			return Reporte{}, err
		}
		if alcance != permisos.AlcanceTodos {
			restringido = true
			rutas := []int64{}
			if alcance == permisos.AlcanceMisClientes {
				if rutas, err = clienteRutasDe(ctx, u.ID); err != nil {
					return Reporte{}, err
				}
			}
			if len(rutas) == 0 {
				condicion += " and p.UsuarioId = ?"
				args = append(args, u.ID)
			} else {
				condicion += " and (p.UsuarioId = ? or c.RutaId in (?))"
				args = append(args, u.ID, db.In(rutas))
			}
		}
		if veNovedades, err = permisos.Puede(ctx, u.ID, "tms.novedades", permisos.Ver); err != nil {
			return Reporte{}, err
		}
	}

	vistas := []ReporteVista{reporteV("pedido", "Por pedido"), reporteV("ruta", "Por ruta"), reporteV("vendedor", "Por vendedor"),
		reporteV("cliente", "Por cliente"), reporteV("dia", "Por día")}
	if veNovedades {
		vistas = append(vistas, reporteV("novedades", "Novedades"), reporteV("motivo", "Novedades por motivo"))
	}
	vista := reporteVistaDe(d, vistas)

	pedidos, err := db.Select[reportePedido](ctx, `select p.Id, p.Numero, p.Fecha, p.Estado,
			coalesce(c.Nombre, 'Sin cliente') as Cliente,
			case when c.Id is not null and r.Id is not null then r.Nombre else 'Sin ruta' end as Ruta,
			coalesce(u.Nombre, 'Sin asignar') as Vendedor,
			coalesce((select sum(d.CantidadPresentacion * d.PrecioPresentacion) from PedidoDetalle d
				where d.PedidoId = p.Id and not d.Anulado), 0.0) as Total,
			(select n.Numero from NotasVenta n where n.PedidoId = p.Id and n.Estado <> 'ANULADA' limit 1) as Venta
		from Pedidos p
		left join Clientes c on c.Id = p.ClienteId
		left join Rutas r on r.Id = c.RutaId
		left join Usuarios u on u.Id = p.UsuarioId
		where `+condicion+` order by p.Id`, args...)
	if err != nil {
		return Reporte{}, err
	}
	for i := range pedidos {
		pedidos[i].dia = reporteDiaDe(pedidos[i].Fecha)
	}

	novedades := []reporteNovedad{}
	if veNovedades {
		novedades, err = db.Select[reporteNovedad](ctx, `select n.Id, n.Fecha, coalesce(p.Numero, '') as Pedido,
				nv.Numero as Venta,
				case when p.Id is not null and c.Id is not null then c.Nombre else 'Sin cliente' end as Cliente,
				case when p.Id is not null and c.Id is not null and r.Id is not null then r.Nombre else 'Sin ruta' end as Ruta,
				case when p.Id is not null and u.Id is not null then u.Nombre else 'Sin asignar' end as Vendedor,
				coalesce(pr.Nombre, '') as Producto, coalesce(m.Nombre, 'Sin motivo') as Motivo, n.Importe, n.Estado
			from NovedadesEntrega n
			left join Pedidos p on p.Id = n.PedidoId
			left join Clientes c on c.Id = p.ClienteId
			left join Rutas r on r.Id = c.RutaId
			left join Usuarios u on u.Id = p.UsuarioId
			left join NotasVenta nv on nv.Id = n.NotaVentaId
			left join Productos pr on pr.Id = n.ProductoId
			left join MotivosNovedad m on m.Id = n.MotivoId
			where n.Estado <> 'ANULADA' and n.Fecha >= ? and n.Fecha < ?
			order by n.Id`, inicio, fin)
		if err != nil {
			return Reporte{}, err
		}
		for i := range novedades {
			novedades[i].dia = reporteDiaDe(novedades[i].Fecha)
		}
	}

	var rutas, vendedores, clientes, motivos []string
	var estados [][2]string
	for _, p := range pedidos {
		rutas, vendedores, clientes = append(rutas, p.Ruta), append(vendedores, p.Vendedor), append(clientes, p.Cliente)
		estados = append(estados, [2]string{p.Estado, reporteTextoEstadoPedido(p.Estado)})
	}
	for _, n := range novedades {
		motivos = append(motivos, n.Motivo)
	}
	filtros := []ReporteFiltro{
		reporteFiltro("ruta", "Ruta", rutas),
		reporteFiltro("vendedor", "Vendedor", vendedores),
		reporteFiltro("cliente", "Cliente", clientes),
		reporteFiltroOpciones("estado", "Estado", estados),
	}
	if veNovedades {
		filtros = append(filtros, reporteFiltro("motivo", "Motivo de novedad", motivos))
	}

	es := func(clave, valor string) bool { f := d.Filtro(clave); return f == "" || f == valor }
	lista := reporteDonde(pedidos, func(p reportePedido) bool {
		return es("ruta", p.Ruta) && es("vendedor", p.Vendedor) && es("cliente", p.Cliente) && es("estado", p.Estado)
	})
	noLlego := reporteDonde(novedades, func(n reporteNovedad) bool {
		return es("ruta", n.Ruta) && es("vendedor", n.Vendedor) && es("cliente", n.Cliente) && es("motivo", n.Motivo)
	})

	vigente := func(p reportePedido) bool { return p.Estado != "ANULADO" }
	totalDe := func(p reportePedido) net.Decimal { return p.Total }
	importeDe := func(n reporteNovedad) net.Decimal { return n.Importe }

	// El total de un grupo es de los pedidos vigentes: uno anulado no se vendió.
	conteos := []ReporteColumna{
		reporteCol("pedidos", "Pedidos", reporteColOpc{tipo: TipoEntero, suma: true, ancho: 54}),
		reporteCol("convertidos", "Convertidos", reporteColOpc{tipo: TipoEntero, suma: true, ancho: 66}),
		reporteCol("anulados", "Anulados", reporteColOpc{tipo: TipoEntero, suma: true, ancho: 56}),
		reporteCol("total", "Total", reporteColOpc{tipo: TipoMoneda, suma: true, destacada: true, ancho: 78}),
	}
	grupo := func(clave string, items []reportePedido, extra ...any) *ReporteFila {
		fila := reporteFila(clave, extra...)
		fila.Poner("pedidos", len(items))
		fila.Poner("convertidos", reporteCuenta(items, func(p reportePedido) bool { return p.Estado == "CONFIRMADO" }))
		fila.Poner("anulados", reporteCuenta(items, func(p reportePedido) bool { return p.Estado == "ANULADO" }))
		fila.Poner("total", reporteR2(reporteSuma(reporteDonde(items, vigente), totalDe)))
		return fila
	}
	fecha := reporteCol("fecha", "Fecha", reporteColOpc{tipo: TipoFecha, ancho: 64})

	var columnas []ReporteColumna
	var filas []*ReporteFila
	switch vista {
	case "ruta", "vendedor", "cliente":
		titulo := map[string]string{"ruta": "Ruta", "vendedor": "Vendedor", "cliente": "Cliente"}[vista]
		columnas = append([]ReporteColumna{reporteCol("nombre", titulo, reporteColOpc{})}, conteos...)
		grupos := reporteAgrupar(lista, func(p reportePedido) string {
			switch vista {
			case "ruta":
				return p.Ruta
			case "vendedor":
				return p.Vendedor
			}
			return p.Cliente
		})
		reporteMayorPrimero(grupos, func(g reporteGrupo[string, reportePedido]) net.Decimal {
			return reporteSuma(reporteDonde(g.Items, vigente), totalDe)
		})
		for _, g := range grupos {
			filas = append(filas, grupo(g.Clave, g.Items, "nombre", g.Clave))
		}
	case "dia":
		columnas = append([]ReporteColumna{reporteCol("fecha", "Fecha", reporteColOpc{tipo: TipoFecha, apoyo: "semana"})}, conteos...)
		grupos := reporteAgrupar(lista, func(p reportePedido) time.Time { return p.dia })
		slices.SortStableFunc(grupos, func(a, b reporteGrupo[time.Time, reportePedido]) int { return a.Clave.Compare(b.Clave) })
		for _, g := range grupos {
			filas = append(filas, grupo(g.Clave.Format("2006-01-02"), g.Items, "fecha", reporteDia(g.Clave),
				"semana", reporteDiaSemana(g.Clave)))
		}
	case "novedades":
		columnas = []ReporteColumna{fecha, reporteCol("pedido", "Pedido", reporteColOpc{apoyo: "venta", ancho: 70}),
			reporteCol("cliente", "Cliente", reporteColOpc{apoyo: "ruta"}), reporteCol("producto", "Producto", reporteColOpc{}),
			reporteCol("motivo", "Motivo", reporteColOpc{}), reporteCol("estado", "Estado", reporteColOpc{ancho: 70}),
			reporteCol("importe", "No entregado", reporteColOpc{tipo: TipoMoneda, suma: true, destacada: true, ancho: 76})}
		orden := slices.Clone(noLlego)
		slices.SortStableFunc(orden, func(a, b reporteNovedad) int {
			if c := b.dia.Compare(a.dia); c != 0 {
				return c
			}
			return int(b.ID - a.ID)
		})
		for _, n := range orden {
			var venta any
			if n.Venta != nil {
				venta = *n.Venta
			}
			filas = append(filas, reporteFila(strconv.FormatInt(n.ID, 10), "fecha", reporteDia(n.dia), "pedido", n.Pedido,
				"venta", venta, "cliente", n.Cliente, "ruta", n.Ruta, "producto", n.Producto, "motivo", n.Motivo,
				"estado", reporteTextoNovedad(n.Estado), "importe", reporteR2(n.Importe)))
		}
	case "motivo":
		columnas = []ReporteColumna{reporteCol("nombre", "Motivo", reporteColOpc{}),
			reporteCol("novedades", "Novedades", reporteColOpc{tipo: TipoEntero, suma: true, ancho: 66}),
			reporteCol("importe", "No entregado", reporteColOpc{tipo: TipoMoneda, suma: true, destacada: true, ancho: 76})}
		grupos := reporteAgrupar(noLlego, func(n reporteNovedad) string { return n.Motivo })
		reporteMayorPrimero(grupos, func(g reporteGrupo[string, reporteNovedad]) net.Decimal { return reporteSuma(g.Items, importeDe) })
		for _, g := range grupos {
			filas = append(filas, reporteFila(g.Clave, "nombre", g.Clave, "novedades", len(g.Items),
				"importe", reporteR2(reporteSuma(g.Items, importeDe))))
		}
	default:
		columnas = []ReporteColumna{fecha, reporteCol("nombre", "Pedido", reporteColOpc{apoyo: "venta", ancho: 70}),
			reporteCol("cliente", "Cliente", reporteColOpc{apoyo: "ruta"}), reporteCol("vendedor", "Vendedor", reporteColOpc{}),
			reporteCol("estado", "Estado", reporteColOpc{ancho: 70}),
			reporteCol("total", "Total", reporteColOpc{tipo: TipoMoneda, suma: true, destacada: true, ancho: 78})}
		orden := slices.Clone(lista)
		slices.SortStableFunc(orden, func(a, b reportePedido) int {
			if c := b.dia.Compare(a.dia); c != 0 {
				return c
			}
			return strings.Compare(b.Numero, a.Numero)
		})
		for _, p := range orden {
			var venta any
			if p.Venta != nil {
				venta = "Venta " + *p.Venta
			}
			// Un anulado se ve, pero no suma: no se vendió.
			total := net.DeEntero(0)
			if vigente(p) {
				total = reporteR2(p.Total)
			}
			filas = append(filas, reporteFila(strconv.FormatInt(p.ID, 10), "fecha", reporteDia(p.dia), "nombre", p.Numero,
				"venta", venta, "cliente", p.Cliente, "ruta", p.Ruta, "vendedor", p.Vendedor,
				"estado", reporteTextoEstadoPedido(p.Estado), "total", total))
		}
	}

	vigentes := reporteDonde(lista, vigente)
	anulados := reporteCuenta(lista, func(p reportePedido) bool { return p.Estado == "ANULADO" })
	cuarto := reporteResumen("Pendientes", net.DeEntero(int64(reporteCuenta(lista, func(p reportePedido) bool {
		return p.Estado == "PENDIENTE"
	}))), TipoEntero, "warning", nil)
	if veNovedades {
		cuarto = reporteResumen("No entregado", reporteSuma(noLlego, importeDe), "", "danger",
			reporteTexto(strconv.Itoa(len(noLlego))+" novedades"))
	}
	r := Reporte{Titulo: "Reporte de pedidos y reparto", Vista: vista, Vistas: vistas, Columnas: columnas, Filas: filas,
		Filtros: filtros,
		Resumen: []ReporteResumen{
			reporteResumen("Pedidos", net.DeEntero(int64(len(vigentes))), TipoEntero, "sys",
				reporteTexto(strconv.Itoa(anulados)+" anulados aparte")),
			reporteResumen("Convertidos a venta", net.DeEntero(int64(reporteCuenta(lista, func(p reportePedido) bool {
				return p.Estado == "CONFIRMADO"
			}))), TipoEntero, "success", nil),
			reporteResumen("Total pedido", reporteSuma(vigentes, totalDe), "", "", nil),
			cuarto,
		},
		Nota: reporteTexto("Total: lo pedido en los pedidos vigentes; los anulados se cuentan aparte y no suman."),
	}
	if restringido {
		r.Aviso = reporteTexto("Solo ves los pedidos que te tocan: el reporte no es de todo el negocio.")
	}
	reporteConFechas(&r, primero, ultimo)
	return r, nil
}
