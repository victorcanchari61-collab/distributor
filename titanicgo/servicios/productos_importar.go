package servicios

import (
	"context"
	"errors"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/support/errores"
	"app/support/net"
	"app/tiemporeal"
)

// ImportarProductosDatos es una tanda de filas de un catálogo de un sistema viejo: la unidad viene por código
// ("KG", "UND") y hasta tres precios sueltos en vez de la estructura de listas.
type ImportarProductosDatos struct {
	Filas                []ProductoImportado `json:"filas"`
	ActualizarExistentes bool                `json:"actualizarExistentes"`
}

type ProductoImportado struct {
	Codigo           *string       `json:"codigo"`
	Nombre           *string       `json:"nombre"`
	UnidadBaseCodigo *string       `json:"unidadBaseCodigo"`
	CostoReferencia  *net.Decimal  `json:"costoReferencia"`
	Presentaciones   []net.Decimal `json:"presentaciones"`
	PrecioContado    *net.Decimal  `json:"precioContado"`
	PrecioPorSaco    *net.Decimal  `json:"precioPorSaco"`
	PrecioMayorista  *net.Decimal  `json:"precioMayorista"`
}

// ImportarProductos es el alta masiva. Cada fila va por su cuenta: una mala no tumba a las buenas. Si el
// producto ya existe y se pide actualizar, se refresca su nombre, costo y precios, nunca sus presentaciones,
// para no pisar lo que ya se ajustó a mano. Las listas "Por saco" y "Mayorista" se crean solas la primera
// vez que una fila trae ese precio: un catálogo sin columnas de precio no crea ninguna lista.
func ImportarProductos(ctx context.Context, d ImportarProductosDatos) (ResultadoImportacion, error) {
	resultado := ResultadoImportacion{Errores: []ErrorDeImportado{}}
	unidades, err := db.Select[models.UnidadMedida](ctx, "select * from UnidadesMedida order by Tipo, Codigo")
	if err != nil {
		return resultado, err
	}
	listas, err := db.Select[models.ListaPrecio](ctx,
		"select * from ListasPrecio order by Activo desc, EsPredeterminada desc, Nombre")
	if err != nil {
		return resultado, err
	}

	var contado, porSaco, mayorista *models.ListaPrecio
	obtener := func(nombre string) (*models.ListaPrecio, error) {
		for i := range listas {
			if listas[i].Nombre == nombre {
				return &listas[i], nil
			}
		}
		l := models.ListaPrecio{Nombre: nombre, Activo: true, FechaCreacion: net.Ahora()}
		if err := model.Create(ctx, &l); err != nil {
			return nil, err
		}
		listas = append(listas, l)
		return &listas[len(listas)-1], nil
	}
	precios := productoPreciosImportados{
		contado: func() (*models.ListaPrecio, error) {
			if contado == nil {
				for i := range listas {
					if listas[i].EsPredeterminada {
						contado = &listas[i]
						break
					}
				}
			}
			if contado == nil {
				l, err := obtener("Contado")
				contado = l
				return l, err
			}
			return contado, nil
		},
		porSaco: func() (l *models.ListaPrecio, err error) {
			if porSaco == nil {
				porSaco, err = obtener("Por saco")
			}
			return porSaco, err
		},
		mayorista: func() (l *models.ListaPrecio, err error) {
			if mayorista == nil {
				mayorista, err = obtener("Mayorista")
			}
			return mayorista, err
		},
	}

	vistos := map[string]bool{}
	for i, fila := range d.Filas {
		codigo := strings.ToUpper(strings.TrimSpace(productoTexto(fila.Codigo)))
		omitir := func(motivo string) {
			resultado.Omitidos++
			resultado.Errores = append(resultado.Errores, ErrorDeImportado{Fila: i + 1, Documento: codigo, Motivo: motivo})
		}

		creado, err := productoImportarFila(ctx, d.ActualizarExistentes, fila, codigo, unidades, vistos, precios)
		var app *errores.App
		switch {
		case errors.As(err, &app) && (app.Status == 400 || app.Status == 409):
			omitir(app.Mensaje)
		case err != nil:
			return resultado, err
		case creado == productoFilaCreada:
			resultado.Creados++
		case creado == productoFilaActualizada:
			resultado.Actualizados++
		}
	}

	tiemporeal.Avisar("productos", "importado", map[string]any{"creados": resultado.Creados, "actualizados": resultado.Actualizados})
	// Sin precios en el archivo no hay nada que recargar en Listas de precios.
	if contado != nil || porSaco != nil || mayorista != nil {
		tiemporeal.Avisar("listasprecio", "precios", map[string]any{})
	}
	return resultado, nil
}

type productoDesenlace int

const (
	productoFilaOmitida productoDesenlace = iota
	productoFilaCreada
	productoFilaActualizada
)

type productoPreciosImportados struct {
	contado, porSaco, mayorista func() (*models.ListaPrecio, error)
}

// productoOmitido marca una fila que se salta con su motivo; no es un error de la base.
func productoOmitido(motivo string) error { return errores.Conflicto("%s", motivo) }

func productoImportarFila(ctx context.Context, actualizar bool, fila ProductoImportado, codigo string,
	unidades []models.UnidadMedida, vistos map[string]bool, precios productoPreciosImportados) (productoDesenlace, error) {
	if codigo == "" {
		return 0, errores.Invalido("Falta el código")
	}
	if strings.TrimSpace(productoTexto(fila.Nombre)) == "" {
		return 0, errores.Invalido("Falta el nombre")
	}
	pedida := strings.TrimSpace(productoTexto(fila.UnidadBaseCodigo))
	var unidad *models.UnidadMedida
	for i := range unidades {
		if strings.EqualFold(unidades[i].Codigo, pedida) {
			unidad = &unidades[i]
			break
		}
	}
	if unidad == nil {
		return 0, errores.Invalido("No existe la unidad '%s'", productoTexto(fila.UnidadBaseCodigo))
	}
	if vistos[codigo] {
		return 0, productoOmitido("El código se repite dentro del archivo")
	}
	vistos[codigo] = true

	existentes, err := db.Select[models.Producto](ctx, "select * from Productos where Codigo = ? limit 1", codigo)
	if err != nil {
		return 0, err
	}
	if len(existentes) > 0 {
		if !actualizar {
			return 0, productoOmitido("Ya existe un producto con ese código")
		}
		existente := existentes[0]
		valores := db.Values{"Nombre": strings.TrimSpace(*fila.Nombre)}
		if fila.CostoReferencia != nil {
			valores["CostoReferencia"] = *fila.CostoReferencia
		}
		if err := model.Update(ctx, &existente, valores); err != nil {
			return 0, err
		}
		bases, err := db.Select[int64](ctx,
			"select Id from ProductoPresentaciones where ProductoId = ? and Factor = 1 order by Id limit 1", existente.ID)
		if err != nil {
			return 0, err
		}
		if len(bases) > 0 {
			if err := productoAsignarPrecios(ctx, bases[0], precios, fila); err != nil {
				return 0, err
			}
		}
		return productoFilaActualizada, nil
	}

	p := models.Producto{Codigo: codigo, Nombre: strings.TrimSpace(*fila.Nombre), UnidadBaseId: unidad.ID,
		CostoReferencia: fila.CostoReferencia, ControlaStock: true, StockMinimo: net.DeEntero(0), Activo: true,
		FechaCreacion: net.Ahora()}
	presentaciones := []models.ProductoPresentacion{{UnidadId: unidad.ID, Nombre: unidad.Nombre, Factor: net.DeEntero(1),
		EsCompra: true, EsVenta: true, PredeterminadaVenta: true, PredeterminadaCompra: true, Activo: true}}
	for _, factor := range fila.Presentaciones {
		if factor.Signo() <= 0 || productoEsBase(factor) || productoFactorRepetido(presentaciones, factor) {
			continue
		}
		presentaciones = append(presentaciones, models.ProductoPresentacion{UnidadId: unidad.ID,
			Nombre: productoFactorTexto(factor) + " " + unidad.Codigo, Factor: factor, EsCompra: true, EsVenta: true,
			Activo: true})
	}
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
		return 0, err
	}
	if err := productoAsignarPrecios(ctx, presentaciones[0].ID, precios, fila); err != nil {
		return 0, err
	}
	return productoFilaCreada, nil
}

func productoFactorRepetido(presentaciones []models.ProductoPresentacion, factor net.Decimal) bool {
	for _, p := range presentaciones[1:] {
		if p.Factor.Cmp(factor.Decimal) == 0 {
			return true
		}
	}
	return false
}

// productoAsignarPrecios deja cada precio que traiga la fila en su lista, sobre la presentación base. Una
// columna vacía o en cero no toca nada, ni crea la lista.
func productoAsignarPrecios(ctx context.Context, presentacionID int64, precios productoPreciosImportados, fila ProductoImportado) error {
	asignar := func(obtener func() (*models.ListaPrecio, error), precio *net.Decimal) error {
		if precio == nil || precio.Signo() <= 0 {
			return nil
		}
		lista, err := obtener()
		if err != nil {
			return err
		}
		existentes, err := db.Select[models.PrecioProducto](ctx,
			"select * from Precios where ListaPrecioId = ? and PresentacionId = ? and CantidadMinima = 1 limit 1",
			lista.ID, presentacionID)
		if err != nil {
			return err
		}
		if len(existentes) == 0 {
			nuevo := models.PrecioProducto{ListaPrecioId: lista.ID, PresentacionId: presentacionID, Precio: *precio,
				CantidadMinima: net.DeEntero(1), Activo: true, FechaActualizacion: net.Ahora()}
			return model.Create(ctx, &nuevo)
		}
		return model.Update(ctx, &existentes[0], db.Values{"Precio": *precio, "Activo": true, "FechaActualizacion": net.Ahora()})
	}
	if err := asignar(precios.contado, fila.PrecioContado); err != nil {
		return err
	}
	if err := asignar(precios.porSaco, fila.PrecioPorSaco); err != nil {
		return err
	}
	return asignar(precios.mayorista, fila.PrecioMayorista)
}
