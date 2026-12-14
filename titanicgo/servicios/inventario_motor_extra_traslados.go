package servicios

import (
	"context"
	"fmt"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/support/errores"
	"app/support/net"
	"app/tiemporeal"
)

// Añadidos al motor que necesitan transferencias y préstamos (y que sirven igual a ajustes y recepciones):
//
//   InventarioAnularDocumento(ctx, documentoID, usuarioID) → AnularAsync de .NET: crea el documento espejo
//                                                   (ANULACION) que deshace otro, devuelve lo que salió a las
//                                                   mismas capas, retira las capas que creó lo que entró,
//                                                   corrige la compra o el préstamo de cada línea y avisa en
//                                                   tiempo real según el tipo del documento anulado.
//   InventarioProductoConStock(ctx, id)               → el producto del motor más ControlaStock y CostoReferencia.

// InventarioProductoStock es lo que se necesita de un producto para moverlo entre almacenes o prestarlo.
type InventarioProductoStock struct {
	ProductoInventario
	ControlaStock   bool
	CostoReferencia *net.Decimal
}

func InventarioProductoConStock(ctx context.Context, id int64) (InventarioProductoStock, error) {
	p, err := InventarioProducto(ctx, id)
	if err != nil {
		return InventarioProductoStock{}, err
	}
	type fila struct {
		ControlaStock   bool         `db:"ControlaStock"`
		CostoReferencia *net.Decimal `db:"CostoReferencia"`
	}
	f, err := db.SelectOne[fila](ctx, "select ControlaStock, CostoReferencia from Productos where Id = ?", id)
	if err != nil {
		return InventarioProductoStock{}, err
	}
	return InventarioProductoStock{ProductoInventario: p, ControlaStock: f.ControlaStock, CostoReferencia: f.CostoReferencia}, nil
}

// trasladoUsuario es el Id de quien registra el documento (nil fuera de una petición).
func trasladoUsuario(ctx context.Context) *int64 {
	if u := models.UsuarioActual(ctx); u != nil {
		id := u.ID
		return &id
	}
	return nil
}

func trasladoCapasDeMovimiento(ctx context.Context, movimientoID int64) ([]models.CapaCosto, error) {
	return db.Select[models.CapaCosto](ctx, "select * from CapasCosto where MovimientoId = ? order by Id", movimientoID)
}

// trasladoDocumentoCreado es el GET del documento recién guardado, con la fecha que se le dio antes de
// guardarlo: si fue la hora del servidor, .NET la escribía con "Z" (DateTime.UtcNow) hasta volver a leerla de
// la base. model.Create relee la fila, así que hay que pasarla aparte.
func trasladoDocumentoCreado(ctx context.Context, id int64, fecha net.Fecha) (DocumentoInventarioRespuesta, error) {
	r, err := InventarioDocumento(ctx, id)
	if err != nil {
		return r, err
	}
	r.Fecha = fecha
	return r, nil
}

type trasladoAvisoDocumento struct {
	DocumentoID int64 `json:"documentoId"`
}

type trasladoAvisoCompra struct {
	CompraID *int64 `json:"compraId"`
}

// InventarioAnularDocumento no borra nada: deja un documento espejo y el historial queda entero.
func InventarioAnularDocumento(ctx context.Context, documentoID int64, usuarioID *int64) (DocumentoInventarioRespuesta, error) {
	originales, err := db.Select[models.DocumentoInventario](ctx, "select * from DocumentosInventario where Id = ?", documentoID)
	if err != nil {
		return DocumentoInventarioRespuesta{}, err
	}
	if len(originales) == 0 {
		return DocumentoInventarioRespuesta{}, errores.NoEncontrado("No existe el documento %d", documentoID)
	}
	original := originales[0]
	if original.Estado == InvDocAnulado {
		return DocumentoInventarioRespuesta{}, errores.Invalido("El documento ya está anulado")
	}
	if original.Tipo == InvAnulacion {
		return DocumentoInventarioRespuesta{}, errores.Invalido("Una anulación no se anula. Registra un ajuste nuevo.")
	}

	observacion := "Anula " + original.Numero
	fecha := net.Ahora()
	anulacion := models.DocumentoInventario{Tipo: InvAnulacion, AlmacenId: original.AlmacenId,
		AlmacenDestinoId: original.AlmacenDestinoId, CompraId: original.CompraId, MotivoId: original.MotivoId,
		Fecha: fecha, Observacion: &observacion, UsuarioId: usuarioID, DocumentoAnuladoId: &original.ID}

	err = db.Transaction(ctx, func(ctx context.Context) error {
		if err := InventarioCrearDocumento(ctx, &anulacion); err != nil {
			return err
		}
		movimientos, err := db.Select[models.MovimientoInventario](ctx,
			"select * from MovimientosInventario where DocumentoId = ? order by Id", original.ID)
		if err != nil {
			return err
		}
		for _, m := range movimientos {
			if err := trasladoRevertir(ctx, m, anulacion); err != nil {
				return err
			}
		}
		original.Estado = InvDocAnulado
		return model.Save(ctx, &original)
	})
	if err != nil {
		return DocumentoInventarioRespuesta{}, err
	}

	respuesta, err := trasladoDocumentoCreado(ctx, anulacion.ID, fecha)
	if err != nil {
		return respuesta, err
	}
	modulo := "ajustes"
	switch original.Tipo {
	case InvTransferencia:
		modulo = "transferencias"
	case InvRecepcion:
		modulo = "recepciones"
	case InvNotaVenta:
		modulo = "notasventa"
	case InvPrestamo, InvDevolucionPrestamo:
		modulo = "prestamos"
	}
	tiemporeal.Avisar(modulo, "anulado", respuesta)
	if original.Tipo == InvRecepcion {
		tiemporeal.Avisar("compras", "actualizado", trasladoAvisoCompra{original.CompraId})
	}
	tiemporeal.Avisar("stock", "cambio", trasladoAvisoDocumento{original.ID})
	tiemporeal.Avisar("kardex", "cambio", trasladoAvisoDocumento{original.ID})
	return respuesta, nil
}

// trasladoRevertir deshace un movimiento. Se decide por movimiento, no por documento: una transferencia trae
// en el mismo documento una salida (origen) y una entrada (destino).
func trasladoRevertir(ctx context.Context, m models.MovimientoInventario, anulacion models.DocumentoInventario) error {
	eraEntrada := m.Tipo == InvEntrada
	// Una recepción o una venta anulada se tipifican aparte en el kardex (COMPRA_ANULADA, VENTA_ANULADA).
	motivo := m.MotivoId
	if m.CompraDetalleId != nil {
		motivo = InvMotivoCompraAnulada
	} else if m.NotaVentaDetalleId != nil {
		motivo = InvMotivoVentaAnulada
	}
	tipo := InvEntrada
	if eraEntrada {
		tipo = InvSalida
	}
	origenID := m.ID
	espejo := models.MovimientoInventario{DocumentoId: anulacion.ID, ProductoId: m.ProductoId, AlmacenId: m.AlmacenId,
		MotivoId: motivo, Tipo: tipo, PresentacionId: m.PresentacionId, CantidadPresentacion: m.CantidadPresentacion,
		Cantidad: m.Cantidad, CostoUnitario: m.CostoUnitario, CostoTotal: m.CostoTotal, Fecha: anulacion.Fecha,
		MovimientoOrigenId: &origenID}
	if err := InventarioCrearMovimiento(ctx, &espejo); err != nil {
		return err
	}

	if eraEntrada {
		// Se retiran las capas que creó. Si ya se usó algo de cualquiera, retirarlas descuadraría el costo de lo
		// que ya salió.
		capas, err := trasladoCapasDeMovimiento(ctx, m.ID)
		if err != nil {
			return err
		}
		if len(capas) == 0 {
			return errores.Invalido("No se encontró la mercadería de este documento.")
		}
		for _, c := range capas {
			if c.CantidadDisponible.Cmp(c.CantidadInicial.Decimal) < 0 {
				return errores.Invalido("No se puede anular: ya se vendió o se usó parte de esta mercadería. " +
					"Registra un ajuste de salida por la diferencia.")
			}
		}
		for i := range capas {
			capas[i].CantidadDisponible = net.DeEntero(0)
			if err := model.Save(ctx, &capas[i]); err != nil {
				return err
			}
		}
		if m.CompraDetalleId != nil {
			if err := trasladoDescontarRecepcion(ctx, *m.CompraDetalleId, m.Cantidad); err != nil {
				return err
			}
		}
	} else {
		// Vuelve a las mismas capas de las que salió, al costo que tenían entonces.
		consumos, err := InventarioConsumos(ctx, m.ID)
		if err != nil {
			return err
		}
		for _, consumo := range consumos {
			capa, err := InventarioCapa(ctx, consumo.CapaId)
			if err != nil {
				return err
			}
			if capa == nil {
				continue
			}
			capa.CantidadDisponible = capa.CantidadDisponible.Mas(consumo.Cantidad)
			if err := InventarioGuardarCapa(ctx, capa); err != nil {
				return err
			}
		}
	}

	// Era una devolución de préstamo: la línea deja de contarla como devuelta y el préstamo vuelve a
	// Pendiente si ya se había marcado Devuelto.
	if m.PrestamoDetalleId != nil {
		return trasladoDescontarDevolucion(ctx, *m.PrestamoDetalleId, m.Cantidad)
	}
	return nil
}

func trasladoDescontarRecepcion(ctx context.Context, compraDetalleID int64, cantidad net.Decimal) error {
	detalles, err := db.Select[models.CompraDetalle](ctx, "select * from CompraDetalle where Id = ?", compraDetalleID)
	if err != nil || len(detalles) == 0 {
		return err
	}
	detalle := detalles[0]
	compras, err := db.Select[models.Compra](ctx, "select * from Compras where Id = ?", detalle.CompraId)
	if err != nil || len(compras) == 0 {
		return err
	}
	compra := compras[0]
	detalle.CantidadRecibida = detalle.CantidadRecibida.Menos(cantidad)
	if err := model.Save(ctx, &detalle); err != nil {
		return err
	}
	hermanas, err := db.Select[models.CompraDetalle](ctx, "select * from CompraDetalle where CompraId = ?", compra.ID)
	if err != nil {
		return err
	}
	todo, nada := true, true
	for _, h := range hermanas {
		if h.CantidadRecibida.Cmp(h.Cantidad.Decimal) < 0 {
			todo = false
		}
		if h.CantidadRecibida.Signo() > 0 {
			nada = false
		}
	}
	switch {
	case todo:
		compra.Estado = "RECIBIDA_TOTAL"
	case nada:
		compra.Estado = "PENDIENTE"
	default:
		compra.Estado = "RECIBIDA_PARCIAL"
	}
	return model.Save(ctx, &compra)
}

func trasladoDescontarDevolucion(ctx context.Context, prestamoDetalleID int64, cantidad net.Decimal) error {
	detalles, err := db.Select[models.PrestamoDetalle](ctx, "select * from PrestamoDetalle where Id = ?", prestamoDetalleID)
	if err != nil || len(detalles) == 0 {
		return err
	}
	detalle := detalles[0]
	detalle.CantidadDevuelta = detalle.CantidadDevuelta.Menos(cantidad)
	if err := model.Save(ctx, &detalle); err != nil {
		return err
	}
	return prestamoRecalcularEstado(ctx, detalle.PrestamoId)
}

// prestamoRecalcularEstado: Devuelto si todas sus líneas se devolvieron, si no Pendiente.
func prestamoRecalcularEstado(ctx context.Context, prestamoID int64) error {
	prestamos, err := db.Select[models.Prestamo](ctx, "select * from Prestamos where Id = ?", prestamoID)
	if err != nil || len(prestamos) == 0 {
		return err
	}
	p := prestamos[0]
	lineas, err := db.Select[models.PrestamoDetalle](ctx, "select * from PrestamoDetalle where PrestamoId = ?", prestamoID)
	if err != nil {
		return err
	}
	p.Estado = prestamoEstadoSegun(lineas)
	return model.Save(ctx, &p)
}

func prestamoEstadoSegun(lineas []models.PrestamoDetalle) string {
	for _, l := range lineas {
		if l.CantidadDevuelta.Cmp(l.Cantidad.Decimal) < 0 {
			return PrestamoPendiente
		}
	}
	return PrestamoDevuelto
}

// trasladoPonerEnUbicacion deja el producto en ese lugar del almacén, sin quitarlo de donde ya estuviera.
func trasladoPonerEnUbicacion(ctx context.Context, productoID, ubicacionID int64) error {
	n, err := db.SelectOne[int](ctx, "select count(*) from ProductosUbicacion where ProductoId = ? and UbicacionId = ?",
		productoID, ubicacionID)
	if err != nil || n > 0 {
		return err
	}
	return model.Create(ctx, &models.ProductoUbicacion{ProductoId: productoID, UbicacionId: ubicacionID, FechaCreacion: net.Ahora()})
}

// trasladoUbicacionesValidas son, de las pedidas, las que son del almacén y están activas.
func trasladoUbicacionesValidas(ctx context.Context, almacenID int64, ids []int64) (map[int64]bool, error) {
	validas := map[int64]bool{}
	if len(ids) == 0 {
		return validas, nil
	}
	encontradas, err := db.Select[int64](ctx, "select Id from UbicacionesAlmacen where AlmacenId = ? and Activo = 1 and Id in (?)",
		almacenID, db.In(ids))
	if err != nil {
		return nil, err
	}
	for _, id := range encontradas {
		validas[id] = true
	}
	return validas, nil
}

// trasladoTexto escribe un decimal como lo interpolaba .NET en un mensaje (con su escala).
func trasladoTexto(d net.Decimal) string { return fmt.Sprint(d.Decimal) }
