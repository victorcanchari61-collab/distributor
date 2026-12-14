package servicios

import (
	"context"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/support/errores"
	"app/support/net"
	"app/tiemporeal"
)

// AgregarPresentacion agrega una forma de comprar o vender: saco de 50, caja x12.
func AgregarPresentacion(ctx context.Context, productoID int64, d PresentacionDatos) (PresentacionRespuesta, error) {
	if err := errores.Validar(d.problemas()...); err != nil {
		return PresentacionRespuesta{}, err
	}
	if _, err := productoModelo(ctx, productoID); err != nil {
		return PresentacionRespuesta{}, err
	}
	if err := productoValidarUnidad(ctx, d.UnidadID); err != nil {
		return PresentacionRespuesta{}, err
	}
	if productoEsBase(d.Factor) {
		return PresentacionRespuesta{}, errores.Invalido("El factor 1 ya lo tiene la presentación base del producto.")
	}
	n, err := db.SelectOne[int](ctx,
		"select count(*) from ProductoPresentaciones where ProductoId = ? and Factor = ?", productoID, d.Factor)
	if err != nil {
		return PresentacionRespuesta{}, err
	}
	if n > 0 {
		return PresentacionRespuesta{}, errores.Conflicto("El producto ya tiene una presentación de factor %s.", d.Factor.String())
	}

	p := models.ProductoPresentacion{ProductoId: productoID, UnidadId: d.UnidadID, Nombre: strings.TrimSpace(d.Nombre),
		Factor: d.Factor, EsCompra: productoSi(d.EsCompra), EsVenta: productoSi(d.EsVenta),
		PredeterminadaVenta: d.PredeterminadaVenta, PredeterminadaCompra: d.PredeterminadaCompra,
		PrecioPorPresentacion: d.PrecioPorPresentacion, CodigoBarras: limpiar(d.CodigoBarras), Activo: productoSi(d.Activo)}
	err = db.Transaction(ctx, func(ctx context.Context) error {
		if err := model.Create(ctx, &p); err != nil {
			return err
		}
		return presentacionUnicaPredeterminada(ctx, p)
	})
	if err != nil {
		return PresentacionRespuesta{}, err
	}

	r, err := presentacionOError(ctx, p.ID)
	if err != nil {
		return r, err
	}
	tiemporeal.Avisar("productos", "presentacion", r)
	return r, nil
}

func EditarPresentacion(ctx context.Context, id int64, d PresentacionDatos) (PresentacionRespuesta, error) {
	if err := errores.Validar(d.problemas()...); err != nil {
		return PresentacionRespuesta{}, err
	}
	p, err := presentacionModelo(ctx, id)
	if err != nil {
		return PresentacionRespuesta{}, err
	}

	esBase := productoEsBase(p.Factor)
	// Cambiar el factor de la base equivale a cambiar la unidad base.
	if esBase && !productoEsBase(d.Factor) {
		return PresentacionRespuesta{}, errores.Invalido(
			"La presentación base es la referencia del producto: su factor siempre es 1.")
	}
	if !esBase {
		if err := productoValidarUnidad(ctx, d.UnidadID); err != nil {
			return PresentacionRespuesta{}, err
		}
		// La base de datos no admite dos presentaciones del mismo producto con el mismo factor: se dice con
		// cuál choca en vez de dejar que el guardado falle sin explicación.
		if productoEsBase(d.Factor) {
			return PresentacionRespuesta{}, errores.Invalido("El factor 1 ya lo tiene la presentación base del producto: " +
				"una unidad suelta es la base misma, no otra presentación.")
		}
		if d.Factor.Cmp(p.Factor.Decimal) != 0 {
			otras, err := db.Select[models.ProductoPresentacion](ctx,
				"select * from ProductoPresentaciones where ProductoId = ? and Id <> ? and Factor = ? order by Factor, Id limit 1",
				p.ProductoId, p.ID, d.Factor)
			if err != nil {
				return PresentacionRespuesta{}, err
			}
			if len(otras) > 0 {
				return PresentacionRespuesta{}, errores.Conflicto("«%s» ya tiene factor %s: "+
					"dos presentaciones del mismo producto no pueden equivaler a lo mismo.", otras[0].Nombre, productoFactorTexto(d.Factor))
			}
		}
		p.UnidadId = d.UnidadID
		p.Factor = d.Factor
	}

	p.Nombre = strings.TrimSpace(d.Nombre)
	p.EsCompra = productoSi(d.EsCompra)
	p.EsVenta = productoSi(d.EsVenta)
	p.PredeterminadaVenta = d.PredeterminadaVenta
	p.PredeterminadaCompra = d.PredeterminadaCompra
	p.PrecioPorPresentacion = d.PrecioPorPresentacion
	p.CodigoBarras = limpiar(d.CodigoBarras)
	p.Activo = esBase || productoSi(d.Activo)
	err = db.Transaction(ctx, func(ctx context.Context) error {
		if err := model.Save(ctx, &p); err != nil {
			return err
		}
		return presentacionUnicaPredeterminada(ctx, p)
	})
	if err != nil {
		return PresentacionRespuesta{}, err
	}

	r, err := presentacionOError(ctx, id)
	if err != nil {
		return r, err
	}
	tiemporeal.Avisar("productos", "presentacion", r)
	return r, nil
}

func EliminarPresentacion(ctx context.Context, id int64) error {
	p, err := presentacionModelo(ctx, id)
	if err != nil {
		return err
	}
	if productoEsBase(p.Factor) {
		return errores.Invalido("La presentación base no se elimina: es la unidad en la que se lleva el stock.")
	}
	precios, err := productoContarPrecios(ctx, id)
	if err != nil {
		return err
	}
	if precios > 0 {
		return errores.Invalido("La presentación tiene %d precio(s) cargado(s). Desactívala en vez de eliminarla.", precios)
	}
	if err := model.Delete(ctx, &p); err != nil {
		return err
	}
	tiemporeal.Avisar("productos", "presentacion", map[string]any{"id": id})
	return nil
}

// AUnidadBase dice cuánta unidad base mueve una cantidad en cierta presentación: 2 sacos de 50 kg → 100 kg.
func AUnidadBase(ctx context.Context, presentacionID int64, cantidad net.Decimal) (net.Decimal, error) {
	p, err := presentacionModelo(ctx, presentacionID)
	if err != nil {
		return net.Decimal{}, err
	}
	return cantidad.Por(p.Factor), nil
}

// presentacionUnicaPredeterminada deja una sola predeterminada de venta y una de compra.
func presentacionUnicaPredeterminada(ctx context.Context, p models.ProductoPresentacion) error {
	if !p.PredeterminadaVenta && !p.PredeterminadaCompra {
		return nil
	}
	otras, err := db.Select[models.ProductoPresentacion](ctx,
		"select * from ProductoPresentaciones where ProductoId = ? and Id <> ? order by Id", p.ProductoId, p.ID)
	if err != nil {
		return err
	}
	for i := range otras {
		valores := db.Values{}
		if p.PredeterminadaVenta {
			valores["PredeterminadaVenta"] = false
		}
		if p.PredeterminadaCompra {
			valores["PredeterminadaCompra"] = false
		}
		if err := model.Update(ctx, &otras[i], valores); err != nil {
			return err
		}
	}
	return nil
}

func presentacionModelo(ctx context.Context, id int64) (models.ProductoPresentacion, error) {
	lista, err := db.Select[models.ProductoPresentacion](ctx, "select * from ProductoPresentaciones where Id = ?", id)
	if err != nil {
		return models.ProductoPresentacion{}, err
	}
	if len(lista) == 0 {
		return models.ProductoPresentacion{}, errores.NoEncontrado("No existe la presentación %d", id)
	}
	return lista[0], nil
}

func presentacionOError(ctx context.Context, id int64) (PresentacionRespuesta, error) {
	lista, err := db.Select[presentacionLeida](ctx, presentacionSelect+" where pr.Id = ?", id)
	if err != nil {
		return PresentacionRespuesta{}, err
	}
	if len(lista) == 0 {
		return PresentacionRespuesta{}, errores.NoEncontrado("No existe la presentación %d", id)
	}
	return presentacionRespuesta(lista[0]), nil
}

// productoFactorTexto es el formato "0.####" de .NET: hasta cuatro decimales, sin ceros sobrantes.
func productoFactorTexto(d net.Decimal) string {
	s := d.Round(4).String()
	if strings.Contains(s, ".") {
		s = strings.TrimRight(strings.TrimRight(s, "0"), ".")
	}
	return s
}
