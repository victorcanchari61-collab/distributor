package servicios

import (
	"context"
	"sort"
	"time"

	"go.laravel.com/db"

	"app/support/net"
	"app/support/zona"
)

// TableroAcreedor es un proveedor al que se le debe.
type TableroAcreedor struct {
	Proveedor string      `json:"proveedor"`
	Saldo     net.Decimal `json:"saldo"`
	Compras   int         `json:"compras"`
	Dias      int         `json:"dias"`
}

// TableroCompraDia es lo comprado un día, al contado y a crédito.
type TableroCompraDia struct {
	Fecha   net.Fecha   `json:"fecha"`
	Contado net.Decimal `json:"contado"`
	Credito net.Decimal `json:"credito"`
}

// TableroCostoProducto es cómo cambió el costo de un producto: su última compra del período contra la de
// antes, por unidad base. Variacion en %: +8.5 es que subió.
type TableroCostoProducto struct {
	Producto      string      `json:"producto"`
	Unidad        string      `json:"unidad"`
	CostoAnterior net.Decimal `json:"costoAnterior"`
	CostoActual   net.Decimal `json:"costoActual"`
	Variacion     net.Decimal `json:"variacion"`
}

type TableroCompras struct {
	Desde            net.Fecha              `json:"desde"`
	Hasta            net.Fecha              `json:"hasta"`
	TotalPorPagar    net.Decimal            `json:"totalPorPagar"`
	Cuentas          int                    `json:"cuentas"`
	Proveedores      int                    `json:"proveedores"`
	Antiguedad       []TableroItem          `json:"antiguedad"`
	Acreedores       []TableroAcreedor      `json:"acreedores"`
	PorRecibir       net.Decimal            `json:"porRecibir"`
	Comprado         net.Decimal            `json:"comprado"`
	CompradoAnterior net.Decimal            `json:"compradoAnterior"`
	Compras          int                    `json:"compras"`
	CompradoCredito  net.Decimal            `json:"compradoCredito"`
	PagadoPeriodo    net.Decimal            `json:"pagadoPeriodo"`
	Metodos          []string               `json:"metodos"`
	Pagos            []TableroCobroDia      `json:"pagos"`
	Serie            []TableroCompraDia     `json:"serie"`
	PorProveedor     []TableroItem          `json:"porProveedor"`
	PorCategoria     []TableroItem          `json:"porCategoria"`
	Costos           []TableroCostoProducto `json:"costos"`
}

// TableroDeCompras es el otro lado de Cobranza: lo que se le debe a los proveedores, lo que se compra y a
// quién, y cómo cambia lo que cuesta cada producto.
func TableroDeCompras(ctx context.Context, desde, hasta *time.Time) (TableroCompras, error) {
	periodo, err := TableroRango(desde, hasta)
	if err != nil {
		return TableroCompras{}, err
	}
	primero, ultimo := periodo.Primero, periodo.Ultimo
	hoy := zona.Hoy()
	dias := tableroDias(primero, ultimo) + 1
	inicio, fin := zona.AUtc(primero), zona.AUtc(ultimo.AddDate(0, 0, 1))
	inicioAnterior := zona.AUtc(primero.AddDate(0, 0, -dias))

	// Lo que se debe: la misma regla de Cuentas por pagar, compra a crédito no anulada cuyo total, redondeado
	// a centavos, vale más que lo pagado. Se filtra en MySQL (con su ROUND, como lo traducía EF).
	type abierta struct {
		Fecha       time.Time   `db:"Fecha"`
		ProveedorID int64       `db:"ProveedorId"`
		Proveedor   *string     `db:"Proveedor"`
		Total       net.Decimal `db:"Total"`
		Pagado      net.Decimal `db:"Pagado"`

		saldo net.Decimal
		dias  int
	}
	abiertas, err := db.Select[abierta](ctx, `select * from (select c.Fecha, c.ProveedorId, pr.Nombre as Proveedor,
		coalesce((select sum(d.Cantidad * d.CostoUnitario) from CompraDetalle d where d.CompraId = c.Id), 0.0) as Total,
		coalesce((select sum(p.Monto) from CompraPago p where p.CompraId = c.Id and not p.Anulado), 0.0) as Pagado
		from Compras c
		join Proveedores pr on pr.Id = c.ProveedorId
		where c.Estado <> 'ANULADA' and c.FormaPago = 'CREDITO') x where round(x.Total, 2) > x.Pagado`)
	if err != nil {
		return TableroCompras{}, err
	}
	deudas := make([]tableroDeuda, len(abiertas))
	proveedores := map[int64]bool{}
	for i := range abiertas {
		a := &abiertas[i]
		a.saldo = a.Total.Redondear(2).Menos(a.Pagado)
		a.dias = max(0, tableroDias(TableroDiaDe(a.Fecha), hoy))
		deudas[i] = tableroDeuda{a.saldo, a.dias}
		proveedores[a.ProveedorID] = true
	}
	saldo := func(a abierta) net.Decimal { return a.saldo }

	acreedores := []TableroAcreedor{}
	for _, g := range tableroAgrupar(abiertas, func(a abierta) int64 { return a.ProveedorID }) {
		ac := TableroAcreedor{Proveedor: tableroTexto(g.filas[0].Proveedor, tableroSinProveedor),
			Saldo: tableroR2(tableroSumar(g.filas, saldo)), Compras: len(g.filas)}
		for _, a := range g.filas {
			ac.Dias = max(ac.Dias, a.dias)
		}
		acreedores = append(acreedores, ac)
	}
	sort.SliceStable(acreedores, func(a, b int) bool { return acreedores[a].Saldo.Cmp(acreedores[b].Saldo.Decimal) > 0 })

	// Lo que se compró y todavía no llega, lo pida quien lo pida: es una foto de hoy.
	porRecibir, err := tableroSuma(ctx, `select coalesce(sum((d.Cantidad - d.CantidadRecibida) * d.CostoUnitario), 0.0)
		from Compras c join CompraDetalle d on d.CompraId = c.Id
		where c.Estado in ('PENDIENTE', 'RECIBIDA_PARCIAL') and d.Cantidad > d.CantidadRecibida`)
	if err != nil {
		return TableroCompras{}, err
	}

	// Las compras del período y las del período anterior de igual largo, para comparar.
	type compra struct {
		Fecha       time.Time   `db:"Fecha"`
		FormaPago   string      `db:"FormaPago"`
		ProveedorID int64       `db:"ProveedorId"`
		Proveedor   *string     `db:"Proveedor"`
		Total       net.Decimal `db:"Total"`
	}
	compras, err := db.Select[compra](ctx, `select c.Fecha, c.FormaPago, c.ProveedorId, pr.Nombre as Proveedor,
		coalesce((select sum(d.Cantidad * d.CostoUnitario) from CompraDetalle d where d.CompraId = c.Id), 0.0) as Total
		from Compras c
		join Proveedores pr on pr.Id = c.ProveedorId
		where c.Estado <> 'ANULADA' and c.Fecha >= ? and c.Fecha < ?`, inicioAnterior, fin)
	if err != nil {
		return TableroCompras{}, err
	}
	var delPeriodo, anteriores []compra
	for _, c := range compras {
		if c.Fecha.Before(inicio) {
			anteriores = append(anteriores, c)
		} else {
			delPeriodo = append(delPeriodo, c)
		}
	}
	total := func(c compra) net.Decimal { return c.Total }
	aCredito := func(c compra) bool { return c.FormaPago == "CREDITO" }
	alContado := func(c compra) bool { return c.FormaPago != "CREDITO" }

	porDia := map[time.Time][]compra{}
	for _, c := range delPeriodo {
		dia := TableroDiaDe(c.Fecha)
		porDia[dia] = append(porDia[dia], c)
	}
	serie := make([]TableroCompraDia, dias)
	for i := range serie {
		dia := primero.AddDate(0, 0, i)
		del := porDia[dia]
		serie[i] = TableroCompraDia{Fecha: periodo.Fecha(dia), Contado: tableroR2(tableroSumarSi(del, total, alContado)),
			Credito: tableroR2(tableroSumarSi(del, total, aCredito))}
	}

	porProveedor := []TableroItem{}
	for _, g := range tableroAgrupar(delPeriodo, func(c compra) int64 { return c.ProveedorID }) {
		porProveedor = append(porProveedor, TableroItem{Nombre: tableroTexto(g.filas[0].Proveedor, tableroSinProveedor),
			Valor: tableroR2(tableroSumar(g.filas, total)), Cantidad: len(g.filas)})
	}
	tableroOrdenarItems(porProveedor)

	type linea struct {
		Categoria *string     `db:"Categoria"`
		Importe   net.Decimal `db:"Importe"`
	}
	lineas, err := db.Select[linea](ctx, `select cat.Nombre as Categoria, d.Cantidad * d.CostoUnitario as Importe
		from Compras c
		join CompraDetalle d on d.CompraId = c.Id
		join Productos p on p.Id = d.ProductoId
		left join Categorias cat on cat.Id = p.CategoriaId
		where c.Estado <> 'ANULADA' and c.Fecha >= ? and c.Fecha < ?`, inicio, fin)
	if err != nil {
		return TableroCompras{}, err
	}
	porCategoria := []TableroItem{}
	for _, g := range tableroAgrupar(lineas, func(l linea) string { return tableroTexto(l.Categoria, tableroSinCategoria) }) {
		porCategoria = append(porCategoria, TableroItem{Nombre: g.clave,
			Valor: tableroR2(tableroSumar(g.filas, func(l linea) net.Decimal { return l.Importe })), Cantidad: len(g.filas)})
	}
	tableroOrdenarItems(porCategoria)

	// Lo pagado a proveedores en el período, por día y por método.
	pagos, err := db.Select[tableroMovimiento](ctx, `select p.Fecha, p.Monto, coalesce(mp.Nombre, 'Otro') as Metodo,
		null as Usuario, false as Credito
		from CompraPago p
		join Compras c on c.Id = p.CompraId
		left join MetodosPago mp on mp.Id = p.MetodoPagoId
		where not p.Anulado and c.Estado <> 'ANULADA' and p.Fecha >= ? and p.Fecha < ?`, inicio, fin)
	if err != nil {
		return TableroCompras{}, err
	}
	metodos, seriePagos := tableroPorMetodo(pagos, periodo)

	costos, err := tableroCostos(ctx, inicio, fin)
	if err != nil {
		return TableroCompras{}, err
	}

	return TableroCompras{
		Desde:            periodo.Desde(),
		Hasta:            periodo.Hasta(),
		TotalPorPagar:    tableroR2(tableroSumar(abiertas, saldo)),
		Cuentas:          len(abiertas),
		Proveedores:      len(proveedores),
		Antiguedad:       tableroAntiguedad(deudas),
		Acreedores:       tableroPrimeros(acreedores, 8),
		PorRecibir:       tableroR2(porRecibir),
		Comprado:         tableroR2(tableroSumar(delPeriodo, total)),
		CompradoAnterior: tableroR2(tableroSumar(anteriores, total)),
		Compras:          len(delPeriodo),
		CompradoCredito:  tableroR2(tableroSumarSi(delPeriodo, total, aCredito)),
		PagadoPeriodo:    tableroR2(tableroSumar(pagos, tableroMonto)),
		Metodos:          metodos,
		Pagos:            seriePagos,
		Serie:            serie,
		PorProveedor:     tableroPrimeros(porProveedor, 8),
		PorCategoria:     porCategoria,
		Costos:           costos,
	}, nil
}

// tableroSumarSi es Where(si).Sum(valor).
func tableroSumarSi[T any](filas []T, valor func(T) net.Decimal, si func(T) bool) net.Decimal {
	suma := tableroCero()
	for _, f := range filas {
		if si(f) {
			suma = suma.Mas(valor(f))
		}
	}
	return suma
}

// tableroCostos son los productos cuyo costo más cambió: lo que costó en su última compra del período contra
// lo que costó en la última de antes. Por unidad base, que es como se guarda el costo: así una compra por
// caja y otra por unidad se comparan con la misma vara.
func tableroCostos(ctx context.Context, inicio, fin time.Time) ([]TableroCostoProducto, error) {
	costos := []TableroCostoProducto{}
	comprados, err := db.Select[int64](ctx, `select distinct d.ProductoId from Compras c
		join CompraDetalle d on d.CompraId = c.Id
		where c.Estado <> 'ANULADA' and c.Fecha >= ? and c.Fecha < ? and d.CostoUnitario > 0.0`, inicio, fin)
	if err != nil || len(comprados) == 0 {
		return costos, err
	}

	type compraDe struct {
		Fecha         time.Time   `db:"Fecha"`
		CompraID      int64       `db:"CompraId"`
		ProductoID    int64       `db:"ProductoId"`
		Producto      string      `db:"Producto"`
		Unidad        string      `db:"Unidad"`
		CostoUnitario net.Decimal `db:"CostoUnitario"`
	}
	historial, err := db.Select[compraDe](ctx, `select c.Fecha, c.Id as CompraId, d.ProductoId, p.Nombre as Producto,
		coalesce(um.Nombre, '') as Unidad, d.CostoUnitario
		from Compras c
		join CompraDetalle d on d.CompraId = c.Id
		join Productos p on p.Id = d.ProductoId
		join UnidadesMedida um on um.Id = p.UnidadBaseId
		where c.Estado <> 'ANULADA' and c.Fecha < ? and d.CostoUnitario > 0.0 and d.ProductoId in (?)`,
		fin, db.In(comprados))
	if err != nil {
		return nil, err
	}

	for _, g := range tableroAgrupar(historial, func(h compraDe) int64 { return h.ProductoID }) {
		orden := g.filas
		sort.SliceStable(orden, func(a, b int) bool {
			if !orden[a].Fecha.Equal(orden[b].Fecha) {
				return orden[a].Fecha.After(orden[b].Fecha)
			}
			return orden[a].CompraID > orden[b].CompraID
		})
		var actual, anterior *compraDe
		for i := range orden {
			if actual == nil && !orden[i].Fecha.Before(inicio) {
				actual = &orden[i]
			}
			if anterior == nil && orden[i].Fecha.Before(inicio) {
				anterior = &orden[i]
			}
		}
		if actual == nil || anterior == nil || anterior.CostoUnitario.Cmp(actual.CostoUnitario.Decimal) == 0 {
			continue
		}
		variacion := tableroPorciento(actual.CostoUnitario.Menos(anterior.CostoUnitario), anterior.CostoUnitario)
		if variacion.Signo() == 0 {
			continue
		}
		costos = append(costos, TableroCostoProducto{Producto: actual.Producto, Unidad: actual.Unidad,
			CostoAnterior: tableroR2(anterior.CostoUnitario), CostoActual: tableroR2(actual.CostoUnitario), Variacion: variacion})
	}
	sort.SliceStable(costos, func(a, b int) bool {
		return costos[a].Variacion.Abs().Cmp(costos[b].Variacion.Abs()) > 0
	})
	return tableroPrimeros(costos, 8), nil
}
