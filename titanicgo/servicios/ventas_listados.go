package servicios

import (
	"context"
	"strings"

	"go.laravel.com/db"

	"app/models"
	"app/support/net"
)

// Los listados paginados, resúmenes y opciones de filtro de pedidos, notas de venta y cuentas por cobrar.

// ventaOrden es el "order by" pedido con el Id de desempate en el mismo sentido; sin columna conocida, por fecha.
func ventaOrden(c ConsultaTabla, t string, columnas map[string]string) string {
	return compraOrden(c, t, columnas)
}

func ventaRango(c ConsultaTabla, t string, where string, args []any) (string, []any) {
	desde, hasta := inventarioRangoFechas(c, "fecha")
	if desde != nil {
		where += " and " + t + ".Fecha >= ?"
		args = append(args, *desde)
	}
	if hasta != nil {
		where += " and " + t + ".Fecha <= ?"
		args = append(args, *hasta)
	}
	return where, args
}

// ------------------------------------------------------------------ Pedidos

const ventaSqlPedidoFila = `select p.Id, p.Numero, p.ClienteId, coalesce(cl.Nombre, '') as Cliente, r.Nombre as Ruta,
	cl.DiaVisita, p.Fecha, p.Estado, p.CondicionPago, u.Nombre as Usuario, p.ReservaStock, p.AlmacenId,
	a.Nombre as Almacen,
	(select n.Id from NotasVenta n where n.PedidoId = p.Id and n.Estado <> 'ANULADA' order by n.Id limit 1) as NotaVentaId,
	(select n.Numero from NotasVenta n where n.PedidoId = p.Id and n.Estado <> 'ANULADA' order by n.Id limit 1) as NotaVentaNumero,
	coalesce((select sum(d.CantidadPresentacion * d.PrecioPresentacion) from PedidoDetalle d
		where d.PedidoId = p.Id and d.Anulado = 0), 0) as Total `

const ventaSqlPedidoDesde = `from Pedidos p left join Clientes cl on cl.Id = p.ClienteId left join Rutas r on r.Id = cl.RutaId
	left join Usuarios u on u.Id = p.UsuarioId left join Almacenes a on a.Id = p.AlmacenId where `

func ListarPedidos(ctx context.Context, c ConsultaTabla) (Pagina[PedidoFila], error) {
	alcance, err := ventaAlcanceDe(ctx, "fact.pedidos")
	if err != nil {
		return Pagina[PedidoFila]{}, err
	}
	where, args := alcance.filtro("p", "cl")
	if buscar := c.TextoBuscado(); buscar != "" {
		where += " and (p.Numero like ? or cl.Nombre like ? or cl.Documento like ?)"
		args = append(args, Like(buscar), Like(buscar), Like(buscar))
	}
	if numero := c.ValorDe("numero"); numero != "" {
		where += " and p.Numero like ?"
		args = append(args, Like(numero))
	}
	if cliente := c.ValorDe("cliente"); cliente != "" {
		where += " and cl.Nombre like ?"
		args = append(args, Like(cliente))
	}
	if estado := c.ValorDe("estado"); estado != "" {
		where += " and p.Estado = ?"
		args = append(args, estado)
	}
	if ruta := c.ValorDe("ruta"); ruta != "" {
		where += " and r.Nombre = ?"
		args = append(args, ruta)
	}
	if dia := c.ValorDe("diaVisita"); dia != "" {
		where += " and cl.DiaVisita = ?"
		args = append(args, *clienteNormalizarDia(&dia))
	}
	// "Convertido" es el que ya tiene una venta vigente.
	if convertido := c.ValorDe("notaVentaNumero"); convertido != "" {
		existe := "exists (select 1 from NotasVenta n where n.PedidoId = p.Id and n.Estado <> 'ANULADA')"
		if strings.EqualFold(convertido, "Convertido") {
			where += " and " + existe
		} else {
			where += " and not " + existe
		}
	}
	where, args = ventaRango(c, "p", where, args)
	orden := ventaOrden(c, "p", map[string]string{"numero": "p.Numero", "cliente": "cl.Nombre", "estado": "p.Estado",
		"total": "coalesce((select sum(d.Cantidad * d.PrecioUnitario) from PedidoDetalle d where d.PedidoId = p.Id and d.Anulado = 0), 0)"})

	total, err := db.SelectOne[int](ctx, "select count(*) "+ventaSqlPedidoDesde+where, args...)
	if err != nil {
		return Pagina[PedidoFila]{}, err
	}
	filas, err := db.Select[PedidoFila](ctx, ventaSqlPedidoFila+ventaSqlPedidoDesde+where+" order by "+orden+" limit ? offset ?",
		append(args, c.PorPaginaSegura(), c.Desplazamiento())...)
	if err != nil {
		return Pagina[PedidoFila]{}, err
	}
	ids := make([]int64, len(filas))
	for i := range filas {
		ids[i] = filas[i].ID
		filas[i].Total = filas[i].Total.Redondear(2)
	}
	marcas, err := ventaNoEntregados(ctx, ids)
	if err != nil {
		return Pagina[PedidoFila]{}, err
	}
	for i := range filas {
		if m, ok := marcas[filas[i].ID]; ok && filas[i].NotaVentaID == nil {
			motivo := m.Motivo
			filas[i].NoEntregadoMotivo, filas[i].NoEntregadoObservacion = &motivo, m.Observacion
		}
	}
	return Pagina[PedidoFila]{Items: ventaVacio(filas), Total: total, Pagina: c.PaginaSegura(), PorPagina: c.PorPaginaSegura()}, nil
}

// Los contadores se acotan igual que la lista: si no, arriba diría "40 pedidos" y abajo se verían tres.
func ResumenDePedidos(ctx context.Context) (ResumenPedidos, error) {
	alcance, err := ventaAlcanceDe(ctx, "fact.pedidos")
	if err != nil {
		return ResumenPedidos{}, err
	}
	where, args := alcance.filtro("p", "cl")
	return db.SelectOne[ResumenPedidos](ctx, `select count(*) as Total, coalesce(sum(p.Estado = ?), 0) as Pendientes,
		coalesce(sum(p.Estado = ?), 0) as Confirmados from Pedidos p left join Clientes cl on cl.Id = p.ClienteId where `+where,
		append([]any{PedidoPendiente, PedidoConfirmado}, args...)...)
}

func OpcionesPedidos(ctx context.Context) (OpcionesFiltroVentas, error) {
	alcance, err := ventaAlcanceDe(ctx, "fact.pedidos")
	if err != nil {
		return OpcionesFiltroVentas{}, err
	}
	where, args := alcance.filtro("p", "cl")
	desde := " from Pedidos p join Clientes cl on cl.Id = p.ClienteId left join Rutas r on r.Id = cl.RutaId where " + where
	o := OpcionesFiltroVentas{Mercados: []string{}}
	if o.Clientes, err = db.Select[string](ctx, "select distinct cl.Nombre"+desde+" order by cl.Nombre", args...); err != nil {
		return o, err
	}
	o.Rutas, err = db.Select[string](ctx, "select distinct r.Nombre"+desde+" and r.Id is not null order by r.Nombre", args...)
	o.Clientes, o.Rutas = ventaVacio(o.Clientes), ventaVacio(o.Rutas)
	return o, err
}

// ------------------------------------------------------------------ Notas de venta

const ventaSqlCpePrincipal = `(select c.%s from ComprobantesElectronicos c where c.NotaVentaId = n.Id and c.Tipo in ('01', '03')
	order by (c.Estado = 'RECHAZADO'), c.Id desc limit 1)`

var ventaSqlNotaFila = `select n.Id, n.Numero, n.ClienteId, coalesce(cl.Nombre, '') as Cliente, r.Nombre as Ruta,
	m.Nombre as Mercado, n.PedidoId, pe.Numero as PedidoNumero, n.Fecha, n.Estado, n.FormaPago, u.Nombre as Usuario,
	` + VentaSqlTotal + ` as Total, ` + VentaSqlPagado + ` as TotalPagado,
	` + strings.ReplaceAll(ventaSqlCpePrincipal, "%s", "Id") + ` as ComprobanteId,
	` + strings.ReplaceAll(ventaSqlCpePrincipal, "%s", "Tipo") + ` as ComprobanteTipo,
	` + strings.ReplaceAll(ventaSqlCpePrincipal, "c.%s", "concat(c.Serie, '-', c.Numero)") + ` as ComprobanteNumero,
	` + strings.ReplaceAll(ventaSqlCpePrincipal, "%s", "Estado") + ` as ComprobanteEstado,
	(select count(*) from ComprobantesElectronicos c where c.NotaVentaId = n.Id and c.Tipo = '07' and c.Estado <> 'RECHAZADO') as NotasCredito,
	(select count(*) from ComprobantesElectronicos c where c.NotaVentaId = n.Id and c.Tipo = '08' and c.Estado <> 'RECHAZADO') as NotasDebito `

const ventaSqlNotaDesde = `from NotasVenta n left join Clientes cl on cl.Id = n.ClienteId left join Rutas r on r.Id = cl.RutaId
	left join Mercados m on m.Id = cl.MercadoId left join Pedidos pe on pe.Id = n.PedidoId
	left join Usuarios u on u.Id = n.UsuarioId where `

func ventaPaginaNotas(ctx context.Context, c ConsultaTabla, where string, args []any, orden string) (Pagina[NotaVentaFila], error) {
	total, err := db.SelectOne[int](ctx, "select count(*) "+ventaSqlNotaDesde+where, args...)
	if err != nil {
		return Pagina[NotaVentaFila]{}, err
	}
	filas, err := db.Select[NotaVentaFila](ctx, ventaSqlNotaFila+ventaSqlNotaDesde+where+" order by "+orden+" limit ? offset ?",
		append(args, c.PorPaginaSegura(), c.Desplazamiento())...)
	if err != nil {
		return Pagina[NotaVentaFila]{}, err
	}
	ventaRedondearFilas(filas)
	return Pagina[NotaVentaFila]{Items: ventaVacio(filas), Total: total, Pagina: c.PaginaSegura(), PorPagina: c.PorPaginaSegura()}, nil
}

func ventaRedondearFilas(filas []NotaVentaFila) {
	for i := range filas {
		filas[i].Total = filas[i].Total.Redondear(2)
		filas[i].TotalPagado = filas[i].TotalPagado.Redondear(2)
	}
}

const ventaSqlConCpe = "exists (select 1 from ComprobantesElectronicos c where c.NotaVentaId = n.Id and "

func ListarNotasVenta(ctx context.Context, c ConsultaTabla) (Pagina[NotaVentaFila], error) {
	alcance, err := ventaAlcanceDe(ctx, "fact.notaventa")
	if err != nil {
		return Pagina[NotaVentaFila]{}, err
	}
	where, args := alcance.filtro("n", "cl")
	where += " and n.SoloComprobante = 0"
	if buscar := c.TextoBuscado(); buscar != "" {
		where += " and (n.Numero like ? or cl.Nombre like ? or cl.Documento like ? or pe.Numero like ?)"
		args = append(args, Like(buscar), Like(buscar), Like(buscar), Like(buscar))
	}
	if numero := c.ValorDe("numero"); numero != "" {
		where += " and n.Numero like ?"
		args = append(args, Like(numero))
	}
	if cliente := c.ValorDe("cliente"); cliente != "" {
		where += " and cl.Nombre like ?"
		args = append(args, Like(cliente))
	}
	if estado := c.ValorDe("estado"); estado != "" {
		where += " and n.Estado = ?"
		args = append(args, estado)
	}
	if forma := c.ValorDe("formaPago"); forma != "" {
		where += " and n.FormaPago = ?"
		args = append(args, forma)
	}
	if usuario := c.ValorDe("usuario"); usuario != "" {
		where += " and u.Nombre = ?"
		args = append(args, usuario)
	}
	// "Directa" es la que no viene de confirmar un pedido.
	if origen := c.ValorDe("pedidoNumero"); origen != "" {
		if strings.EqualFold(origen, "Directa") {
			where += " and n.PedidoId is null"
		} else {
			where += " and n.PedidoId is not null"
		}
	}
	// La rechazada no cuenta como facturada: la venta se puede volver a emitir.
	switch c.ValorDe("comprobante") {
	case "Sin comprobante":
		where += " and not " + ventaSqlConCpe + "c.Tipo in ('01', '03') and c.Estado <> 'RECHAZADO')"
	case "Factura":
		where += " and " + ventaSqlConCpe + "c.Tipo = '01' and c.Estado <> 'RECHAZADO')"
	case "Boleta":
		where += " and " + ventaSqlConCpe + "c.Tipo = '03' and c.Estado <> 'RECHAZADO')"
	case "Con problema en SUNAT":
		where += " and " + ventaSqlConCpe + "c.Tipo in ('01', '03') and c.Estado <> 'ACEPTADO')" +
			" and not " + ventaSqlConCpe + "c.Tipo in ('01', '03') and c.Estado = 'ACEPTADO')"
	}
	switch c.ValorDe("notas") {
	case "Con nota de crédito":
		where += " and " + ventaSqlConCpe + "c.Tipo = '07' and c.Estado <> 'RECHAZADO')"
	case "Con nota de débito":
		where += " and " + ventaSqlConCpe + "c.Tipo = '08' and c.Estado <> 'RECHAZADO')"
	case "Sin notas":
		where += " and not " + ventaSqlConCpe + "c.Tipo in ('07', '08') and c.Estado <> 'RECHAZADO')"
	}
	where, args = ventaRango(c, "n", where, args)
	orden := ventaOrden(c, "n", map[string]string{"numero": "n.Numero", "cliente": "cl.Nombre", "estado": "n.Estado",
		"total": "coalesce((select sum(d.Cantidad * d.PrecioUnitario) from NotaVentaDetalle d where d.NotaVentaId = n.Id and d.Anulado = 0), 0)"})
	return ventaPaginaNotas(ctx, c, where, args, orden)
}

func ResumenDeNotasVenta(ctx context.Context) (ResumenNotasVenta, error) {
	alcance, err := ventaAlcanceDe(ctx, "fact.notaventa")
	if err != nil {
		return ResumenNotasVenta{}, err
	}
	where, args := alcance.filtro("n", "cl")
	desde := " from NotasVenta n left join Clientes cl on cl.Id = n.ClienteId left join Usuarios u on u.Id = n.UsuarioId where " +
		where + " and n.SoloComprobante = 0"
	type fila struct {
		Total       int `db:"Total"`
		Confirmadas int `db:"Confirmadas"`
	}
	f, err := db.SelectOne[fila](ctx, "select count(*) as Total, coalesce(sum(n.Estado = ?), 0) as Confirmadas"+desde,
		append([]any{models.NotaVentaConfirmada}, args...)...)
	if err != nil {
		return ResumenNotasVenta{}, err
	}
	vendido, err := db.SelectOne[net.Decimal](ctx, `select coalesce(sum(d.Cantidad * d.PrecioUnitario), 0) from NotaVentaDetalle d
		where d.Anulado = 0 and d.NotaVentaId in (select n.Id`+desde+" and n.Estado = ?)",
		append(args, models.NotaVentaConfirmada)...)
	if err != nil {
		return ResumenNotasVenta{}, err
	}
	r := ResumenNotasVenta{Total: f.Total, Confirmadas: f.Confirmadas, TotalVendido: vendido}
	r.Vendedores, err = db.Select[string](ctx, "select distinct u.Nombre"+desde+" and u.Id is not null order by u.Nombre", args...)
	r.Vendedores = ventaVacio(r.Vendedores)
	return r, err
}

func OpcionesNotasVenta(ctx context.Context) (OpcionesFiltroVentas, error) {
	alcance, err := ventaAlcanceDe(ctx, "fact.notaventa")
	if err != nil {
		return OpcionesFiltroVentas{}, err
	}
	where, args := alcance.filtro("n", "cl")
	clientes, err := db.Select[string](ctx, "select distinct cl.Nombre from NotasVenta n join Clientes cl on cl.Id = n.ClienteId where "+
		where+" and n.SoloComprobante = 0 order by cl.Nombre", args...)
	return OpcionesFiltroVentas{Clientes: ventaVacio(clientes), Rutas: []string{}, Mercados: []string{}}, err
}

// ------------------------------------------------------------------ Cuentas por cobrar

// Las notas a crédito que todavía deben algo: la cuenta de la nota (líneas menos recojos, a centavos) contra lo
// pagado vigente. Lo devuelto ya viene descontado del detalle al aprobarse.
var ventaSqlDebe = "n.Estado = 'CONFIRMADA' and n.FormaPago = 'CREDITO' and round(" + VentaSqlTotal + ", 2) > " + VentaSqlPagado

func ListarCuentasPorCobrar(ctx context.Context, c ConsultaTabla) (Pagina[NotaVentaFila], error) {
	where, args := ventaSqlDebe, []any{}
	if buscar := c.TextoBuscado(); buscar != "" {
		where += " and (n.Numero like ? or cl.Nombre like ? or cl.Documento like ?)"
		args = append(args, Like(buscar), Like(buscar), Like(buscar))
	}
	if numero := c.ValorDe("numero"); numero != "" {
		where += " and n.Numero like ?"
		args = append(args, Like(numero))
	}
	if cliente := c.ValorDe("cliente"); cliente != "" {
		where += " and cl.Nombre like ?"
		args = append(args, Like(cliente))
	}
	if ruta := c.ValorDe("ruta"); ruta != "" {
		where += " and r.Nombre = ?"
		args = append(args, ruta)
	}
	if mercado := c.ValorDe("mercado"); mercado != "" {
		where += " and m.Nombre = ?"
		args = append(args, mercado)
	}
	where, args = ventaRango(c, "n", where, args)
	orden := ventaOrden(c, "n", map[string]string{"numero": "n.Numero", "cliente": "cl.Nombre",
		"saldo": "(" + VentaSqlTotal + " - " + VentaSqlPagado + ")"})
	return ventaPaginaNotas(ctx, c, where, args, orden)
}

func ResumenCuentasPorCobrar(ctx context.Context) (ResumenCuentas, error) {
	filas, err := db.Select[NotaVentaFila](ctx, ventaSqlNotaFila+ventaSqlNotaDesde+ventaSqlDebe)
	if err != nil {
		return ResumenCuentas{}, err
	}
	facturado, cubierto := ventaCero(), ventaCero()
	for _, f := range filas {
		facturado = facturado.Mas(f.Total.Redondear(2))
		cubierto = cubierto.Mas(f.TotalPagado.Redondear(2))
	}
	return ResumenCuentas{Cuentas: len(filas), TotalFacturado: facturado, TotalCubierto: cubierto,
		TotalPendiente: facturado.Menos(cubierto)}, nil
}

func OpcionesCuentasPorCobrar(ctx context.Context) (OpcionesFiltroVentas, error) {
	desde := " from NotasVenta n join Clientes cl on cl.Id = n.ClienteId left join Rutas r on r.Id = cl.RutaId " +
		"left join Mercados m on m.Id = cl.MercadoId where " + ventaSqlDebe
	var o OpcionesFiltroVentas
	var err error
	if o.Clientes, err = db.Select[string](ctx, "select distinct cl.Nombre"+desde+" order by cl.Nombre"); err != nil {
		return o, err
	}
	if o.Rutas, err = db.Select[string](ctx, "select distinct r.Nombre"+desde+" and r.Id is not null order by r.Nombre"); err != nil {
		return o, err
	}
	o.Mercados, err = db.Select[string](ctx, "select distinct m.Nombre"+desde+" and m.Id is not null order by m.Nombre")
	o.Clientes, o.Rutas, o.Mercados = ventaVacio(o.Clientes), ventaVacio(o.Rutas), ventaVacio(o.Mercados)
	return o, err
}

// CuentasPorCobrar son las notas que deben, completas y de la más vieja a la más nueva (sin comprobante).
func CuentasPorCobrar(ctx context.Context) ([]NotaVentaRespuesta, error) {
	return ventaNotas(ctx, "n.Id in (select n.Id from NotasVenta n where "+ventaSqlDebe+") order by n.Fecha, n.Id", nil, false)
}
