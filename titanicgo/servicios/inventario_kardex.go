package servicios

import (
	"context"
	"slices"
	"sort"
	"strings"
	"time"

	"go.laravel.com/db"

	"app/support/net"
	"app/support/zona"
)

// El kardex: todo lo que entró y salió, con el saldo que dejó (InventarioService en .NET, sección Kardex).
// Sale de dos fuentes: los movimientos y lo que reservan los pedidos, que no mueve stock pero lo compromete.

const (
	inventarioKardexVigente = "VIGENTE"
	inventarioKardexAnulado = "ANULADO"
	inventarioMotivoReserva = "Reserva de pedido"
)

type KardexRespuesta struct {
	ID                   int64       `json:"id"`
	Fecha                net.Fecha   `json:"fecha"`
	Documento            string      `json:"documento"`
	TipoDocumento        string      `json:"tipoDocumento"`
	Motivo               string      `json:"motivo"`
	Tipo                 string      `json:"tipo"`
	ProductoID           int64       `json:"productoId"`
	Producto             string      `json:"producto"`
	UnidadBase           string      `json:"unidadBase"`
	Almacen              string      `json:"almacen"`
	Presentacion         *string     `json:"presentacion"`
	CantidadPresentacion net.Decimal `json:"cantidadPresentacion"`
	Cantidad             net.Decimal `json:"cantidad"`
	CostoUnitario        net.Decimal `json:"costoUnitario"`
	CostoTotal           net.Decimal `json:"costoTotal"`
	SaldoAnterior        net.Decimal `json:"saldoAnterior"`
	Saldo                net.Decimal `json:"saldo"`
	ValorizadoAnterior   net.Decimal `json:"valorizadoAnterior"`
	Valorizado           net.Decimal `json:"valorizado"`
	Anulado              bool        `json:"anulado"`
}

type ResumenKardexRespuesta struct {
	Entradas int64 `json:"entradas"`
	Salidas  int64 `json:"salidas"`
}

// inventarioFilaKardex es un renglón del libro, venga de un movimiento o de una reserva.
type inventarioFilaKardex struct {
	ID                   int64       `db:"Id"`
	Fecha                net.Fecha   `db:"Fecha"`
	Documento            *string     `db:"Documento"`
	TipoDocumento        *string     `db:"TipoDocumento"`
	Anulado              bool        `db:"Anulado"`
	Motivo               *string     `db:"Motivo"`
	Tipo                 string      `db:"Tipo"`
	ProductoID           int64       `db:"ProductoId"`
	Producto             *string     `db:"Producto"`
	UnidadBase           *string     `db:"UnidadBase"`
	AlmacenID            int64       `db:"AlmacenId"`
	Almacen              *string     `db:"Almacen"`
	Presentacion         *string     `db:"Presentacion"`
	CantidadPresentacion net.Decimal `db:"CantidadPresentacion"`
	Cantidad             net.Decimal `db:"Cantidad"`
	CostoUnitario        net.Decimal `db:"CostoUnitario"`
	CostoTotal           net.Decimal `db:"CostoTotal"`
}

type inventarioSaldo struct{ cantidad, valor net.Decimal }

type inventarioClave struct{ producto, almacen int64 }

type inventarioMovimientoSaldo struct {
	ID         int64       `db:"Id"`
	Fecha      net.Fecha   `db:"Fecha"`
	ProductoID int64       `db:"ProductoId"`
	AlmacenID  int64       `db:"AlmacenId"`
	Tipo       string      `db:"Tipo"`
	Cantidad   net.Decimal `db:"Cantidad"`
	CostoTotal net.Decimal `db:"CostoTotal"`
}

const inventarioMovimientosKardexSQL = `select m.Id, m.Fecha, doc.Numero as Documento, doc.Tipo as TipoDocumento,
	doc.Estado = 'ANULADO' as Anulado, mo.Nombre as Motivo, m.Tipo, m.ProductoId, p.Nombre as Producto,
	u.Codigo as UnidadBase, m.AlmacenId, a.Nombre as Almacen, pr.Nombre as Presentacion,
	m.CantidadPresentacion, m.Cantidad, m.CostoUnitario, m.CostoTotal
	from MovimientosInventario m
	join DocumentosInventario doc on doc.Id = m.DocumentoId
	join MotivosMovimiento mo on mo.Id = m.MotivoId
	join Productos p on p.Id = m.ProductoId
	join UnidadesMedida u on u.Id = p.UnidadBaseId
	join Almacenes a on a.Id = m.AlmacenId
	left join ProductoPresentaciones pr on pr.Id = m.PresentacionId`

// Una reserva: el id va en negativo para no chocar con el de un movimiento en la misma lista.
const inventarioReservasKardexSQL = `select -d.Id as Id, pe.Fecha, pe.Numero as Documento, '' as TipoDocumento,
	pe.Estado = 'ANULADO' as Anulado, 'Reserva de pedido' as Motivo, 'RESERVA' as Tipo, d.ProductoId,
	p.Nombre as Producto, u.Codigo as UnidadBase, pe.AlmacenId, a.Nombre as Almacen, pr.Nombre as Presentacion,
	d.CantidadPresentacion, d.Cantidad, 0 as CostoUnitario, 0 as CostoTotal
	from PedidoDetalle d
	join Pedidos pe on pe.Id = d.PedidoId
	join Productos p on p.Id = d.ProductoId
	join UnidadesMedida u on u.Id = p.UnidadBaseId
	join Almacenes a on a.Id = pe.AlmacenId
	left join ProductoPresentaciones pr on pr.Id = d.PresentacionId`

// ListarKardex es una página del kardex. El saldo es un acumulado del libro entero, así que además de las filas
// de la página se lee con cuánto entra cada producto y los movimientos de en medio.
func ListarKardex(ctx context.Context, c ConsultaTabla, almacenID *int64) (Pagina[KardexRespuesta], error) {
	whereMov, argsMov := inventarioFiltrosMovimientos(c, almacenID)
	whereRes, argsRes := inventarioFiltrosReservas(c, almacenID)

	totalMov, err := db.SelectOne[int](ctx, "select count(*) from ("+inventarioMovimientosKardexSQL+whereMov+") t", argsMov...)
	if err != nil {
		return Pagina[KardexRespuesta]{}, err
	}
	totalRes, err := db.SelectOne[int](ctx, "select count(*) from ("+inventarioReservasKardexSQL+whereRes+") t", argsRes...)
	if err != nil {
		return Pagina[KardexRespuesta]{}, err
	}

	// El kardex es un libro cronológico: el único orden que admite es por fecha.
	desc := c.Descendente()
	saltar, hasta := c.Desplazamiento(), c.Desplazamiento()+c.PorPaginaSegura()
	ordenMov, ordenRes := " order by m.Fecha, m.Id", " order by pe.Fecha, -d.Id"
	if desc {
		ordenMov, ordenRes = " order by m.Fecha desc, m.Id desc", " order by pe.Fecha desc, -d.Id desc"
	}
	movimientos, err := db.Select[inventarioFilaKardex](ctx, inventarioMovimientosKardexSQL+whereMov+ordenMov+" limit ?",
		append(argsMov, hasta)...)
	if err != nil {
		return Pagina[KardexRespuesta]{}, err
	}
	reservas, err := db.Select[inventarioFilaKardex](ctx, inventarioReservasKardexSQL+whereRes+ordenRes+" limit ?",
		append(argsRes, hasta)...)
	if err != nil {
		return Pagina[KardexRespuesta]{}, err
	}

	mezcla := append(movimientos, reservas...)
	sort.SliceStable(mezcla, func(i, j int) bool {
		a, b := mezcla[i], mezcla[j]
		if !a.Fecha.Equal(b.Fecha.Time) {
			return a.Fecha.Before(b.Fecha.Time) != desc
		}
		return (a.ID < b.ID) != desc
	})
	items := mezcla[min(saltar, len(mezcla)):min(saltar+c.PorPaginaSegura(), len(mezcla))]

	aperturas := map[inventarioClave]inventarioSaldo{}
	intermedios := []inventarioMovimientoSaldo{}
	if len(items) > 0 {
		cronologico := slices.Clone(items)
		sort.SliceStable(cronologico, func(i, j int) bool { return inventarioAntes(cronologico[i], cronologico[j]) })
		primera, ultima := cronologico[0], cronologico[len(cronologico)-1]

		// El saldo es del libro entero, no de lo filtrado, pero solo de los productos y almacenes de la página.
		productos, almacenes := []int64{}, []int64{}
		for _, f := range items {
			productos, almacenes = append(productos, f.ProductoID), append(almacenes, f.AlmacenID)
		}
		libro, argsLibro := ` from MovimientosInventario where (? is null or AlmacenId = ?)
			and ProductoId in (?) and AlmacenId in (?)`, []any{almacenID, almacenID, db.In(productos), db.In(almacenes)}

		// Los movimientos reales entre la primera y la última fila, estén o no en la página.
		intermedios, err = db.Select[inventarioMovimientoSaldo](ctx,
			"select Id, Fecha, ProductoId, AlmacenId, Tipo, Cantidad, CostoTotal"+libro+
				` and (Fecha > ? or (Fecha = ? and Id >= ?)) and (Fecha < ? or (Fecha = ? and Id <= ?))`,
			append(argsLibro, primera.Fecha, primera.Fecha, primera.ID, ultima.Fecha, ultima.Fecha, ultima.ID)...)
		if err != nil {
			return Pagina[KardexRespuesta]{}, err
		}

		// Con qué saldo entra la página: todo lo anterior al renglón más viejo. Solo cuentan los movimientos.
		type previo struct {
			ProductoID int64       `db:"ProductoId"`
			AlmacenID  int64       `db:"AlmacenId"`
			Saldo      net.Decimal `db:"Saldo"`
			Valor      net.Decimal `db:"Valor"`
		}
		previos, err := db.Select[previo](ctx, `select ProductoId, AlmacenId,
			sum(case when Tipo = 'ENTRADA' then Cantidad else -Cantidad end) as Saldo,
			sum(case when Tipo = 'ENTRADA' then CostoTotal else -CostoTotal end) as Valor`+libro+
			` and (Fecha < ? or (Fecha = ? and Id < ?)) group by ProductoId, AlmacenId`,
			append(argsLibro, primera.Fecha, primera.Fecha, primera.ID)...)
		if err != nil {
			return Pagina[KardexRespuesta]{}, err
		}
		for _, p := range previos {
			aperturas[inventarioClave{p.ProductoID, p.AlmacenID}] = inventarioSaldo{p.Saldo, p.Valor}
		}
	}

	// Se recorre el libro real (los movimientos intermedios) más las reservas de la página, que no mueven nada,
	// siempre de lo más viejo a lo más nuevo: es el único orden en el que un acumulado tiene sentido.
	recorrido := make([]inventarioMovimientoSaldo, 0, len(intermedios))
	recorrido = append(recorrido, intermedios...)
	for _, f := range items {
		if f.Tipo == InvReserva {
			recorrido = append(recorrido, inventarioMovimientoSaldo{f.ID, f.Fecha, f.ProductoID, f.AlmacenID, f.Tipo, f.Cantidad, f.CostoTotal})
		}
	}
	sort.SliceStable(recorrido, func(i, j int) bool {
		a, b := recorrido[i], recorrido[j]
		if !a.Fecha.Equal(b.Fecha.Time) {
			return a.Fecha.Before(b.Fecha.Time)
		}
		return a.ID < b.ID
	})
	saldos := aperturas
	antes, despues := map[int64]inventarioSaldo{}, map[int64]inventarioSaldo{}
	for _, m := range recorrido {
		clave := inventarioClave{m.ProductoID, m.AlmacenID}
		previo := inventarioSaldoDe(saldos, clave)
		nuevo := inventarioAplicar(previo, m.Tipo, m.Cantidad, m.CostoTotal)
		saldos[clave] = nuevo
		antes[m.ID], despues[m.ID] = previo, nuevo
	}

	lista := make([]KardexRespuesta, len(items))
	for i, f := range items {
		lista[i] = inventarioKardexRespuesta(f, antes[f.ID], despues[f.ID])
	}
	return Pagina[KardexRespuesta]{Items: lista, Total: totalMov + totalRes, Pagina: c.PaginaSegura(), PorPagina: c.PorPaginaSegura()}, nil
}

func ResumenKardex(ctx context.Context, almacenID *int64) (ResumenKardexRespuesta, error) {
	var r ResumenKardexRespuesta
	var err error
	r.Entradas, err = db.SelectOne[int64](ctx, "select count(*) from MovimientosInventario where (? is null or AlmacenId = ?) and Tipo = 'ENTRADA'", almacenID, almacenID)
	if err != nil {
		return r, err
	}
	r.Salidas, err = db.SelectOne[int64](ctx, "select count(*) from MovimientosInventario where (? is null or AlmacenId = ?) and Tipo = 'SALIDA'", almacenID, almacenID)
	return r, err
}

// Kardex es el que no pagina (lo pide la app): el último mes por defecto, nunca más de un año, y cada producto
// arranca con el saldo que traía antes del rango. Se devuelve del más nuevo al más viejo.
func Kardex(ctx context.Context, productoID, almacenID *int64, desde, hasta *time.Time) ([]KardexRespuesta, error) {
	inicio, fin := inventarioRangoUtc(desde, hasta)
	movimientos, err := db.Select[inventarioFilaKardex](ctx, inventarioMovimientosKardexSQL+
		` where (? is null or m.ProductoId = ?) and (? is null or m.AlmacenId = ?) and m.Fecha >= ? and m.Fecha <= ?
		order by m.Fecha, m.Id`, productoID, productoID, almacenID, almacenID, inicio, fin.Add(-100*time.Nanosecond))
	if err != nil {
		return nil, err
	}
	saldos := map[inventarioClave]inventarioSaldo{}
	if len(movimientos) > 0 {
		ids := []int64{}
		for _, m := range movimientos {
			ids = append(ids, m.ProductoID)
		}
		type previo struct {
			ProductoID int64       `db:"ProductoId"`
			AlmacenID  int64       `db:"AlmacenId"`
			Cantidad   net.Decimal `db:"Cantidad"`
			Valor      net.Decimal `db:"Valor"`
		}
		previos, err := db.Select[previo](ctx, `select ProductoId, AlmacenId,
			sum(case when Tipo = 'ENTRADA' then Cantidad else -Cantidad end) as Cantidad,
			sum(case when Tipo = 'ENTRADA' then CostoTotal else -CostoTotal end) as Valor
			from MovimientosInventario where Fecha < ? and ProductoId in (?) and (? is null or AlmacenId = ?)
			group by ProductoId, AlmacenId`, inicio, db.In(ids), almacenID, almacenID)
		if err != nil {
			return nil, err
		}
		for _, p := range previos {
			saldos[inventarioClave{p.ProductoID, p.AlmacenID}] = inventarioSaldo{p.Cantidad, p.Valor}
		}
	}

	lista := make([]KardexRespuesta, len(movimientos))
	for i, m := range movimientos {
		clave := inventarioClave{m.ProductoID, m.AlmacenID}
		previo := inventarioSaldoDe(saldos, clave)
		// Este kardex sigue siendo solo de movimientos: la entrada suma y la salida resta.
		nuevo := inventarioAplicar(previo, m.Tipo, m.Cantidad, m.CostoTotal)
		saldos[clave] = nuevo
		lista[len(movimientos)-1-i] = inventarioKardexRespuesta(m, previo, nuevo)
	}
	return lista, nil
}

// inventarioRangoUtc es Zona.RangoUtc: días de Perú como límites UTC; sin "hasta" es hoy, sin "desde" los
// últimos 30 días, y nunca más de 366.
func inventarioRangoUtc(desde, hasta *time.Time) (time.Time, time.Time) {
	dia := func(t time.Time) time.Time { return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC) }
	ultimo := zona.Hoy()
	if hasta != nil {
		ultimo = dia(*hasta)
	}
	primero := ultimo.AddDate(0, 0, -30)
	if desde != nil {
		primero = dia(*desde)
	}
	if primero.After(ultimo) {
		primero, ultimo = ultimo, primero
	}
	if ultimo.Sub(primero).Hours()/24 > 366 {
		primero = ultimo.AddDate(0, 0, -366)
	}
	return zona.AUtc(primero), zona.AUtc(ultimo.AddDate(0, 0, 1))
}

// inventarioAplicar es el saldo después de un movimiento, en cantidad y en plata. Una entrada suma lo que costó;
// una salida resta lo que costaba la capa que consumió. Una reserva no mueve nada.
func inventarioAplicar(antes inventarioSaldo, tipo string, cantidad, costoTotal net.Decimal) inventarioSaldo {
	switch tipo {
	case InvReserva:
		return antes
	case InvEntrada:
		return inventarioSaldo{antes.cantidad.Mas(cantidad), antes.valor.Mas(costoTotal)}
	}
	return inventarioSaldo{antes.cantidad.Menos(cantidad), antes.valor.Menos(costoTotal)}
}

func inventarioSaldoDe(saldos map[inventarioClave]inventarioSaldo, clave inventarioClave) inventarioSaldo {
	if s, ok := saldos[clave]; ok {
		return s
	}
	return inventarioSaldo{net.DeEntero(0), net.DeEntero(0)}
}

func inventarioAntes(a, b inventarioFilaKardex) bool {
	if !a.Fecha.Equal(b.Fecha.Time) {
		return a.Fecha.Before(b.Fecha.Time)
	}
	return a.ID < b.ID
}

func inventarioKardexRespuesta(f inventarioFilaKardex, antes, despues inventarioSaldo) KardexRespuesta {
	if antes.cantidad.Decimal == (net.Decimal{}).Decimal && antes.valor.Decimal == (net.Decimal{}).Decimal {
		antes = inventarioSaldo{net.DeEntero(0), net.DeEntero(0)}
	}
	return KardexRespuesta{
		ID: f.ID, Fecha: f.Fecha, Documento: inventarioDeref(f.Documento), TipoDocumento: inventarioDeref(f.TipoDocumento),
		Motivo: inventarioDeref(f.Motivo), Tipo: f.Tipo, ProductoID: f.ProductoID, Producto: inventarioDeref(f.Producto),
		UnidadBase: inventarioDeref(f.UnidadBase), Almacen: inventarioDeref(f.Almacen), Presentacion: f.Presentacion,
		CantidadPresentacion: f.CantidadPresentacion, Cantidad: f.Cantidad, CostoUnitario: f.CostoUnitario,
		CostoTotal: f.CostoTotal, SaldoAnterior: antes.cantidad, Saldo: despues.cantidad,
		ValorizadoAnterior: InventarioRedondear(antes.valor, 2), Valorizado: InventarioRedondear(despues.valor, 2), Anulado: f.Anulado,
	}
}

// inventarioFiltrosMovimientos es el buscador y los filtros de la tabla sobre los movimientos.
func inventarioFiltrosMovimientos(c ConsultaTabla, almacenID *int64) (string, []any) {
	where, args := " where (? is null or m.AlmacenId = ?)", []any{almacenID, almacenID}
	if texto := c.TextoBuscado(); texto != "" {
		like := Like(texto)
		where += " and (p.Nombre like ? or doc.Numero like ? or mo.Nombre like ? or a.Nombre like ?)"
		args = append(args, like, like, like, like)
	}
	if v := c.ValorDe("producto"); v != "" {
		where, args = where+" and p.Nombre = ?", append(args, v)
	}
	if v := c.ValorDe("motivo"); v != "" {
		where, args = where+" and mo.Nombre = ?", append(args, v)
	}
	if v := c.ValorDe("almacen"); v != "" {
		where, args = where+" and a.Nombre = ?", append(args, v)
	}
	if v := c.ValorDe("documento"); v != "" {
		where, args = where+" and doc.Numero like ?", append(args, Like(v))
	}
	if v := c.ValorDe("tipoDocumento"); v != "" {
		where, args = where+" and doc.Tipo = ?", append(args, v)
	}
	// Filtrar por RESERVA no deja ningún movimiento: son de la otra fuente.
	if v := c.ValorDe("tipo"); v != "" {
		where, args = where+" and m.Tipo = ?", append(args, v)
	}
	// El estado de la fila es el de su documento: ANULADO o VIGENTE.
	if v := c.ValorDe("estado"); v != "" {
		if v == inventarioKardexAnulado {
			where += " and doc.Estado = 'ANULADO'"
		} else {
			where += " and doc.Estado <> 'ANULADO'"
		}
	}
	desde, hasta := inventarioRangoFechas(c, "fecha")
	if desde != nil {
		where, args = where+" and m.Fecha >= ?", append(args, *desde)
	}
	if hasta != nil {
		where, args = where+" and m.Fecha <= ?", append(args, *hasta)
	}
	return where, args
}

// inventarioFiltrosReservas: lo que un pedido aparta, como un renglón más del libro. Salen los pedidos que
// pidieron reserva, incluso los ya convertidos o anulados: es el historial, no la foto de lo apartado.
func inventarioFiltrosReservas(c ConsultaTabla, almacenID *int64) (string, []any) {
	where := " where pe.ReservaStock = 1 and d.Anulado = 0 and pe.AlmacenId is not null and (? is null or pe.AlmacenId = ?)"
	args := []any{almacenID, almacenID}
	if texto := c.TextoBuscado(); texto != "" {
		like := Like(texto)
		where += " and (p.Nombre like ? or pe.Numero like ? or a.Nombre like ? or 'Reserva de pedido' like ?)"
		args = append(args, like, like, like, like)
	}
	if v := c.ValorDe("producto"); v != "" {
		where, args = where+" and p.Nombre = ?", append(args, v)
	}
	if v := c.ValorDe("almacen"); v != "" {
		where, args = where+" and a.Nombre = ?", append(args, v)
	}
	if v := c.ValorDe("documento"); v != "" {
		where, args = where+" and pe.Numero like ?", append(args, Like(v))
	}
	// Una reserva no nace de ningún documento, su motivo es siempre el mismo y su tipo también: si se filtra
	// por otro, esta fuente no aporta nada.
	if c.ValorDe("tipoDocumento") != "" {
		where += " and 1 = 0"
	}
	if v := c.ValorDe("motivo"); v != "" && v != inventarioMotivoReserva {
		where += " and 1 = 0"
	}
	if v := c.ValorDe("tipo"); v != "" && v != InvReserva {
		where += " and 1 = 0"
	}
	// El estado de una reserva es el de su pedido.
	if v := c.ValorDe("estado"); v != "" {
		if v == inventarioKardexAnulado {
			where += " and pe.Estado = 'ANULADO'"
		} else {
			where += " and pe.Estado <> 'ANULADO'"
		}
	}
	desde, hasta := inventarioRangoFechas(c, "fecha")
	if desde != nil {
		where, args = where+" and pe.Fecha >= ?", append(args, *desde)
	}
	if hasta != nil {
		where, args = where+" and pe.Fecha <= ?", append(args, *hasta)
	}
	return where, args
}

// inventarioRangoFechas son los dos extremos de un filtro de fecha. El "hasta" se estira al final del día:
// quien filtra hasta el 5 no espera perder lo del 5 a las 3 p. m.
func inventarioRangoFechas(c ConsultaTabla, columna string) (*time.Time, *time.Time) {
	f := c.Filtro(columna)
	if f == nil {
		return nil, nil
	}
	var desde, hasta *time.Time
	if f.Valor != nil {
		if t, ok := InventarioFecha(*f.Valor); ok {
			desde = &t
		}
	}
	if f.ValorHasta != nil {
		if t, ok := InventarioFecha(*f.ValorHasta); ok {
			fin := time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC).AddDate(0, 0, 1).Add(-100 * time.Nanosecond)
			hasta = &fin
		}
	}
	return desde, hasta
}

// InventarioFecha lee una fecha como DateTime.TryParse: "2026-12-05", con hora o ISO.
func InventarioFecha(texto string) (time.Time, bool) {
	texto = strings.TrimSpace(texto)
	for _, formato := range []string{"2006-01-02", "2006-01-02T15:04:05.9999999", "2006-01-02T15:04", "2006-01-02 15:04:05",
		time.RFC3339Nano, "02/01/2006", "2/1/2006"} {
		if t, err := time.Parse(formato, texto); err == nil {
			return t.UTC(), true
		}
	}
	return time.Time{}, false
}
