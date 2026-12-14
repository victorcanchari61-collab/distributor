package servicios

import (
	"context"
	"strings"
	"sync"
	"time"

	"go.laravel.com/db"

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
	// Siempre la lista predeterminada: quien abre el enlace no elige lista ni ve cuáles hay.
	catalogo, err := CatalogoDeLista(ctx, nil)
	if err != nil {
		return nil, err
	}
	resultado := &CatalogoPublico{Categorias: catalogo.Categorias, Marcas: catalogo.Marcas,
		Productos: make([]CatalogoPublicoProducto, 0, len(catalogo.Productos))}
	for _, p := range catalogo.Productos {
		// Sin ids: el enlace público no expone ids internos.
		vende := make([]CatalogoPublicoPresentacion, 0, len(p.Presentaciones))
		for _, pr := range p.Presentaciones {
			vende = append(vende, CatalogoPublicoPresentacion{Nombre: pr.Nombre, Unidad: pr.Unidad, Factor: pr.Factor,
				Precio: pr.Precio, PrecioUnidadBase: pr.PrecioUnidadBase, Escalones: pr.Escalones})
		}
		resultado.Productos = append(resultado.Productos, CatalogoPublicoProducto{Nombre: p.Nombre,
			Descripcion: p.Descripcion, Categoria: p.Categoria, Marca: p.Marca, Foto: p.Foto, UnidadBase: p.UnidadBase,
			Contenido: p.Contenido, PrecioDesde: p.PrecioDesde, Presentaciones: vende})
	}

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
