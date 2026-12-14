package servicios

import (
	"context"
	"slices"
	"strings"
	"sync"
	"time"

	"go.laravel.com/db"
	"golang.org/x/text/collate"
	"golang.org/x/text/language"

	"app/models"
	"app/support/net"
)

// El catálogo que los clientes abren con un enlace, sin cuenta ni sesión (CatalogoPublicoController y
// CatalogoClienteService en .NET). Solo lo que un cliente debe ver: nombre, categoría, marca, foto, precios y
// presentaciones de venta, con los precios de la lista predeterminada. Nada de costos, stock ni ids.

type CatalogoPublico struct {
	Empresa    string                    `json:"empresa"`
	Telefono   *string                   `json:"telefono"`
	Categorias []string                  `json:"categorias"`
	Marcas     []string                  `json:"marcas"`
	Productos  []CatalogoPublicoProducto `json:"productos"`
}

type CatalogoPublicoProducto struct {
	Nombre         string                        `json:"nombre"`
	Descripcion    *string                       `json:"descripcion"`
	Categoria      *string                       `json:"categoria"`
	Marca          *string                       `json:"marca"`
	Foto           *string                       `json:"foto"`
	UnidadBase     string                        `json:"unidadBase"`
	Contenido      *string                       `json:"contenido"`
	PrecioDesde    net.Decimal                   `json:"precioDesde"`
	Presentaciones []CatalogoPublicoPresentacion `json:"presentaciones"`
}

type CatalogoPublicoPresentacion struct {
	Nombre           string                   `json:"nombre"`
	Unidad           string                   `json:"unidad"`
	Factor           net.Decimal              `json:"factor"`
	Precio           net.Decimal              `json:"precio"`
	PrecioUnidadBase net.Decimal              `json:"precioUnidadBase"`
	Escalones        []CatalogoPublicoEscalon `json:"escalones"`
}

type CatalogoPublicoEscalon struct {
	CantidadMinima net.Decimal `json:"cantidadMinima"`
	Precio         net.Decimal `json:"precio"`
}

// El enlace es público: lo abre cualquiera, cuantas veces quiera. Se guarda armado un minuto para que cada
// apertura no sea una consulta completa del catálogo.
var catalogoCache struct {
	sync.Mutex
	valor  *CatalogoPublico
	vencer time.Time
}

func CatalogoDelPublico(ctx context.Context) (*CatalogoPublico, error) {
	catalogoCache.Lock()
	defer catalogoCache.Unlock()
	if catalogoCache.valor != nil && time.Now().Before(catalogoCache.vencer) {
		return catalogoCache.valor, nil
	}
	c, err := catalogoArmarPublico(ctx)
	if err != nil {
		return nil, err
	}
	catalogoCache.valor, catalogoCache.vencer = c, time.Now().Add(time.Minute)
	return c, nil
}

func catalogoArmarPublico(ctx context.Context) (*CatalogoPublico, error) {
	listas, err := db.Select[models.ListaPrecio](ctx,
		"select * from ListasPrecio where Activo = 1 order by EsPredeterminada desc, Nombre")
	if err != nil {
		return nil, err
	}
	// Siempre la lista predeterminada (o la primera): quien abre el enlace no elige lista ni ve cuáles hay.
	precios := map[int64][]models.PrecioProducto{}
	if len(listas) > 0 {
		lista := listas[0]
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
	resultado := &CatalogoPublico{Productos: []CatalogoPublicoProducto{}}
	for _, p := range productos {
		lista := porProducto[p.ID]
		slices.SortStableFunc(lista, func(a, b presentacion) int {
			if c := a.Factor.Cmp(b.Factor.Decimal); c != 0 {
				return c
			}
			return orden.CompareString(a.Nombre, b.Nombre)
		})

		var vende []CatalogoPublicoPresentacion
		for _, pr := range lista {
			deLista := precios[pr.ID]
			var precio net.Decimal
			normal := slices.IndexFunc(deLista, func(x models.PrecioProducto) bool { return x.CantidadMinima.Cmp(net.DeEntero(1).Decimal) <= 0 })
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
				if x.CantidadMinima.Cmp(net.DeEntero(1).Decimal) > 0 && x.Precio.Signo() > 0 && x.Precio.Cmp(precio.Decimal) < 0 {
					escalones = append(escalones, CatalogoPublicoEscalon{CantidadMinima: x.CantidadMinima, Precio: x.Precio})
				}
			}
			unidad := ""
			if pr.UnidadNombre != nil {
				unidad = *pr.UnidadNombre
			}
			vende = append(vende, CatalogoPublicoPresentacion{Nombre: pr.Nombre, Unidad: unidad, Factor: pr.Factor,
				Precio: precio, PrecioUnidadBase: porBase, Escalones: escalones})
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
		item := CatalogoPublicoProducto{Nombre: p.Nombre, Categoria: p.CategoriaNombre, Marca: p.MarcaNombre,
			PrecioDesde: desde, Presentaciones: vende}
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

	resultado.Categorias = catalogoDistintos(resultado.Productos, func(p CatalogoPublicoProducto) *string { return p.Categoria })
	resultado.Marcas = catalogoDistintos(resultado.Productos, func(p CatalogoPublicoProducto) *string { return p.Marca })

	empresas, err := db.Select[models.Empresa](ctx, "select * from Empresas where Activa = 1 limit 1")
	if err != nil {
		return nil, err
	}
	if len(empresas) > 0 {
		e := empresas[0]
		resultado.Empresa = e.RazonSocial
		if e.NombreComercial != "" {
			resultado.Empresa = e.NombreComercial
		}
		if e.Telefono != nil && strings.TrimSpace(*e.Telefono) != "" {
			t := strings.TrimSpace(*e.Telefono)
			resultado.Telefono = &t
		}
	}
	return resultado, nil
}

// catalogoNumeroCorto escribe como el formato "0.##" de .NET: hasta dos decimales, sin ceros de relleno.
func catalogoNumeroCorto(d net.Decimal) string {
	texto := d.Round(2).String()
	if strings.Contains(texto, ".") {
		texto = strings.TrimRight(strings.TrimRight(texto, "0"), ".")
	}
	return texto
}

func catalogoDistintos(productos []CatalogoPublicoProducto, valor func(CatalogoPublicoProducto) *string) []string {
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
