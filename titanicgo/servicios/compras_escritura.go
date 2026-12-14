package servicios

import (
	"context"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/support/errores"
	"app/support/net"
	"app/tiemporeal"
)

// ------------------------------------------------------------------ Datos

type LineaCompraDatos struct {
	ProductoID        int64       `json:"productoId"`
	PresentacionID    *int64      `json:"presentacionId"`
	Cantidad          net.Decimal `json:"cantidad"`
	CostoPresentacion net.Decimal `json:"costoPresentacion"`
}

type OrdenCompraDatos struct {
	ProveedorID       int64              `json:"proveedorId"`
	SolicitudCompraID *int64             `json:"solicitudCompraId"`
	Fecha             *net.Fecha         `json:"fecha"`
	FechaEsperada     *net.Fecha         `json:"fechaEsperada"`
	Observacion       *string            `json:"observacion"`
	Detalle           []LineaCompraDatos `json:"detalle"`
}

type PagoCompraDatos struct {
	MetodoPagoID int64       `json:"metodoPagoId"`
	Monto        net.Decimal `json:"monto"`
	DesdeBoveda  bool        `json:"desdeBoveda"`
}

type CompraDatos struct {
	ProveedorID       int64              `json:"proveedorId"`
	Fecha             *net.Fecha         `json:"fecha"`
	TipoComprobante   *string            `json:"tipoComprobante"`
	SerieComprobante  *string            `json:"serieComprobante"`
	NumeroComprobante *string            `json:"numeroComprobante"`
	FormaPago         *string            `json:"formaPago"`
	Pagos             []PagoCompraDatos  `json:"pagos"`
	Observacion       *string            `json:"observacion"`
	Detalle           []LineaCompraDatos `json:"detalle"`
}

func compraValidarLineas(lineas []LineaCompraDatos) []string {
	var problemas []string
	for _, l := range lineas {
		problemas = append(problemas,
			errores.Si(l.ProductoID <= 0, "Elige el producto"),
			errores.Si(l.Cantidad.Signo() <= 0, "La cantidad debe ser mayor que cero"),
			errores.Si(l.CostoPresentacion.Signo() <= 0, "Indica el costo pactado con el proveedor"))
	}
	return problemas
}

func (p PagoCompraDatos) problemas() []string {
	return []string{
		errores.Si(p.MetodoPagoID <= 0, "Elige el método de pago"),
		errores.Si(p.Monto.Signo() <= 0, "El monto debe ser mayor que cero"),
	}
}

func (d OrdenCompraDatos) validar() error {
	problemas := []string{
		errores.Si(d.ProveedorID <= 0, "Elige el proveedor"),
		catalogoMaximoNulo("Observacion", d.Observacion, 250),
		errores.Si(len(d.Detalle) == 0, "Agrega al menos un producto"),
	}
	return errores.Validar(append(problemas, compraValidarLineas(d.Detalle)...)...)
}

func (d CompraDatos) validar() error {
	problemas := []string{
		errores.Si(d.ProveedorID <= 0, "Elige el proveedor"),
		errores.Si(!compraVacioOEn(d.TipoComprobante, ComprobanteFactura, ComprobanteBoleta, ComprobanteNotaVenta),
			"Tipo de comprobante inválido"),
		catalogoMaximoNulo("Serie Comprobante", d.SerieComprobante, 10),
		catalogoMaximoNulo("Numero Comprobante", d.NumeroComprobante, 20),
		errores.Si(!compraVacioOEn(d.FormaPago, CompraContado, CompraCredito), "Forma de pago inválida"),
	}
	for _, p := range d.Pagos {
		problemas = append(problemas, p.problemas()...)
	}
	problemas = append(problemas,
		catalogoMaximoNulo("Observacion", d.Observacion, 250),
		errores.Si(len(d.Detalle) == 0, "Agrega al menos un producto"))
	return errores.Validar(append(problemas, compraValidarLineas(d.Detalle)...)...)
}

func compraVacioOEn(valor *string, validos ...string) bool {
	return valor == nil || strings.TrimSpace(*valor) == "" || slices.Contains(validos, *valor)
}

// ------------------------------------------------------------------ Órdenes

func CrearOrdenCompra(ctx context.Context, d OrdenCompraDatos) (OrdenCompraRespuesta, error) {
	if err := d.validar(); err != nil {
		return OrdenCompraRespuesta{}, err
	}
	// Si sale de una solicitud del almacén, tiene que poder atenderse (no rechazada ni anulada).
	if d.SolicitudCompraID != nil {
		if err := SolicitudCompraExigirAtendible(ctx, *d.SolicitudCompraID); err != nil {
			return OrdenCompraRespuesta{}, err
		}
	}

	fecha := net.Ahora()
	if d.Fecha != nil {
		fecha = *d.Fecha
	}
	orden := models.OrdenCompra{ProveedorId: d.ProveedorID, SolicitudCompraId: d.SolicitudCompraID, Fecha: fecha,
		FechaEsperada: d.FechaEsperada, Estado: EstadoOrdenPendiente, Observacion: limpiar(d.Observacion),
		UsuarioId: compraActor(ctx), FechaCreacion: net.Ahora()}

	err := db.Transaction(ctx, func(ctx context.Context) error {
		lineas, err := compraResolverLineas(ctx, d.Detalle)
		if err != nil {
			return err
		}
		if orden.Numero, err = compraSiguienteNumero(ctx, "OrdenesCompra", "OC"); err != nil {
			return err
		}
		if err := model.Create(ctx, &orden); err != nil {
			return err
		}
		for _, l := range lineas {
			l.OrdenCompraId = orden.ID
			if err := model.Create(ctx, &l); err != nil {
				return err
			}
		}
		// La orden ya existe: la solicitud de la que salió pasa a Atendida.
		if d.SolicitudCompraID != nil {
			return SolicitudCompraMarcarAtendida(ctx, *d.SolicitudCompraID)
		}
		return nil
	})
	if err != nil {
		return OrdenCompraRespuesta{}, err
	}

	creada, err := OrdenCompra(ctx, orden.ID)
	if err != nil {
		return creada, err
	}
	creada.Fecha = fecha
	tiemporeal.Avisar("ordenescompra", "creado", creada)
	return creada, nil
}

func EditarOrdenCompra(ctx context.Context, id int64, d OrdenCompraDatos) (OrdenCompraRespuesta, error) {
	if err := d.validar(); err != nil {
		return OrdenCompraRespuesta{}, err
	}
	orden, err := compraOrdenOError(ctx, id)
	if err != nil {
		return OrdenCompraRespuesta{}, err
	}
	if orden.Estado != EstadoOrdenPendiente {
		return OrdenCompraRespuesta{}, errores.Invalido(
			"Solo se puede editar una orden Pendiente. Si el proveedor ya la confirmó, anúlala y crea una nueva.")
	}

	orden.ProveedorId = d.ProveedorID
	if d.Fecha != nil {
		orden.Fecha = *d.Fecha
	}
	orden.FechaEsperada = d.FechaEsperada
	orden.Observacion = limpiar(d.Observacion)

	err = db.Transaction(ctx, func(ctx context.Context) error {
		if err := model.Save(ctx, &orden); err != nil {
			return err
		}
		lineas, err := compraResolverLineas(ctx, d.Detalle)
		if err != nil {
			return err
		}
		actuales, err := db.Select[models.OrdenCompraDetalle](ctx, "select * from OrdenCompraDetalle where OrdenCompraId = ?", id)
		if err != nil {
			return err
		}
		for _, a := range actuales {
			if err := model.Delete(ctx, &a); err != nil {
				return err
			}
		}
		for _, l := range lineas {
			l.OrdenCompraId = id
			if err := model.Create(ctx, &l); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return OrdenCompraRespuesta{}, err
	}

	actualizada, err := OrdenCompra(ctx, id)
	if err != nil {
		return actualizada, err
	}
	tiemporeal.Avisar("ordenescompra", "actualizado", actualizada)
	return actualizada, nil
}

// ConfirmarOrdenCompra: el proveedor aceptó despachar. Cierra la orden y nace la Compra con las mismas líneas y
// el costo pactado, lista para recibir.
func ConfirmarOrdenCompra(ctx context.Context, id int64) (OrdenCompraRespuesta, error) {
	orden, err := compraOrdenOError(ctx, id)
	if err != nil {
		return OrdenCompraRespuesta{}, err
	}
	if orden.Estado != EstadoOrdenPendiente {
		return OrdenCompraRespuesta{}, errores.Invalido("Esta orden ya fue confirmada o anulada.")
	}

	var compra models.Compra
	err = db.Transaction(ctx, func(ctx context.Context) error {
		orden.Estado = EstadoOrdenConfirmada
		if err := model.Save(ctx, &orden); err != nil {
			return err
		}
		lineas, err := db.Select[models.OrdenCompraDetalle](ctx,
			"select * from OrdenCompraDetalle where OrdenCompraId = ? order by Id", id)
		if err != nil {
			return err
		}
		ordenID := orden.ID
		compra = models.Compra{ProveedorId: orden.ProveedorId, OrdenCompraId: &ordenID, Fecha: net.Ahora(),
			Estado: EstadoCompraPendiente, Observacion: orden.Observacion, UsuarioId: orden.UsuarioId,
			TipoComprobante: ComprobanteFactura, FormaPago: CompraContado, FechaCreacion: net.Ahora()}
		if compra.Numero, err = compraSiguienteNumero(ctx, "Compras", "CP"); err != nil {
			return err
		}
		if err := model.Create(ctx, &compra); err != nil {
			return err
		}
		for _, l := range lineas {
			detalle := models.CompraDetalle{CompraId: compra.ID, ProductoId: l.ProductoId, PresentacionId: l.PresentacionId,
				CantidadPresentacion: l.CantidadPresentacion, Cantidad: l.Cantidad, CostoUnitario: l.CostoUnitario,
				CantidadRecibida: net.DeEntero(0)}
			if err := model.Create(ctx, &detalle); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return OrdenCompraRespuesta{}, err
	}

	confirmada, err := OrdenCompra(ctx, id)
	if err != nil {
		return confirmada, err
	}
	tiemporeal.Avisar("ordenescompra", "confirmada", confirmada)
	if creada, err := compraSinAlmacen(ctx, compra.ID); err == nil {
		tiemporeal.Avisar("compras", "creado", creada)
	}
	return confirmada, nil
}

func AnularOrdenCompra(ctx context.Context, id int64) error {
	orden, err := compraOrdenOError(ctx, id)
	if err != nil {
		return err
	}
	if orden.Estado != EstadoOrdenPendiente {
		return errores.Invalido("Solo se puede anular una orden Pendiente. Una confirmada ya generó su compra: anula esa.")
	}
	orden.Estado = EstadoOrdenAnulada
	if err := model.Save(ctx, &orden); err != nil {
		return err
	}
	if anulada, err := OrdenCompra(ctx, id); err == nil {
		tiemporeal.Avisar("ordenescompra", "anulada", anulada)
	}
	return nil
}

// ConvertirOrdenCompra es convertir a compra, como un pedido a venta: la orden se cierra y nace su compra con el
// comprobante, las cantidades y los pagos que se revisaron. El proveedor es el de la orden. Todo o nada.
func ConvertirOrdenCompra(ctx context.Context, id int64, d CompraDatos) (CompraRespuesta, error) {
	orden, err := compraOrdenOError(ctx, id)
	if err != nil {
		return CompraRespuesta{}, err
	}
	if orden.Estado != EstadoOrdenPendiente {
		return CompraRespuesta{}, errores.Invalido("Esta orden ya fue confirmada o anulada.")
	}
	d.ProveedorID = orden.ProveedorId

	var creada compraCreada
	err = db.Transaction(ctx, func(ctx context.Context) error {
		orden.Estado = EstadoOrdenConfirmada
		if err := model.Save(ctx, &orden); err != nil {
			return err
		}
		ordenID := orden.ID
		creada, err = compraCrear(ctx, d, &ordenID)
		return err
	})
	if err != nil {
		return CompraRespuesta{}, err
	}

	compra, err := creada.respuesta(ctx)
	if err != nil {
		return compra, err
	}
	if confirmada, err := OrdenCompra(ctx, id); err == nil {
		tiemporeal.Avisar("ordenescompra", "confirmada", confirmada)
	}
	tiemporeal.Avisar("compras", "creado", compra)
	return compra, nil
}

// ------------------------------------------------------------------ Compras

// CrearCompra es la compra directa, sin orden previa.
func CrearCompra(ctx context.Context, d CompraDatos) (CompraRespuesta, error) {
	var creada compraCreada
	err := db.Transaction(ctx, func(ctx context.Context) error {
		var err error
		creada, err = compraCrear(ctx, d, nil)
		return err
	})
	if err != nil {
		return CompraRespuesta{}, err
	}
	compra, err := creada.respuesta(ctx)
	if err != nil {
		return compra, err
	}
	tiemporeal.Avisar("compras", "creado", compra)
	return compra, nil
}

// compraCreada recuerda las fechas puestas en memoria, que .NET devolvía con "Z" en la misma respuesta.
type compraCreada struct {
	id      int64
	fecha   net.Fecha
	frescas map[int64]net.Fecha
}

func (c compraCreada) respuesta(ctx context.Context) (CompraRespuesta, error) {
	compra, err := CompraDetallada(ctx, c.id)
	if err != nil {
		return compra, err
	}
	compra.Fecha = c.fecha
	compraFechasFrescas(&compra, c.frescas)
	return compra, nil
}

func compraFechasFrescas(compra *CompraRespuesta, frescas map[int64]net.Fecha) {
	for i := range compra.Pagos {
		if f, ok := frescas[compra.Pagos[i].ID]; ok {
			compra.Pagos[i].Fecha = f
		}
	}
}

func compraCrear(ctx context.Context, d CompraDatos, ordenID *int64) (compraCreada, error) {
	if err := d.validar(); err != nil {
		return compraCreada{}, err
	}
	actor := compraActor(ctx)
	fecha := net.Ahora()
	if d.Fecha != nil {
		fecha = *d.Fecha
	}
	compra := models.Compra{ProveedorId: d.ProveedorID, OrdenCompraId: ordenID, Fecha: fecha, Estado: EstadoCompraPendiente,
		TipoComprobante:  compraOPorDefecto(d.TipoComprobante, ComprobanteFactura),
		SerieComprobante: limpiar(d.SerieComprobante), NumeroComprobante: limpiar(d.NumeroComprobante),
		FormaPago: compraOPorDefecto(d.FormaPago, CompraContado), Observacion: limpiar(d.Observacion),
		UsuarioId: actor, FechaCreacion: net.Ahora()}

	lineas, err := compraResolverLineas(ctx, d.Detalle)
	if err != nil {
		return compraCreada{}, err
	}
	// Un pago mixto puede quedar corto (crédito parcial), pero nunca pasarse de lo que cuesta la compra.
	if err := compraPagosNoSePasan(lineas, d.Pagos); err != nil {
		return compraCreada{}, err
	}
	if err := compraValidarPuedePagar(ctx, d.Pagos, actor); err != nil {
		return compraCreada{}, err
	}

	if compra.Numero, err = compraSiguienteNumero(ctx, "Compras", "CP"); err != nil {
		return compraCreada{}, err
	}
	if err := model.Create(ctx, &compra); err != nil {
		return compraCreada{}, err
	}
	if err := compraGuardarLineas(ctx, compra.ID, lineas); err != nil {
		return compraCreada{}, err
	}
	frescas, err := compraGuardarPagos(ctx, compra, d.Pagos, actor)
	if err != nil {
		return compraCreada{}, err
	}
	return compraCreada{id: compra.ID, fecha: fecha, frescas: frescas}, nil
}

// compraGuardarPagos crea los pagos y saca cada uno de su cuenta (el egreso los enlaza por su id).
func compraGuardarPagos(ctx context.Context, compra models.Compra, pagos []PagoCompraDatos, actor *int64) (map[int64]net.Fecha, error) {
	frescas := map[int64]net.Fecha{}
	for _, p := range pagos {
		metodo := p.MetodoPagoID
		fecha := net.Ahora()
		pago := models.CompraPago{CompraId: compra.ID, MetodoPagoId: &metodo, Monto: p.Monto, Fecha: fecha,
			UsuarioId: actor, DesdeBoveda: p.DesdeBoveda}
		if err := model.Create(ctx, &pago); err != nil {
			return nil, err
		}
		pago.Fecha = fecha
		if err := compraPostearPago(ctx, &pago, compra.Numero, actor); err != nil {
			return nil, err
		}
		frescas[pago.ID] = fecha
	}
	return frescas, nil
}

func EditarCompra(ctx context.Context, id int64, d CompraDatos) (CompraRespuesta, error) {
	if err := d.validar(); err != nil {
		return CompraRespuesta{}, err
	}
	compra, err := compraOError(ctx, id)
	if err != nil {
		return CompraRespuesta{}, err
	}
	if compra.Estado != EstadoCompraPendiente {
		return CompraRespuesta{}, errores.Invalido(
			"Solo se puede editar una compra Pendiente. Si ya tiene mercadería recibida, anula las recepciones primero.")
	}
	// Una devolución bajó las cantidades de sus líneas: reemplazarlas borraría lo devuelto.
	if devoluciones, err := compraTieneDevoluciones(ctx, id); err != nil || devoluciones {
		if err != nil {
			return CompraRespuesta{}, err
		}
		return CompraRespuesta{}, errores.Invalido("Esta compra tiene devoluciones al proveedor: anúlalas antes de editarla.")
	}

	lineas, err := compraResolverLineas(ctx, d.Detalle)
	if err != nil {
		return CompraRespuesta{}, err
	}
	if err := compraPagosNoSePasan(lineas, d.Pagos); err != nil {
		return CompraRespuesta{}, err
	}

	// Los pagos solo se tocan si cambian: reemplazarlos igual en cada edición llenaría el libro de reversas de
	// plata que nunca se movió.
	actor := compraActor(ctx)
	pagos, err := db.Select[models.CompraPago](ctx, "select * from CompraPago where CompraId = ? order by Id", id)
	if err != nil {
		return CompraRespuesta{}, err
	}
	var vigentes []models.CompraPago
	for _, p := range pagos {
		if !p.Anulado {
			vigentes = append(vigentes, p)
		}
	}
	cambianPagos := compraFirmaVigentes(vigentes) != compraFirmaPedidos(d.Pagos)
	if cambianPagos {
		// El formulario no sabe de saldo a favor: si se reemplazaran, ese pago se perdería sin volver al saldo.
		for _, p := range vigentes {
			if p.SaldoFavor {
				return CompraRespuesta{}, errores.Invalido(
					"Esta compra tiene un pago con saldo a favor: anúlalo antes de cambiar los pagos.")
			}
		}
		if err := compraValidarPuedePagar(ctx, d.Pagos, actor); err != nil {
			return CompraRespuesta{}, err
		}
	}

	compra.ProveedorId = d.ProveedorID
	if d.Fecha != nil {
		compra.Fecha = *d.Fecha
	}
	compra.TipoComprobante = compraOPorDefecto(d.TipoComprobante, ComprobanteFactura)
	compra.SerieComprobante = limpiar(d.SerieComprobante)
	compra.NumeroComprobante = limpiar(d.NumeroComprobante)
	compra.FormaPago = compraOPorDefecto(d.FormaPago, CompraContado)
	compra.Observacion = limpiar(d.Observacion)

	frescas := map[int64]net.Fecha{}
	err = db.Transaction(ctx, func(ctx context.Context) error {
		if err := model.Save(ctx, &compra); err != nil {
			return err
		}
		actuales, err := db.Select[models.CompraDetalle](ctx, "select * from CompraDetalle where CompraId = ?", id)
		if err != nil {
			return err
		}
		for _, a := range actuales {
			if err := model.Delete(ctx, &a); err != nil {
				return err
			}
		}
		if err := compraGuardarLineas(ctx, id, lineas); err != nil {
			return err
		}
		if !cambianPagos {
			return nil
		}
		for i := range vigentes {
			if err := compraReversarPago(ctx, &vigentes[i], actor); err != nil {
				return err
			}
		}
		// Se reemplazan todos, como ReemplazarPagosCompraAsync (también los anulados).
		todos, err := db.Select[models.CompraPago](ctx, "select * from CompraPago where CompraId = ?", id)
		if err != nil {
			return err
		}
		for _, p := range todos {
			if err := model.Delete(ctx, &p); err != nil {
				return err
			}
		}
		frescas, err = compraGuardarPagos(ctx, compra, d.Pagos, actor)
		return err
	})
	if err != nil {
		return CompraRespuesta{}, err
	}

	actualizada, err := CompraDetallada(ctx, id)
	if err != nil {
		return actualizada, err
	}
	compraFechasFrescas(&actualizada, frescas)
	tiemporeal.Avisar("compras", "actualizado", actualizada)
	return actualizada, nil
}

func AnularCompra(ctx context.Context, id int64) error {
	compra, err := compraOError(ctx, id)
	if err != nil {
		return err
	}
	if compra.Estado == EstadoCompraAnulada {
		return errores.Invalido("Esta compra ya está anulada.")
	}
	if compra.Estado != EstadoCompraPendiente {
		return errores.Invalido("Esta compra ya tiene mercadería recibida: anula las recepciones, no la compra completa.")
	}
	if devoluciones, err := compraTieneDevoluciones(ctx, id); err != nil || devoluciones {
		if err != nil {
			return err
		}
		return errores.Invalido("Esta compra tiene devoluciones al proveedor: anúlalas antes de anular la compra.")
	}

	// Lo que se le pagó al proveedor vuelve a sus cuentas.
	actor := compraActor(ctx)
	err = db.Transaction(ctx, func(ctx context.Context) error {
		pagos, err := db.Select[models.CompraPago](ctx,
			"select * from CompraPago where CompraId = ? and Anulado = 0 order by Id", id)
		if err != nil {
			return err
		}
		for i := range pagos {
			antes := pagos[i].MovimientoCuentaId
			if err := compraReversarPago(ctx, &pagos[i], actor); err != nil {
				return err
			}
			if antes != nil && pagos[i].MovimientoCuentaId == nil {
				if err := model.Save(ctx, &pagos[i]); err != nil {
					return err
				}
			}
		}
		compra.Estado = EstadoCompraAnulada
		return model.Save(ctx, &compra)
	})
	if err != nil {
		return err
	}
	if anulada, err := compraSinAlmacen(ctx, id); err == nil {
		tiemporeal.Avisar("compras", "anulada", anulada)
	}
	return nil
}

// ------------------------------------------------------------------ Auxiliares

// compraResolverLineas resuelve producto y presentación de cada línea y pasa cantidad y costo a unidad base,
// igual que un ajuste al registrar una entrada.
func compraResolverLineas(ctx context.Context, detalle []LineaCompraDatos) ([]models.OrdenCompraDetalle, error) {
	var lineas []models.OrdenCompraDetalle
	for _, linea := range detalle {
		productos, err := db.Select[models.Producto](ctx, "select * from Productos where Id = ?", linea.ProductoID)
		if err != nil {
			return nil, err
		}
		if len(productos) == 0 {
			return nil, errores.Invalido("No existe el producto %d", linea.ProductoID)
		}
		producto := productos[0]
		if !producto.ControlaStock {
			return nil, errores.Invalido("'%s' no controla stock: no se puede comprar.", producto.Nombre)
		}

		factor := net.DeEntero(1)
		var presentacion *models.ProductoPresentacion
		if linea.PresentacionID != nil {
			lista, err := db.Select[models.ProductoPresentacion](ctx, "select * from ProductoPresentaciones where Id = ?", *linea.PresentacionID)
			if err != nil {
				return nil, err
			}
			if len(lista) == 0 {
				return nil, errores.Invalido("La presentación indicada no existe")
			}
			presentacion = &lista[0]
			if presentacion.ProductoId != producto.ID {
				return nil, errores.Invalido("La presentación '%s' no es de '%s'.", presentacion.Nombre, producto.Nombre)
			}
			factor = presentacion.Factor
		}

		seCompra, err := compraSeCompra(ctx, producto.ID, presentacion)
		if err != nil {
			return nil, err
		}
		if !seCompra {
			en := "su unidad base"
			if presentacion != nil {
				en = presentacion.Nombre
			}
			return nil, errores.Invalido("'%s' no se compra en %s: elige otra presentación o quita la línea.", producto.Nombre, en)
		}

		cantidad := linea.Cantidad.Por(factor)
		costoTotal := linea.CostoPresentacion.Por(linea.Cantidad)
		costo := net.DeEntero(0)
		if !cantidad.IsZero() {
			costo = compraDividir(costoTotal, cantidad).Redondear(4)
		}
		var presentacionID *int64
		if presentacion != nil {
			presentacionID = &presentacion.ID
		}
		lineas = append(lineas, models.OrdenCompraDetalle{ProductoId: producto.ID, PresentacionId: presentacionID,
			CantidadPresentacion: linea.Cantidad, Cantidad: cantidad, CostoUnitario: costo})
	}
	return lineas, nil
}

// compraSeCompra es DisponibilidadPresentacion.SeCompra: la presentación activa y marcada para compra; sin
// presentación, la de factor 1 activa (si el producto no tiene ninguna, nada la apaga).
func compraSeCompra(ctx context.Context, productoID int64, presentacion *models.ProductoPresentacion) (bool, error) {
	if presentacion != nil {
		return presentacion.Activo && presentacion.EsCompra, nil
	}
	bases, err := db.Select[bool](ctx,
		"select EsCompra from ProductoPresentaciones where ProductoId = ? and Factor = 1 and Activo = 1", productoID)
	if err != nil {
		return false, err
	}
	return len(bases) == 0 || slices.Contains(bases, true), nil
}

func compraGuardarLineas(ctx context.Context, compraID int64, lineas []models.OrdenCompraDetalle) error {
	for _, l := range lineas {
		detalle := models.CompraDetalle{CompraId: compraID, ProductoId: l.ProductoId, PresentacionId: l.PresentacionId,
			CantidadPresentacion: l.CantidadPresentacion, Cantidad: l.Cantidad, CostoUnitario: l.CostoUnitario,
			CantidadRecibida: net.DeEntero(0)}
		if err := model.Create(ctx, &detalle); err != nil {
			return err
		}
	}
	return nil
}

func compraPagosNoSePasan(lineas []models.OrdenCompraDetalle, pagos []PagoCompraDatos) error {
	total := net.DeEntero(0)
	for _, l := range lineas {
		total = total.Mas(l.Cantidad.Por(l.CostoUnitario))
	}
	total = total.Redondear(2)
	pagado := net.DeEntero(0)
	for _, p := range pagos {
		pagado = pagado.Mas(p.Monto)
	}
	pagado = pagado.Redondear(2)
	if pagado.Cmp(total.Decimal) > 0 {
		return errores.Invalido("Los pagos suman S/ %s, más que el total de la compra (S/ %s).", pagado, total)
	}
	return nil
}

// compraFirma* son los pagos como conjunto (método, bóveda y monto a centavos), para saber si una edición los
// cambia. Con formato fijo: 10.0000 de la base y 10 de la edición son lo mismo.
func compraFirmaVigentes(pagos []models.CompraPago) string {
	var partes []string
	for _, p := range pagos {
		metodo := int64(0)
		if p.MetodoPagoId != nil {
			metodo = *p.MetodoPagoId
		}
		partes = append(partes, compraFirma(metodo, p.DesdeBoveda, p.Monto))
	}
	return compraUnirFirma(partes)
}

func compraFirmaPedidos(pagos []PagoCompraDatos) string {
	var partes []string
	for _, p := range pagos {
		partes = append(partes, compraFirma(p.MetodoPagoID, p.DesdeBoveda, p.Monto))
	}
	return compraUnirFirma(partes)
}

func compraFirma(metodo int64, boveda bool, monto net.Decimal) string {
	b := ""
	if boveda {
		b = "B"
	}
	return fmt.Sprintf("%d:%s:%s", metodo, b, CuentaSoles(monto))
}

func compraUnirFirma(partes []string) string {
	slices.Sort(partes)
	return strings.Join(partes, "|")
}

// compraSiguienteNumero es el correlativo visible: el último número más uno, con al menos cuatro dígitos.
func compraSiguienteNumero(ctx context.Context, tabla, prefijo string) (string, error) {
	ultimos, err := db.Select[string](ctx, "select Numero from "+tabla+" order by Id desc limit 1 for update")
	if err != nil {
		return "", err
	}
	correlativo := 1
	if len(ultimos) > 0 {
		partes := strings.Split(ultimos[0], "-")
		if n, err := strconv.Atoi(partes[len(partes)-1]); err == nil {
			correlativo = n + 1
		}
	}
	return fmt.Sprintf("%s-%04d", prefijo, correlativo), nil
}

func compraOrdenOError(ctx context.Context, id int64) (models.OrdenCompra, error) {
	ordenes, err := db.Select[models.OrdenCompra](ctx, "select * from OrdenesCompra where Id = ?", id)
	if err != nil {
		return models.OrdenCompra{}, err
	}
	if len(ordenes) == 0 {
		return models.OrdenCompra{}, errores.NoEncontrado("No existe la orden de compra %d", id)
	}
	return ordenes[0], nil
}

func compraOError(ctx context.Context, id int64) (models.Compra, error) {
	compras, err := db.Select[models.Compra](ctx, "select * from Compras where Id = ?", id)
	if err != nil {
		return models.Compra{}, err
	}
	if len(compras) == 0 {
		return models.Compra{}, errores.NoEncontrado("No existe la compra %d", id)
	}
	return compras[0], nil
}

// compraSinAlmacen es MapCompra sin el almacén de recepción: lo que llevan los avisos en tiempo real.
func compraSinAlmacen(ctx context.Context, id int64) (CompraRespuesta, error) {
	compras, err := compraArmar(ctx, []int64{id}, true)
	if err != nil || len(compras) == 0 {
		return CompraRespuesta{}, err
	}
	return compras[0], nil
}

func compraTieneDevoluciones(ctx context.Context, compraID int64) (bool, error) {
	n, err := db.SelectOne[int](ctx, "select count(*) from DevolucionesProveedor where CompraId = ? and Estado <> ?",
		compraID, estadoDevolucionProveedorAnulada)
	return n > 0, err
}

func compraOPorDefecto(valor *string, defecto string) string {
	if valor == nil || strings.TrimSpace(*valor) == "" {
		return defecto
	}
	return *valor
}

// compraActor es quien hace la petición (UsuarioId del token en .NET); nil fuera de una petición.
func compraActor(ctx context.Context) *int64 {
	if u := models.UsuarioActual(ctx); u != nil {
		id := u.ID
		return &id
	}
	return nil
}

// compraDividir es la división de decimal de .NET con la escala que .NET le da: si el cociente es exacto se
// queda con los decimales justos (20 / 2 = 10, 10 / 4 = 2.5, nunca menos que los del dividendo menos los del
// divisor); si no termina, con todos los que caben (InventarioDividir).
func compraDividir(a, b net.Decimal) net.Decimal {
	if b.IsZero() {
		return net.DeEntero(0)
	}
	exacto := a.Div(b.Decimal, 40)
	for k := max(int(a.Scale())-int(b.Scale()), 0); k <= 28; k++ {
		if r := exacto.Round(k); r.Equal(exacto) {
			return net.Decimal{Decimal: r}
		}
	}
	return InventarioDividir(a, b)
}
