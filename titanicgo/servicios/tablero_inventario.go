package servicios

import (
	"context"
	"slices"
	"sort"
	"time"

	"go.laravel.com/db"

	"app/support/net"
	"app/support/zona"
)

type TableroCobertura struct {
	Producto    string      `json:"producto"`
	Stock       net.Decimal `json:"stock"`
	Unidad      string      `json:"unidad"`
	VentaDiaria net.Decimal `json:"ventaDiaria"`
	Dias        net.Decimal `json:"dias"`
}

type TableroInventario struct {
	ValorTotal        net.Decimal        `json:"valorTotal"`
	Productos         int                `json:"productos"`
	Cobertura         []TableroCobertura `json:"cobertura"`
	Salud             []TableroItem      `json:"salud"`
	ValorPorCategoria []TableroItem      `json:"valorPorCategoria"`
	Dormido           []TableroItem      `json:"dormido"`
	DormidoTotal      net.Decimal        `json:"dormidoTotal"`
	Vencimientos      []TableroItem      `json:"vencimientos"`
}

// El estado de salud del stock de un producto, en el orden en que se muestran.
var tableroEstadosStock = []string{"Agotado", "Crítico", "Atención", "Sano", "Sobrestock", "Sin rotación"}

func TableroDeInventario(ctx context.Context) (TableroInventario, error) {
	hoy := zona.Hoy()

	type capa struct {
		ProductoID         int64       `db:"ProductoId"`
		CantidadDisponible net.Decimal `db:"CantidadDisponible"`
		CostoUnitario      net.Decimal `db:"CostoUnitario"`
		FechaVencimiento   *time.Time  `db:"FechaVencimiento"`
	}
	capas, err := db.Select[capa](ctx, `select c.ProductoId, c.CantidadDisponible, c.CostoUnitario, c.FechaVencimiento
		from CapasCosto c join Productos p on p.Id = c.ProductoId
		where c.CantidadDisponible > 0.0 and p.ControlaStock and p.Activo`)
	if err != nil {
		return TableroInventario{}, err
	}

	// El ritmo de venta: lo que sale por día, en unidad base, en los últimos 30 días.
	type vendido struct {
		ProductoID int64       `db:"ProductoId"`
		Cantidad   net.Decimal `db:"Cantidad"`
	}
	vendidos, err := db.Select[vendido](ctx, `select d.ProductoId, coalesce(sum(d.Cantidad), 0.0) as Cantidad
		from NotaVentaDetalle d join NotasVenta n on n.Id = d.NotaVentaId
		where not d.Anulado and n.Estado <> 'ANULADA' and n.Fecha >= ?
		group by d.ProductoId`, zona.AUtc(hoy.AddDate(0, 0, -29)))
	if err != nil {
		return TableroInventario{}, err
	}
	ritmo := map[int64]net.Decimal{}
	for _, v := range vendidos {
		ritmo[v.ProductoID] = compraDividir(v.Cantidad, net.DeEntero(30))
	}

	type existencia struct{ stock, valor net.Decimal }
	stock := map[int64]existencia{}
	var ids []int64
	for _, g := range tableroAgrupar(capas, func(c capa) int64 { return c.ProductoID }) {
		stock[g.clave] = existencia{
			tableroSumar(g.filas, func(c capa) net.Decimal { return c.CantidadDisponible }),
			tableroSumar(g.filas, func(c capa) net.Decimal { return c.CantidadDisponible.Por(c.CostoUnitario) }),
		}
		ids = append(ids, g.clave)
	}
	// Los productos que importan: los que tienen algo y los que se venden.
	for _, v := range vendidos {
		if !slices.Contains(ids, v.ProductoID) {
			ids = append(ids, v.ProductoID)
		}
	}

	type fila struct {
		ID        int64   `db:"Id"`
		Nombre    string  `db:"Nombre"`
		Categoria *string `db:"Categoria"`
		Unidad    string  `db:"Unidad"`
		stock     net.Decimal
		valor     net.Decimal
		venta     net.Decimal
		dias      *net.Decimal
	}
	filas := []fila{}
	if len(ids) > 0 {
		filas, err = db.Select[fila](ctx, `select p.Id, p.Nombre, cat.Nombre as Categoria,
			coalesce(um.Codigo, '') as Unidad
			from Productos p
			left join Categorias cat on cat.Id = p.CategoriaId
			join UnidadesMedida um on um.Id = p.UnidadBaseId
			where p.Id in (?) and p.ControlaStock
			order by p.Id`, db.In(ids))
		if err != nil {
			return TableroInventario{}, err
		}
	}
	for i := range filas {
		f := &filas[i]
		s, ok := stock[f.ID]
		if !ok {
			s = existencia{tableroCero(), tableroCero()}
		}
		f.stock, f.valor = s.stock, s.valor
		f.venta = tableroCero()
		if v, ok := ritmo[f.ID]; ok {
			f.venta = v
		}
		if f.venta.Signo() > 0 {
			d := compraDividir(f.stock, f.venta)
			f.dias = &d
		}
	}

	estado := func(f fila) string {
		switch {
		case f.venta.Signo() <= 0:
			return "Sin rotación"
		case f.stock.Signo() <= 0:
			return "Agotado"
		case f.dias.Cmp(net.DeEntero(7).Decimal) < 0:
			return "Crítico"
		case f.dias.Cmp(net.DeEntero(15).Decimal) < 0:
			return "Atención"
		case f.dias.Cmp(net.DeEntero(60).Decimal) <= 0:
			return "Sano"
		}
		return "Sobrestock"
	}
	var conAlgo []fila
	for _, f := range filas {
		if f.stock.Signo() > 0 || f.venta.Signo() > 0 {
			conAlgo = append(conAlgo, f)
		}
	}
	salud := []TableroItem{}
	for _, g := range tableroAgrupar(conAlgo, estado) {
		salud = append(salud, TableroItem{Nombre: g.clave, Valor: net.DeEntero(int64(len(g.filas))), Cantidad: len(g.filas)})
	}
	sort.SliceStable(salud, func(a, b int) bool {
		return slices.Index(tableroEstadosStock, salud[a].Nombre) < slices.Index(tableroEstadosStock, salud[b].Nombre)
	})

	valor := func(f fila) net.Decimal { return f.valor }
	var dormidos []fila
	for _, f := range filas {
		if f.stock.Signo() > 0 && f.venta.Signo() <= 0 {
			dormidos = append(dormidos, f)
		}
	}
	sort.SliceStable(dormidos, func(a, b int) bool { return dormidos[a].valor.Cmp(dormidos[b].valor.Decimal) > 0 })
	dormido := []TableroItem{}
	for _, f := range tableroPrimeros(dormidos, 8) {
		dormido = append(dormido, TableroItem{Nombre: f.Nombre, Valor: tableroR2(f.valor)})
	}

	// Lo que vence, valorizado a costo, por ventanas desde hoy.
	valorizar := func(dentro func(dias int) bool) net.Decimal {
		suma := tableroCero()
		for _, c := range capas {
			if c.FechaVencimiento != nil && dentro(tableroDias(hoy, tableroFecha(*c.FechaVencimiento))) {
				suma = suma.Mas(c.CantidadDisponible.Por(c.CostoUnitario))
			}
		}
		return suma
	}
	vencimientos := []TableroItem{
		{Nombre: "Vencido", Valor: tableroR2(valorizar(func(d int) bool { return d < 0 }))},
		{Nombre: "0–15 días", Valor: tableroR2(valorizar(func(d int) bool { return d >= 0 && d <= 15 }))},
		{Nombre: "16–30 días", Valor: tableroR2(valorizar(func(d int) bool { return d > 15 && d <= 30 }))},
		{Nombre: "31–60 días", Valor: tableroR2(valorizar(func(d int) bool { return d > 30 && d <= 60 }))},
		{Nombre: "61–90 días", Valor: tableroR2(valorizar(func(d int) bool { return d > 60 && d <= 90 }))},
	}

	var valorizadas []fila
	for _, f := range filas {
		if f.valor.Signo() > 0 {
			valorizadas = append(valorizadas, f)
		}
	}
	porCategoria := []TableroItem{}
	for _, g := range tableroAgrupar(valorizadas, func(f fila) string { return tableroTexto(f.Categoria, tableroSinCategoria) }) {
		porCategoria = append(porCategoria, TableroItem{Nombre: g.clave, Valor: tableroR2(tableroSumar(g.filas, valor)),
			Cantidad: len(g.filas)})
	}
	tableroOrdenarItems(porCategoria)

	var seVenden []fila
	productos := 0
	for _, f := range filas {
		if f.venta.Signo() > 0 {
			seVenden = append(seVenden, f)
		}
		if f.stock.Signo() > 0 {
			productos++
		}
	}
	sort.SliceStable(seVenden, func(a, b int) bool { return seVenden[a].dias.Cmp(seVenden[b].dias.Decimal) < 0 })
	cobertura := []TableroCobertura{}
	for _, f := range tableroPrimeros(seVenden, 12) {
		cobertura = append(cobertura, TableroCobertura{Producto: f.Nombre, Stock: f.stock.Redondear(2), Unidad: f.Unidad,
			VentaDiaria: f.venta.Redondear(2), Dias: f.dias.Redondear(1)})
	}

	return TableroInventario{
		ValorTotal:        tableroR2(tableroSumar(filas, valor)),
		Productos:         productos,
		Cobertura:         cobertura,
		Salud:             salud,
		ValorPorCategoria: porCategoria,
		Dormido:           dormido,
		DormidoTotal:      tableroR2(tableroSumar(dormidos, valor)),
		Vencimientos:      vencimientos,
	}, nil
}
