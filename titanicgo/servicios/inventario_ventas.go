package servicios

import (
	"context"
	"fmt"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/support/errores"
	"app/support/net"
)

// Los documentos de inventario que nacen de Ventas y de Compras. Cada módulo los llama dentro de su propia
// transacción (aquí se abre un savepoint) y los avisos de stock salen cuando esa transacción confirma.

// LineaDevolucionCliente es una línea devuelta junto con la línea de venta de la que sale (nil si no se
// encontró: es un error).
type LineaDevolucionCliente struct {
	Detalle models.DevolucionDetalle
	Venta   *models.NotaVentaDetalle
}

// LineaDevolucionProveedor es lo que se devuelve de una línea de compra, en unidad base.
type LineaDevolucionProveedor struct {
	Detalle  models.CompraDetalle
	Cantidad net.Decimal
}

// InventarioSalidaVenta saca del almacén lo vendido en una nota (sus líneas no anuladas), al costo FIFO.
func InventarioSalidaVenta(ctx context.Context, nota models.NotaVenta, detalle []models.NotaVentaDetalle, usuarioID *int64) (DocumentoInventarioRespuesta, error) {
	almacen, err := InventarioAlmacen(ctx, nota.AlmacenId)
	if err != nil {
		return DocumentoInventarioRespuesta{}, err
	}
	motivo, err := InventarioMotivo(ctx, InvMotivoVenta)
	if err != nil {
		return DocumentoInventarioRespuesta{}, err
	}
	notaID := nota.ID
	documento := models.DocumentoInventario{Tipo: InvNotaVenta, AlmacenId: almacen.ID, MotivoId: motivo.ID,
		NotaVentaId: &notaID, Fecha: nota.Fecha, UsuarioId: usuarioID}

	err = db.Transaction(ctx, func(ctx context.Context) error {
		if err := InventarioCrearDocumento(ctx, &documento); err != nil {
			return err
		}
		// Una línea anulada al editar la nota no sale del almacén: se conserva solo para el historial.
		for _, linea := range detalle {
			if linea.Anulado {
				continue
			}
			producto, err := InventarioProducto(ctx, linea.ProductoId)
			if err != nil {
				return err
			}
			lineaID := linea.ID
			m := models.MovimientoInventario{DocumentoId: documento.ID, ProductoId: producto.ID, AlmacenId: almacen.ID,
				MotivoId: motivo.ID, Tipo: motivo.Tipo, PresentacionId: linea.PresentacionId,
				CantidadPresentacion: linea.CantidadPresentacion, Cantidad: linea.Cantidad, Fecha: nota.Fecha,
				NotaVentaDetalleId: &lineaID, CostoUnitario: net.DeEntero(0), CostoTotal: net.DeEntero(0)}
			if err := InventarioCrearMovimiento(ctx, &m); err != nil {
				return err
			}
			// El costo NO se declara: sale de las capas que se consumen, las más antiguas primero.
			if err := InventarioConsumir(ctx, &m, producto, almacen.ID, linea.Cantidad); err != nil {
				return err
			}
		}
		return InventarioAvisarStock(ctx, almacen.ID)
	})
	if err != nil {
		return DocumentoInventarioRespuesta{}, err
	}
	return InventarioDocumento(ctx, documento.ID)
}

// InventarioDevolucionCliente devuelve al almacén lo que el cliente regresó, a las capas de las que salió.
// Lo que no reingresa (dañado) entra y sale en el acto como merma: así queda cuánto se perdió.
func InventarioDevolucionCliente(ctx context.Context, devolucion models.Devolucion, lineas []LineaDevolucionCliente, usuarioID *int64) (DocumentoInventarioRespuesta, error) {
	almacen, err := InventarioAlmacen(ctx, devolucion.AlmacenId)
	if err != nil {
		return DocumentoInventarioRespuesta{}, err
	}
	entrada, err := InventarioMotivo(ctx, InvMotivoDevolucionCliente)
	if err != nil {
		return DocumentoInventarioRespuesta{}, err
	}
	merma, err := InventarioMotivo(ctx, InvMotivoMerma)
	if err != nil {
		return DocumentoInventarioRespuesta{}, err
	}
	fecha := net.Ahora()
	notaID := devolucion.NotaVentaId
	observacion := "Devolución " + devolucion.Numero
	documento := models.DocumentoInventario{Tipo: InvDevolucionCliente, AlmacenId: almacen.ID, MotivoId: entrada.ID,
		NotaVentaId: &notaID, Fecha: fecha, Observacion: &observacion, UsuarioId: usuarioID}

	err = db.Transaction(ctx, func(ctx context.Context) error {
		if err := InventarioCrearDocumento(ctx, &documento); err != nil {
			return err
		}
		for _, linea := range lineas {
			venta := linea.Venta
			if venta == nil {
				return errores.Invalido("La línea devuelta no tiene su línea de venta.")
			}
			producto, err := InventarioProducto(ctx, venta.ProductoId)
			if err != nil {
				return err
			}
			ventaID := venta.ID
			m := models.MovimientoInventario{DocumentoId: documento.ID, ProductoId: producto.ID, AlmacenId: almacen.ID,
				MotivoId: entrada.ID, Tipo: InvEntrada, PresentacionId: venta.PresentacionId,
				CantidadPresentacion: linea.Detalle.CantidadPresentacion, Cantidad: linea.Detalle.Cantidad, Fecha: fecha,
				NotaVentaDetalleId: &ventaID, CostoUnitario: net.DeEntero(0), CostoTotal: net.DeEntero(0)}
			if err := InventarioCrearMovimiento(ctx, &m); err != nil {
				return err
			}
			repuesto, err := InventarioReponerDeLaVenta(ctx, &m, *venta, linea.Detalle.Cantidad, almacen.ID)
			if err != nil {
				return err
			}
			if linea.Detalle.Cantidad.Signo() > 0 {
				m.CostoUnitario = InventarioRedondear(InventarioDividir(repuesto, linea.Detalle.Cantidad), 4)
			}
			m.CostoTotal = InventarioRedondear(repuesto, 4)
			if err := model.Save(ctx, &m); err != nil {
				return err
			}
			if linea.Detalle.ReingresaStock {
				continue
			}
			baja := models.MovimientoInventario{DocumentoId: documento.ID, ProductoId: producto.ID, AlmacenId: almacen.ID,
				MotivoId: merma.ID, Tipo: InvSalida, PresentacionId: venta.PresentacionId,
				CantidadPresentacion: linea.Detalle.CantidadPresentacion, Cantidad: linea.Detalle.Cantidad, Fecha: fecha,
				NotaVentaDetalleId: &ventaID, CostoUnitario: net.DeEntero(0), CostoTotal: net.DeEntero(0)}
			if err := InventarioCrearMovimiento(ctx, &baja); err != nil {
				return err
			}
			if err := InventarioConsumir(ctx, &baja, producto, almacen.ID, linea.Detalle.Cantidad); err != nil {
				return err
			}
		}
		return InventarioAvisarStock(ctx, almacen.ID)
	})
	if err != nil {
		return DocumentoInventarioRespuesta{}, err
	}
	return InventarioDocumento(ctx, documento.ID)
}

// InventarioRecojo ingresa lo que el repartidor recogió de una venta. No viene de ninguna capa conocida, así
// que entra como capa nueva valorizada al precio del propio recojo. numeroNota puede ir vacío.
func InventarioRecojo(ctx context.Context, recojo models.RecojoVenta, numeroNota string, usuarioID *int64) (DocumentoInventarioRespuesta, error) {
	if recojo.AlmacenId == nil {
		return DocumentoInventarioRespuesta{}, errores.Invalido("El recojo todavía no tiene almacén: hay que verificarlo primero.")
	}
	almacen, err := InventarioAlmacen(ctx, *recojo.AlmacenId)
	if err != nil {
		return DocumentoInventarioRespuesta{}, err
	}
	entrada, err := InventarioMotivo(ctx, InvMotivoDevolucionCliente)
	if err != nil {
		return DocumentoInventarioRespuesta{}, err
	}
	producto, err := InventarioProducto(ctx, recojo.ProductoId)
	if err != nil {
		return DocumentoInventarioRespuesta{}, err
	}
	fecha := net.Ahora()
	if numeroNota == "" {
		numeroNota = fmt.Sprintf("venta %d", recojo.NotaVentaId)
	}
	notaID, recojoID := recojo.NotaVentaId, recojo.ID
	observacion := "Recojo en " + numeroNota
	documento := models.DocumentoInventario{Tipo: InvRecojo, AlmacenId: almacen.ID, MotivoId: entrada.ID,
		NotaVentaId: &notaID, Fecha: fecha, Observacion: &observacion, UsuarioId: usuarioID}

	err = db.Transaction(ctx, func(ctx context.Context) error {
		if err := InventarioCrearDocumento(ctx, &documento); err != nil {
			return err
		}
		costo := net.DeEntero(0)
		if recojo.Cantidad.Signo() > 0 {
			costo = InventarioRedondear(InventarioDividir(recojo.Importe, recojo.Cantidad), 4)
		}
		m := models.MovimientoInventario{DocumentoId: documento.ID, ProductoId: producto.ID, AlmacenId: almacen.ID,
			MotivoId: entrada.ID, Tipo: InvEntrada, PresentacionId: recojo.PresentacionId,
			CantidadPresentacion: recojo.CantidadPresentacion, Cantidad: recojo.Cantidad, Fecha: fecha,
			RecojoVentaId: &recojoID, CostoUnitario: costo, CostoTotal: recojo.Importe}
		if err := InventarioCrearMovimiento(ctx, &m); err != nil {
			return err
		}
		if _, err := InventarioEntrada(ctx, &m, EntradaCapa{Origen: InvOrigenDevolucion}); err != nil {
			return err
		}
		return InventarioAvisarStock(ctx, almacen.ID)
	})
	if err != nil {
		return DocumentoInventarioRespuesta{}, err
	}
	return InventarioDocumento(ctx, documento.ID)
}

// InventarioReponerDeLaVenta devuelve la mercadería a las capas de las que salió esa venta, repartida en
// proporción a lo que se tomó de cada una: si la venta se llevó 6 de una capa y 4 de otra, devolver 5 repone
// 3 y 2. Si no se encuentra la salida original (datos viejos), entra como capa nueva al precio de venta.
// Devuelve lo que vale lo repuesto.
func InventarioReponerDeLaVenta(ctx context.Context, m *models.MovimientoInventario, venta models.NotaVentaDetalle,
	cantidad net.Decimal, almacenID int64) (net.Decimal, error) {
	salidas, err := db.Select[int64](ctx, `select Id from MovimientosInventario
		where NotaVentaDetalleId = ? and Tipo = 'SALIDA' order by Id limit 1`, venta.ID)
	if err != nil {
		return net.Decimal{}, err
	}
	var consumos []models.ConsumoCapa
	if len(salidas) > 0 {
		if consumos, err = InventarioConsumos(ctx, salidas[0]); err != nil {
			return net.Decimal{}, err
		}
	}
	total := net.DeEntero(0)
	for _, c := range consumos {
		total = total.Mas(c.Cantidad)
	}
	if total.Signo() <= 0 {
		capa := models.CapaCosto{ProductoId: venta.ProductoId, AlmacenId: almacenID, MovimientoId: m.ID,
			CantidadInicial: cantidad, CantidadDisponible: cantidad, CostoUnitario: venta.PrecioUnitario,
			Origen: InvOrigenDevolucion, Fecha: m.Fecha}
		if err := model.Create(ctx, &capa); err != nil {
			return net.Decimal{}, err
		}
		return cantidad.Por(venta.PrecioUnitario), nil
	}

	repuesto, restante := net.DeEntero(0), cantidad
	tocadas := map[int64]*models.CapaCosto{}
	capaDe := func(id int64) (*models.CapaCosto, error) {
		if c, ok := tocadas[id]; ok {
			return c, nil
		}
		c, err := InventarioCapa(ctx, id)
		if c != nil {
			tocadas[id] = c
		}
		return c, err
	}
	for _, consumo := range consumos {
		if restante.Signo() <= 0 {
			break
		}
		parte := inventarioMin(restante, InventarioRedondear(cantidad.Por(InventarioDividir(consumo.Cantidad, total)), 4))
		if parte.Signo() <= 0 {
			continue
		}
		capa, err := capaDe(consumo.CapaId)
		if err != nil {
			return net.Decimal{}, err
		}
		if capa == nil {
			continue
		}
		capa.CantidadDisponible = capa.CantidadDisponible.Mas(parte)
		repuesto = repuesto.Mas(parte.Por(capa.CostoUnitario))
		restante = restante.Menos(parte)
	}
	// El redondeo puede dejar una miga: va a la última capa tocada.
	if restante.Signo() > 0 {
		capa, err := capaDe(consumos[len(consumos)-1].CapaId)
		if err != nil {
			return net.Decimal{}, err
		}
		if capa != nil {
			capa.CantidadDisponible = capa.CantidadDisponible.Mas(restante)
			repuesto = repuesto.Mas(restante.Por(capa.CostoUnitario))
		}
	}
	for _, consumo := range consumos {
		if capa, ok := tocadas[consumo.CapaId]; ok {
			if err := model.Save(ctx, capa); err != nil {
				return net.Decimal{}, err
			}
			delete(tocadas, consumo.CapaId)
		}
	}
	return repuesto, nil
}

// InventarioDevolucionProveedor saca del almacén lo que se le devuelve al proveedor. Consume primero las capas
// que creó la recepción de cada línea: lo que se devuelve es lo que entró por esta compra, a su costo. Si ya
// se vendió parte, sigue por las más antiguas del almacén.
func InventarioDevolucionProveedor(ctx context.Context, numeroDevolucion string, compra models.Compra, almacenID int64,
	lineas []LineaDevolucionProveedor, fecha net.Fecha, usuarioID *int64) (models.DocumentoInventario, error) {
	almacen, err := InventarioAlmacen(ctx, almacenID)
	if err != nil {
		return models.DocumentoInventario{}, err
	}
	if !almacen.Activo {
		return models.DocumentoInventario{}, errores.Invalido("El almacén está desactivado")
	}
	motivo, err := InventarioMotivo(ctx, InvMotivoDevolucionProveedor)
	if err != nil {
		return models.DocumentoInventario{}, err
	}
	compraID := compra.ID
	observacion := fmt.Sprintf("Devolución %s de la compra %s", numeroDevolucion, compra.Numero)
	documento := models.DocumentoInventario{Tipo: InvDevolucionProveedor, AlmacenId: almacen.ID, MotivoId: motivo.ID,
		CompraId: &compraID, Fecha: fecha, Observacion: &observacion, UsuarioId: usuarioID}

	err = db.Transaction(ctx, func(ctx context.Context) error {
		if err := InventarioCrearDocumento(ctx, &documento); err != nil {
			return err
		}
		for _, linea := range lineas {
			producto, err := InventarioProducto(ctx, linea.Detalle.ProductoId)
			if err != nil {
				return err
			}
			// Sin CompraDetalleId a propósito: ese enlace dice "esto entró por la compra", y anular este
			// documento tocaría lo recibido de la línea.
			m := models.MovimientoInventario{DocumentoId: documento.ID, ProductoId: producto.ID, AlmacenId: almacen.ID,
				MotivoId: motivo.ID, Tipo: motivo.Tipo, PresentacionId: linea.Detalle.PresentacionId,
				CantidadPresentacion: linea.Cantidad, Cantidad: linea.Cantidad, Fecha: fecha,
				CostoUnitario: net.DeEntero(0), CostoTotal: net.DeEntero(0)}
			if err := InventarioCrearMovimiento(ctx, &m); err != nil {
				return err
			}
			deLaCompra, err := db.Select[int64](ctx, `select m.Id from MovimientosInventario m
				join DocumentosInventario d on d.Id = m.DocumentoId
				where m.CompraDetalleId = ? and m.Tipo = 'ENTRADA' and d.Estado = 'CONFIRMADO'`, linea.Detalle.ID)
			if err != nil {
				return err
			}
			primero := map[int64]bool{}
			for _, id := range deLaCompra {
				primero[id] = true
			}
			unidad := inventarioDeref(producto.UnidadBase)
			err = InventarioConsumirPrefiriendo(ctx, &m, producto.ID, almacen.ID, linea.Cantidad, primero,
				func(disponible net.Decimal) error {
					return errores.Invalido("'%s': se quieren devolver %s %s y en %s quedan %s.",
						producto.Nombre, linea.Cantidad, unidad, almacen.Nombre, disponible)
				})
			if err != nil {
				return err
			}
		}
		return InventarioAvisarStock(ctx, almacen.ID)
	})
	return documento, err
}
