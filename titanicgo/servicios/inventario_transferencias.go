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

// Transferencias: mercadería que pasa de un almacén propio a otro. El costo viaja con ella: en el destino
// nace una capa por cada capa que se tocó en el origen, con su mismo costo, lote y vencimiento.

type TransferenciaDatos struct {
	AlmacenOrigenID  int64                     `json:"almacenOrigenId"`
	AlmacenDestinoID int64                     `json:"almacenDestinoId"`
	Fecha            *net.Fecha                `json:"fecha"`
	Observacion      *string                   `json:"observacion"`
	Detalle          []LineaTransferenciaDatos `json:"detalle"`
}

type LineaTransferenciaDatos struct {
	ProductoID         int64       `json:"productoId"`
	PresentacionID     *int64      `json:"presentacionId"`
	Cantidad           net.Decimal `json:"cantidad"`
	UbicacionDestinoID *int64      `json:"ubicacionDestinoId"`
}

func (d TransferenciaDatos) validar() error {
	problemas := []string{
		errores.Si(d.AlmacenOrigenID <= 0, "Elige el almacén de origen"),
		errores.Si(d.AlmacenDestinoID <= 0, "Elige el almacén de destino"),
		// Sin esto "transferir" no mueve nada: sale y entra al mismo lugar.
		errores.Si(d.AlmacenDestinoID == d.AlmacenOrigenID, "El origen y el destino no pueden ser el mismo almacén"),
		catalogoMaximoNulo("Observacion", d.Observacion, 250),
		errores.Si(len(d.Detalle) == 0, "Agrega al menos un producto"),
	}
	for _, l := range d.Detalle {
		problemas = append(problemas,
			errores.Si(l.ProductoID <= 0, "Elige el producto"),
			errores.Si(l.Cantidad.Signo() <= 0, "La cantidad debe ser mayor que cero"))
	}
	return errores.Validar(problemas...)
}

// Transferencias son las últimas 300, con las anulaciones de transferencias (GET /inventario/transferencias).
func Transferencias(ctx context.Context) ([]DocumentoInventarioRespuesta, error) {
	familia := InvTransferencia
	where, args := inventarioFamilia(&familia)
	filas, err := db.Select[inventarioDocumentoFila](ctx,
		inventarioDocumentosSQL+where+" order by d.Fecha desc, d.Id desc limit 300", args...)
	if err != nil {
		return nil, err
	}
	lista := make([]DocumentoInventarioRespuesta, len(filas))
	for i, f := range filas {
		lista[i] = inventarioDocumentoRespuesta(f, nil)
	}
	return lista, nil
}

func CrearTransferencia(ctx context.Context, d TransferenciaDatos) (DocumentoInventarioRespuesta, error) {
	if err := d.validar(); err != nil {
		return DocumentoInventarioRespuesta{}, err
	}
	origen, err := InventarioAlmacen(ctx, d.AlmacenOrigenID)
	if err != nil {
		return DocumentoInventarioRespuesta{}, err
	}
	destino, err := InventarioAlmacen(ctx, d.AlmacenDestinoID)
	if err != nil {
		return DocumentoInventarioRespuesta{}, err
	}
	if !origen.Activo {
		return DocumentoInventarioRespuesta{}, errores.Invalido("El almacén de origen está desactivado")
	}
	if !destino.Activo {
		return DocumentoInventarioRespuesta{}, errores.Invalido("El almacén de destino está desactivado")
	}

	// El lugar de cada línea tiene que ser del almacén de destino y estar activo.
	var pedidos []int64
	for _, l := range d.Detalle {
		if l.UbicacionDestinoID != nil {
			pedidos = append(pedidos, *l.UbicacionDestinoID)
		}
	}
	lugares, err := trasladoUbicacionesValidas(ctx, destino.ID, pedidos)
	if err != nil {
		return DocumentoInventarioRespuesta{}, err
	}
	for _, id := range pedidos {
		if !lugares[id] {
			return DocumentoInventarioRespuesta{}, errores.Invalido("Uno de los lugares elegidos no es del almacén de destino o está desactivado.")
		}
	}

	salida, err := InventarioMotivo(ctx, InvMotivoTransferenciaSalida)
	if err != nil {
		return DocumentoInventarioRespuesta{}, err
	}
	ingreso, err := InventarioMotivo(ctx, InvMotivoTransferenciaIngreso)
	if err != nil {
		return DocumentoInventarioRespuesta{}, err
	}
	fecha := net.Ahora()
	if d.Fecha != nil {
		fecha = *d.Fecha
	}
	destinoID := destino.ID
	documento := models.DocumentoInventario{Tipo: InvTransferencia, AlmacenId: origen.ID, AlmacenDestinoId: &destinoID,
		MotivoId: salida.ID, Fecha: fecha, Observacion: limpiar(d.Observacion), UsuarioId: trasladoUsuario(ctx)}

	err = db.Transaction(ctx, func(ctx context.Context) error {
		if err := InventarioCrearDocumento(ctx, &documento); err != nil {
			return err
		}
		for _, linea := range d.Detalle {
			if err := transferirLinea(ctx, documento, linea, salida.ID, ingreso.ID); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return DocumentoInventarioRespuesta{}, err
	}

	creada, err := trasladoDocumentoCreado(ctx, documento.ID, fecha)
	if err != nil {
		return creada, err
	}
	tiemporeal.Avisar("transferencias", "creado", creada)
	aviso := struct {
		Origen  int64 `json:"origen"`
		Destino int64 `json:"destino"`
	}{origen.ID, destino.ID}
	tiemporeal.Avisar("stock", "cambio", aviso)
	tiemporeal.Avisar("kardex", "cambio", aviso)
	return creada, nil
}

func transferirLinea(ctx context.Context, documento models.DocumentoInventario, linea LineaTransferenciaDatos, motivoSalida, motivoIngreso int64) error {
	producto, err := InventarioProductoConStock(ctx, linea.ProductoID)
	if err != nil {
		return err
	}
	if !producto.ControlaStock {
		return errores.Invalido("'%s' no controla stock: no se puede transferir.", producto.Nombre)
	}
	factor, presentacion, err := InventarioResolverFactor(ctx, linea.PresentacionID, producto.ProductoInventario)
	if err != nil {
		return err
	}
	var presentacionID *int64
	if presentacion != nil {
		presentacionID = &presentacion.ID
	}
	cantidad := linea.Cantidad.Por(factor)
	destino := *documento.AlmacenDestinoId

	sale := models.MovimientoInventario{DocumentoId: documento.ID, ProductoId: producto.ID, AlmacenId: documento.AlmacenId,
		MotivoId: motivoSalida, Tipo: InvSalida, PresentacionId: presentacionID, CantidadPresentacion: linea.Cantidad,
		Cantidad: cantidad, CostoUnitario: net.DeEntero(0), CostoTotal: net.DeEntero(0), Fecha: documento.Fecha}
	if err := InventarioCrearMovimiento(ctx, &sale); err != nil {
		return err
	}
	// El costo no se declara: es el mismo con el que la mercadería estaba en el origen.
	if err := InventarioConsumir(ctx, &sale, producto.ProductoInventario, documento.AlmacenId, cantidad); err != nil {
		return err
	}

	entra := models.MovimientoInventario{DocumentoId: documento.ID, ProductoId: producto.ID, AlmacenId: destino,
		MotivoId: motivoIngreso, Tipo: InvEntrada, PresentacionId: presentacionID, CantidadPresentacion: linea.Cantidad,
		Cantidad: cantidad, CostoUnitario: sale.CostoUnitario, CostoTotal: sale.CostoTotal, Fecha: documento.Fecha}
	if err := InventarioCrearMovimiento(ctx, &entra); err != nil {
		return err
	}

	// Una capa en el destino por cada capa tocada en el origen: preserva el costo exacto de cada una en vez de
	// promediarlas. El lote y el vencimiento viajan con la mercadería.
	consumos, err := InventarioConsumos(ctx, sale.ID)
	if err != nil {
		return err
	}
	for _, consumo := range consumos {
		capa := models.CapaCosto{ProductoId: producto.ID, AlmacenId: destino, MovimientoId: entra.ID,
			CantidadInicial: consumo.Cantidad, CantidadDisponible: consumo.Cantidad, CostoUnitario: consumo.CostoUnitario,
			Origen: InvOrigenTransferencia, Fecha: documento.Fecha}
		if origen, err := InventarioCapa(ctx, consumo.CapaId); err != nil {
			return err
		} else if origen != nil {
			capa.Lote, capa.FechaVencimiento = origen.Lote, origen.FechaVencimiento
		}
		if err := model.Create(ctx, &capa); err != nil {
			return err
		}
	}

	if linea.UbicacionDestinoID != nil {
		return trasladoPonerEnUbicacion(ctx, producto.ID, *linea.UbicacionDestinoID)
	}
	return nil
}
