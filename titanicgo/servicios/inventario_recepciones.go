package servicios

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/support/errores"
	"app/support/net"
	"app/tiemporeal"
)

// Recepciones: registrar que llegó mercadería de una compra, total o parcialmente (CrearRecepcionAsync en
// .NET). La anulación es InventarioAnularDocumento.

const (
	EstadoCompraPendiente       = "PENDIENTE"
	EstadoCompraRecibidaParcial = "RECIBIDA_PARCIAL"
	EstadoCompraRecibidaTotal   = "RECIBIDA_TOTAL"
	EstadoCompraAnulada         = "ANULADA"
)

type LineaRecepcionDatos struct {
	CompraDetalleID  int64       `json:"compraDetalleId"`
	Cantidad         net.Decimal `json:"cantidad"`
	Lote             *string     `json:"lote"`
	FechaVencimiento *net.Fecha  `json:"fechaVencimiento"`
	UbicacionID      *int64      `json:"ubicacionId"`
}

type RecepcionDatos struct {
	CompraID    int64                 `json:"compraId"`
	AlmacenID   int64                 `json:"almacenId"`
	Fecha       *net.Fecha            `json:"fecha"`
	Observacion *string               `json:"observacion"`
	Detalle     []LineaRecepcionDatos `json:"detalle"`
}

func (d RecepcionDatos) validar() error {
	problemas := []string{
		errores.Si(d.CompraID <= 0, "Elige la compra"),
		errores.Si(d.AlmacenID <= 0, "Elige el almacén"),
		catalogoMaximoNulo("Observacion", d.Observacion, 250),
		errores.Si(len(d.Detalle) == 0, "Indica qué llegó"),
	}
	for _, l := range d.Detalle {
		problemas = append(problemas,
			errores.Si(l.CompraDetalleID <= 0, "Elige la línea a recibir"),
			errores.Si(l.Cantidad.Signo() <= 0, "La cantidad debe ser mayor que cero"),
		)
	}
	return errores.Validar(problemas...)
}

// recepcionLinea es una línea de la compra con lo que hace falta para el mensaje de "no se puede recibir más".
type recepcionLinea struct {
	models.CompraDetalle
	Producto   *string `db:"Producto"`
	UnidadBase *string `db:"UnidadBase"`
}

func CrearRecepcion(ctx context.Context, d RecepcionDatos, usuarioID *int64) (DocumentoInventarioRespuesta, error) {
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
	compras, err := db.Select[models.Compra](ctx, "select * from Compras where Id = ?", d.CompraID)
	if err != nil {
		return DocumentoInventarioRespuesta{}, err
	}
	if len(compras) == 0 {
		return DocumentoInventarioRespuesta{}, errores.NoEncontrado("No existe la compra %d", d.CompraID)
	}
	compra := compras[0]
	if compra.Estado == EstadoCompraAnulada {
		return DocumentoInventarioRespuesta{}, errores.Invalido("Esta compra está anulada.")
	}
	if compra.Estado == EstadoCompraRecibidaTotal {
		return DocumentoInventarioRespuesta{}, errores.Invalido("Esta compra ya se recibió por completo.")
	}

	// El lugar de cada línea tiene que ser de ESTE almacén y estar activo: guardar mercadería en un cuarto
	// de otro almacén sería decir una cosa falsa. Se revisa antes de mover nada.
	var pedidos []int64
	for _, l := range d.Detalle {
		if l.UbicacionID != nil {
			pedidos = append(pedidos, *l.UbicacionID)
		}
	}
	if len(pedidos) > 0 {
		validos, err := db.Select[int64](ctx, "select Id from UbicacionesAlmacen where AlmacenId = ? and Activo = 1 and Id in (?)",
			almacen.ID, db.In(pedidos))
		if err != nil {
			return DocumentoInventarioRespuesta{}, err
		}
		existe := map[int64]bool{}
		for _, id := range validos {
			existe[id] = true
		}
		for _, id := range pedidos {
			if !existe[id] {
				return DocumentoInventarioRespuesta{}, errores.Invalido("Uno de los lugares elegidos no es de este almacén o está desactivado.")
			}
		}
	}

	motivo, err := InventarioMotivo(ctx, InvMotivoCompra)
	if err != nil {
		return DocumentoInventarioRespuesta{}, err
	}
	fecha := net.Ahora()
	if d.Fecha != nil {
		fecha = *d.Fecha
	}
	documento := models.DocumentoInventario{Tipo: InvRecepcion, AlmacenId: almacen.ID, MotivoId: motivo.ID,
		CompraId: &compra.ID, Fecha: fecha, Observacion: limpiar(d.Observacion), UsuarioId: usuarioID}

	err = db.Transaction(ctx, func(ctx context.Context) error {
		if err := InventarioCrearDocumento(ctx, &documento); err != nil {
			return err
		}
		lineas, err := db.Select[recepcionLinea](ctx, `select d.*, p.Nombre as Producto, u.Codigo as UnidadBase
			from CompraDetalle d left join Productos p on p.Id = d.ProductoId
			left join UnidadesMedida u on u.Id = p.UnidadBaseId
			where d.CompraId = ? order by d.Id for update`, compra.ID)
		if err != nil {
			return err
		}
		porID := map[int64]*recepcionLinea{}
		for i := range lineas {
			porID[lineas[i].ID] = &lineas[i]
		}

		for _, l := range d.Detalle {
			detalle := porID[l.CompraDetalleID]
			if detalle == nil {
				return errores.Invalido("La línea %d no pertenece a esta compra.", l.CompraDetalleID)
			}
			pendiente := detalle.Cantidad.Menos(detalle.CantidadRecibida)
			if l.Cantidad.Cmp(pendiente.Decimal) > 0 {
				return errores.Invalido("'%s': quedan %s %s por recibir, no se puede recibir más que eso.",
					inventarioDeref(detalle.Producto), pendiente, inventarioDeref(detalle.UnidadBase))
			}
			// Como en una devolución de préstamo: se registra en unidad base, que es lo único que no cambia si
			// llega solo una parte de lo pactado en la línea.
			detalleID := detalle.ID
			m := models.MovimientoInventario{DocumentoId: documento.ID, ProductoId: detalle.ProductoId, AlmacenId: almacen.ID,
				MotivoId: motivo.ID, Tipo: motivo.Tipo, PresentacionId: detalle.PresentacionId,
				CantidadPresentacion: l.Cantidad, Cantidad: l.Cantidad, CostoUnitario: detalle.CostoUnitario,
				CostoTotal: InventarioRedondear(l.Cantidad.Por(detalle.CostoUnitario), 4), Fecha: fecha,
				CompraDetalleId: &detalleID}
			if err := InventarioCrearMovimiento(ctx, &m); err != nil {
				return err
			}
			if _, err := InventarioEntrada(ctx, &m, EntradaCapa{Origen: InvOrigenCompra, Lote: limpiar(l.Lote),
				FechaVencimiento: l.FechaVencimiento}); err != nil {
				return err
			}
			// Dónde se guardó: el producto queda puesto en ese lugar (sin quitarlo de donde ya estuviera).
			if l.UbicacionID != nil {
				if err := recepcionUbicar(ctx, detalle.ProductoId, *l.UbicacionID); err != nil {
					return err
				}
			}
			detalle.CantidadRecibida = detalle.CantidadRecibida.Mas(l.Cantidad)
		}

		for i := range lineas {
			if _, tocada := recepcionTocadas(d.Detalle)[lineas[i].ID]; tocada {
				if err := model.Save(ctx, &lineas[i].CompraDetalle); err != nil {
					return err
				}
			}
		}
		detalles := make([]models.CompraDetalle, len(lineas))
		for i := range lineas {
			detalles[i] = lineas[i].CompraDetalle
		}
		compra.Estado = CompraSegunLoRecibido(detalles)
		return model.Save(ctx, &compra)
	})
	if err != nil {
		return DocumentoInventarioRespuesta{}, err
	}

	creada, err := InventarioDocumento(ctx, documento.ID)
	if err != nil {
		return DocumentoInventarioRespuesta{}, err
	}
	tiemporeal.Avisar("recepciones", "creado", creada)
	tiemporeal.Avisar("compras", "actualizado", struct {
		CompraID int64 `json:"compraId"`
	}{compra.ID})
	_ = InventarioAvisarStock(ctx, almacen.ID)
	return creada, nil
}

func recepcionTocadas(lineas []LineaRecepcionDatos) map[int64]struct{} {
	ids := map[int64]struct{}{}
	for _, l := range lineas {
		ids[l.CompraDetalleID] = struct{}{}
	}
	return ids
}

// CompraSegunLoRecibido es EstadoCompra.SegunLoRecibido: todo recibido, nada recibido o una parte.
func CompraSegunLoRecibido(detalle []models.CompraDetalle) string {
	todo, nada := true, true
	for _, d := range detalle {
		if d.CantidadRecibida.Cmp(d.Cantidad.Decimal) < 0 {
			todo = false
		}
		if d.CantidadRecibida.Signo() > 0 {
			nada = false
		}
	}
	switch {
	case todo:
		return EstadoCompraRecibidaTotal
	case nada:
		return EstadoCompraPendiente
	default:
		return EstadoCompraRecibidaParcial
	}
}

func recepcionUbicar(ctx context.Context, productoID, ubicacionID int64) error {
	n, err := db.SelectOne[int](ctx, "select count(*) from ProductosUbicacion where ProductoId = ? and UbicacionId = ?",
		productoID, ubicacionID)
	if err != nil || n > 0 {
		return err
	}
	pu := models.ProductoUbicacion{ProductoId: productoID, UbicacionId: ubicacionID, FechaCreacion: net.Ahora()}
	return model.Create(ctx, &pu)
}
