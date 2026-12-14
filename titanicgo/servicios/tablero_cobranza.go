package servicios

import (
	"context"
	"sort"
	"time"

	"go.laravel.com/db"

	"app/support/net"
	"app/support/zona"
)

type TableroDeudor struct {
	Cliente string      `json:"cliente"`
	Saldo   net.Decimal `json:"saldo"`
	Notas   int         `json:"notas"`
	Dias    int         `json:"dias"`
}

// TableroDeudaDia es un día de la deuda de los clientes: lo fiado, lo cobrado de lo fiado y cuánto se debía
// al cerrar el día.
type TableroDeudaDia struct {
	Fecha   net.Fecha   `json:"fecha"`
	Fiado   net.Decimal `json:"fiado"`
	Cobrado net.Decimal `json:"cobrado"`
	Saldo   net.Decimal `json:"saldo"`
}

type TableroCobranza struct {
	Desde           net.Fecha         `json:"desde"`
	Hasta           net.Fecha         `json:"hasta"`
	TotalPorCobrar  net.Decimal       `json:"totalPorCobrar"`
	Cuentas         int               `json:"cuentas"`
	Clientes        int               `json:"clientes"`
	Antiguedad      []TableroItem     `json:"antiguedad"`
	Deudores        []TableroDeudor   `json:"deudores"`
	CobradoPeriodo  net.Decimal       `json:"cobradoPeriodo"`
	Metodos         []string          `json:"metodos"`
	Cobros          []TableroCobroDia `json:"cobros"`
	CreditoOtorgado net.Decimal       `json:"creditoOtorgado"`
	Evolucion       []TableroDeudaDia `json:"evolucion"`
	PorRuta         []TableroItem     `json:"porRuta"`
	PorCobrador     []TableroItem     `json:"porCobrador"`
	PorMetodo       []TableroItem     `json:"porMetodo"`
}

// tableroMovimiento es un cobro o un pago con su método: lo que se reparte por día y por método.
type tableroMovimiento struct {
	Fecha   time.Time   `db:"Fecha"`
	Monto   net.Decimal `db:"Monto"`
	Metodo  string      `db:"Metodo"`
	Usuario *string     `db:"Usuario"`
	Credito bool        `db:"Credito"`
}

func TableroDeCobranza(ctx context.Context, desde, hasta *time.Time) (TableroCobranza, error) {
	periodo, err := TableroRango(desde, hasta)
	if err != nil {
		return TableroCobranza{}, err
	}
	primero, ultimo := periodo.Primero, periodo.Ultimo
	hoy := zona.Hoy()
	inicio, fin := zona.AUtc(primero), zona.AUtc(ultimo.AddDate(0, 0, 1))

	// Lo que todavía se debe: la misma regla de Cuentas por cobrar, crédito vigente cuyo detalle vale más que
	// lo pagado. Se filtra en MySQL para que solo viajen las notas abiertas, no todo el historial.
	type abierta struct {
		Fecha     time.Time   `db:"Fecha"`
		ClienteID int64       `db:"ClienteId"`
		Cliente   *string     `db:"Cliente"`
		Ruta      *string     `db:"Ruta"`
		Total     net.Decimal `db:"Total"`
		Pagado    net.Decimal `db:"Pagado"`

		nombre, ruta string
		saldo        net.Decimal
		dias         int
	}
	abiertas, err := db.Select[abierta](ctx, `select * from (select n.Fecha, n.ClienteId, cl.Nombre as Cliente,
		r.Nombre as Ruta,
		coalesce((select sum(d.Cantidad * d.PrecioUnitario) from NotaVentaDetalle d
			where d.NotaVentaId = n.Id and not d.Anulado), 0.0) as Total,
		coalesce((select sum(p.Monto) from PagoVenta p where p.NotaVentaId = n.Id and not p.Anulado), 0.0) as Pagado
		from NotasVenta n
		join Clientes cl on cl.Id = n.ClienteId
		left join Rutas r on r.Id = cl.RutaId
		where n.Estado = 'CONFIRMADA' and n.FormaPago = 'CREDITO') x where x.Total > x.Pagado`)
	if err != nil {
		return TableroCobranza{}, err
	}
	deudas := make([]tableroDeuda, len(abiertas))
	clientes := map[int64]bool{}
	for i := range abiertas {
		a := &abiertas[i]
		a.nombre = tableroTexto(a.Cliente, tableroSinCliente)
		a.ruta = tableroTexto(a.Ruta, tableroSinRuta)
		a.saldo = a.Total.Menos(a.Pagado)
		a.dias = max(0, tableroDias(TableroDiaDe(a.Fecha), hoy))
		deudas[i] = tableroDeuda{a.saldo, a.dias}
		clientes[a.ClienteID] = true
	}
	saldo := func(a abierta) net.Decimal { return a.saldo }

	deudores := []TableroDeudor{}
	for _, g := range tableroAgrupar(abiertas, func(a abierta) int64 { return a.ClienteID }) {
		d := TableroDeudor{Cliente: g.filas[0].nombre, Saldo: tableroR2(tableroSumar(g.filas, saldo)), Notas: len(g.filas)}
		for _, a := range g.filas {
			d.Dias = max(d.Dias, a.dias)
		}
		deudores = append(deudores, d)
	}
	sort.SliceStable(deudores, func(a, b int) bool { return deudores[a].Saldo.Cmp(deudores[b].Saldo.Decimal) > 0 })

	// Lo cobrado en el período, por día y por método.
	cobros, err := db.Select[tableroMovimiento](ctx, `select p.Fecha, p.Monto, mp.Nombre as Metodo,
		u.Nombre as Usuario, n.FormaPago = 'CREDITO' as Credito
		from PagoVenta p
		join NotasVenta n on n.Id = p.NotaVentaId
		join MetodosPago mp on mp.Id = p.MetodoPagoId
		left join Usuarios u on u.Id = p.UsuarioId
		where not p.Anulado and n.Estado = 'CONFIRMADA' and p.Fecha >= ? and p.Fecha < ?`, inicio, fin)
	if err != nil {
		return TableroCobranza{}, err
	}
	dias := tableroDias(primero, ultimo) + 1
	metodos, serie := tableroPorMetodo(cobros, periodo)

	// Cómo se movió la deuda: se parte de lo que se debía al empezar el período (todo lo fiado antes, menos lo
	// cobrado de eso antes) y cada día se le suma lo fiado y se le resta lo cobrado de lo fiado.
	fiadoAntes, err := tableroSuma(ctx, `select coalesce(sum(d.Cantidad * d.PrecioUnitario), 0.0) from NotasVenta n
		join NotaVentaDetalle d on d.NotaVentaId = n.Id
		where n.Estado = 'CONFIRMADA' and n.FormaPago = 'CREDITO' and n.Fecha < ? and not d.Anulado`, inicio)
	if err != nil {
		return TableroCobranza{}, err
	}
	cobradoAntes, err := tableroSuma(ctx, `select coalesce(sum(p.Monto), 0.0) from PagoVenta p
		join NotasVenta n on n.Id = p.NotaVentaId
		where not p.Anulado and n.Estado = 'CONFIRMADA' and n.FormaPago = 'CREDITO' and p.Fecha < ?`, inicio)
	if err != nil {
		return TableroCobranza{}, err
	}
	type fiada struct {
		Fecha time.Time   `db:"Fecha"`
		Total net.Decimal `db:"Total"`
	}
	fiadas, err := db.Select[fiada](ctx, `select n.Fecha,
		coalesce((select sum(d.Cantidad * d.PrecioUnitario) from NotaVentaDetalle d
			where d.NotaVentaId = n.Id and not d.Anulado), 0.0) as Total
		from NotasVenta n
		where n.Estado = 'CONFIRMADA' and n.FormaPago = 'CREDITO' and n.Fecha >= ? and n.Fecha < ?`, inicio, fin)
	if err != nil {
		return TableroCobranza{}, err
	}
	fiadoPorDia := map[time.Time]net.Decimal{}
	credito := tableroCero()
	for _, g := range tableroAgrupar(fiadas, func(f fiada) time.Time { return TableroDiaDe(f.Fecha) }) {
		total := tableroSumar(g.filas, func(f fiada) net.Decimal { return f.Total })
		fiadoPorDia[g.clave] = total
		credito = credito.Mas(total)
	}
	cobradoFiadoPorDia := map[time.Time]net.Decimal{}
	for _, c := range cobros {
		if c.Credito {
			dia := TableroDiaDe(c.Fecha)
			v, ok := cobradoFiadoPorDia[dia]
			if !ok {
				v = tableroCero()
			}
			cobradoFiadoPorDia[dia] = v.Mas(c.Monto)
		}
	}
	corrido := fiadoAntes.Menos(cobradoAntes)
	evolucion := make([]TableroDeudaDia, dias)
	for i := range evolucion {
		dia := primero.AddDate(0, 0, i)
		fiado, ok := fiadoPorDia[dia]
		if !ok {
			fiado = tableroCero()
		}
		cobrado, ok := cobradoFiadoPorDia[dia]
		if !ok {
			cobrado = tableroCero()
		}
		corrido = corrido.Mas(fiado.Menos(cobrado))
		evolucion[i] = TableroDeudaDia{Fecha: periodo.Fecha(dia), Fiado: tableroR2(fiado), Cobrado: tableroR2(cobrado),
			Saldo: tableroR2(corrido)}
	}

	r := TableroCobranza{
		Desde:           periodo.Desde(),
		Hasta:           periodo.Hasta(),
		TotalPorCobrar:  tableroR2(tableroSumar(abiertas, saldo)),
		Cuentas:         len(abiertas),
		Clientes:        len(clientes),
		Antiguedad:      tableroAntiguedad(deudas),
		Deudores:        tableroPrimeros(deudores, 8),
		CobradoPeriodo:  tableroR2(tableroSumar(cobros, tableroMonto)),
		Metodos:         metodos,
		Cobros:          serie,
		CreditoOtorgado: tableroR2(credito),
		Evolucion:       evolucion,
		PorRuta:         []TableroItem{},
	}
	for _, g := range tableroAgrupar(abiertas, func(a abierta) string { return a.ruta }) {
		distintos := map[int64]bool{}
		for _, a := range g.filas {
			distintos[a.ClienteID] = true
		}
		r.PorRuta = append(r.PorRuta, TableroItem{Nombre: g.clave, Valor: tableroR2(tableroSumar(g.filas, saldo)),
			Cantidad: len(distintos)})
	}
	tableroOrdenarItems(r.PorRuta)
	r.PorCobrador = tableroItemsPor(cobros, func(c tableroMovimiento) string { return tableroTexto(c.Usuario, tableroSinUsuario) })
	r.PorCobrador = tableroPrimeros(r.PorCobrador, 8)
	r.PorMetodo = tableroItemsPor(cobros, func(c tableroMovimiento) string { return c.Metodo })
	return r, nil
}

func tableroMonto(m tableroMovimiento) net.Decimal { return m.Monto }

// tableroItemsPor suma los montos por una clave, de más a menos.
func tableroItemsPor(movimientos []tableroMovimiento, clave func(tableroMovimiento) string) []TableroItem {
	items := []TableroItem{}
	for _, g := range tableroAgrupar(movimientos, clave) {
		items = append(items, TableroItem{Nombre: g.clave, Valor: tableroR2(tableroSumar(g.filas, tableroMonto)),
			Cantidad: len(g.filas)})
	}
	tableroOrdenarItems(items)
	return items
}

// tableroPorMetodo son los métodos usados (de más a menos monto) y, por cada día del rango, lo de cada uno.
func tableroPorMetodo(movimientos []tableroMovimiento, periodo TableroPeriodo) ([]string, []TableroCobroDia) {
	type total struct {
		metodo string
		suma   net.Decimal
	}
	var totales []total
	for _, g := range tableroAgrupar(movimientos, func(m tableroMovimiento) string { return m.Metodo }) {
		totales = append(totales, total{g.clave, tableroSumar(g.filas, tableroMonto)})
	}
	sort.SliceStable(totales, func(a, b int) bool { return totales[a].suma.Cmp(totales[b].suma.Decimal) > 0 })
	metodos := make([]string, len(totales))
	for i, t := range totales {
		metodos[i] = t.metodo
	}

	type clave struct {
		dia    time.Time
		metodo string
	}
	porDia := map[clave]net.Decimal{}
	for _, m := range movimientos {
		k := clave{TableroDiaDe(m.Fecha), m.Metodo}
		v, ok := porDia[k]
		if !ok {
			v = tableroCero()
		}
		porDia[k] = v.Mas(m.Monto)
	}
	serie := make([]TableroCobroDia, periodo.Dias())
	for i := range serie {
		dia := periodo.Primero.AddDate(0, 0, i)
		valores := make([]net.Decimal, len(metodos))
		for j, m := range metodos {
			v, ok := porDia[clave{dia, m}]
			if !ok {
				v = tableroCero()
			}
			valores[j] = tableroR2(v)
		}
		serie[i] = TableroCobroDia{Fecha: periodo.Fecha(dia), Valores: valores}
	}
	return metodos, serie
}

// tableroSuma lee un solo total. EF traduce SumAsync a coalesce(sum(...), 0.0): sin filas, el cero sale con
// la escala de la columna, y así hay que escribir la consulta.
func tableroSuma(ctx context.Context, sql string, args ...any) (net.Decimal, error) {
	return db.SelectOne[net.Decimal](ctx, sql, args...)
}
