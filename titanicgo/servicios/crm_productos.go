package servicios

// Productos sin ventas (CrmProductosService en .NET): lo que está en el catálogo, tenga o no stock, y no se vende.
// Un producto "se vendió" si lo vendido en los últimos N días, menos lo recogido, es mayor que cero. Con un mercado
// o una ruta solo cuentan las ventas a clientes de esa zona: así se ve qué se mueve en otras partes y ahí no.

import (
	"context"
	"math"
	"slices"
	"time"

	"go.laravel.com/db"

	"app/support/errores"
	"app/support/net"
	"app/support/zona"
)

const crmProductosMaxDias = 365

type CrmProductoSinVenta struct {
	ProductoID          int64       `json:"productoId"`
	Codigo              string      `json:"codigo"`
	Producto            string      `json:"producto"`
	CategoriaID         *int64      `json:"categoriaId"`
	Categoria           *string     `json:"categoria"`
	Marca               *string     `json:"marca"`
	UnidadBase          string      `json:"unidadBase"`
	Stock               net.Decimal `json:"stock"`
	ValorStock          net.Decimal `json:"valorStock"`
	UltimaVenta         *net.Fecha  `json:"ultimaVenta"`
	DiasSinVender       *int        `json:"diasSinVender"`
	VendidoEnOtrasZonas net.Decimal `json:"vendidoEnOtrasZonas"`
}

type CrmProductosResumen struct {
	ProductosActivos int         `json:"productosActivos"`
	SinVentas        int         `json:"sinVentas"`
	ConStock         int         `json:"conStock"`
	SinStock         int         `json:"sinStock"`
	NuncaVendidos    int         `json:"nuncaVendidos"`
	CapitalParado    net.Decimal `json:"capitalParado"`
}

type CrmProductos struct {
	Dias    int                   `json:"dias"`
	Rango   CaidaRango            `json:"rango"`
	Mercado *string               `json:"mercado"`
	Ruta    *string               `json:"ruta"`
	Resumen CrmProductosResumen   `json:"resumen"`
	Items   []CrmProductoSinVenta `json:"items"`
}

func ProductosSinVentas(ctx context.Context, dias int, mercadoID, rutaID, categoriaID *int64, stock string) (CrmProductos, error) {
	if dias < 1 || dias > crmProductosMaxDias {
		return CrmProductos{}, errores.Invalido("Elige entre 1 y %d días.", crmProductosMaxDias)
	}
	if stock != "" && stock != "con" && stock != "sin" {
		return CrmProductos{}, errores.Invalido("El filtro de stock es con o sin.")
	}
	hoy := zona.Hoy()
	desde := hoy.AddDate(0, 0, -(dias - 1))
	ini, fin := zona.AUtc(desde), zona.AUtc(hoy.AddDate(0, 0, 1))
	conZona := mercadoID != nil || rutaID != nil

	where, args := "p.Activo = 1", []any{}
	if categoriaID != nil {
		where, args = where+" and p.CategoriaId = ?", append(args, *categoriaID)
	}
	type producto struct {
		ID          int64   `db:"Id"`
		Codigo      string  `db:"Codigo"`
		Nombre      string  `db:"Nombre"`
		CategoriaID *int64  `db:"CategoriaId"`
		Categoria   *string `db:"Categoria"`
		Marca       *string `db:"Marca"`
		UnidadBase  *string `db:"UnidadBase"`
	}
	catalogo, err := db.Select[producto](ctx, `select p.Id, p.Codigo, p.Nombre, p.CategoriaId, ca.Nombre as Categoria,
		m.Nombre as Marca, u.Codigo as UnidadBase
		from Productos p left join Categorias ca on ca.Id = p.CategoriaId left join Marcas m on m.Id = p.MarcaId
		left join UnidadesMedida u on u.Id = p.UnidadBaseId where `+where+" order by p.Id", args...)
	if err != nil {
		return CrmProductos{}, err
	}
	existencias, err := productosExistencias(ctx, nil)
	if err != nil {
		return CrmProductos{}, err
	}
	vendidoZona, err := crmProductosVendido(ctx, ini, fin, mercadoID, rutaID)
	if err != nil {
		return CrmProductos{}, err
	}
	vendidoTodo := vendidoZona
	if conZona {
		if vendidoTodo, err = crmProductosVendido(ctx, ini, fin, nil, nil); err != nil {
			return CrmProductos{}, err
		}
	}
	ultimas, err := productosUltimasVentas(ctx, nil, nil, mercadoID, rutaID)
	if err != nil {
		return CrmProductos{}, err
	}
	valorDe := func(m map[int64]net.Decimal, id int64) net.Decimal {
		if v, ok := m[id]; ok {
			return v
		}
		return caidaCero
	}

	items := []CrmProductoSinVenta{}
	for _, p := range catalogo {
		// Si el neto del periodo es positivo, se vendió: no es noticia.
		if valorDe(vendidoZona, p.ID).Signo() > 0 {
			continue
		}
		unidad := ""
		if p.UnidadBase != nil {
			unidad = *p.UnidadBase
		}
		item := CrmProductoSinVenta{ProductoID: p.ID, Codigo: p.Codigo, Producto: p.Nombre, CategoriaID: p.CategoriaID,
			Categoria: p.Categoria, Marca: p.Marca, UnidadBase: unidad, Stock: caidaCero, ValorStock: caidaCero,
			VendidoEnOtrasZonas: caidaCero}
		if e, ok := existencias[p.ID]; ok {
			item.Stock, item.ValorStock = e.stock, e.costo.Redondear(2)
		}
		if ultima, ok := ultimas[p.ID]; ok {
			dia := caidaDiaDe(ultima)
			d := max(0, caidaDiasEntre(dia, hoy))
			item.UltimaVenta, item.DiasSinVender = &net.Fecha{Time: dia}, &d
		}
		if conZona {
			item.VendidoEnOtrasZonas = caidaMayor(caidaCero, valorDe(vendidoTodo, p.ID).Menos(valorDe(vendidoZona, p.ID))).Redondear(2)
		}
		items = append(items, item)
	}

	// El resumen es de todo lo que no se vendió, antes de elegir con o sin stock: así los contadores no cambian al
	// tocar ese filtro.
	resumen := CrmProductosResumen{ProductosActivos: len(catalogo), SinVentas: len(items),
		CapitalParado: caidaSumar(items, func(i CrmProductoSinVenta) net.Decimal { return i.ValorStock })}
	for _, i := range items {
		if i.Stock.Signo() > 0 {
			resumen.ConStock++
		} else {
			resumen.SinStock++
		}
		if i.UltimaVenta == nil {
			resumen.NuncaVendidos++
		}
	}
	switch stock {
	case "con":
		items = productosDonde(items, func(i CrmProductoSinVenta) bool { return i.Stock.Signo() > 0 })
	case "sin":
		items = productosDonde(items, func(i CrmProductoSinVenta) bool { return i.Stock.Signo() <= 0 })
	}

	respuesta := CrmProductos{Dias: dias, Rango: CaidaRango{net.Fecha{Time: desde}, net.Fecha{Time: hoy}}, Resumen: resumen}
	if mercadoID != nil {
		if respuesta.Mercado, err = crmProductosNombre(ctx, "Mercados", *mercadoID); err != nil {
			return CrmProductos{}, err
		}
	}
	if rutaID != nil {
		if respuesta.Ruta, err = crmProductosNombre(ctx, "Rutas", *rutaID); err != nil {
			return CrmProductos{}, err
		}
	}
	// La plata parada primero; a igual valor, el que lleva más tiempo sin moverse.
	diasDe := func(i CrmProductoSinVenta) int {
		if i.DiasSinVender == nil {
			return math.MaxInt32
		}
		return *i.DiasSinVender
	}
	slices.SortStableFunc(items, func(a, b CrmProductoSinVenta) int {
		if d := b.ValorStock.Cmp(a.ValorStock.Decimal); d != 0 {
			return d
		}
		if d := diasDe(b) - diasDe(a); d != 0 {
			return d
		}
		return caidaCompararTexto(a.Producto, b.Producto)
	})
	respuesta.Items = items
	return respuesta, nil
}

func crmProductosNombre(ctx context.Context, tabla string, id int64) (*string, error) {
	nombres, err := db.Select[string](ctx, "select Nombre from "+tabla+" where Id = ? limit 1", id)
	if err != nil || len(nombres) == 0 {
		return nil, err
	}
	return &nombres[0], nil
}

// crmProductosVendido es lo vendido por producto en [ini, fin), en importe: las líneas vigentes menos lo recogido.
// Con mercado o ruta, solo a los clientes de esa zona.
func crmProductosVendido(ctx context.Context, ini, fin time.Time, mercadoID, rutaID *int64) (map[int64]net.Decimal, error) {
	zonaSQL, zonaArgs := "", []any{}
	if mercadoID != nil {
		zonaSQL, zonaArgs = zonaSQL+" and c.MercadoId = ?", append(zonaArgs, *mercadoID)
	}
	if rutaID != nil {
		zonaSQL, zonaArgs = zonaSQL+" and c.RutaId = ?", append(zonaArgs, *rutaID)
	}
	type fila struct {
		ProductoID int64       `db:"ProductoId"`
		Importe    net.Decimal `db:"Importe"`
	}
	args := append([]any{ini, fin}, zonaArgs...)
	vendido, err := db.Select[fila](ctx, `select d.ProductoId, coalesce(sum(`+caidaSumaLinea+`), 0.0) as Importe
		from NotaVentaDetalle d join NotasVenta n on n.Id = d.NotaVentaId left join Clientes c on c.Id = n.ClienteId
		where d.Anulado = 0 and n.Estado <> 'ANULADA' and n.Fecha >= ? and n.Fecha < ?`+zonaSQL+" group by d.ProductoId", args...)
	if err != nil {
		return nil, err
	}
	recogido, err := db.Select[fila](ctx, `select r.ProductoId, coalesce(sum(r.Importe), 0.0) as Importe
		from RecojosVenta r join NotasVenta n on n.Id = r.NotaVentaId left join Clientes c on c.Id = n.ClienteId
		where r.Estado <> 'ANULADO' and n.Estado <> 'ANULADA' and n.Fecha >= ? and n.Fecha < ?`+zonaSQL+" group by r.ProductoId", args...)
	if err != nil {
		return nil, err
	}
	r := make(map[int64]net.Decimal, len(vendido))
	for _, v := range vendido {
		r[v.ProductoID] = v.Importe
	}
	for _, x := range recogido {
		previo, ok := r[x.ProductoID]
		if !ok {
			previo = caidaCero
		}
		r[x.ProductoID] = previo.Menos(x.Importe)
	}
	return r, nil
}
