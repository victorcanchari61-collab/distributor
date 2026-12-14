package servicios

import (
	"context"
	"strings"

	"go.laravel.com/db"

	"app/models"
	"app/support/errores"
	"app/support/net"
)

// Reglas de los productos (ProductoService en .NET):
//   - El código no se repite.
//   - Todo producto nace con una presentación base de factor 1 en su unidad base: sin ella no habría forma
//     de vender ni de convertir stock. La base no se elimina ni cambia de factor.
//   - Un factor siempre es mayor que cero, y dos presentaciones del mismo producto no comparten factor.
//   - Solo una presentación es la predeterminada de venta, y una la de compra.
//   - No se elimina una presentación con precios cargados.
//   - Categoría, marca y unidades deben existir y estar activas al asignarse.

type ProductoRespuesta struct {
	ID                int64                   `json:"id"`
	TieneMovimientos  bool                    `json:"tieneMovimientos"`
	Codigo            string                  `json:"codigo"`
	Nombre            string                  `json:"nombre"`
	Descripcion       *string                 `json:"descripcion"`
	CategoriaID       *int64                  `json:"categoriaId"`
	Categoria         *string                 `json:"categoria"`
	MarcaID           *int64                  `json:"marcaId"`
	Marca             *string                 `json:"marca"`
	UnidadBaseID      int64                   `json:"unidadBaseId"`
	UnidadBase        string                  `json:"unidadBase"`
	Contenido         *net.Decimal            `json:"contenido"`
	ContenidoUnidadID *int64                  `json:"contenidoUnidadId"`
	ContenidoUnidad   *string                 `json:"contenidoUnidad"`
	CostoReferencia   *net.Decimal            `json:"costoReferencia"`
	PrecioReferencia  *net.Decimal            `json:"precioReferencia"`
	AfectoIgv         bool                    `json:"afectoIgv"`
	PesoUnidadBase    *net.Decimal            `json:"pesoUnidadBase"`
	Foto              *string                 `json:"foto"`
	ControlaStock     bool                    `json:"controlaStock"`
	StockMinimo       net.Decimal             `json:"stockMinimo"`
	Activo            bool                    `json:"activo"`
	FechaCreacion     net.Fecha               `json:"fechaCreacion"`
	Presentaciones    []PresentacionRespuesta `json:"presentaciones"`
}

type PresentacionRespuesta struct {
	ID                    int64       `json:"id"`
	ProductoID            int64       `json:"productoId"`
	UnidadID              int64       `json:"unidadId"`
	Unidad                string      `json:"unidad"`
	Nombre                string      `json:"nombre"`
	Factor                net.Decimal `json:"factor"`
	EsBase                bool        `json:"esBase"`
	EsCompra              bool        `json:"esCompra"`
	EsVenta               bool        `json:"esVenta"`
	PredeterminadaVenta   bool        `json:"predeterminadaVenta"`
	PredeterminadaCompra  bool        `json:"predeterminadaCompra"`
	PrecioPorPresentacion bool        `json:"precioPorPresentacion"`
	CodigoBarras          *string     `json:"codigoBarras"`
	Activo                bool        `json:"activo"`
}

// ProductoFila es un producto como fila del listado: solo lo que muestra la tabla.
type ProductoFila struct {
	ID              int64                       `json:"id"`
	Codigo          string                      `json:"codigo"`
	Nombre          string                      `json:"nombre"`
	Categoria       *string                     `json:"categoria"`
	Marca           *string                     `json:"marca"`
	UnidadBase      string                      `json:"unidadBase"`
	CostoReferencia *net.Decimal                `json:"costoReferencia"`
	Foto            *string                     `json:"foto"`
	Activo          bool                        `json:"activo"`
	Presentaciones  []PresentacionFilaRespuesta `json:"presentaciones"`
}

type PresentacionFilaRespuesta struct {
	ID     int64       `json:"id"`
	Nombre string      `json:"nombre"`
	Factor net.Decimal `json:"factor"`
	EsBase bool        `json:"esBase"`
}

type ResumenProductos struct {
	Activos        int      `json:"activos"`
	Desactivados   int      `json:"desactivados"`
	Presentaciones int      `json:"presentaciones"`
	Categorias     []string `json:"categorias"`
	Marcas         []string `json:"marcas"`
}

// productoLeido es el producto con los nombres de sus relaciones, como lo traía ConDetalle() en .NET.
type productoLeido struct {
	models.Producto
	CategoriaNombre *string `db:"CategoriaNombre"`
	MarcaNombre     *string `db:"MarcaNombre"`
	UnidadBaseCod   *string `db:"UnidadBaseCodigo"`
	ContenidoCod    *string `db:"ContenidoUnidadCodigo"`
}

type presentacionLeida struct {
	models.ProductoPresentacion
	UnidadCodigo *string `db:"UnidadCodigo"`
}

const productoSelect = `select p.*, c.Nombre as CategoriaNombre, m.Nombre as MarcaNombre,
	ub.Codigo as UnidadBaseCodigo, cu.Codigo as ContenidoUnidadCodigo
	from Productos p
	left join Categorias c on c.Id = p.CategoriaId
	left join Marcas m on m.Id = p.MarcaId
	left join UnidadesMedida ub on ub.Id = p.UnidadBaseId
	left join UnidadesMedida cu on cu.Id = p.ContenidoUnidadId`

const presentacionSelect = `select pr.*, u.Codigo as UnidadCodigo
	from ProductoPresentaciones pr left join UnidadesMedida u on u.Id = pr.UnidadId`

// Productos es el catálogo entero, para los selectores de todo el sistema. Quien no administra el catálogo
// no ve el costo: vende al precio de la lista.
func Productos(ctx context.Context, conCosto bool) ([]ProductoRespuesta, error) {
	leidos, err := db.Select[productoLeido](ctx, productoSelect+" order by p.Activo desc, p.Nombre, p.Id")
	if err != nil {
		return nil, err
	}
	presentaciones, err := db.Select[presentacionLeida](ctx, presentacionSelect+" order by pr.ProductoId, pr.Factor, pr.Id")
	if err != nil {
		return nil, err
	}
	porProducto := map[int64][]presentacionLeida{}
	for _, p := range presentaciones {
		porProducto[p.ProductoId] = append(porProducto[p.ProductoId], p)
	}
	lista := make([]ProductoRespuesta, len(leidos))
	for i, p := range leidos {
		lista[i] = productoRespuesta(p, porProducto[p.ID])
		if !conCosto {
			lista[i].CostoReferencia = nil
		}
	}
	return lista, nil
}

// Producto es la ficha completa, con si ya tiene movimientos (cambiar su unidad base no los convierte).
func Producto(ctx context.Context, id int64) (ProductoRespuesta, error) {
	r, err := productoOError(ctx, id)
	if err != nil {
		return r, err
	}
	n, err := db.SelectOne[int](ctx, "select count(*) from MovimientosInventario where ProductoId = ?", id)
	if err != nil {
		return r, err
	}
	r.TieneMovimientos = n > 0
	return r, nil
}

// ListarProductos es una página del catálogo, con búsqueda, filtros y orden en la base.
func ListarProductos(ctx context.Context, c ConsultaTabla) (Pagina[ProductoFila], error) {
	var where []string
	var args []any
	agregar := func(condicion string, valores ...any) {
		where = append(where, condicion)
		args = append(args, valores...)
	}

	if texto := c.TextoBuscado(); texto != "" {
		l := Like(texto)
		agregar(`(p.Codigo like ? or p.Nombre like ? or (p.Descripcion is not null and p.Descripcion like ?)
			or (c.Id is not null and c.Nombre like ?) or (m.Id is not null and m.Nombre like ?))`, l, l, l, l, l)
	}
	if v := c.ValorDe("codigo"); v != "" {
		agregar("p.Codigo like ?", Like(v))
	}
	if v := c.ValorDe("nombre"); v != "" {
		agregar("p.Nombre like ?", Like(v))
	}
	if v := c.ValorDe("categoria"); v != "" {
		agregar("c.Id is not null and c.Nombre = ?", v)
	}
	if v := c.ValorDe("marca"); v != "" {
		agregar("m.Id is not null and m.Nombre = ?", v)
	}
	if v := c.ValorDe("unidadBase"); v != "" {
		agregar("ub.Id is not null and ub.Codigo = ?", v)
	}
	// Los que se venden en esa unidad: "Bolsa" deja los que tienen alguna bolsa.
	if v := c.ValorDe("presentaciones"); v != "" {
		agregar(`exists (select 1 from ProductoPresentaciones x join UnidadesMedida u on u.Id = x.UnidadId
			where x.ProductoId = p.Id and x.Activo = 1 and u.Codigo = ?)`, v)
	}
	if v := c.ValorDe("costoReferencia"); v != "" {
		if strings.EqualFold(v, "Sin costo") {
			agregar("(p.CostoReferencia is null or p.CostoReferencia = 0)")
		} else {
			agregar("(p.CostoReferencia is not null and p.CostoReferencia > 0)")
		}
	}
	// En pantalla el estado se lee "Activo" / "Inactivo", no true/false.
	if v := c.ValorDe("activo"); v != "" {
		agregar("p.Activo = ?", strings.EqualFold(v, "Activo"))
	}

	desde := ` from Productos p
		left join Categorias c on c.Id = p.CategoriaId
		left join Marcas m on m.Id = p.MarcaId
		left join UnidadesMedida ub on ub.Id = p.UnidadBaseId`
	if len(where) > 0 {
		desde += " where " + strings.Join(where, " and ")
	}

	sentido := " asc"
	if c.Descendente() {
		sentido = " desc"
	}
	orden := map[string]string{"codigo": "p.Codigo", "nombre": "p.Nombre", "categoria": "c.Nombre",
		"marca": "m.Nombre", "activo": "p.Activo"}
	ordenar := " order by p.Activo desc, p.Nombre, p.Id"
	if col, ok := orden[c.Columna()]; ok {
		ordenar = " order by " + col + sentido + ", p.Id" + sentido
	}

	total, err := db.SelectOne[int](ctx, "select count(*)"+desde, args...)
	if err != nil {
		return Pagina[ProductoFila]{}, err
	}

	type fila struct {
		ID              int64        `db:"Id"`
		Codigo          string       `db:"Codigo"`
		Nombre          string       `db:"Nombre"`
		Categoria       *string      `db:"Categoria"`
		Marca           *string      `db:"Marca"`
		UnidadBase      *string      `db:"UnidadBase"`
		CostoReferencia *net.Decimal `db:"CostoReferencia"`
		Foto            *string      `db:"Foto"`
		Activo          bool         `db:"Activo"`
	}
	filas, err := db.Select[fila](ctx, `select p.Id, p.Codigo, p.Nombre, c.Nombre as Categoria, m.Nombre as Marca,
		ub.Codigo as UnidadBase, p.CostoReferencia, p.Foto, p.Activo`+desde+ordenar+" limit ? offset ?",
		append(args, c.PorPaginaSegura(), c.Desplazamiento())...)
	if err != nil {
		return Pagina[ProductoFila]{}, err
	}

	items := make([]ProductoFila, len(filas))
	ids := make([]int64, len(filas))
	for i, f := range filas {
		ids[i] = f.ID
		items[i] = ProductoFila{ID: f.ID, Codigo: f.Codigo, Nombre: f.Nombre, Categoria: f.Categoria, Marca: f.Marca,
			UnidadBase: productoTexto(f.UnidadBase), CostoReferencia: f.CostoReferencia, Foto: f.Foto, Activo: f.Activo,
			Presentaciones: []PresentacionFilaRespuesta{}}
	}
	if len(ids) > 0 {
		presentaciones, err := db.Select[models.ProductoPresentacion](ctx,
			"select * from ProductoPresentaciones where ProductoId in (?) order by Factor, Id", db.In(ids))
		if err != nil {
			return Pagina[ProductoFila]{}, err
		}
		posicion := map[int64]int{}
		for i, id := range ids {
			posicion[id] = i
		}
		for _, pr := range presentaciones {
			i := posicion[pr.ProductoId]
			items[i].Presentaciones = append(items[i].Presentaciones, PresentacionFilaRespuesta{
				ID: pr.ID, Nombre: pr.Nombre, Factor: pr.Factor, EsBase: productoEsBase(pr.Factor)})
		}
	}

	return Pagina[ProductoFila]{Items: items, Total: total, Pagina: c.PaginaSegura(), PorPagina: c.PorPaginaSegura()}, nil
}

// ResumenDeProductos son los contadores y los valores de filtro del catálogo completo, no de la página.
func ResumenDeProductos(ctx context.Context) (ResumenProductos, error) {
	var r ResumenProductos
	var err error
	if r.Activos, err = db.SelectOne[int](ctx, "select count(*) from Productos where Activo = 1"); err != nil {
		return r, err
	}
	if r.Desactivados, err = db.SelectOne[int](ctx, "select count(*) from Productos where Activo = 0"); err != nil {
		return r, err
	}
	if r.Presentaciones, err = db.SelectOne[int](ctx, "select count(*) from ProductoPresentaciones"); err != nil {
		return r, err
	}
	if r.Categorias, err = db.Select[string](ctx, `select distinct c.Nombre from Productos p
		join Categorias c on c.Id = p.CategoriaId order by c.Nombre`); err != nil {
		return r, err
	}
	if r.Marcas, err = db.Select[string](ctx, `select distinct m.Nombre from Productos p
		join Marcas m on m.Id = p.MarcaId order by m.Nombre`); err != nil {
		return r, err
	}
	return r, nil
}

func productoOError(ctx context.Context, id int64) (ProductoRespuesta, error) {
	r, ok, err := productoPor(ctx, "p.Id = ?", id)
	if err != nil {
		return r, err
	}
	if !ok {
		return r, errores.NoEncontrado("No existe el producto %d", id)
	}
	return r, nil
}

func productoPor(ctx context.Context, condicion string, valor any) (ProductoRespuesta, bool, error) {
	leidos, err := db.Select[productoLeido](ctx, productoSelect+" where "+condicion+" limit 1", valor)
	if err != nil || len(leidos) == 0 {
		return ProductoRespuesta{}, false, err
	}
	presentaciones, err := db.Select[presentacionLeida](ctx,
		presentacionSelect+" where pr.ProductoId = ? order by pr.Factor, pr.Id", leidos[0].ID)
	if err != nil {
		return ProductoRespuesta{}, false, err
	}
	return productoRespuesta(leidos[0], presentaciones), true, nil
}

func productoRespuesta(p productoLeido, presentaciones []presentacionLeida) ProductoRespuesta {
	r := ProductoRespuesta{ID: p.ID, Codigo: p.Codigo, Nombre: p.Nombre, Descripcion: p.Descripcion,
		CategoriaID: p.CategoriaId, Categoria: p.CategoriaNombre, MarcaID: p.MarcaId, Marca: p.MarcaNombre,
		UnidadBaseID: p.UnidadBaseId, UnidadBase: productoTexto(p.UnidadBaseCod), Contenido: p.Contenido,
		ContenidoUnidadID: p.ContenidoUnidadId, ContenidoUnidad: p.ContenidoCod, CostoReferencia: p.CostoReferencia,
		PrecioReferencia: p.PrecioReferencia, AfectoIgv: p.AfectoIgv, PesoUnidadBase: p.PesoUnidadBase, Foto: p.Foto,
		ControlaStock: p.ControlaStock, StockMinimo: p.StockMinimo, Activo: p.Activo, FechaCreacion: p.FechaCreacion,
		Presentaciones: make([]PresentacionRespuesta, len(presentaciones))}
	for i, pr := range presentaciones {
		r.Presentaciones[i] = presentacionRespuesta(pr)
	}
	return r
}

func presentacionRespuesta(p presentacionLeida) PresentacionRespuesta {
	return PresentacionRespuesta{ID: p.ID, ProductoID: p.ProductoId, UnidadID: p.UnidadId, Unidad: productoTexto(p.UnidadCodigo),
		Nombre: p.Nombre, Factor: p.Factor, EsBase: productoEsBase(p.Factor), EsCompra: p.EsCompra, EsVenta: p.EsVenta,
		PredeterminadaVenta: p.PredeterminadaVenta, PredeterminadaCompra: p.PredeterminadaCompra,
		PrecioPorPresentacion: p.PrecioPorPresentacion, CodigoBarras: p.CodigoBarras, Activo: p.Activo}
}

var productoUno = net.DeEntero(1)

func productoEsBase(factor net.Decimal) bool { return factor.Cmp(productoUno.Decimal) == 0 }

func productoTexto(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}
