package servicios

import (
	"context"
	"slices"
	"strings"

	"go.laravel.com/db"
	"golang.org/x/text/collate"
	"golang.org/x/text/language"

	"app/models"
	"app/support/errores"
	"app/support/net"
)

// El catálogo para mostrarle al cliente (CatalogoClienteService en .NET). Solo lo que es seguro enseñar:
// productos activos con alguna presentación de venta activa y con precio. El precio sale de la lista (el escalón
// de cantidad 1); si la lista no lo tiene, del precio de referencia del producto por su factor. Nunca costos ni
// stock.

type CatalogoCliente struct {
	Listas     []CatalogoLista           `json:"listas"`
	ListaID    *int64                    `json:"listaId"`
	Categorias []string                  `json:"categorias"`
	Marcas     []string                  `json:"marcas"`
	Productos  []CatalogoClienteProducto `json:"productos"`
}

type CatalogoLista struct {
	ID               int64  `json:"id"`
	Nombre           string `json:"nombre"`
	EsPredeterminada bool   `json:"esPredeterminada"`
}

type CatalogoClienteProducto struct {
	ID             int64                         `json:"id"`
	Codigo         string                        `json:"codigo"`
	Nombre         string                        `json:"nombre"`
	Descripcion    *string                       `json:"descripcion"`
	Categoria      *string                       `json:"categoria"`
	Marca          *string                       `json:"marca"`
	Foto           *string                       `json:"foto"`
	UnidadBase     string                        `json:"unidadBase"`
	Contenido      *string                       `json:"contenido"`
	PrecioDesde    net.Decimal                   `json:"precioDesde"`
	Presentaciones []CatalogoClientePresentacion `json:"presentaciones"`
}

type CatalogoClientePresentacion struct {
	ID               int64                    `json:"id"`
	Nombre           string                   `json:"nombre"`
	Unidad           string                   `json:"unidad"`
	Factor           net.Decimal              `json:"factor"`
	Precio           net.Decimal              `json:"precio"`
	PrecioUnidadBase net.Decimal              `json:"precioUnidadBase"`
	Escalones        []CatalogoPublicoEscalon `json:"escalones"`
}

// CatalogoDeLista arma el catálogo con los precios de una lista activa; sin lista, con la predeterminada (o la
// primera).
func CatalogoDeLista(ctx context.Context, listaID *int64) (*CatalogoCliente, error) {
	listas, err := db.Select[models.ListaPrecio](ctx,
		"select * from ListasPrecio where Activo = 1 order by EsPredeterminada desc, Nombre")
	if err != nil {
		return nil, err
	}
	var lista *models.ListaPrecio
	if listaID != nil {
		i := slices.IndexFunc(listas, func(l models.ListaPrecio) bool { return l.ID == *listaID })
		if i < 0 {
			return nil, errores.NoEncontrado("No existe la lista de precios %d", *listaID)
		}
		lista = &listas[i]
	} else if len(listas) > 0 {
		lista = &listas[0]
	}

	precios := map[int64][]models.PrecioProducto{}
	if lista != nil {
		filas, err := db.Select[models.PrecioProducto](ctx,
			"select * from Precios where ListaPrecioId = ? and Activo = 1", lista.ID)
		if err != nil {
			return nil, err
		}
		for _, p := range filas {
			precios[p.PresentacionId] = append(precios[p.PresentacionId], p)
		}
		for id := range precios {
			slices.SortStableFunc(precios[id], func(a, b models.PrecioProducto) int {
				return a.CantidadMinima.Cmp(b.CantidadMinima.Decimal)
			})
		}
	}

	type producto struct {
		models.Producto
		CategoriaNombre *string `db:"CategoriaNombre"`
		MarcaNombre     *string `db:"MarcaNombre"`
		UnidadBase      *string `db:"UnidadBaseNombre"`
		ContenidoCodigo *string `db:"ContenidoCodigo"`
	}
	productos, err := db.Select[producto](ctx, `select p.*, c.Nombre as CategoriaNombre, m.Nombre as MarcaNombre,
			ub.Nombre as UnidadBaseNombre, cu.Codigo as ContenidoCodigo
		from Productos p
		left join Categorias c on c.Id = p.CategoriaId
		left join Marcas m on m.Id = p.MarcaId
		left join UnidadesMedida ub on ub.Id = p.UnidadBaseId
		left join UnidadesMedida cu on cu.Id = p.ContenidoUnidadId
		where p.Activo = 1 order by p.Nombre`)
	if err != nil {
		return nil, err
	}

	type presentacion struct {
		models.ProductoPresentacion
		UnidadNombre *string `db:"UnidadNombre"`
	}
	filas, err := db.Select[presentacion](ctx, `select pp.*, u.Nombre as UnidadNombre from ProductoPresentaciones pp
		join Productos p on p.Id = pp.ProductoId left join UnidadesMedida u on u.Id = pp.UnidadId
		where p.Activo = 1 and pp.Activo = 1 and pp.EsVenta = 1`)
	if err != nil {
		return nil, err
	}
	porProducto := map[int64][]presentacion{}
	for _, f := range filas {
		porProducto[f.ProductoId] = append(porProducto[f.ProductoId], f)
	}

	orden := collate.New(language.Spanish)
	uno := net.DeEntero(1).Decimal
	resultado := &CatalogoCliente{Listas: []CatalogoLista{}, Productos: []CatalogoClienteProducto{}}
	for _, l := range listas {
		resultado.Listas = append(resultado.Listas, CatalogoLista{ID: l.ID, Nombre: l.Nombre, EsPredeterminada: l.EsPredeterminada})
	}
	if lista != nil {
		resultado.ListaID = &lista.ID
	}

	for _, p := range productos {
		deProducto := porProducto[p.ID]
		slices.SortStableFunc(deProducto, func(a, b presentacion) int {
			if c := a.Factor.Cmp(b.Factor.Decimal); c != 0 {
				return c
			}
			return orden.CompareString(a.Nombre, b.Nombre)
		})

		var vende []CatalogoClientePresentacion
		for _, pr := range deProducto {
			deLista := precios[pr.ID]
			var precio net.Decimal
			normal := slices.IndexFunc(deLista, func(x models.PrecioProducto) bool { return x.CantidadMinima.Cmp(uno) <= 0 })
			switch {
			case normal >= 0 && deLista[normal].Precio.Signo() > 0:
				precio = deLista[normal].Precio
			case p.PrecioReferencia != nil && p.PrecioReferencia.Signo() > 0:
				precio = p.PrecioReferencia.Por(pr.Factor).Redondear(2)
			default:
				continue
			}
			porBase := precio
			if pr.Factor.Signo() > 0 {
				porBase = net.Decimal{Decimal: precio.Div(pr.Factor.Decimal, 28)}.Redondear(2)
			}
			escalones := []CatalogoPublicoEscalon{}
			for _, x := range deLista {
				if x.CantidadMinima.Cmp(uno) > 0 && x.Precio.Signo() > 0 && x.Precio.Cmp(precio.Decimal) < 0 {
					escalones = append(escalones, CatalogoPublicoEscalon{CantidadMinima: x.CantidadMinima, Precio: x.Precio})
				}
			}
			unidad := ""
			if pr.UnidadNombre != nil {
				unidad = *pr.UnidadNombre
			}
			vende = append(vende, CatalogoClientePresentacion{ID: pr.ID, Nombre: pr.Nombre, Unidad: unidad,
				Factor: pr.Factor, Precio: precio, PrecioUnidadBase: porBase, Escalones: escalones})
		}
		// Un producto que no se vende en ninguna presentación, o sin precio, no es de catálogo.
		if len(vende) == 0 {
			continue
		}

		desde := vende[0].Precio
		for _, v := range vende[1:] {
			if v.Precio.Cmp(desde.Decimal) < 0 {
				desde = v.Precio
			}
		}
		item := CatalogoClienteProducto{ID: p.ID, Codigo: p.Codigo, Nombre: p.Nombre, Categoria: p.CategoriaNombre,
			Marca: p.MarcaNombre, PrecioDesde: desde, Presentaciones: vende}
		if p.Descripcion != nil && strings.TrimSpace(*p.Descripcion) != "" {
			d := strings.TrimSpace(*p.Descripcion)
			item.Descripcion = &d
		}
		if p.Foto != nil && strings.TrimSpace(*p.Foto) != "" {
			item.Foto = p.Foto
		}
		if p.UnidadBase != nil {
			item.UnidadBase = *p.UnidadBase
		}
		if p.Contenido != nil && p.ContenidoCodigo != nil {
			c := catalogoNumeroCorto(*p.Contenido) + " " + *p.ContenidoCodigo
			item.Contenido = &c
		}
		resultado.Productos = append(resultado.Productos, item)
	}

	resultado.Categorias = catalogoDistintos(resultado.Productos, func(p CatalogoClienteProducto) *string { return p.Categoria })
	resultado.Marcas = catalogoDistintos(resultado.Productos, func(p CatalogoClienteProducto) *string { return p.Marca })
	return resultado, nil
}

func catalogoDistintos(productos []CatalogoClienteProducto, valor func(CatalogoClienteProducto) *string) []string {
	vistos := map[string]bool{}
	lista := []string{}
	for _, p := range productos {
		v := valor(p)
		if v == nil || strings.TrimSpace(*v) == "" || vistos[*v] {
			continue
		}
		vistos[*v] = true
		lista = append(lista, *v)
	}
	orden := collate.New(language.Spanish, collate.IgnoreCase)
	slices.SortStableFunc(lista, orden.CompareString)
	return lista
}
