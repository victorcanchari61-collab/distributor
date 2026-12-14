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

// ------------------------------------------------------------------ Lectura

func Pedidos(ctx context.Context, estado string) ([]PedidoRespuesta, error) {
	alcance, err := ventaAlcanceDe(ctx, "fact.pedidos")
	if err != nil {
		return nil, err
	}
	filtro, args := alcance.filtro("p", "cl")
	donde := filtro
	if estado != "" {
		donde += " and p.Estado = ?"
		args = append(args, estado)
	}
	return ventaPedidos(ctx, donde+" order by p.Fecha desc, p.Id desc limit 300", args, true)
}

func Pedido(ctx context.Context, id int64) (PedidoRespuesta, error) {
	return ventaPedidoRespuesta(ctx, id, true)
}

// ------------------------------------------------------------------ Escritura

func CrearPedido(ctx context.Context, d PedidoDatos) (PedidoRespuesta, error) {
	if err := d.validar(); err != nil {
		return PedidoRespuesta{}, err
	}
	if err := ventaExigirClienteDeMiRuta(ctx, d.ClienteID, "fact.pedidos"); err != nil {
		return PedidoRespuesta{}, err
	}
	if d.ReservaStock {
		if err := ventaAlmacenActivo(ctx, *d.AlmacenID); err != nil {
			return PedidoRespuesta{}, err
		}
	}
	usuarioID := ventaActor(ctx)
	fecha := net.Ahora()
	if d.Fecha != nil {
		fecha = *d.Fecha
	}
	pedido := models.Pedido{ClienteId: d.ClienteID, ListaPrecioId: d.ListaPrecioID, Fecha: fecha,
		Estado: PedidoPendiente, CondicionPago: ventaForma(d.CondicionPago), Observacion: limpiar(d.Observacion),
		ReservaStock: d.ReservaStock, UsuarioId: usuarioID, FechaCreacion: net.Ahora()}
	if d.ReservaStock {
		pedido.AlmacenId = d.AlmacenID
	}

	var cotizacion *models.Cotizacion
	err := db.Transaction(ctx, func(ctx context.Context) error {
		var err error
		if pedido.Numero, err = ventaSiguienteNumero(ctx, "Pedidos", "PD"); err != nil {
			return err
		}
		lineas, err := ventaResolverLineas(ctx, map[int64]*ventaProducto{}, d.Detalle, 0)
		if err != nil {
			return err
		}
		// Jalada de una cotización del portal: queda atendida en el mismo guardado que el pedido. Si dos la jalan
		// a la vez, el índice único de Pedidos.CotizacionId deja pasar solo a la primera.
		if d.CotizacionID != nil {
			if cotizacion, err = ventaCotizacionAtendible(ctx, *d.CotizacionID, d.ClienteID); err != nil {
				return err
			}
			pedido.CotizacionId = &cotizacion.ID
		}
		if err := model.Create(ctx, &pedido); err != nil {
			if cotizacion != nil && strings.Contains(strings.ToLower(err.Error()), "duplicate") {
				return errores.Conflicto("La cotización %s ya la atendió otra persona.", cotizacion.Numero)
			}
			return err
		}
		for _, l := range lineas {
			l.ID, l.PedidoId = 0, pedido.ID
			if err := model.Create(ctx, &l); err != nil {
				return err
			}
		}
		if cotizacion != nil {
			cierre := net.Ahora()
			cotizacion.Estado, cotizacion.FechaCierre, cotizacion.CerradaPorId = ventaCotizacionAtendida, &cierre, usuarioID
			if err := model.Save(ctx, cotizacion); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return PedidoRespuesta{}, err
	}

	creado, err := Pedido(ctx, pedido.ID)
	if err != nil {
		return creado, err
	}
	tiemporeal.Avisar("pedidos", "creado", creado)
	if cotizacion != nil {
		tiemporeal.Avisar("cotizaciones", "atendida", struct {
			ID       int64 `json:"id"`
			PedidoID int64 `json:"pedidoId"`
		}{cotizacion.ID, pedido.ID})
	}
	return creado, nil
}

func ventaForma(f *string) string {
	if f == nil || strings.TrimSpace(*f) == "" {
		return models.PagoContado
	}
	return strings.TrimSpace(*f)
}

// ventaCotizacionAtendible: la cotización que se quiere jalar existe, sigue en espera y es de este cliente.
func ventaCotizacionAtendible(ctx context.Context, id, clienteID int64) (*models.Cotizacion, error) {
	lista, err := db.Select[models.Cotizacion](ctx, "select * from Cotizaciones where Id = ?", id)
	if err != nil {
		return nil, err
	}
	if len(lista) == 0 {
		return nil, errores.NoEncontrado("No existe la cotización %d", id)
	}
	c := lista[0]
	if c.Estado != ventaCotizacionEnEspera {
		estado := "ya no está en espera"
		switch c.Estado {
		case ventaCotizacionAtendida:
			estado = "ya se atendió"
		case "DESCARTADA":
			estado = "se descartó"
		case "CANCELADA":
			estado = "la canceló el cliente"
		}
		return nil, errores.Conflicto("La cotización %s %s.", c.Numero, estado)
	}
	if c.ClienteId != clienteID {
		return nil, errores.Invalido("La cotización %s es de otro cliente.", c.Numero)
	}
	return &c, nil
}

func EditarPedido(ctx context.Context, id int64, d PedidoDatos) (PedidoRespuesta, error) {
	if err := d.validar(); err != nil {
		return PedidoRespuesta{}, err
	}
	v, err := ventaCargarPedido(ctx, id)
	if err != nil {
		return PedidoRespuesta{}, err
	}
	pedido := v.Pedido
	if pedido.Estado != PedidoPendiente {
		return PedidoRespuesta{}, errores.Invalido("Solo se puede editar un pedido Pendiente. Si ya se despachó, anúlalo y crea uno nuevo.")
	}
	if d.ReservaStock {
		if err := ventaAlmacenActivo(ctx, *d.AlmacenID); err != nil {
			return PedidoRespuesta{}, err
		}
	}
	// Solo si cambia de cliente: corregir un pedido viejo no debe fallar porque la ruta ya no sea la mía.
	if pedido.ClienteId != d.ClienteID {
		if err := ventaExigirClienteDeMiRuta(ctx, d.ClienteID, "fact.pedidos"); err != nil {
			return PedidoRespuesta{}, err
		}
	}
	lineas, err := ventaResolverLineas(ctx, map[int64]*ventaProducto{}, d.Detalle, id)
	if err != nil {
		return PedidoRespuesta{}, err
	}

	pedido.ClienteId, pedido.ListaPrecioId = d.ClienteID, d.ListaPrecioID
	if d.Fecha != nil {
		pedido.Fecha = *d.Fecha
	}
	pedido.CondicionPago, pedido.Observacion = ventaForma(d.CondicionPago), limpiar(d.Observacion)
	pedido.ReservaStock, pedido.AlmacenId = d.ReservaStock, nil
	if d.ReservaStock {
		pedido.AlmacenId = d.AlmacenID
	}
	err = db.Transaction(ctx, func(ctx context.Context) error {
		if err := model.Save(ctx, &pedido); err != nil {
			return err
		}
		return ventaReemplazarDetallePedido(ctx, v.Detalle, lineas, id)
	})
	if err != nil {
		return PedidoRespuesta{}, err
	}
	actualizado, err := Pedido(ctx, id)
	if err != nil {
		return actualizado, err
	}
	tiemporeal.Avisar("pedidos", "actualizado", actualizado)
	return actualizado, nil
}

// ventaReemplazarDetallePedido actualiza línea por línea (la auditoría queda como "cantidad: 2 → 5" sobre la
// misma fila) y la que ya no viene queda anulada, nunca borrada. Como en .NET, una línea existente cambia
// producto, presentación, cantidades, precio por unidad y anulación; su precio de presentación se conserva.
func ventaReemplazarDetallePedido(ctx context.Context, actuales []models.PedidoDetalle, lineas []models.PedidoDetalle, pedidoID int64) error {
	porID := map[int64]*models.PedidoDetalle{}
	for i := range actuales {
		porID[actuales[i].ID] = &actuales[i]
	}
	conservadas := map[int64]bool{}
	for _, l := range lineas {
		if existente, ok := porID[l.ID]; ok && l.ID > 0 {
			existente.ProductoId, existente.PresentacionId = l.ProductoId, l.PresentacionId
			existente.CantidadPresentacion, existente.Cantidad = l.CantidadPresentacion, l.Cantidad
			existente.PrecioUnitario, existente.Anulado = l.PrecioUnitario, l.Anulado
			conservadas[l.ID] = true
			continue
		}
		l.ID, l.PedidoId = 0, pedidoID
		if err := model.Create(ctx, &l); err != nil {
			return err
		}
	}
	for i := range actuales {
		if !conservadas[actuales[i].ID] {
			actuales[i].Anulado = true
		}
		if err := model.Save(ctx, &actuales[i]); err != nil {
			return err
		}
	}
	return nil
}

// cambioEntrega es una línea del pedido que se entregó en menos de lo pedido.
type ventaCambioEntrega struct {
	linea       models.PedidoDetalle
	entregada   net.Decimal
	importe     net.Decimal
	motivoID    int64
	observacion *string
}

func ConfirmarPedido(ctx context.Context, id int64, d ConfirmarPedidoDatos) (NotaVentaRespuesta, error) {
	if err := d.validar(); err != nil {
		return NotaVentaRespuesta{}, err
	}
	v, err := ventaCargarPedido(ctx, id)
	if err != nil {
		return NotaVentaRespuesta{}, err
	}
	pedido := v.Pedido
	if pedido.Estado == PedidoAnulado {
		return NotaVentaRespuesta{}, errores.Invalido("Este pedido está anulado.")
	}
	// La regla es la venta viva, no el estado: anulada la venta, el pedido vuelve a poder convertirse.
	if v.Vigente != nil {
		return NotaVentaRespuesta{}, errores.Invalido("Este pedido ya se convirtió en la venta %s. Anúlala si necesitas rehacerla.", v.Vigente.Numero)
	}
	// Si el pedido apartó stock, sale de ese almacén; sin reserva se pide al confirmar.
	var almacenID int64
	switch {
	case pedido.ReservaStock && pedido.AlmacenId != nil:
		almacenID = *pedido.AlmacenId
	case d.AlmacenID != nil:
		almacenID = *d.AlmacenID
	default:
		return NotaVentaRespuesta{}, errores.Invalido("Elige el almacén del que sale la mercadería.")
	}

	cache := map[int64]*ventaProducto{}
	lineasVenta, cambios, err := ventaResolverEntrega(ctx, cache, v.Detalle, d.Lineas)
	if err != nil {
		return NotaVentaRespuesta{}, err
	}
	if err := ventaExigirPreciosSobreCosto(ctx, cache, lineasVenta); err != nil {
		return NotaVentaRespuesta{}, err
	}
	motivoIDs := make([]int64, len(cambios))
	for i, c := range cambios {
		motivoIDs[i] = c.motivoID
	}
	motivos, err := ventaExigirMotivos(ctx, motivoIDs)
	if err != nil {
		return NotaVentaRespuesta{}, err
	}

	// La forma de pago sale de lo que se cobró, no de lo que se acordó: si cubre el total es contado; si no,
	// crédito con ese adelanto (que puede ser cero).
	totalLineas, totalRecojos, cobrado := ventaCero(), ventaCero(), ventaCero()
	for _, l := range lineasVenta {
		totalLineas = totalLineas.Mas(l.CantidadPresentacion.Por(l.PrecioPresentacion))
	}
	for _, r := range d.Recojos {
		totalRecojos = totalRecojos.Mas(r.Cantidad.Por(r.PrecioUnitario))
	}
	for _, p := range d.Pagos {
		cobrado = cobrado.Mas(p.Monto)
	}
	totalVenta := totalLineas.Redondear(2).Menos(totalRecojos.Redondear(2))
	cobrado = cobrado.Redondear(2)
	forma := models.PagoCredito
	if cobrado.Signo() > 0 && cobrado.Cmp(totalVenta.Decimal) >= 0 {
		forma = models.PagoContado
	}

	pedidoID := pedido.ID
	nota, err := ventaCrearNotaInterna(ctx, ventaNuevaNota{clienteID: pedido.ClienteId, almacenID: almacenID,
		pedidoID: &pedidoID, formaPago: &forma, pagos: d.Pagos, observacion: pedido.Observacion,
		lineas: lineasVenta, recojos: d.Recojos})
	if err != nil {
		return NotaVentaRespuesta{}, err
	}

	usuarioID := ventaActor(ctx)
	err = db.Transaction(ctx, func(ctx context.Context) error {
		pedido.Estado = PedidoConfirmado
		if err := model.Save(ctx, &pedido); err != nil {
			return err
		}
		// Solo con la venta ya hecha: si el stock no alcanzó, no queda ninguna novedad huérfana.
		if err := ventaRegistrarLineas(ctx, pedido.ID, nota.ID, cambios, motivos, usuarioID); err != nil {
			return err
		}
		// Si antes se marcó como no entregado y al final sí se entregó, esa marca ya no aplica.
		return ventaAnularNovedades(ctx, "PedidoId = ? and Tipo = ?", pedido.ID, NovedadTipoPedido)
	})
	if err != nil {
		return NotaVentaRespuesta{}, err
	}
	if confirmado, err := ventaPedidoRespuesta(ctx, pedido.ID, false); err == nil {
		tiemporeal.Avisar("pedidos", "confirmado", confirmado)
	}
	return nota, nil
}

// ventaResolverEntrega: qué se le entrega de verdad al cliente. Por defecto todo lo pedido; una línea en menos
// exige su motivo, y una en cero deja de ir en la venta — pero no todas a la vez.
func ventaResolverEntrega(ctx context.Context, cache map[int64]*ventaProducto, detalle []models.PedidoDetalle,
	indicadas []LineaEntregaDatos) ([]models.PedidoDetalle, []ventaCambioEntrega, error) {
	var vivas []models.PedidoDetalle
	for _, d := range detalle {
		if !d.Anulado {
			vivas = append(vivas, d)
		}
	}
	porLinea := map[int64]LineaEntregaDatos{}
	for _, l := range indicadas {
		if _, ya := porLinea[l.PedidoDetalleID]; ya {
			return nil, nil, errores.Invalido("Una línea del pedido viene repetida.")
		}
		porLinea[l.PedidoDetalleID] = l
		esViva := false
		for _, d := range vivas {
			esViva = esViva || d.ID == l.PedidoDetalleID
		}
		if !esViva {
			return nil, nil, errores.Invalido("Una de las líneas ya no pertenece al pedido. Vuelve a abrirlo.")
		}
	}

	var lineas []models.PedidoDetalle
	var cambios []ventaCambioEntrega
	for _, d := range vivas {
		producto, err := ventaProductoDe(ctx, cache, d.ProductoId)
		if err != nil {
			return nil, nil, err
		}
		nombre := "un producto"
		if producto != nil {
			nombre = producto.Nombre
			d.AfectoIgv = producto.AfectoIgv
		}
		factor := ventaFactorDe(producto, d)
		entregada := d.Cantidad
		if indicada, ok := porLinea[d.ID]; ok {
			entregada = indicada.Cantidad.Redondear(4)
			if entregada.Cmp(d.Cantidad.Decimal) > 0 {
				return nil, nil, errores.Invalido("No se puede entregar más de lo pedido en %s. Si el cliente quiere más, es otro pedido.", nombre)
			}
			if entregada.Cmp(d.Cantidad.Decimal) < 0 {
				if indicada.MotivoID == nil {
					return nil, nil, errores.Invalido("Elige el motivo por el que %s se entrega en menos.", nombre)
				}
				// Cuánto vale lo que quedó sin entregar, al precio del pedido.
				faltante := compraDividir(d.Cantidad.Menos(entregada), factor)
				cambios = append(cambios, ventaCambioEntrega{linea: d, entregada: entregada,
					importe: faltante.Por(d.PrecioPresentacion).Redondear(2), motivoID: *indicada.MotivoID,
					observacion: indicada.Observacion})
			}
		}
		if entregada.Signo() <= 0 {
			continue
		}
		// Completa, tal cual se pidió: un redondeo aquí movería el total de un pedido que se entrega entero.
		if entregada.Equal(d.Cantidad.Decimal) {
			lineas = append(lineas, ventaCopiarLinea(d, d.PresentacionId, d.CantidadPresentacion, d.Cantidad, d.PrecioPresentacion))
			continue
		}
		lineas = append(lineas, ventaLineasEntregadas(producto, d, entregada, factor)...)
	}
	if len(lineas) == 0 {
		return nil, nil, errores.Invalido("No queda nada por entregar en este pedido. Si el cliente no recibió nada, márcalo como \"No entregado\".")
	}
	return lineas, cambios, nil
}

// ventaFactorDe es cuántas unidades base trae una presentación de esa línea.
func ventaFactorDe(producto *ventaProducto, d models.PedidoDetalle) net.Decimal {
	if producto != nil && d.PresentacionId != nil {
		if p := producto.presentacion(*d.PresentacionId); p != nil && p.Factor.Signo() > 0 {
			return p.Factor
		}
	}
	if d.CantidadPresentacion.Signo() > 0 {
		return compraDividir(d.Cantidad, d.CantidadPresentacion)
	}
	return net.DeEntero(1)
}

func ventaCopiarLinea(d models.PedidoDetalle, presentacionID *int64, cantidadPresentacion, cantidad, precioPresentacion net.Decimal) models.PedidoDetalle {
	return models.PedidoDetalle{ProductoId: d.ProductoId, PresentacionId: presentacionID,
		CantidadPresentacion: cantidadPresentacion, Cantidad: cantidad, PrecioPresentacion: precioPresentacion,
		PrecioUnitario: d.PrecioUnitario, AfectoIgv: d.AfectoIgv}
}

// ventaLineasEntregadas parte una entrega parcial en cajas enteras y unidades sueltas (113 unidades de una caja
// de 12 son 9 cajas y 5 sueltas), para que cada línea sea un número exacto de su presentación.
func ventaLineasEntregadas(producto *ventaProducto, d models.PedidoDetalle, entregada, factor net.Decimal) []models.PedidoDetalle {
	if d.PresentacionId != nil && factor.Cmp(ventaUno.Decimal) > 0 && producto != nil {
		cajas := net.DeEntero(inventarioPiso(InventarioDividir(entregada, factor).Mas(net.D("0.000001"))))
		sueltas := entregada.Menos(cajas.Por(factor)).Redondear(4)
		var unidad *models.ProductoPresentacion
		for i := range producto.Presentaciones {
			p := &producto.Presentaciones[i]
			if p.Factor.Equal(ventaUno.Decimal) && p.Activo {
				unidad = p
				break
			}
		}
		if unidad != nil {
			var partes []models.PedidoDetalle
			if cajas.Signo() > 0 {
				partes = append(partes, ventaCopiarLinea(d, d.PresentacionId, cajas, cajas.Por(factor), d.PrecioPresentacion))
			}
			if sueltas.Signo() > 0 {
				partes = append(partes, ventaCopiarLinea(d, &unidad.ID, sueltas, sueltas, d.PrecioUnitario))
			}
			return partes
		}
	}
	return []models.PedidoDetalle{ventaCopiarLinea(d, d.PresentacionId, InventarioDividir(entregada, factor).Redondear(4), entregada, d.PrecioPresentacion)}
}

func MarcarNoEntregado(ctx context.Context, id int64, d NoEntregadoDatos) (PedidoRespuesta, error) {
	if err := d.validar(); err != nil {
		return PedidoRespuesta{}, err
	}
	v, err := ventaCargarPedido(ctx, id)
	if err != nil {
		return PedidoRespuesta{}, err
	}
	if v.Pedido.Estado == PedidoAnulado {
		return PedidoRespuesta{}, errores.Invalido("Este pedido está anulado.")
	}
	if v.Vigente != nil {
		return PedidoRespuesta{}, errores.Invalido("Este pedido ya se convirtió en la venta %s: no se puede marcar como no entregado.", v.Vigente.Numero)
	}
	motivos, err := ventaExigirMotivos(ctx, []int64{d.MotivoID})
	if err != nil {
		return PedidoRespuesta{}, err
	}
	if err := db.Transaction(ctx, func(ctx context.Context) error {
		return ventaRegistrarNoEntregado(ctx, v, motivos[d.MotivoID], d.Observacion, ventaActor(ctx))
	}); err != nil {
		return PedidoRespuesta{}, err
	}
	respuesta, err := Pedido(ctx, id)
	if err != nil {
		return respuesta, err
	}
	tiemporeal.Avisar("pedidos", "noEntregado", respuesta)
	return respuesta, nil
}

func DeshacerNoEntregado(ctx context.Context, id int64) (PedidoRespuesta, error) {
	if _, err := ventaCargarPedido(ctx, id); err != nil {
		return PedidoRespuesta{}, err
	}
	if err := ventaDeshacerNoEntregado(ctx, id); err != nil {
		return PedidoRespuesta{}, err
	}
	respuesta, err := Pedido(ctx, id)
	if err != nil {
		return respuesta, err
	}
	tiemporeal.Avisar("pedidos", "noEntregadoQuitado", respuesta)
	return respuesta, nil
}

func AnularPedido(ctx context.Context, id int64) error {
	v, err := ventaCargarPedido(ctx, id)
	if err != nil {
		return err
	}
	pedido := v.Pedido
	if pedido.Estado != PedidoPendiente {
		return errores.Invalido("Solo se puede anular un pedido Pendiente. Uno confirmado ya generó su venta: anula esa.")
	}
	err = db.Transaction(ctx, func(ctx context.Context) error {
		pedido.Estado = PedidoAnulado
		if err := model.Save(ctx, &pedido); err != nil {
			return err
		}
		// Un "no entregado" pendiente de un pedido que ya no existe no se puede seguir esperando en el camión.
		return ventaAnularNovedades(ctx, "PedidoId = ?", id)
	})
	if err != nil {
		return err
	}
	if anulado, err := ventaPedidoRespuesta(ctx, id, false); err == nil {
		tiemporeal.Avisar("pedidos", "anulado", anulado)
	}
	return nil
}
