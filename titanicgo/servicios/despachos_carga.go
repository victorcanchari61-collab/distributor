package servicios

import (
	"context"
	"encoding/json"
	"slices"
	"strconv"
	"time"

	"go.laravel.com/db"

	"app/support/errores"
	"app/support/net"
	"app/support/zona"
)

/*
 * El reporte de carga: qué productos hay que subir al camión, sumados por mercado, producto y presentación.
 *
 * El camión se va llenando durante el día, así que el reporte se puede sacar por cortes de horario (CortesCarga en
 * .NET): el primero son los pedidos como quedaron hasta las 15:00 del día de carga, el segundo lo que se agregó
 * hasta las 17:00 y el tercero lo de ahí en adelante. Los tres suman lo mismo que el camión completo. El día de
 * carga es el de los pedidos: el más reciente anterior al día de reparto.
 */

const (
	CorteTodos   = 0
	CortePrimero = 1
	CorteSegundo = 2
	CorteTercero = 3
)

const (
	corteHoraPrimero = 15 * time.Hour
	corteHoraSegundo = 17 * time.Hour
)

func CorteValido(corte int) bool { return corte >= CortePrimero && corte <= CorteTercero }

// CorteEsAumento: los cortes 2 y 3 son aumentos y pueden traer bajas, que salen en negativo.
func CorteEsAumento(corte int) bool { return corte == CorteSegundo || corte == CorteTercero }

// CorteNombre es cómo se lee el corte en el selector y en la cabecera del papel.
func CorteNombre(corte int) string {
	switch corte {
	case CortePrimero:
		return "PRIMER CORTE — Pedidos base (00:00 - 15:00 día carga)"
	case CorteSegundo:
		return "SEGUNDO CORTE — Aumentos (15:00 - 17:00 día carga)"
	case CorteTercero:
		return "TERCER CORTE — Aumentos (17:00 - 23:59 día carga)"
	}
	return "Todos"
}

// LineaCarga es un producto en una presentación, sumado de los pedidos de un mercado.
type LineaCarga struct {
	MercadoID      int64       `json:"mercadoId"`
	Mercado        string      `json:"mercado"`
	ProductoID     int64       `json:"productoId"`
	Codigo         string      `json:"codigo"`
	Producto       string      `json:"producto"`
	CategoriaID    int64       `json:"categoriaId"`
	Categoria      string      `json:"categoria"`
	PresentacionID *int64      `json:"presentacionId"`
	Presentacion   string      `json:"presentacion"`
	Factor         net.Decimal `json:"factor"`
	UnidadCodigo   string      `json:"unidadCodigo"`
	UnidadNombre   string      `json:"unidadNombre"`
	UnidadBase     string      `json:"unidadBase"`
	Cantidad       net.Decimal `json:"cantidad"`
	EnUnidadBase   net.Decimal `json:"enUnidadBase"`
}

type OpcionMercadoCarga struct {
	ID      int64  `json:"id"`
	Nombre  string `json:"nombre"`
	Pedidos int    `json:"pedidos"`
}

type OpcionCategoriaCarga struct {
	ID        int64  `json:"id"`
	Nombre    string `json:"nombre"`
	Productos int    `json:"productos"`
}

type OpcionUnidadCarga struct {
	Codigo    string `json:"codigo"`
	Nombre    string `json:"nombre"`
	Productos int    `json:"productos"`
}

type OpcionCorteCarga struct {
	Codigo int    `json:"codigo"`
	Nombre string `json:"nombre"`
}

// OpcionesCarga es lo que se puede elegir para el reporte de carga: solo lo que ese camión lleva.
type OpcionesCarga struct {
	Mercados   []OpcionMercadoCarga   `json:"mercados"`
	Categorias []OpcionCategoriaCarga `json:"categorias"`
	Unidades   []OpcionUnidadCarga    `json:"unidades"`
	Cortes     []OpcionCorteCarga     `json:"cortes"`
}

// lineaPedidoCarga es una línea de pedido de un camión, con lo que hace falta para sumarla al reporte de carga.
type lineaPedidoCarga struct {
	ID                   int64        `db:"Id"`
	PedidoFecha          time.Time    `db:"PedidoFecha"`
	Registro             time.Time    `db:"Registro"`
	MercadoID            *int64       `db:"MercadoId"`
	Mercado              *string      `db:"Mercado"`
	ProductoID           int64        `db:"ProductoId"`
	Codigo               string       `db:"Codigo"`
	Producto             string       `db:"Producto"`
	CategoriaID          *int64       `db:"CategoriaId"`
	Categoria            *string      `db:"Categoria"`
	PresentacionID       *int64       `db:"PresentacionId"`
	Presentacion         *string      `db:"Presentacion"`
	Factor               *net.Decimal `db:"Factor"`
	UnidadCodigo         string       `db:"UnidadCodigo"`
	UnidadNombre         string       `db:"UnidadNombre"`
	UnidadBase           string       `db:"UnidadBase"`
	CantidadPresentacion net.Decimal  `db:"CantidadPresentacion"`
	Cantidad             net.Decimal  `db:"Cantidad"`
	Anulado              bool         `db:"Anulado"`
}

func despachoLineas(ctx context.Context, id int64, conAnuladas bool) ([]lineaPedidoCarga, error) {
	// Sin presentación se vendió en la unidad base: esa es su unidad.
	return db.Select[lineaPedidoCarga](ctx, `
		select l.Id, p.Fecha PedidoFecha, p.FechaCreacion Registro, c.MercadoId, m.Nombre Mercado,
			l.ProductoId, pr.Codigo, pr.Nombre Producto, pr.CategoriaId, cat.Nombre Categoria,
			l.PresentacionId, pp.Nombre Presentacion, pp.Factor,
			coalesce(up.Codigo, ub.Codigo) UnidadCodigo, coalesce(up.Nombre, ub.Nombre) UnidadNombre, ub.Codigo UnidadBase,
			l.CantidadPresentacion, l.Cantidad, l.Anulado
		from PedidoDetalle l
		join Pedidos p on p.Id = l.PedidoId
		join Clientes c on c.Id = p.ClienteId
		left join Mercados m on m.Id = c.MercadoId
		join Productos pr on pr.Id = l.ProductoId
		left join Categorias cat on cat.Id = pr.CategoriaId
		left join ProductoPresentaciones pp on pp.Id = l.PresentacionId
		left join UnidadesMedida up on up.Id = pp.UnidadId
		join UnidadesMedida ub on ub.Id = pr.UnidadBaseId
		where (? or l.Anulado = 0)
			and exists (select 1 from DespachoDetalles x where x.DespachoId = ? and x.PedidoId = l.PedidoId)
		order by l.Id`, conAnuladas, id)
}

type filaCarga struct {
	linea          lineaPedidoCarga
	presentaciones net.Decimal
	enBase         net.Decimal
}

// despachoAgruparCarga suma por mercado, producto y presentación, en el orden en que aparece cada grupo.
func despachoAgruparCarga(filas []filaCarga) []LineaCarga {
	type clave struct {
		mercado, producto, presentacion int64
		conMercado, conPresentacion     bool
	}
	orden := []clave{}
	grupos := map[clave]*LineaCarga{}
	for _, f := range filas {
		l := f.linea
		k := clave{producto: l.ProductoID}
		if l.MercadoID != nil {
			k.mercado, k.conMercado = *l.MercadoID, true
		}
		if l.PresentacionID != nil {
			k.presentacion, k.conPresentacion = *l.PresentacionID, true
		}
		g, ok := grupos[k]
		if !ok {
			g = &LineaCarga{Mercado: "Sin mercado", ProductoID: l.ProductoID, Codigo: l.Codigo, Producto: l.Producto,
				Categoria: "Sin categoría", PresentacionID: l.PresentacionID, Presentacion: l.UnidadBase,
				Factor: net.D("1"), UnidadCodigo: l.UnidadCodigo, UnidadNombre: l.UnidadNombre, UnidadBase: l.UnidadBase,
				Cantidad: net.D("0"), EnUnidadBase: net.D("0")}
			if l.MercadoID != nil {
				g.MercadoID = *l.MercadoID
			}
			if l.Mercado != nil {
				g.Mercado = *l.Mercado
			}
			if l.CategoriaID != nil {
				g.CategoriaID = *l.CategoriaID
			}
			if l.Categoria != nil {
				g.Categoria = *l.Categoria
			}
			if l.Presentacion != nil {
				g.Presentacion = *l.Presentacion
			}
			if l.Factor != nil {
				g.Factor = *l.Factor
			}
			grupos[k] = g
			orden = append(orden, k)
		}
		g.Cantidad = g.Cantidad.Mas(f.presentaciones)
		g.EnUnidadBase = g.EnUnidadBase.Mas(f.enBase)
	}
	lista := make([]LineaCarga, len(orden))
	for i, k := range orden {
		lista[i] = *grupos[k]
	}
	return lista
}

func despachoExiste(ctx context.Context, id int64) error {
	n, err := db.SelectOne[int](ctx, "select count(*) from Despachos where Id = ?", id)
	if err != nil {
		return err
	}
	if n == 0 {
		return errores.NoEncontrado("No existe el despacho %d", id)
	}
	return nil
}

// LineasCargaDespacho es todo lo que lleva el camión ahora.
func LineasCargaDespacho(ctx context.Context, id int64) ([]LineaCarga, error) {
	if err := despachoExiste(ctx, id); err != nil {
		return nil, err
	}
	lineas, err := despachoLineas(ctx, id, false)
	if err != nil {
		return nil, err
	}
	filas := make([]filaCarga, len(lineas))
	for i, l := range lineas {
		filas[i] = filaCarga{l, l.CantidadPresentacion, l.Cantidad}
	}
	return despachoAgruparCarga(filas), nil
}

// LineasCargaCorteDespacho es lo que cae en un corte, y el día de carga que se tomó.
func LineasCargaCorteDespacho(ctx context.Context, id int64, corte int) ([]LineaCarga, time.Time, error) {
	if !CorteValido(corte) {
		return nil, time.Time{}, errores.Invalido("Elige un corte válido.")
	}
	fechas, err := db.Select[net.Fecha](ctx, "select Fecha from Despachos where Id = ?", id)
	if err != nil {
		return nil, time.Time{}, err
	}
	if len(fechas) == 0 {
		return nil, time.Time{}, errores.NoEncontrado("No existe el despacho %d", id)
	}
	diaReparto := despachoDia(fechas[0].Time)

	// Con las anuladas: una línea que hoy está quitada pudo estar pedida a las 15:00, y la base tiene que contarla.
	lineas, err := despachoLineas(ctx, id, true)
	if err != nil {
		return nil, time.Time{}, err
	}

	// Un pedido tomado el mismo día de reparto no mueve el día de carga: cae en el tercer corte, con los aumentos.
	var diaCarga time.Time
	hayAnterior, hayDia := false, false
	var ultimoDia time.Time
	for _, l := range lineas {
		dia := TableroDiaDe(l.PedidoFecha)
		if !hayDia || dia.After(ultimoDia) {
			ultimoDia, hayDia = dia, true
		}
		if dia.Before(diaReparto) && (!hayAnterior || dia.After(diaCarga)) {
			diaCarga, hayAnterior = dia, true
		}
	}
	if !hayAnterior {
		if hayDia {
			diaCarga = ultimoDia
		} else {
			diaCarga = zona.Hoy()
		}
	}
	primerCorte := zona.AUtc(diaCarga.Add(corteHoraPrimero))
	segundoCorte := zona.AUtc(diaCarga.Add(corteHoraSegundo))

	historiales, err := despachoHistoriales(ctx, lineas)
	if err != nil {
		return nil, time.Time{}, err
	}

	filas := []filaCarga{}
	for _, l := range lineas {
		h := historiales[l.ID]
		actual := cantidadesCarga{l.CantidadPresentacion, l.Cantidad}
		if l.Anulado {
			actual = cantidadesCarga{net.D("0"), net.D("0")}
		}
		var c cantidadesCarga
		switch corte {
		case CortePrimero:
			c = h.en(primerCorte)
		case CorteSegundo:
			c = h.en(segundoCorte).menos(h.en(primerCorte))
		default:
			// Por diferencia con lo actual: así los tres cortes suman siempre lo mismo que el camión completo.
			c = actual.menos(h.en(segundoCorte))
		}
		if c.pres.Signo() != 0 || c.base.Signo() != 0 {
			filas = append(filas, filaCarga{l, c.pres, c.base})
		}
	}
	agrupadas := despachoAgruparCarga(filas)
	lista := make([]LineaCarga, 0, len(agrupadas))
	for _, l := range agrupadas {
		if l.Cantidad.Signo() != 0 || l.EnUnidadBase.Signo() != 0 {
			lista = append(lista, l)
		}
	}
	return lista, diaCarga, nil
}

type cantidadesCarga struct{ pres, base net.Decimal }

func (a cantidadesCarga) menos(b cantidadesCarga) cantidadesCarga {
	return cantidadesCarga{a.pres.Menos(b.pres), a.base.Menos(b.base)}
}

type puntoHistorial struct {
	desde      time.Time
	pres, base net.Decimal
	anulado    bool
}

// historialLinea es cuánto valía una línea de pedido en cada momento, según el registro de cambios: es lo único
// que guarda la hora exacta de cada aumento, baja o anulación.
type historialLinea []puntoHistorial

// en es lo que valía a esa hora; cero si el pedido todavía no existía o la línea estaba anulada.
func (h historialLinea) en(instante time.Time) cantidadesCarga {
	for i := len(h) - 1; i >= 0; i-- {
		if !h[i].desde.After(instante) {
			if h[i].anulado {
				break
			}
			return cantidadesCarga{h[i].pres, h[i].base}
		}
	}
	return cantidadesCarga{net.D("0"), net.D("0")}
}

func despachoHistoriales(ctx context.Context, lineas []lineaPedidoCarga) (map[int64]historialLinea, error) {
	resultado := map[int64]historialLinea{}
	if len(lineas) == 0 {
		return resultado, nil
	}
	ids := make([]string, len(lineas))
	for i, l := range lineas {
		ids[i] = strconv.FormatInt(l.ID, 10)
	}
	eventos, err := db.Select[struct {
		EntidadID string    `db:"EntidadId"`
		Accion    string    `db:"Accion"`
		Fecha     time.Time `db:"Fecha"`
		Antes     *string   `db:"ValoresAnteriores"`
		Nuevos    *string   `db:"ValoresNuevos"`
	}](ctx, `select EntidadId, Accion, Fecha, ValoresAnteriores, ValoresNuevos from Auditoria
		where Entidad = 'PedidoDetalle' and EntidadId in (?) order by Fecha, Id`, db.In(ids))
	if err != nil {
		return nil, err
	}
	type evento struct {
		accion string
		fecha  time.Time
		antes  valoresLinea
		nuevos valoresLinea
	}
	porLinea := map[string][]evento{}
	for _, e := range eventos {
		porLinea[e.EntidadID] = append(porLinea[e.EntidadID], evento{e.Accion, e.Fecha.UTC(), leerValoresLinea(e.Antes), leerValoresLinea(e.Nuevos)})
	}

	for _, l := range lineas {
		propios := porLinea[strconv.FormatInt(l.ID, 10)]
		var creado *evento
		var cambios []evento
		for i := range propios {
			switch propios[i].accion {
			case "Creado":
				if creado == nil {
					creado = &propios[i]
				}
			case "Actualizado":
				cambios = append(cambios, propios[i])
			}
		}

		pres, base, anulado := l.CantidadPresentacion, l.Cantidad, l.Anulado
		var desde time.Time
		if creado != nil {
			// El alta trae todos los valores: de ahí se parte.
			if creado.nuevos.pres != nil {
				pres = *creado.nuevos.pres
			}
			if creado.nuevos.base != nil {
				base = *creado.nuevos.base
			}
			anulado = creado.nuevos.anulado != nil && *creado.nuevos.anulado
			desde = creado.fecha
		} else {
			// Sin alta en el registro (una línea anterior a la bitácora): se parte de lo que valía antes del primer
			// cambio de cada dato, y se da por existente desde que se creó el pedido.
			vistoPres, vistoBase, vistoAnulado := false, false, false
			for _, c := range cambios {
				if !vistoPres && c.antes.pres != nil {
					pres, vistoPres = *c.antes.pres, true
				}
				if !vistoBase && c.antes.base != nil {
					base, vistoBase = *c.antes.base, true
				}
				if !vistoAnulado && c.antes.anulado != nil {
					anulado, vistoAnulado = *c.antes.anulado, true
				}
			}
			desde = l.Registro.UTC()
		}

		h := historialLinea{{desde, pres, base, anulado}}
		for _, c := range cambios {
			if c.nuevos.pres != nil {
				pres = *c.nuevos.pres
			}
			if c.nuevos.base != nil {
				base = *c.nuevos.base
			}
			if c.nuevos.anulado != nil {
				anulado = *c.nuevos.anulado
			}
			h = append(h, puntoHistorial{c.fecha, pres, base, anulado})
		}
		resultado[l.ID] = h
	}
	return resultado, nil
}

type valoresLinea struct {
	pres, base *net.Decimal
	anulado    *bool
}

// leerValoresLinea es lo que un registro de cambios dice de cantidad y anulación; lo que no dice, vacío.
func leerValoresLinea(texto *string) valoresLinea {
	var v valoresLinea
	if texto == nil {
		return v
	}
	var raiz map[string]json.RawMessage
	if json.Unmarshal([]byte(*texto), &raiz) != nil {
		return v
	}
	numero := func(nombre string) *net.Decimal {
		crudo, ok := raiz[nombre]
		if !ok || len(crudo) == 0 || crudo[0] == '"' || crudo[0] == 'n' || crudo[0] == 't' || crudo[0] == 'f' ||
			crudo[0] == '{' || crudo[0] == '[' {
			return nil
		}
		var d net.Decimal
		if d.UnmarshalJSON(crudo) != nil {
			return nil
		}
		return &d
	}
	if crudo, ok := raiz["Anulado"]; ok {
		switch string(crudo) {
		case "true":
			b := true
			v.anulado = &b
		case "false":
			b := false
			v.anulado = &b
		}
	}
	v.pres, v.base = numero("CantidadPresentacion"), numero("Cantidad")
	return v
}

// OpcionesCargaDespacho son los mercados, categorías, unidades y cortes que se pueden elegir para la carga.
func OpcionesCargaDespacho(ctx context.Context, id int64) (OpcionesCarga, error) {
	if err := despachoExiste(ctx, id); err != nil {
		return OpcionesCarga{}, err
	}
	lineas, err := LineasCargaDespacho(ctx, id)
	if err != nil {
		return OpcionesCarga{}, err
	}
	pedidos, err := db.Select[struct {
		MercadoID *int64  `db:"MercadoId"`
		Mercado   *string `db:"Mercado"`
	}](ctx, `select c.MercadoId, m.Nombre Mercado from DespachoDetalles x
		join Pedidos p on p.Id = x.PedidoId
		left join Clientes c on c.Id = p.ClienteId
		left join Mercados m on m.Id = c.MercadoId
		where x.DespachoId = ? order by x.Id`, id)
	if err != nil {
		return OpcionesCarga{}, err
	}
	cultura := despachoCultura()

	o := OpcionesCarga{Mercados: []OpcionMercadoCarga{}, Categorias: []OpcionCategoriaCarga{}, Unidades: []OpcionUnidadCarga{}}
	type claveMercado struct {
		id     int64
		nombre string
	}
	posMercado := map[claveMercado]int{}
	for _, p := range pedidos {
		k := claveMercado{0, "Sin mercado"}
		if p.MercadoID != nil {
			k.id = *p.MercadoID
		}
		if p.Mercado != nil {
			k.nombre = *p.Mercado
		}
		if i, ok := posMercado[k]; ok {
			o.Mercados[i].Pedidos++
			continue
		}
		posMercado[k] = len(o.Mercados)
		o.Mercados = append(o.Mercados, OpcionMercadoCarga{ID: k.id, Nombre: k.nombre, Pedidos: 1})
	}
	// Como número cuando lo es: 1, 7, 8, 11 y no 1, 11, 7, 8.
	slices.SortStableFunc(o.Mercados, func(a, b OpcionMercadoCarga) int {
		_, na := despachoNumero(&a.Nombre)
		_, nb := despachoNumero(&b.Nombre)
		if na != nb {
			if na {
				return -1
			}
			return 1
		}
		if c := despachoSigno(despachoClave(&a.Nombre) - despachoClave(&b.Nombre)); c != 0 {
			return c
		}
		return cultura(a.Nombre, b.Nombre)
	})

	type claveCategoria struct {
		id     int64
		nombre string
	}
	posCategoria := map[claveCategoria]int{}
	productosCategoria := map[claveCategoria]map[int64]bool{}
	type claveUnidad struct{ codigo, nombre string }
	posUnidad := map[claveUnidad]int{}
	productosUnidad := map[claveUnidad]map[int64]bool{}
	for _, l := range lineas {
		kc := claveCategoria{l.CategoriaID, l.Categoria}
		if _, ok := posCategoria[kc]; !ok {
			posCategoria[kc] = len(o.Categorias)
			o.Categorias = append(o.Categorias, OpcionCategoriaCarga{ID: kc.id, Nombre: kc.nombre})
			productosCategoria[kc] = map[int64]bool{}
		}
		productosCategoria[kc][l.ProductoID] = true
		o.Categorias[posCategoria[kc]].Productos = len(productosCategoria[kc])

		ku := claveUnidad{l.UnidadCodigo, l.UnidadNombre}
		if _, ok := posUnidad[ku]; !ok {
			posUnidad[ku] = len(o.Unidades)
			o.Unidades = append(o.Unidades, OpcionUnidadCarga{Codigo: ku.codigo, Nombre: ku.nombre})
			productosUnidad[ku] = map[int64]bool{}
		}
		productosUnidad[ku][l.ProductoID] = true
		o.Unidades[posUnidad[ku]].Productos = len(productosUnidad[ku])
	}
	// "Sin categoría" al final: es lo que quedó sin clasificar, no una más.
	slices.SortStableFunc(o.Categorias, func(a, b OpcionCategoriaCarga) int {
		if (a.ID == 0) != (b.ID == 0) {
			if a.ID == 0 {
				return 1
			}
			return -1
		}
		return cultura(a.Nombre, b.Nombre)
	})
	slices.SortStableFunc(o.Unidades, func(a, b OpcionUnidadCarga) int { return cultura(a.Nombre, b.Nombre) })
	for _, c := range []int{CorteTodos, CortePrimero, CorteSegundo, CorteTercero} {
		o.Cortes = append(o.Cortes, OpcionCorteCarga{c, CorteNombre(c)})
	}
	return o, nil
}
