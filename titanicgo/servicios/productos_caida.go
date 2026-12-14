package servicios

// Productos con caída (ProductosCaidaService en .NET): lo que vendió cada producto en el tramo elegido contra el
// mismo tramo del mes anterior (o del año anterior), y en qué estado queda. El estado sale de la variación de la
// venta (la escala de Clientes con caída) o de los días sin vender (0-15 normal, 16-30 seguimiento, 31-60 riesgo,
// 61 o más crítico). Se mide en soles o en unidades; con un almacén elegido, todo se mide en él.

import (
	"context"
	"fmt"
	"slices"
	"time"

	"go.laravel.com/db"

	"app/support/errores"
	"app/support/net"
	"app/support/zona"
)

// Hasta cuántos días un punto de la evolución es un día; de ahí en adelante, un mes.
const productosCaidaMaxDiasPorDia = 62

type ProductosCaidaPeriodo struct {
	Desde         net.Fecha `json:"desde"`
	Hasta         net.Fecha `json:"hasta"`
	AnteriorDesde net.Fecha `json:"anteriorDesde"`
	AnteriorHasta net.Fecha `json:"anteriorHasta"`
}

type ProductoCaidaFila struct {
	ProductoID   int64        `json:"productoId"`
	Codigo       string       `json:"codigo"`
	Producto     string       `json:"producto"`
	Foto         *string      `json:"foto"`
	Marca        *string      `json:"marca"`
	CategoriaID  *int64       `json:"categoriaId"`
	Categoria    string       `json:"categoria"`
	UnidadBase   string       `json:"unidadBase"`
	UltimaVenta  *net.Fecha   `json:"ultimaVenta"`
	NuncaVendido bool         `json:"nuncaVendido"`
	DiasSinVenta int          `json:"diasSinVenta"`
	Stock        net.Decimal  `json:"stock"`
	CostoStock   net.Decimal  `json:"costoStock"`
	UltimaCompra *net.Fecha   `json:"ultimaCompra"`
	Anterior     net.Decimal  `json:"anterior"`
	Actual       net.Decimal  `json:"actual"`
	Variacion    net.Decimal  `json:"variacion"`
	CaidaPct     *net.Decimal `json:"caidaPct"`
	Perdida      net.Decimal  `json:"perdida"`
	Estado       string       `json:"estado"`
}

type ProductosCaidaEstado struct {
	Estado     string      `json:"estado"`
	Productos  int         `json:"productos"`
	CostoStock net.Decimal `json:"costoStock"`
	Perdida    net.Decimal `json:"perdida"`
}

type ProductosCaidaCategoria struct {
	Categoria string       `json:"categoria"`
	Anterior  net.Decimal  `json:"anterior"`
	Actual    net.Decimal  `json:"actual"`
	Variacion net.Decimal  `json:"variacion"`
	CaidaPct  *net.Decimal `json:"caidaPct"`
}

type ProductosCaidaPunto struct {
	Etiqueta string      `json:"etiqueta"`
	Anterior net.Decimal `json:"anterior"`
	Actual   net.Decimal `json:"actual"`
}

type ProductosCaidaSerie struct {
	Clave    string                `json:"clave"`
	Anterior net.Decimal           `json:"anterior"`
	Actual   net.Decimal           `json:"actual"`
	Puntos   []ProductosCaidaPunto `json:"puntos"`
}

type ProductosCaidaResumen struct {
	TotalProductos        int         `json:"totalProductos"`
	EnCaida               int         `json:"enCaida"`
	ConStock              int         `json:"conStock"`
	UnidadesInmovilizadas net.Decimal `json:"unidadesInmovilizadas"`
	StockInmovilizado     net.Decimal `json:"stockInmovilizado"`
	VentaPerdida          net.Decimal `json:"ventaPerdida"`
}

type ProductosCaida struct {
	Periodo      ProductosCaidaPeriodo     `json:"periodo"`
	Comparar     string                    `json:"comparar"`
	Medida       string                    `json:"medida"`
	Criterio     string                    `json:"criterio"`
	Granularidad string                    `json:"granularidad"`
	Corte        net.Fecha                 `json:"corte"`
	Resumen      ProductosCaidaResumen     `json:"resumen"`
	Estados      []ProductosCaidaEstado    `json:"estados"`
	PorCategoria []ProductosCaidaCategoria `json:"porCategoria"`
	Evolucion    []ProductosCaidaSerie     `json:"evolucion"`
	Items        []ProductoCaidaFila       `json:"items"`
}

// ProductosCaidaConsulta son los filtros del análisis (los parámetros de AnalisisAsync).
type ProductosCaidaConsulta struct {
	Desde, Hasta                    *time.Time
	Comparar, Medida, Criterio      string
	AlmacenID, CategoriaID, MarcaID *int64
	IncluirSinStock                 bool
}

type productoMedida struct{ Monto, Unidades net.Decimal }

func productoEstadoPorDias(dias int) string {
	switch {
	case dias >= 61:
		return CaidaCritico
	case dias >= 31:
		return CaidaRiesgo
	case dias >= 16:
		return CaidaSeguimiento
	}
	return CaidaNormal
}

func AnalisisProductosCaida(ctx context.Context, c ProductosCaidaConsulta) (ProductosCaida, error) {
	if c.Comparar != "" && c.Comparar != "mes" && c.Comparar != "anio" {
		return ProductosCaida{}, errores.Invalido("Compara contra el mes anterior (mes) o el año anterior (anio).")
	}
	if c.Medida != "" && c.Medida != "soles" && c.Medida != "unidades" {
		return ProductosCaida{}, errores.Invalido("Mide en soles o en unidades.")
	}
	if c.Criterio != "" && c.Criterio != "variacion" && c.Criterio != "dias" {
		return ProductosCaida{}, errores.Invalido("El criterio es la variación de ventas o los días sin vender.")
	}
	contraAnio, enSoles, porDias := c.Comparar == "anio", c.Medida != "unidades", c.Criterio == "dias"
	periodo, err := CaidaPeriodoDe(c.Desde, c.Hasta, c.Comparar)
	if err != nil {
		return ProductosCaida{}, err
	}

	// Los días sin vender se cuentan hasta el fin del tramo; si llega al futuro, hasta hoy.
	hoy := zona.Hoy()
	corte := periodo.Hasta
	if corte.After(hoy) {
		corte = hoy
	}
	corteFin := zona.AUtc(corte.AddDate(0, 0, 1))

	where, args := "p.Activo = 1 and p.ControlaStock = 1", []any{}
	if c.CategoriaID != nil {
		where, args = where+" and p.CategoriaId = ?", append(args, *c.CategoriaID)
	}
	if c.MarcaID != nil {
		where, args = where+" and p.MarcaId = ?", append(args, *c.MarcaID)
	}
	type producto struct {
		ID            int64     `db:"Id"`
		Codigo        string    `db:"Codigo"`
		Nombre        string    `db:"Nombre"`
		Foto          *string   `db:"Foto"`
		CategoriaID   *int64    `db:"CategoriaId"`
		Categoria     *string   `db:"Categoria"`
		Marca         *string   `db:"Marca"`
		UnidadBase    *string   `db:"UnidadBase"`
		FechaCreacion net.Fecha `db:"FechaCreacion"`
	}
	catalogo, err := db.Select[producto](ctx, `select p.Id, p.Codigo, p.Nombre, p.Foto, p.CategoriaId, ca.Nombre as Categoria,
		m.Nombre as Marca, u.Codigo as UnidadBase, p.FechaCreacion
		from Productos p left join Categorias ca on ca.Id = p.CategoriaId left join Marcas m on m.Id = p.MarcaId
		left join UnidadesMedida u on u.Id = p.UnidadBaseId where `+where+" order by p.Id", args...)
	if err != nil {
		return ProductosCaida{}, err
	}

	ventaActual, err := productosVentas(ctx, periodo.ActualIni(), periodo.ActualFin(), c.AlmacenID)
	if err != nil {
		return ProductosCaida{}, err
	}
	ventaAnterior, err := productosVentas(ctx, periodo.AnteriorIni(), periodo.AnteriorFin(), c.AlmacenID)
	if err != nil {
		return ProductosCaida{}, err
	}
	ultimas, err := productosUltimasVentas(ctx, &corteFin, c.AlmacenID, nil, nil)
	if err != nil {
		return ProductosCaida{}, err
	}
	existencias, err := productosExistencias(ctx, c.AlmacenID)
	if err != nil {
		return ProductosCaida{}, err
	}
	ingresos, err := productosIngresos(ctx, corteFin, c.AlmacenID)
	if err != nil {
		return ProductosCaida{}, err
	}

	items := make([]ProductoCaidaFila, 0, len(catalogo))
	for _, p := range catalogo {
		va, ok := ventaActual[p.ID]
		if !ok {
			va = productoMedida{caidaCero, caidaCero}
		}
		vb, ok := ventaAnterior[p.ID]
		if !ok {
			vb = productoMedida{caidaCero, caidaCero}
		}
		actual, anterior := va.Unidades, vb.Unidades
		if enSoles {
			actual, anterior = va.Monto, vb.Monto
		}
		existencia, ok := existencias[p.ID]
		if !ok {
			existencia = productoExistencia{caidaCero, caidaCero}
		}
		ingreso := ingresos[p.ID]
		ultima, tieneVenta := ultimas[p.ID]

		// Sin ventas, los días corren desde que pudo venderse: su primer ingreso y, si no hay, el alta del producto.
		referencia := p.FechaCreacion.Time
		if tieneVenta {
			referencia = ultima
		} else if ingreso.primero != nil {
			referencia = *ingreso.primero
		}
		dias := max(0, caidaDiasEntre(caidaDiaDe(referencia), corte))

		if !c.IncluirSinStock && existencia.stock.Signo() <= 0 {
			continue
		}
		categoria, unidad := "SIN CATEGORÍA", ""
		if p.Categoria != nil {
			categoria = *p.Categoria
		}
		if p.UnidadBase != nil {
			unidad = *p.UnidadBase
		}
		estado := CaidaClasificar(actual, anterior)
		if porDias {
			estado = CaidaSinBase
			if tieneVenta {
				estado = productoEstadoPorDias(dias)
			}
		}
		fila := ProductoCaidaFila{
			ProductoID: p.ID, Codigo: p.Codigo, Producto: p.Nombre, Foto: p.Foto, Marca: p.Marca,
			CategoriaID: p.CategoriaID, Categoria: categoria, UnidadBase: unidad, NuncaVendido: !tieneVenta,
			DiasSinVenta: dias, Stock: existencia.stock, CostoStock: existencia.costo.Redondear(2),
			Anterior: anterior.Redondear(2), Actual: actual.Redondear(2), Variacion: actual.Menos(anterior).Redondear(2),
			CaidaPct: CaidaPct(actual, anterior), Perdida: caidaMayor(anterior.Menos(actual), caidaCero).Redondear(2),
			Estado: estado,
		}
		if tieneVenta {
			fila.UltimaVenta = &net.Fecha{Time: caidaDiaDe(ultima)}
		}
		if ingreso.ultimo != nil {
			fila.UltimaCompra = &net.Fecha{Time: caidaDiaDe(*ingreso.ultimo)}
		}
		items = append(items, fila)
	}

	slices.SortStableFunc(items, func(a, b ProductoCaidaFila) int {
		if porDias {
			if d := b.DiasSinVenta - a.DiasSinVenta; d != 0 {
				return d
			}
			if d := b.Perdida.Cmp(a.Perdida.Decimal); d != 0 {
				return d
			}
		} else {
			if d := a.Variacion.Cmp(b.Variacion.Decimal); d != 0 {
				return d
			}
			if d := b.Perdida.Cmp(a.Perdida.Decimal); d != 0 {
				return d
			}
			if d := b.DiasSinVenta - a.DiasSinVenta; d != 0 {
				return d
			}
		}
		return caidaCompararTexto(a.Producto, b.Producto)
	})

	porDia := caidaDiasEntre(periodo.Desde, periodo.Hasta)+1 <= productosCaidaMaxDiasPorDia
	evolucion, err := productosEvolucion(ctx, periodo, items, c.AlmacenID, enSoles, porDia)
	if err != nil {
		return ProductosCaida{}, err
	}

	estados := make([]ProductosCaidaEstado, 0, len(CaidaEstados))
	for _, e := range CaidaEstados {
		del := productosDonde(items, func(i ProductoCaidaFila) bool { return i.Estado == e })
		estados = append(estados, ProductosCaidaEstado{Estado: e, Productos: len(del),
			CostoStock: caidaSumar(del, func(i ProductoCaidaFila) net.Decimal { return i.CostoStock }).Redondear(2),
			Perdida:    caidaSumar(del, func(i ProductoCaidaFila) net.Decimal { return i.Perdida }).Redondear(2)})
	}

	respuesta := ProductosCaida{
		Periodo: ProductosCaidaPeriodo{net.Fecha{Time: periodo.Desde}, net.Fecha{Time: periodo.Hasta},
			net.Fecha{Time: periodo.AnteriorDesde}, net.Fecha{Time: periodo.AnteriorHasta}},
		Comparar: "mes", Medida: "soles", Criterio: "variacion", Granularidad: "mes",
		Corte:        net.Fecha{Time: corte},
		Resumen:      productosResumir(items),
		Estados:      estados,
		PorCategoria: productosCategoriasConMayorCaida(items),
		Evolucion:    evolucion,
		Items:        items,
	}
	if contraAnio {
		respuesta.Comparar = "anio"
	}
	if !enSoles {
		respuesta.Medida = "unidades"
	}
	if porDias {
		respuesta.Criterio = "dias"
	}
	if porDia {
		respuesta.Granularidad = "dia"
	}
	return respuesta, nil
}

func productosDonde[T any](items []T, cumple func(T) bool) []T {
	r := []T{}
	for _, i := range items {
		if cumple(i) {
			r = append(r, i)
		}
	}
	return r
}

func productosResumir(items []ProductoCaidaFila) ProductosCaidaResumen {
	// Inmovilizado = lo que ya está en riesgo o crítico.
	parado := productosDonde(items, func(i ProductoCaidaFila) bool { return i.Estado == CaidaRiesgo || i.Estado == CaidaCritico })
	enCaida := productosDonde(items, func(i ProductoCaidaFila) bool {
		return i.Estado == CaidaCritico || i.Estado == CaidaRiesgo || i.Estado == CaidaSeguimiento
	})
	conStock := productosDonde(items, func(i ProductoCaidaFila) bool { return i.Stock.Signo() > 0 })
	return ProductosCaidaResumen{
		TotalProductos: len(items),
		EnCaida:        len(enCaida),
		ConStock:       len(conStock),
		UnidadesInmovilizadas: caidaSumar(productosDonde(parado, func(i ProductoCaidaFila) bool { return i.Stock.Signo() > 0 }),
			func(i ProductoCaidaFila) net.Decimal { return i.Stock }),
		StockInmovilizado: caidaSumar(parado, func(i ProductoCaidaFila) net.Decimal { return i.CostoStock }).Redondear(2),
		VentaPerdida:      caidaSumar(enCaida, func(i ProductoCaidaFila) net.Decimal { return i.Perdida }).Redondear(2),
	}
}

// productosCategoriasConMayorCaida son las 10 categorías que más cayeron.
func productosCategoriasConMayorCaida(items []ProductoCaidaFila) []ProductosCaidaCategoria {
	orden, grupos := []string{}, map[string][]ProductoCaidaFila{}
	for _, i := range items {
		if _, ok := grupos[i.Categoria]; !ok {
			orden = append(orden, i.Categoria)
		}
		grupos[i.Categoria] = append(grupos[i.Categoria], i)
	}
	categorias := []ProductosCaidaCategoria{}
	for _, nombre := range orden {
		g := grupos[nombre]
		anterior := caidaSumar(g, func(i ProductoCaidaFila) net.Decimal { return i.Anterior })
		actual := caidaSumar(g, func(i ProductoCaidaFila) net.Decimal { return i.Actual })
		c := ProductosCaidaCategoria{Categoria: nombre, Anterior: anterior.Redondear(2), Actual: actual.Redondear(2),
			Variacion: actual.Menos(anterior).Redondear(2), CaidaPct: CaidaPct(actual, anterior)}
		if c.Variacion.Signo() < 0 {
			categorias = append(categorias, c)
		}
	}
	slices.SortStableFunc(categorias, func(a, b ProductosCaidaCategoria) int { return a.Variacion.Cmp(b.Variacion.Decimal) })
	if len(categorias) > 10 {
		categorias = categorias[:10]
	}
	return categorias
}

// ------------------------------------------------------------------ ventas y stock

const (
	productosLineas = `from NotaVentaDetalle d join NotasVenta n on n.Id = d.NotaVentaId
		where d.Anulado = 0 and n.Estado <> 'ANULADA' and n.Fecha >= ? and n.Fecha < ?`
	productosRecojos = `from RecojosVenta r join NotasVenta n on n.Id = r.NotaVentaId
		where r.Estado <> 'ANULADO' and n.Estado <> 'ANULADA' and n.Fecha >= ? and n.Fecha < ?`
)

func productosAlmacen(sql string, args []any, almacenID *int64) (string, []any) {
	if almacenID == nil {
		return sql, args
	}
	return sql + " and n.AlmacenId = ?", append(args, *almacenID)
}

// productosVentas es lo vendido por producto en [ini, fin): las líneas vigentes menos lo recogido.
func productosVentas(ctx context.Context, ini, fin time.Time, almacenID *int64) (map[int64]productoMedida, error) {
	type fila struct {
		ProductoID int64       `db:"ProductoId"`
		Monto      net.Decimal `db:"Monto"`
		Unidades   net.Decimal `db:"Unidades"`
	}
	sql, args := productosAlmacen(productosLineas, []any{ini, fin}, almacenID)
	vendido, err := db.Select[fila](ctx, "select d.ProductoId, coalesce(sum("+caidaSumaLinea+"), 0.0) as Monto, coalesce(sum(d.Cantidad), 0.0) as Unidades "+
		sql+" group by d.ProductoId", args...)
	if err != nil {
		return nil, err
	}
	sql, args = productosAlmacen(productosRecojos, []any{ini, fin}, almacenID)
	recogido, err := db.Select[fila](ctx, "select r.ProductoId, coalesce(sum(r.Importe), 0.0) as Monto, coalesce(sum(r.Cantidad), 0.0) as Unidades "+
		sql+" group by r.ProductoId", args...)
	if err != nil {
		return nil, err
	}
	resultado := make(map[int64]productoMedida, len(vendido))
	for _, v := range vendido {
		resultado[v.ProductoID] = productoMedida{v.Monto, v.Unidades}
	}
	for _, r := range recogido {
		previo, ok := resultado[r.ProductoID]
		if !ok {
			previo = productoMedida{caidaCero, caidaCero}
		}
		resultado[r.ProductoID] = productoMedida{previo.Monto.Menos(r.Monto), previo.Unidades.Menos(r.Unidades)}
	}
	return resultado, nil
}

// productosUltimasVentas es la fecha (UTC) de la última venta vigente de cada producto (hasta el corte, si hay),
// en un almacén o a los clientes de un mercado o ruta.
func productosUltimasVentas(ctx context.Context, corteFin *time.Time, almacenID, mercadoID, rutaID *int64) (map[int64]time.Time, error) {
	sql := `select d.ProductoId, max(n.Fecha) as Ultima from NotaVentaDetalle d join NotasVenta n on n.Id = d.NotaVentaId
		left join Clientes c on c.Id = n.ClienteId where d.Anulado = 0 and n.Estado <> 'ANULADA'`
	args := []any{}
	if corteFin != nil {
		sql, args = sql+" and n.Fecha < ?", append(args, *corteFin)
	}
	sql, args = productosAlmacen(sql, args, almacenID)
	if mercadoID != nil {
		sql, args = sql+" and c.MercadoId = ?", append(args, *mercadoID)
	}
	if rutaID != nil {
		sql, args = sql+" and c.RutaId = ?", append(args, *rutaID)
	}
	type fila struct {
		ProductoID int64     `db:"ProductoId"`
		Ultima     net.Fecha `db:"Ultima"`
	}
	filas, err := db.Select[fila](ctx, sql+" group by d.ProductoId", args...)
	if err != nil {
		return nil, err
	}
	ultimas := make(map[int64]time.Time, len(filas))
	for _, f := range filas {
		ultimas[f.ProductoID] = f.Ultima.Time
	}
	return ultimas, nil
}

type productoExistencia struct{ stock, costo net.Decimal }

// productosExistencias es lo que hay de cada producto y lo que vale a su costo (las capas con saldo).
func productosExistencias(ctx context.Context, almacenID *int64) (map[int64]productoExistencia, error) {
	sql, args := "select ProductoId, sum(CantidadDisponible) as Stock, sum(CantidadDisponible * CostoUnitario) as Costo from CapasCosto where CantidadDisponible > 0", []any{}
	if almacenID != nil {
		sql, args = sql+" and AlmacenId = ?", append(args, *almacenID)
	}
	type fila struct {
		ProductoID int64       `db:"ProductoId"`
		Stock      net.Decimal `db:"Stock"`
		Costo      net.Decimal `db:"Costo"`
	}
	filas, err := db.Select[fila](ctx, sql+" group by ProductoId", args...)
	if err != nil {
		return nil, err
	}
	r := make(map[int64]productoExistencia, len(filas))
	for _, f := range filas {
		r[f.ProductoID] = productoExistencia{f.Stock, f.Costo}
	}
	return r, nil
}

type productoIngreso struct{ primero, ultimo *time.Time }

// productosIngresos es el primer y el último ingreso de mercadería de cada producto hasta el corte (sin contar
// las devoluciones de stock).
func productosIngresos(ctx context.Context, corteFin time.Time, almacenID *int64) (map[int64]productoIngreso, error) {
	sql, args := `select ProductoId, min(Fecha) as Primero, max(Fecha) as Ultimo from MovimientosInventario
		where Tipo = 'ENTRADA' and MovimientoOrigenId is null and Fecha < ?`, []any{corteFin}
	if almacenID != nil {
		sql, args = sql+" and AlmacenId = ?", append(args, *almacenID)
	}
	type fila struct {
		ProductoID int64     `db:"ProductoId"`
		Primero    net.Fecha `db:"Primero"`
		Ultimo     net.Fecha `db:"Ultimo"`
	}
	filas, err := db.Select[fila](ctx, sql+" group by ProductoId", args...)
	if err != nil {
		return nil, err
	}
	r := make(map[int64]productoIngreso, len(filas))
	for _, f := range filas {
		primero, ultimo := f.Primero.Time, f.Ultimo.Time
		r[f.ProductoID] = productoIngreso{&primero, &ultimo}
	}
	return r, nil
}

// ------------------------------------------------------------------ evolución

type productoPunto struct {
	producto int64
	indice   int
	medida   productoMedida
}

// productosEvolucion es lo vendido punto a punto (un día o un mes) de los productos que cayeron y de cada estado:
// el tramo actual frente al anterior.
func productosEvolucion(ctx context.Context, periodo CaidaPeriodo, items []ProductoCaidaFila, almacenID *int64, enSoles, porDia bool) ([]ProductosCaidaSerie, error) {
	actual, err := productosPuntos(ctx, periodo.ActualIni(), periodo.ActualFin(), periodo.Desde, almacenID, porDia)
	if err != nil {
		return nil, err
	}
	anterior, err := productosPuntos(ctx, periodo.AnteriorIni(), periodo.AnteriorFin(), periodo.AnteriorDesde, almacenID, porDia)
	if err != nil {
		return nil, err
	}
	cantidad := caidaDiasEntre(periodo.Desde, periodo.Hasta) + 1
	if !porDia {
		cantidad = (periodo.Hasta.Year()*12 + int(periodo.Hasta.Month())) - (periodo.Desde.Year()*12 + int(periodo.Desde.Month())) + 1
	}
	etiqueta := func(i int) string {
		if porDia {
			return periodo.Desde.AddDate(0, 0, i).Format("2006-01-02")
		}
		return caidaSumarMeses(periodo.Desde, i).Format("2006-01")
	}
	valor := func(m productoMedida) net.Decimal {
		if enSoles {
			return m.Monto
		}
		return m.Unidades
	}
	serie := func(clave string, productos []ProductoCaidaFila) ProductosCaidaSerie {
		ids := map[int64]bool{}
		for _, p := range productos {
			ids[p.ProductoID] = true
		}
		sumas := func(puntos []productoPunto) map[int]net.Decimal {
			r := map[int]net.Decimal{}
			for _, p := range puntos {
				if ids[p.producto] {
					previo, ok := r[p.indice]
					if !ok {
						previo = caidaCero
					}
					r[p.indice] = previo.Mas(valor(p.medida))
				}
			}
			return r
		}
		pa, pb := sumas(actual), sumas(anterior)
		puntos := make([]ProductosCaidaPunto, cantidad)
		for i := range cantidad {
			a, ok := pa[i]
			if !ok {
				a = caidaCero
			}
			b, ok := pb[i]
			if !ok {
				b = caidaCero
			}
			puntos[i] = ProductosCaidaPunto{Etiqueta: etiqueta(i), Anterior: b.Redondear(2), Actual: a.Redondear(2)}
		}
		return ProductosCaidaSerie{Clave: clave,
			Anterior: caidaSumar(productos, func(p ProductoCaidaFila) net.Decimal { return p.Anterior }).Redondear(2),
			Actual:   caidaSumar(productos, func(p ProductoCaidaFila) net.Decimal { return p.Actual }).Redondear(2),
			Puntos:   puntos}
	}
	// "Todos": los que ya vendieron menos. Por estado: ese estado; los sin comparación entran todos y los demás
	// solo si cayeron.
	series := []ProductosCaidaSerie{serie("TODOS", productosDonde(items, func(i ProductoCaidaFila) bool {
		return i.Estado != CaidaSinBase && i.Perdida.Signo() > 0
	}))}
	for _, e := range CaidaEstados {
		series = append(series, serie(e, productosDonde(items, func(i ProductoCaidaFila) bool {
			return i.Estado == e && (e == CaidaSinBase || i.Perdida.Signo() > 0)
		})))
	}
	return series, nil
}

// caidaSumarMeses es DateTime.AddMonths: el día se recorta al último del mes si no existe.
func caidaSumarMeses(d time.Time, meses int) time.Time {
	m := time.Date(d.Year(), d.Month()+time.Month(meses), 1, 0, 0, 0, 0, time.UTC)
	return time.Date(m.Year(), m.Month(), min(d.Day(), caidaDiasDelMes(m.Year(), m.Month())), 0, 0, 0, 0, time.UTC)
}

// productosPuntos es lo vendido por producto en cada punto del tramo [ini, fin): el índice cuenta días (o meses)
// desde el inicio del tramo en hora local.
func productosPuntos(ctx context.Context, ini, fin, inicioLocal time.Time, almacenID *int64, porDia bool) ([]productoPunto, error) {
	indice := func(dia time.Time) int {
		if porDia {
			return caidaDiasEntre(inicioLocal, dia)
		}
		return (dia.Year()*12 + int(dia.Month())) - (inicioLocal.Year()*12 + int(inicioLocal.Month()))
	}
	type clave struct {
		producto int64
		indice   int
	}
	orden, puntos := []clave{}, map[clave]productoMedida{}
	sumarPunto := func(producto int64, dia time.Time, m productoMedida, signo int) {
		k := clave{producto, indice(dia)}
		previo, ok := puntos[k]
		if !ok {
			previo = productoMedida{caidaCero, caidaCero}
			orden = append(orden, k)
		}
		if signo > 0 {
			puntos[k] = productoMedida{previo.Monto.Mas(m.Monto), previo.Unidades.Mas(m.Unidades)}
		} else {
			puntos[k] = productoMedida{previo.Monto.Menos(m.Monto), previo.Unidades.Menos(m.Unidades)}
		}
	}
	type fila struct {
		ProductoID int64       `db:"ProductoId"`
		Anio       int         `db:"Anio"`
		Mes        int         `db:"Mes"`
		Dia        int         `db:"Dia"`
		Monto      net.Decimal `db:"Monto"`
		Unidades   net.Decimal `db:"Unidades"`
	}
	local := "date_add(n.Fecha, interval -5 hour)"
	grupo := fmt.Sprintf("year(%s) as Anio, month(%s) as Mes, day(%s) as Dia", local, local, local)
	porGrupo := "Anio, Mes, Dia"
	if !porDia {
		grupo = fmt.Sprintf("year(%s) as Anio, month(%s) as Mes, 1 as Dia", local, local)
		porGrupo = "Anio, Mes"
	}
	sql, args := productosAlmacen(productosLineas, []any{ini, fin}, almacenID)
	lineas, err := db.Select[fila](ctx, "select d.ProductoId, "+grupo+", coalesce(sum("+caidaSumaLinea+"), 0.0) as Monto, coalesce(sum(d.Cantidad), 0.0) as Unidades "+
		sql+" group by d.ProductoId, "+porGrupo, args...)
	if err != nil {
		return nil, err
	}
	sql, args = productosAlmacen(productosRecojos, []any{ini, fin}, almacenID)
	recojos, err := db.Select[fila](ctx, "select r.ProductoId, "+grupo+", coalesce(sum(r.Importe), 0.0) as Monto, coalesce(sum(r.Cantidad), 0.0) as Unidades "+
		sql+" group by r.ProductoId, "+porGrupo, args...)
	if err != nil {
		return nil, err
	}
	for _, f := range lineas {
		sumarPunto(f.ProductoID, time.Date(f.Anio, time.Month(f.Mes), f.Dia, 0, 0, 0, 0, time.UTC), productoMedida{f.Monto, f.Unidades}, 1)
	}
	for _, f := range recojos {
		sumarPunto(f.ProductoID, time.Date(f.Anio, time.Month(f.Mes), f.Dia, 0, 0, 0, 0, time.UTC), productoMedida{f.Monto, f.Unidades}, -1)
	}
	r := make([]productoPunto, 0, len(orden))
	for _, k := range orden {
		r = append(r, productoPunto{k.producto, k.indice, puntos[k]})
	}
	return r, nil
}
