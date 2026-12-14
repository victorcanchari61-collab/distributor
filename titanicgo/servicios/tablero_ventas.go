package servicios

import (
	"context"
	"math"
	"sort"
	"strconv"
	"time"

	"go.laravel.com/db"

	"app/support/net"
	"app/support/zona"
)

type TableroTotalesVentas struct {
	Importe  net.Decimal `json:"importe"`
	Notas    int         `json:"notas"`
	Clientes int         `json:"clientes"`
	Ticket   net.Decimal `json:"ticket"`
}

type TableroDiaVenta struct {
	Fecha           net.Fecha   `json:"fecha"`
	Importe         net.Decimal `json:"importe"`
	Notas           int         `json:"notas"`
	ImporteAnterior net.Decimal `json:"importeAnterior"`
}

// TableroAtipico es un día que se sale de lo normal del período: PICO o CAIDA.
type TableroAtipico struct {
	Indice int    `json:"indice"`
	Tipo   string `json:"tipo"`
}

// TableroMes es cómo va el mes en curso frente al pasado, y a dónde llega si sigue así.
type TableroMes struct {
	Nombre                string         `json:"nombre"`
	DiaActual             int            `json:"diaActual"`
	DiasMes               int            `json:"diasMes"`
	Acumulado             net.Decimal    `json:"acumulado"`
	Proyectado            net.Decimal    `json:"proyectado"`
	MesAnterior           net.Decimal    `json:"mesAnterior"`
	MesAnteriorMismoPunto net.Decimal    `json:"mesAnteriorMismoPunto"`
	SerieActual           []net.Decimal  `json:"serieActual"`
	SerieAnterior         []net.Decimal  `json:"serieAnterior"`
	SerieProyeccion       []*net.Decimal `json:"serieProyeccion"`
}

type TableroPareto struct {
	Nombre    string      `json:"nombre"`
	Valor     net.Decimal `json:"valor"`
	Acumulado net.Decimal `json:"acumulado"`
}

// TableroCalor es un casillero del mapa de calor: día de la semana (0 = lunes) × hora.
type TableroCalor struct {
	Dia     int         `json:"dia"`
	Hora    int         `json:"hora"`
	Importe net.Decimal `json:"importe"`
	Notas   int         `json:"notas"`
}

type TableroVentas struct {
	Desde         net.Fecha            `json:"desde"`
	Hasta         net.Fecha            `json:"hasta"`
	SoloPropio    bool                 `json:"soloPropio"`
	Actual        TableroTotalesVentas `json:"actual"`
	Anterior      TableroTotalesVentas `json:"anterior"`
	Serie         []TableroDiaVenta    `json:"serie"`
	Atipicos      []TableroAtipico     `json:"atipicos"`
	Mes           TableroMes           `json:"mes"`
	PorVendedor   []TableroItem        `json:"porVendedor"`
	PorCategoria  []TableroItem        `json:"porCategoria"`
	PorFormaPago  []TableroItem        `json:"porFormaPago"`
	TopProductos  []TableroItem        `json:"topProductos"`
	Pareto        []TableroPareto      `json:"pareto"`
	ClientesAl80  int                  `json:"clientesAl80"`
	ClientesTotal int                  `json:"clientesTotal"`
	Calor         []TableroCalor       `json:"calor"`
}

type tableroNotaVenta struct {
	ID        int64       `db:"Id"`
	Fecha     time.Time   `db:"Fecha"`
	ClienteID int64       `db:"ClienteId"`
	Cliente   *string     `db:"Cliente"`
	Vendedor  *string     `db:"Vendedor"`
	FormaPago string      `db:"FormaPago"`
	Importe   net.Decimal `db:"Importe"`

	dia  time.Time
	hora int
}

// Los meses como los escribe .NET con es-PE: con mayúscula y "Setiembre".
var tableroMeses = []string{"Enero", "Febrero", "Marzo", "Abril", "Mayo", "Junio", "Julio", "Agosto", "Setiembre",
	"Octubre", "Noviembre", "Diciembre"}

func TableroDeVentas(ctx context.Context, desde, hasta *time.Time) (TableroVentas, error) {
	periodo, err := TableroRango(desde, hasta)
	if err != nil {
		return TableroVentas{}, err
	}
	primero, ultimo := periodo.Primero, periodo.Ultimo
	dias := tableroDias(primero, ultimo) + 1
	primeroAnt := primero.AddDate(0, 0, -dias)
	ultimoAnt := primero.AddDate(0, 0, -1)

	hoy := zona.Hoy()
	inicioMes := time.Date(hoy.Year(), hoy.Month(), 1, 0, 0, 0, 0, time.UTC)
	inicioMesAnt := inicioMes.AddDate(0, -1, 0)
	diasMes := inicioMes.AddDate(0, 1, -1).Day()

	// Una sola ventana cubre todo lo que se necesita: el período, el anterior, el mes pasado y las ocho
	// semanas para el ritmo por día.
	ventanaIni := primeroAnt
	for _, f := range []time.Time{inicioMesAnt, hoy.AddDate(0, 0, -56)} {
		if f.Before(ventanaIni) {
			ventanaIni = f
		}
	}
	ventanaFin := ultimo
	if hoy.After(ventanaFin) {
		ventanaFin = hoy
	}

	alcance, err := tableroAlcanceDe(ctx, "fact.notaventa")
	if err != nil {
		return TableroVentas{}, err
	}
	filtro, filtroArgs := alcance.condicion("n")

	args := append([]any{zona.AUtc(ventanaIni), zona.AUtc(ventanaFin.AddDate(0, 0, 1))}, filtroArgs...)
	cabeceras, err := db.Select[tableroNotaVenta](ctx, `select n.Id, n.Fecha, n.ClienteId, cl.Nombre as Cliente,
		u.Nombre as Vendedor, n.FormaPago,
		coalesce((select sum(d.CantidadPresentacion * d.PrecioPresentacion) from NotaVentaDetalle d
			where d.NotaVentaId = n.Id and not d.Anulado), 0.0) as Importe
		from NotasVenta n
		join Clientes cl on cl.Id = n.ClienteId
		left join Usuarios u on u.Id = n.UsuarioId
		where n.Estado <> 'ANULADA' and n.Fecha >= ? and n.Fecha < ?`+filtro, args...)
	if err != nil {
		return TableroVentas{}, err
	}
	for i := range cabeceras {
		c := &cabeceras[i]
		c.dia = TableroDiaDe(c.Fecha)
		c.hora = zona.ALocal(c.Fecha).Hour()
	}

	type delDia struct {
		importe net.Decimal
		notas   int
	}
	porDia := map[time.Time]delDia{}
	for _, c := range cabeceras {
		v, ok := porDia[c.dia]
		if !ok {
			v.importe = tableroCero()
		}
		v.importe = v.importe.Mas(c.Importe)
		v.notas++
		porDia[c.dia] = v
	}
	importeDe := func(dia time.Time) net.Decimal {
		if v, ok := porDia[dia]; ok {
			return v.importe
		}
		return tableroCero()
	}

	var delPeriodo, delAnterior []tableroNotaVenta
	for _, c := range cabeceras {
		if !c.dia.Before(primero) && !c.dia.After(ultimo) {
			delPeriodo = append(delPeriodo, c)
		}
		if !c.dia.Before(primeroAnt) && !c.dia.After(ultimoAnt) {
			delAnterior = append(delAnterior, c)
		}
	}

	serie := make([]TableroDiaVenta, dias)
	for i := range serie {
		dia := primero.AddDate(0, 0, i)
		serie[i] = TableroDiaVenta{Fecha: periodo.Fecha(dia), Importe: tableroR2(importeDe(dia)),
			Notas: porDia[dia].notas, ImporteAnterior: tableroR2(importeDe(primeroAnt.AddDate(0, 0, i)))}
	}

	importes := map[time.Time]net.Decimal{}
	for dia, v := range porDia {
		importes[dia] = v.importe
	}

	r := TableroVentas{
		Desde:      periodo.Desde(),
		Hasta:      periodo.Hasta(),
		SoloPropio: alcance.restringe(),
		Actual:     tableroTotalesVentas(delPeriodo),
		Anterior:   tableroTotalesVentas(delAnterior),
		Serie:      serie,
		Atipicos:   tableroAtipicos(serie),
		Mes:        tableroMesEnCurso(importes, hoy, inicioMesAnt, diasMes),
	}

	for _, g := range tableroAgrupar(delPeriodo, func(c tableroNotaVenta) string { return tableroTexto(c.Vendedor, tableroSinVendedor) }) {
		r.PorVendedor = append(r.PorVendedor, TableroItem{Nombre: g.clave,
			Valor: tableroR2(tableroSumar(g.filas, tableroImporteNota)), Cantidad: len(g.filas)})
	}
	tableroOrdenarItems(r.PorVendedor)

	for _, g := range tableroAgrupar(delPeriodo, func(c tableroNotaVenta) string { return c.FormaPago }) {
		nombre := "Contado"
		if g.clave == "CREDITO" {
			nombre = "Crédito"
		}
		r.PorFormaPago = append(r.PorFormaPago, TableroItem{Nombre: nombre,
			Valor: tableroR2(tableroSumar(g.filas, tableroImporteNota)), Cantidad: len(g.filas)})
	}
	tableroOrdenarItems(r.PorFormaPago)

	// Pareto de clientes: cuántos sostienen el 80 % de lo vendido.
	type deCliente struct {
		nombre string
		valor  net.Decimal
	}
	var porCliente []deCliente
	for _, g := range tableroAgrupar(delPeriodo, func(c tableroNotaVenta) string { return tableroTexto(c.Cliente, tableroSinCliente) }) {
		porCliente = append(porCliente, deCliente{g.clave, tableroSumar(g.filas, tableroImporteNota)})
	}
	sort.SliceStable(porCliente, func(a, b int) bool { return porCliente[a].valor.Cmp(porCliente[b].valor.Decimal) > 0 })
	totalClientes := tableroSumar(porCliente, func(c deCliente) net.Decimal { return c.valor })
	acumulado := tableroCero()
	pareto := []TableroPareto{}
	for _, c := range porCliente {
		acumulado = acumulado.Mas(c.valor)
		p := TableroPareto{Nombre: c.nombre, Valor: tableroR2(c.valor), Acumulado: tableroCero()}
		if totalClientes.Signo() > 0 {
			p.Acumulado = tableroPorciento(acumulado, totalClientes)
		}
		pareto = append(pareto, p)
	}
	r.ClientesTotal = len(pareto)
	r.ClientesAl80 = len(pareto)
	ochenta := net.DeEntero(80)
	for i, p := range pareto {
		if p.Acumulado.Cmp(ochenta.Decimal) >= 0 {
			r.ClientesAl80 = i + 1
			break
		}
	}
	r.Pareto = tableroPrimeros(pareto, 15)

	// Mapa de calor: día de la semana × hora.
	type casillero struct{ dia, hora int }
	r.Calor = []TableroCalor{}
	for _, g := range tableroAgrupar(delPeriodo, func(c tableroNotaVenta) casillero { return casillero{tableroDiaSemana(c.dia), c.hora} }) {
		r.Calor = append(r.Calor, TableroCalor{Dia: g.clave.dia, Hora: g.clave.hora,
			Importe: tableroR2(tableroSumar(g.filas, tableroImporteNota)), Notas: len(g.filas)})
	}

	// Lo que se vendió, por categoría y por producto.
	type linea struct {
		Producto  string      `db:"Producto"`
		Categoria *string     `db:"Categoria"`
		Importe   net.Decimal `db:"Importe"`
	}
	args = append([]any{zona.AUtc(primero), zona.AUtc(ultimo.AddDate(0, 0, 1))}, filtroArgs...)
	lineas, err := db.Select[linea](ctx, `select p.Nombre as Producto, cat.Nombre as Categoria,
		d.CantidadPresentacion * d.PrecioPresentacion as Importe
		from NotasVenta n
		left join Clientes cl on cl.Id = n.ClienteId
		join NotaVentaDetalle d on d.NotaVentaId = n.Id
		join Productos p on p.Id = d.ProductoId
		left join Categorias cat on cat.Id = p.CategoriaId
		where n.Estado <> 'ANULADA' and n.Fecha >= ? and n.Fecha < ?`+filtro+` and not d.Anulado`, args...)
	if err != nil {
		return TableroVentas{}, err
	}
	importeLinea := func(l linea) net.Decimal { return l.Importe }
	r.PorCategoria = []TableroItem{}
	for _, g := range tableroAgrupar(lineas, func(l linea) string { return tableroTexto(l.Categoria, tableroSinCategoria) }) {
		r.PorCategoria = append(r.PorCategoria, TableroItem{Nombre: g.clave, Valor: tableroR2(tableroSumar(g.filas, importeLinea))})
	}
	tableroOrdenarItems(r.PorCategoria)
	var productos []TableroItem
	for _, g := range tableroAgrupar(lineas, func(l linea) string { return l.Producto }) {
		productos = append(productos, TableroItem{Nombre: g.clave, Valor: tableroR2(tableroSumar(g.filas, importeLinea))})
	}
	tableroOrdenarItems(productos)
	r.TopProductos = append([]TableroItem{}, tableroPrimeros(productos, 10)...)

	if r.PorVendedor == nil {
		r.PorVendedor = []TableroItem{}
	}
	if r.PorFormaPago == nil {
		r.PorFormaPago = []TableroItem{}
	}
	return r, nil
}

func tableroImporteNota(c tableroNotaVenta) net.Decimal { return c.Importe }

func tableroTexto(s *string, siNulo string) string {
	if s == nil {
		return siNulo
	}
	return *s
}

func tableroTotalesVentas(filas []tableroNotaVenta) TableroTotalesVentas {
	total := tableroSumar(filas, tableroImporteNota)
	clientes := map[int64]bool{}
	for _, f := range filas {
		clientes[f.ClienteID] = true
	}
	t := TableroTotalesVentas{Importe: tableroR2(total), Notas: len(filas), Clientes: len(clientes), Ticket: tableroCero()}
	if len(filas) > 0 {
		t.Ticket = tableroR2(compraDividir(total, net.DeEntero(int64(len(filas)))))
	}
	return t
}

// tableroAtipicos son los días que se salen de lo normal: más de dos desviaciones del promedio de los días
// que sí vendieron. Con menos de una semana de datos no se dice nada: cualquier día parecería raro.
func tableroAtipicos(serie []TableroDiaVenta) []TableroAtipico {
	var conVenta []float64
	for _, d := range serie {
		if d.Importe.Signo() > 0 {
			conVenta = append(conVenta, tableroDoble(d.Importe))
		}
	}
	atipicos := []TableroAtipico{}
	if len(conVenta) < 7 {
		return atipicos
	}
	suma := 0.0
	for _, v := range conVenta {
		suma += v
	}
	media := suma / float64(len(conVenta))
	cuadrados := 0.0
	for _, v := range conVenta {
		cuadrados += math.Pow(v-media, 2)
	}
	desviacion := math.Sqrt(cuadrados / float64(len(conVenta)))
	if desviacion <= 0 {
		return atipicos
	}
	for i, d := range serie {
		if d.Importe.Signo() <= 0 {
			continue
		}
		z := (tableroDoble(d.Importe) - media) / desviacion
		if math.Abs(z) >= 2 {
			tipo := "CAIDA"
			if z > 0 {
				tipo = "PICO"
			}
			atipicos = append(atipicos, TableroAtipico{Indice: i, Tipo: tipo})
		}
	}
	return atipicos
}

func tableroDoble(d net.Decimal) float64 {
	f, _ := strconv.ParseFloat(d.String(), 64)
	return f
}

// tableroMesEnCurso es el mes en curso contra el pasado, con la proyección del cierre.
func tableroMesEnCurso(importePorDia map[time.Time]net.Decimal, hoy, inicioMesAnt time.Time, diasMes int) TableroMes {
	de := func(dia time.Time) net.Decimal {
		if v, ok := importePorDia[dia]; ok {
			return v
		}
		return tableroCero()
	}
	inicioMes := time.Date(hoy.Year(), hoy.Month(), 1, 0, 0, 0, 0, time.UTC)
	diasMesAnt := inicioMesAnt.AddDate(0, 1, -1).Day()

	actual := []net.Decimal{}
	suma := tableroCero()
	for d := 1; d <= hoy.Day(); d++ {
		suma = suma.Mas(de(inicioMes.AddDate(0, 0, d-1)))
		actual = append(actual, tableroR2(suma))
	}
	anterior := []net.Decimal{}
	suma = tableroCero()
	for d := 1; d <= diasMesAnt; d++ {
		suma = suma.Mas(de(inicioMesAnt.AddDate(0, 0, d-1)))
		anterior = append(anterior, tableroR2(suma))
	}

	// Lo que se vende en promedio cada día de la semana, en las últimas ocho semanas cerradas. Un domingo
	// sin ventas cuenta como cero: es lo que va a pasar el próximo domingo.
	var promedioDia [7]net.Decimal
	for dow := 0; dow < 7; dow++ {
		total, cuantas := tableroCero(), 0
		for n := 1; n <= 56; n++ {
			f := hoy.AddDate(0, 0, -n)
			if tableroDiaSemana(f) == dow {
				total = total.Mas(de(f))
				cuantas++
			}
		}
		promedioDia[dow] = tableroCero()
		if cuantas > 0 {
			promedioDia[dow] = compraDividir(total, net.DeEntero(int64(cuantas)))
		}
	}

	acumulado := actual[len(actual)-1]
	faltaHoy := tableroMaximo(tableroCero(), promedioDia[tableroDiaSemana(hoy)].Menos(de(hoy)))

	proyeccion := make([]*net.Decimal, diasMes)
	a := acumulado
	proyeccion[hoy.Day()-1] = &a
	corrida := acumulado.Mas(faltaHoy)
	for d := hoy.Day() + 1; d <= diasMes; d++ {
		corrida = corrida.Mas(promedioDia[tableroDiaSemana(inicioMes.AddDate(0, 0, d-1))])
		v := tableroR2(corrida)
		proyeccion[d-1] = &v
	}

	mes := TableroMes{
		Nombre:                tableroMeses[inicioMes.Month()-1],
		DiaActual:             hoy.Day(),
		DiasMes:               diasMes,
		Acumulado:             acumulado,
		Proyectado:            acumulado,
		MesAnterior:           tableroCero(),
		MesAnteriorMismoPunto: tableroCero(),
		SerieActual:           actual,
		SerieAnterior:         anterior,
		SerieProyeccion:       proyeccion,
	}
	if ultimo := proyeccion[len(proyeccion)-1]; ultimo != nil {
		mes.Proyectado = *ultimo
	}
	if len(anterior) > 0 {
		mes.MesAnterior = anterior[len(anterior)-1]
		mes.MesAnteriorMismoPunto = anterior[min(hoy.Day(), len(anterior))-1]
	}
	return mes
}
