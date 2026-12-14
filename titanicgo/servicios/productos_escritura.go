package servicios

import (
	"context"
	"fmt"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/support/errores"
	"app/support/net"
	"app/tiemporeal"
)

// ProductoDatos es el cuerpo de crear y editar un producto (Create/UpdateProductoRequest en .NET).
type ProductoDatos struct {
	Codigo            string       `json:"codigo"`
	Nombre            string       `json:"nombre"`
	Descripcion       *string      `json:"descripcion"`
	CategoriaID       *int64       `json:"categoriaId"`
	MarcaID           *int64       `json:"marcaId"`
	UnidadBaseID      int64        `json:"unidadBaseId"`
	Contenido         *net.Decimal `json:"contenido"`
	ContenidoUnidadID *int64       `json:"contenidoUnidadId"`
	CostoReferencia   *net.Decimal `json:"costoReferencia"`
	PrecioReferencia  *net.Decimal `json:"precioReferencia"`
	AfectoIgv         bool         `json:"afectoIgv"`
	PesoUnidadBase    *net.Decimal `json:"pesoUnidadBase"`
	Foto              *string      `json:"foto"`
	ControlaStock     *bool        `json:"controlaStock"`
	StockMinimo       *net.Decimal `json:"stockMinimo"`
	Activo            *bool        `json:"activo"`
	// Solo al crear: presentaciones además de la base, que se crea sola con la unidad base.
	Presentaciones []PresentacionDatos `json:"presentaciones"`
}

type PresentacionDatos struct {
	UnidadID              int64       `json:"unidadId"`
	Nombre                string      `json:"nombre"`
	Factor                net.Decimal `json:"factor"`
	EsCompra              *bool       `json:"esCompra"`
	EsVenta               *bool       `json:"esVenta"`
	PredeterminadaVenta   bool        `json:"predeterminadaVenta"`
	PredeterminadaCompra  bool        `json:"predeterminadaCompra"`
	PrecioPorPresentacion bool        `json:"precioPorPresentacion"`
	CodigoBarras          *string     `json:"codigoBarras"`
	Activo                *bool       `json:"activo"`
}

func (d ProductoDatos) problemas() []string {
	foto := d.Foto != nil && strings.TrimSpace(*d.Foto) != ""
	return []string{
		errores.Si(strings.TrimSpace(d.Codigo) == "", "'Codigo' no debería estar vacío."),
		productoMaximo("Codigo", 30, d.Codigo),
		errores.Si(strings.TrimSpace(d.Nombre) == "", "'Nombre' no debería estar vacío."),
		productoMaximo("Nombre", 150, d.Nombre),
		productoMaximo("Descripcion", 500, productoTexto(d.Descripcion)),
		productoMaximo("Foto", 250, productoTexto(d.Foto)),
		errores.Si(foto && !strings.HasPrefix(*d.Foto, "/uploads/"), "La foto no es una imagen subida al sistema"),
		errores.Si(d.UnidadBaseID <= 0, "Elige la unidad base del producto"),
		errores.Si(d.StockMinimo != nil && d.StockMinimo.Signo() < 0, "El stock mínimo no puede ser negativo"),
		errores.Si(d.CostoReferencia != nil && d.CostoReferencia.Signo() < 0, "El costo no puede ser negativo"),
		errores.Si(d.Contenido != nil && d.Contenido.Signo() <= 0, "El contenido debe ser mayor que cero"),
		// El contenido se lee junto a su unidad: "900 ML". Uno sin el otro no dice nada.
		errores.Si(d.Contenido != nil && d.ContenidoUnidadID == nil, "Indica la unidad del contenido"),
	}
}

func (d PresentacionDatos) problemas() []string {
	return []string{
		errores.Si(strings.TrimSpace(d.Nombre) == "", "'Nombre' no debería estar vacío."),
		productoMaximo("Nombre", 80, d.Nombre),
		errores.Si(d.UnidadID <= 0, "Elige la unidad"),
		// Un factor cero o negativo rompería toda conversión de stock.
		errores.Si(d.Factor.Signo() <= 0, "El factor debe ser mayor que cero"),
		productoMaximo("Codigo Barras", 40, productoTexto(d.CodigoBarras)),
	}
}

// productoMaximo es el MaximumLength de FluentValidation, con su mensaje.
func productoMaximo(campo string, maximo int, valor string) string {
	n := largo(valor)
	return errores.Si(n > maximo,
		fmt.Sprintf("'%s' debe ser menor o igual que %d caracteres. Ingresó %d caracteres.", campo, maximo, n))
}

func CrearProducto(ctx context.Context, d ProductoDatos) (ProductoRespuesta, error) {
	problemas := d.problemas()
	for _, p := range d.Presentaciones {
		problemas = append(problemas, p.problemas()...)
	}
	if err := errores.Validar(problemas...); err != nil {
		return ProductoRespuesta{}, err
	}

	codigo := strings.ToUpper(strings.TrimSpace(d.Codigo))
	if err := productoCodigoLibre(ctx, codigo, 0); err != nil {
		return ProductoRespuesta{}, err
	}
	if err := productoValidarReferencias(ctx, d); err != nil {
		return ProductoRespuesta{}, err
	}
	unidadBase, err := productoUnidad(ctx, d.UnidadBaseID)
	if err != nil {
		return ProductoRespuesta{}, err
	}
	if unidadBase == nil {
		return ProductoRespuesta{}, errores.Invalido("La unidad base indicada no existe")
	}

	// La presentación base va primero y siempre: es la que da sentido a los factores del resto.
	presentaciones := []models.ProductoPresentacion{{UnidadId: unidadBase.ID, Nombre: unidadBase.Nombre,
		Factor: net.DeEntero(1), EsCompra: true, EsVenta: true, PredeterminadaVenta: true, PredeterminadaCompra: true,
		Activo: true}}
	for _, extra := range d.Presentaciones {
		if err := productoValidarUnidad(ctx, extra.UnidadID); err != nil {
			return ProductoRespuesta{}, err
		}
		// Una segunda presentación de factor 1 sería un duplicado de la base con otro nombre.
		if productoEsBase(extra.Factor) {
			return ProductoRespuesta{}, errores.Invalido(
				"La presentación '%s' tiene factor 1: esa ya es la presentación base (%s).", extra.Nombre, unidadBase.Nombre)
		}
		presentaciones = append(presentaciones, models.ProductoPresentacion{UnidadId: extra.UnidadID,
			Nombre: strings.TrimSpace(extra.Nombre), Factor: extra.Factor, EsCompra: productoSi(extra.EsCompra),
			EsVenta: productoSi(extra.EsVenta), PrecioPorPresentacion: extra.PrecioPorPresentacion,
			CodigoBarras: limpiar(extra.CodigoBarras), Activo: productoSi(extra.Activo)})
	}
	productoAjustarPredeterminadas(presentaciones, d.Presentaciones)

	p := models.Producto{Codigo: codigo, Activo: true, FechaCreacion: net.Ahora()}
	productoAsignar(&p, d)
	err = db.Transaction(ctx, func(ctx context.Context) error {
		if err := model.Create(ctx, &p); err != nil {
			return err
		}
		for i := range presentaciones {
			presentaciones[i].ProductoId = p.ID
			if err := model.Create(ctx, &presentaciones[i]); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return ProductoRespuesta{}, err
	}

	r, err := productoOError(ctx, p.ID)
	if err != nil {
		return r, err
	}
	tiemporeal.Avisar("productos", "creado", r)
	return r, nil
}

func EditarProducto(ctx context.Context, id int64, d ProductoDatos) (ProductoRespuesta, error) {
	if err := errores.Validar(d.problemas()...); err != nil {
		return ProductoRespuesta{}, err
	}
	p, err := productoModelo(ctx, id)
	if err != nil {
		return ProductoRespuesta{}, err
	}
	codigo := strings.ToUpper(strings.TrimSpace(d.Codigo))
	if err := productoCodigoLibre(ctx, codigo, id); err != nil {
		return ProductoRespuesta{}, err
	}
	if err := productoValidarReferencias(ctx, d); err != nil {
		return ProductoRespuesta{}, err
	}

	err = db.Transaction(ctx, func(ctx context.Context) error {
		// Cambiar la unidad base no reescribe lo ya registrado (kardex, stock, capas: de UND a KG no hay
		// factor). Lo que sí se arrastra es la presentación base, que es la unidad base con otro nombre.
		if d.UnidadBaseID != p.UnidadBaseId {
			nueva, err := productoUnidad(ctx, d.UnidadBaseID)
			if err != nil {
				return err
			}
			if nueva == nil {
				return errores.Invalido("La unidad base indicada no existe")
			}
			bases, err := db.Select[models.ProductoPresentacion](ctx,
				"select * from ProductoPresentaciones where ProductoId = ? and Factor = 1 order by Id limit 1", id)
			if err != nil {
				return err
			}
			if len(bases) == 1 {
				if err := model.Update(ctx, &bases[0], db.Values{"UnidadId": nueva.ID, "Nombre": nueva.Nombre}); err != nil {
					return err
				}
			}
			p.UnidadBaseId = d.UnidadBaseID
		}
		p.Codigo = codigo
		productoAsignar(&p, d)
		p.Activo = productoSi(d.Activo)
		return model.Save(ctx, &p)
	})
	if err != nil {
		return ProductoRespuesta{}, err
	}

	r, err := productoOError(ctx, id)
	if err != nil {
		return r, err
	}
	tiemporeal.Avisar("productos", "actualizado", r)
	return r, nil
}

func CambiarEstadoProducto(ctx context.Context, id int64, activo bool) (ProductoRespuesta, error) {
	p, err := productoModelo(ctx, id)
	if err != nil {
		return ProductoRespuesta{}, err
	}
	if err := model.Update(ctx, &p, db.Values{"Activo": activo}); err != nil {
		return ProductoRespuesta{}, err
	}
	r, err := productoOError(ctx, id)
	if err != nil {
		return r, err
	}
	tiemporeal.Avisar("productos", "estado", r)
	return r, nil
}

func EliminarProducto(ctx context.Context, id int64) error {
	p, err := productoModelo(ctx, id)
	if err != nil {
		return err
	}
	presentaciones, err := db.Select[models.ProductoPresentacion](ctx,
		"select * from ProductoPresentaciones where ProductoId = ? order by Id", id)
	if err != nil {
		return err
	}
	for _, pr := range presentaciones {
		n, err := productoContarPrecios(ctx, pr.ID)
		if err != nil {
			return err
		}
		if n > 0 {
			return errores.Invalido("El producto tiene precios cargados. Desactívalo en vez de eliminarlo.")
		}
	}

	err = db.Transaction(ctx, func(ctx context.Context) error {
		for i := range presentaciones {
			if err := model.Delete(ctx, &presentaciones[i]); err != nil {
				return err
			}
		}
		return model.Delete(ctx, &p)
	})
	if err != nil {
		return err
	}
	tiemporeal.Avisar("productos", "eliminado", map[string]any{"id": id})
	return nil
}

// productoAsignar copia los campos comunes de crear y editar.
func productoAsignar(p *models.Producto, d ProductoDatos) {
	p.Nombre = strings.TrimSpace(d.Nombre)
	p.Descripcion = limpiar(d.Descripcion)
	p.CategoriaId = d.CategoriaID
	p.MarcaId = d.MarcaID
	p.UnidadBaseId = d.UnidadBaseID
	p.Contenido = d.Contenido
	p.ContenidoUnidadId = d.ContenidoUnidadID
	p.CostoReferencia = d.CostoReferencia
	p.PesoUnidadBase = d.PesoUnidadBase
	p.Foto = limpiar(d.Foto)
	p.PrecioReferencia = d.PrecioReferencia
	p.AfectoIgv = d.AfectoIgv
	p.ControlaStock = productoSi(d.ControlaStock)
	p.StockMinimo = net.DeEntero(0)
	if d.StockMinimo != nil {
		p.StockMinimo = *d.StockMinimo
	}
}

// productoAjustarPredeterminadas pasa las marcas de predeterminada pedidas a la presentación de ese factor,
// dejando la base como respaldo.
func productoAjustarPredeterminadas(presentaciones []models.ProductoPresentacion, pedidas []PresentacionDatos) {
	for _, pedida := range pedidas {
		if pedida.PredeterminadaVenta {
			for i := range presentaciones {
				presentaciones[i].PredeterminadaVenta = presentaciones[i].Factor.Cmp(pedida.Factor.Decimal) == 0
			}
			break
		}
	}
	for _, pedida := range pedidas {
		if pedida.PredeterminadaCompra {
			for i := range presentaciones {
				presentaciones[i].PredeterminadaCompra = presentaciones[i].Factor.Cmp(pedida.Factor.Decimal) == 0
			}
			break
		}
	}
}

func productoModelo(ctx context.Context, id int64) (models.Producto, error) {
	lista, err := db.Select[models.Producto](ctx, "select * from Productos where Id = ?", id)
	if err != nil {
		return models.Producto{}, err
	}
	if len(lista) == 0 {
		return models.Producto{}, errores.NoEncontrado("No existe el producto %d", id)
	}
	return lista[0], nil
}

func productoCodigoLibre(ctx context.Context, codigo string, excepto int64) error {
	n, err := db.SelectOne[int](ctx, "select count(*) from Productos where Codigo = ? and Id <> ?", codigo, excepto)
	if err != nil {
		return err
	}
	if n > 0 {
		return errores.Conflicto("Ya existe un producto con ese código")
	}
	return nil
}

func productoValidarReferencias(ctx context.Context, d ProductoDatos) error {
	if d.CategoriaID != nil {
		activo, existe, err := productoActivo(ctx, "Categorias", *d.CategoriaID)
		if err != nil {
			return err
		}
		if !existe {
			return errores.Invalido("La categoría indicada no existe")
		}
		if !activo {
			return errores.Invalido("La categoría indicada está desactivada")
		}
	}
	if d.MarcaID != nil {
		activo, existe, err := productoActivo(ctx, "Marcas", *d.MarcaID)
		if err != nil {
			return err
		}
		if !existe {
			return errores.Invalido("La marca indicada no existe")
		}
		if !activo {
			return errores.Invalido("La marca indicada está desactivada")
		}
	}
	if err := productoValidarUnidad(ctx, d.UnidadBaseID); err != nil {
		return err
	}
	if d.ContenidoUnidadID != nil {
		return productoValidarUnidad(ctx, *d.ContenidoUnidadID)
	}
	return nil
}

func productoActivo(ctx context.Context, tabla string, id int64) (activo, existe bool, err error) {
	lista, err := db.Select[bool](ctx, "select Activo from "+tabla+" where Id = ?", id)
	if err != nil || len(lista) == 0 {
		return false, false, err
	}
	return lista[0], true, nil
}

func productoUnidad(ctx context.Context, id int64) (*models.UnidadMedida, error) {
	lista, err := db.Select[models.UnidadMedida](ctx, "select * from UnidadesMedida where Id = ?", id)
	if err != nil || len(lista) == 0 {
		return nil, err
	}
	return &lista[0], nil
}

func productoValidarUnidad(ctx context.Context, id int64) error {
	u, err := productoUnidad(ctx, id)
	if err != nil {
		return err
	}
	if u == nil {
		return errores.Invalido("La unidad indicada no existe")
	}
	if !u.Activo {
		return errores.Invalido("La unidad %s está desactivada", u.Codigo)
	}
	return nil
}

func productoContarPrecios(ctx context.Context, presentacionID int64) (int, error) {
	return db.SelectOne[int](ctx, "select count(*) from Precios where PresentacionId = ?", presentacionID)
}

// productoSi lee un bool que en .NET vale true si no viene.
func productoSi(b *bool) bool { return b == nil || *b }
