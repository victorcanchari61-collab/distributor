package servicios

import (
	"context"

	"go.laravel.com/db"

	"app/models"
	"app/support/errores"
	"app/support/net"
	"app/tiemporeal"
)

// Ajustes de inventario (InventarioService en .NET, sección "Ajustes"). La anulación, que comparten ajustes,
// transferencias, recepciones y devoluciones de préstamo, es InventarioAnularDocumento.

type LineaAjusteDatos struct {
	ProductoID        int64        `json:"productoId"`
	PresentacionID    *int64       `json:"presentacionId"`
	Cantidad          net.Decimal  `json:"cantidad"`
	CostoPresentacion *net.Decimal `json:"costoPresentacion"`
	Lote              *string      `json:"lote"`
	FechaVencimiento  *net.Fecha   `json:"fechaVencimiento"`
}

type AjusteDatos struct {
	AlmacenID   int64              `json:"almacenId"`
	MotivoID    int64              `json:"motivoId"`
	Fecha       *net.Fecha         `json:"fecha"`
	Observacion *string            `json:"observacion"`
	Flete       net.Decimal        `json:"flete"`
	Detalle     []LineaAjusteDatos `json:"detalle"`
}

func (d AjusteDatos) validar() error {
	problemas := []string{
		errores.Si(d.AlmacenID <= 0, "Elige el almacén"),
		errores.Si(d.MotivoID <= 0, "Elige el motivo"),
		catalogoMaximoNulo("Observacion", d.Observacion, 250),
		errores.Si(d.Flete.Signo() < 0, "El flete no puede ser negativo"),
		errores.Si(len(d.Detalle) == 0, "Agrega al menos un producto"),
	}
	for _, l := range d.Detalle {
		problemas = append(problemas,
			errores.Si(l.ProductoID <= 0, "Elige el producto"),
			errores.Si(l.Cantidad.Signo() <= 0, "La cantidad debe ser mayor que cero"),
			errores.Si(l.CostoPresentacion != nil && l.CostoPresentacion.Signo() < 0, "El costo no puede ser negativo"),
		)
	}
	return errores.Validar(problemas...)
}

// InventarioDocumentosDeTipo es el GET del listado de una familia (ajustes, transferencias, recepciones):
// los 300 más recientes, sin detalle.
func InventarioDocumentosDeTipo(ctx context.Context, tipo string) ([]DocumentoInventarioRespuesta, error) {
	donde, args := inventarioFamilia(&tipo)
	filas, err := db.Select[inventarioDocumentoFila](ctx,
		inventarioDocumentosSQL+donde+" order by d.Fecha desc, d.Id desc limit 300", args...)
	if err != nil {
		return nil, err
	}
	lista := make([]DocumentoInventarioRespuesta, len(filas))
	for i, f := range filas {
		lista[i] = inventarioDocumentoRespuesta(f, nil)
	}
	return lista, nil
}

func CrearAjusteInventario(ctx context.Context, d AjusteDatos, usuarioID *int64) (DocumentoInventarioRespuesta, error) {
	if err := d.validar(); err != nil {
		return DocumentoInventarioRespuesta{}, err
	}
	almacen, err := InventarioAlmacen(ctx, d.AlmacenID)
	if err != nil {
		return DocumentoInventarioRespuesta{}, err
	}
	if !almacen.Activo {
		return DocumentoInventarioRespuesta{}, errores.Invalido("El almacén está desactivado")
	}
	motivo, err := InventarioMotivo(ctx, d.MotivoID)
	if err != nil {
		return DocumentoInventarioRespuesta{}, err
	}
	// Un ajuste solo admite motivos manuales: si se pudiera elegir "Venta" a mano, el stock bajaría sin que
	// exista la venta.
	if motivo.DelSistema {
		return DocumentoInventarioRespuesta{}, errores.Invalido("'%s' lo genera un documento del sistema; no se elige en un ajuste.", motivo.Nombre)
	}
	if !motivo.Activo {
		return DocumentoInventarioRespuesta{}, errores.Invalido("El motivo está desactivado")
	}

	esEntrada := motivo.Tipo == InvEntrada
	fecha := net.Ahora()
	if d.Fecha != nil {
		fecha = *d.Fecha
	}
	documento := models.DocumentoInventario{Tipo: InvAjuste, AlmacenId: almacen.ID, MotivoId: motivo.ID,
		Fecha: fecha, Observacion: limpiar(d.Observacion), UsuarioId: usuarioID}

	// El flete se reparte entre las líneas según lo que pesa cada una en el total: la línea más cara carga
	// más flete.
	baseFlete := net.DeEntero(0)
	for _, l := range d.Detalle {
		baseFlete = baseFlete.Mas(ajusteCosto(l).Por(l.Cantidad))
	}

	err = db.Transaction(ctx, func(ctx context.Context) error {
		if err := InventarioCrearDocumento(ctx, &documento); err != nil {
			return err
		}
		for _, l := range d.Detalle {
			producto, err := InventarioProducto(ctx, l.ProductoID)
			if err != nil {
				return err
			}
			controla, err := db.SelectOne[bool](ctx, "select ControlaStock from Productos where Id = ?", producto.ID)
			if err != nil {
				return err
			}
			if !controla {
				return errores.Invalido("'%s' no controla stock: no puede entrar en un ajuste.", producto.Nombre)
			}
			factor, presentacion, err := InventarioResolverFactor(ctx, l.PresentacionID, producto)
			if err != nil {
				return err
			}
			cantidad := l.Cantidad.Por(factor)
			m := models.MovimientoInventario{DocumentoId: documento.ID, ProductoId: producto.ID, AlmacenId: almacen.ID,
				MotivoId: motivo.ID, Tipo: motivo.Tipo, CantidadPresentacion: l.Cantidad, Cantidad: cantidad, Fecha: fecha,
				CostoUnitario: net.DeEntero(0), CostoTotal: net.DeEntero(0)}
			if presentacion != nil {
				m.PresentacionId = &presentacion.ID
			}

			if !esEntrada {
				if err := InventarioCrearMovimiento(ctx, &m); err != nil {
					return err
				}
				// El costo NO se declara: sale de las capas que se consumen.
				if err := InventarioConsumir(ctx, &m, producto, almacen.ID, cantidad); err != nil {
					return err
				}
				continue
			}

			costoLinea := ajusteCosto(l).Por(l.Cantidad)
			// Reparto proporcional del flete; si nada tiene costo, se reparte por cantidad de líneas para no
			// perder la plata del flete.
			var flete net.Decimal
			if baseFlete.Signo() > 0 {
				flete = d.Flete.Por(InventarioDividir(costoLinea, baseFlete))
			} else {
				flete = InventarioDividir(d.Flete, net.DeEntero(int64(len(d.Detalle))))
			}
			if !cantidad.IsZero() {
				m.CostoUnitario = InventarioRedondear(InventarioDividir(costoLinea.Mas(flete), cantidad), 4)
			}
			m.CostoTotal = InventarioRedondear(costoLinea.Mas(flete), 4)
			if err := InventarioCrearMovimiento(ctx, &m); err != nil {
				return err
			}
			origen := InvOrigenAjuste
			if motivo.ID == InvMotivoCargaInicial {
				origen = InvOrigenCargaInicial
			}
			if _, err := InventarioEntrada(ctx, &m, EntradaCapa{Origen: origen, Lote: limpiar(l.Lote),
				FechaVencimiento: l.FechaVencimiento}); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return DocumentoInventarioRespuesta{}, err
	}

	creado, err := InventarioDocumento(ctx, documento.ID)
	if err != nil {
		return DocumentoInventarioRespuesta{}, err
	}
	tiemporeal.Avisar("ajustes", "creado", creado)
	_ = InventarioAvisarStock(ctx, almacen.ID)
	return creado, nil
}

func ajusteCosto(l LineaAjusteDatos) net.Decimal {
	if l.CostoPresentacion == nil {
		return net.DeEntero(0)
	}
	return *l.CostoPresentacion
}
