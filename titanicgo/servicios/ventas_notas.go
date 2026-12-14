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

func NotasVenta(ctx context.Context, estado string) ([]NotaVentaRespuesta, error) {
	alcance, err := ventaAlcanceDe(ctx, "fact.notaventa")
	if err != nil {
		return nil, err
	}
	filtro, args := alcance.filtro("n", "cl")
	if estado != "" {
		filtro += " and n.Estado = ?"
		args = append(args, estado)
	}
	return ventaNotas(ctx, filtro+" order by n.Fecha desc, n.Id desc limit 300", args, true)
}

func NotaVenta(ctx context.Context, id int64) (NotaVentaRespuesta, error) {
	return ventaNotaRespuesta(ctx, id, true)
}

// ------------------------------------------------------------------ Cobros

// ventaPuedeCobrar es ValidarPuedeCobrarAsync: que el cobro tenga a dónde entrar, antes de tocar la base. El
// efectivo exige caja asignada a quien cobra; Yape, Plin o transferencia, que su método apunte a una cuenta y
// traiga un número de operación que no se haya cobrado ya. Devuelve ese número limpio (nil en efectivo).
func ventaPuedeCobrar(ctx context.Context, p PagoVentaDatos, cobradorID *int64, pagoID *int64) (*string, error) {
	metodo, err := FinanzasMetodoPago(ctx, p.MetodoPagoID)
	if err != nil {
		return nil, err
	}
	if metodo.Tipo != MetodoEfectivo {
		if metodo.CuentaFinancieraID == nil {
			return nil, errores.Invalido("El método %s no tiene una cuenta asignada: elígela en Finanzas > Métodos de pago.", metodo.Nombre)
		}
		numero := ""
		if p.NumeroOperacion != nil {
			numero = strings.TrimSpace(*p.NumeroOperacion)
		}
		if numero == "" {
			return nil, errores.Invalido("Pon el número de operación del pago por %s: con él se comprueba en el banco que la plata llegó.", metodo.Nombre)
		}
		if err := ventaExigirNumeroLibre(ctx, *metodo.CuentaFinancieraID, numero, pagoID); err != nil {
			return nil, err
		}
		return &numero, nil
	}
	if cobradorID == nil {
		return nil, nil
	}
	caja, err := CuentaCajaDeUsuario(ctx, *cobradorID)
	if err != nil {
		return nil, err
	}
	if caja == nil {
		return nil, errores.Invalido("No tienes una caja asignada: no puedes cobrar en efectivo. Pídele a un administrador que te cree una en Finanzas > Cajas.")
	}
	return nil, nil
}

// ventaExigirNumeroLibre: un mismo Yape o transferencia no se cobra dos veces en la misma cuenta. Solo cuenta
// lo vigente: si la venta se anuló y se rehízo, el mismo número vuelve a registrarse en la nueva.
func ventaExigirNumeroLibre(ctx context.Context, cuentaID int64, numero string, excluir *int64) error {
	args := []any{numero, models.NotaVentaAnulada, cuentaID}
	donde := ""
	if excluir != nil {
		donde = " and p.Id <> ?"
		args = append(args, *excluir)
	}
	repetidos, err := db.Select[string](ctx, `select n.Numero from PagoVenta p join NotasVenta n on n.Id = p.NotaVentaId
		join MetodosPago m on m.Id = p.MetodoPagoId where p.NumeroOperacion = ? and p.Anulado = 0 and n.Estado <> ?
		and m.CuentaFinancieraId = ?`+donde+" limit 1", args...)
	if err != nil {
		return err
	}
	if len(repetidos) > 0 {
		return errores.Invalido("La operación %s ya está cobrada en la %s: un mismo Yape o transferencia no se registra dos veces.", numero, repetidos[0])
	}
	return nil
}

// ventaPostearCobro: el cobro entra en tiempo real, el efectivo a la caja de quien lo cobró y lo digital a la
// cuenta de su método. Guarda en el pago el movimiento que posteó.
func ventaPostearCobro(ctx context.Context, pago *models.PagoVenta, actor *int64) error {
	metodo, err := FinanzasMetodoPago(ctx, pago.MetodoPagoId)
	if err != nil {
		return err
	}
	var cuentaID int64
	if metodo.Tipo == MetodoEfectivo {
		if pago.UsuarioId == nil {
			return nil
		}
		caja, err := CuentaExigirCajaUsuario(ctx, *pago.UsuarioId)
		if err != nil {
			return err
		}
		cuentaID = caja.ID
	} else {
		if metodo.CuentaFinancieraID == nil {
			return nil
		}
		cuentaID = *metodo.CuentaFinancieraID
	}
	origen, fecha := pago.ID, pago.Fecha
	movimiento, err := CuentaPostear(ctx, CuentaAsiento{CuentaID: cuentaID, Tipo: CuentaIngreso, Monto: pago.Monto,
		DocumentoOrigen: CuentaOrigenPagoVenta, OrigenID: &origen, UsuarioID: actor, Fecha: &fecha})
	if err != nil {
		return err
	}
	pago.MovimientoCuentaId = &movimiento.ID
	return model.Save(ctx, pago)
}

// ventaReversarCobro reversa el ingreso que el cobro posteó, si lo tenía. No guarda el pago.
func ventaReversarCobro(ctx context.Context, pago *models.PagoVenta, actor *int64) error {
	if pago.MovimientoCuentaId == nil {
		return nil
	}
	if _, err := CuentaReversar(ctx, *pago.MovimientoCuentaId, actor); err != nil {
		return err
	}
	pago.MovimientoCuentaId = nil
	return nil
}

// ventaLiberarDescuento: un cobro rechazado se le iba a descontar a quien lo cobró; si ya se le descontó en una
// planilla pagada no se puede deshacer aquí.
func ventaLiberarDescuento(ctx context.Context, pagoID int64) error {
	descuentos, err := db.Select[models.DescuentoFaltante](ctx,
		"select * from DescuentosFaltante where PagoVentaId = ? and Estado <> ? limit 1", pagoID, ventaDescuentoAnulado)
	if err != nil || len(descuentos) == 0 {
		return err
	}
	d := descuentos[0]
	if d.MontoAplicado.Signo() > 0 {
		nombres, err := db.Select[string](ctx, "select Nombre from Usuarios where Id = ?", d.UsuarioId)
		if err != nil {
			return err
		}
		nombre := "quien lo cobró"
		if len(nombres) > 0 {
			nombre = nombres[0]
		}
		return errores.Invalido("Ese cobro se rechazó y ya se le descontó a %s en una planilla pagada: anula primero esa planilla.", nombre)
	}
	d.Estado = ventaDescuentoAnulado
	return model.Save(ctx, &d)
}

// ------------------------------------------------------------------ Crear

// ventaNuevaNota son los datos de CrearNotaVentaInternaAsync: una venta directa o la que nace de un pedido.
type ventaNuevaNota struct {
	clienteID       int64
	almacenID       int64
	pedidoID        *int64
	formaPago       *string
	pagos           []PagoVentaDatos
	observacion     *string
	lineas          []models.PedidoDetalle
	recojos         []RecojoDatos
	soloComprobante bool
}

// CrearNotaVenta registra una venta directa (CrearNotaVentaAsync). soloComprobante marca la que nace solo para
// emitir un comprobante: no sale en el listado de notas.
func CrearNotaVenta(ctx context.Context, d NotaVentaDatos, soloComprobante bool) (NotaVentaRespuesta, error) {
	if err := d.validar(); err != nil {
		return NotaVentaRespuesta{}, err
	}
	if err := ventaExigirClienteDeMiRuta(ctx, d.ClienteID, "fact.notaventa"); err != nil {
		return NotaVentaRespuesta{}, err
	}
	lineas, err := ventaResolverLineas(ctx, map[int64]*ventaProducto{}, d.Detalle, 0)
	if err != nil {
		return NotaVentaRespuesta{}, err
	}
	return ventaCrearNotaInterna(ctx, ventaNuevaNota{clienteID: d.ClienteID, almacenID: d.AlmacenID,
		formaPago: d.FormaPago, pagos: d.Pagos, observacion: d.Observacion, lineas: lineas, recojos: d.Recojos,
		soloComprobante: soloComprobante})
}

// ventaCrearNotaInterna guarda la nota (cabecera, líneas, pagos y recojos) y de inmediato descuenta el stock
// contra ella. Si el descuento falla, la nota queda guardada pero Anulada y el error llega tal cual.
func ventaCrearNotaInterna(ctx context.Context, n ventaNuevaNota) (NotaVentaRespuesta, error) {
	if err := ventaAlmacenActivo(ctx, n.almacenID); err != nil {
		return NotaVentaRespuesta{}, err
	}
	usuarioID := ventaActor(ctx)
	recojos, err := ventaResolverRecojos(ctx, map[int64]*ventaProducto{}, n.recojos, usuarioID)
	if err != nil {
		return NotaVentaRespuesta{}, err
	}
	motivoIDs := make([]int64, len(recojos))
	for i, r := range recojos {
		motivoIDs[i] = r.MotivoId
	}
	if _, err := ventaExigirMotivos(ctx, motivoIDs); err != nil {
		return NotaVentaRespuesta{}, err
	}

	forma := models.PagoContado
	if n.formaPago != nil && strings.TrimSpace(*n.formaPago) != "" {
		forma = *n.formaPago
	}
	totalLineas, totalRecojos, cobrado := ventaCero(), ventaCero(), ventaCero()
	for _, l := range n.lineas {
		totalLineas = totalLineas.Mas(l.CantidadPresentacion.Por(l.PrecioPresentacion))
	}
	for _, r := range recojos {
		totalRecojos = totalRecojos.Mas(r.Importe)
	}
	for _, p := range n.pagos {
		cobrado = cobrado.Mas(p.Monto)
	}
	totalLineas, totalRecojos, cobrado = totalLineas.Redondear(2), totalRecojos.Redondear(2), cobrado.Redondear(2)
	if totalRecojos.Cmp(totalLineas.Decimal) > 0 {
		return NotaVentaRespuesta{}, errores.Invalido("Lo recogido (S/ %s) supera el total de la venta (S/ %s).", ventaN2(totalRecojos), ventaN2(totalLineas))
	}
	total := totalLineas.Menos(totalRecojos)

	// Al contado el dinero entra ahora: una venta "cobrada" que nadie pagó no aparecería ni en cuentas por cobrar.
	if forma == models.PagoContado && !cobrado.Equal(total.Decimal) {
		if cobrado.Cmp(total.Decimal) < 0 {
			return NotaVentaRespuesta{}, errores.Invalido("Una venta al contado se cobra completa: faltan S/ %s por registrar.", ventaN2(total.Menos(cobrado)))
		}
		return NotaVentaRespuesta{}, errores.Invalido("Los pagos (S/ %s) superan el total de la venta (S/ %s).", ventaN2(cobrado), ventaN2(total))
	}
	if forma == models.PagoCredito && cobrado.Cmp(total.Decimal) > 0 {
		return NotaVentaRespuesta{}, errores.Invalido("El adelanto (S/ %s) supera el total de la venta (S/ %s).", ventaN2(cobrado), ventaN2(total))
	}

	numeros := make([]*string, len(n.pagos))
	for i, p := range n.pagos {
		if numeros[i], err = ventaPuedeCobrar(ctx, p, usuarioID, nil); err != nil {
			return NotaVentaRespuesta{}, err
		}
	}
	vistos := map[string]bool{}
	for _, numero := range numeros {
		if numero == nil {
			continue
		}
		if vistos[*numero] {
			return NotaVentaRespuesta{}, errores.Invalido("La operación %s está en dos pagos: cada Yape o transferencia tiene su propio número.", *numero)
		}
		vistos[*numero] = true
	}

	ahora := net.Ahora()
	nota := models.NotaVenta{ClienteId: n.clienteID, PedidoId: n.pedidoID, AlmacenId: n.almacenID, Fecha: ahora,
		Estado: models.NotaVentaConfirmada, FormaPago: forma, Observacion: limpiar(n.observacion),
		SoloComprobante: n.soloComprobante, UsuarioId: usuarioID, FechaCreacion: ahora}
	var detalle []models.NotaVentaDetalle
	var pagos []models.PagoVenta
	err = db.Transaction(ctx, func(ctx context.Context) error {
		var err error
		if nota.Numero, err = ventaSiguienteNumero(ctx, "NotasVenta", "NV"); err != nil {
			return err
		}
		if err := model.Create(ctx, &nota); err != nil {
			return err
		}
		for _, l := range n.lineas {
			linea := models.NotaVentaDetalle{NotaVentaId: nota.ID, ProductoId: l.ProductoId, PresentacionId: l.PresentacionId,
				CantidadPresentacion: l.CantidadPresentacion, Cantidad: l.Cantidad, PrecioPresentacion: l.PrecioPresentacion,
				PrecioUnitario: l.PrecioUnitario, AfectoIgv: l.AfectoIgv}
			if err := model.Create(ctx, &linea); err != nil {
				return err
			}
			detalle = append(detalle, linea)
		}
		for i, p := range n.pagos {
			pago := models.PagoVenta{NotaVentaId: nota.ID, MetodoPagoId: p.MetodoPagoID, Monto: p.Monto, Fecha: ahora,
				UsuarioId: usuarioID, NumeroOperacion: numeros[i]}
			if numeros[i] != nil {
				pendiente := CobroVerificacionPendiente
				pago.EstadoVerificacion = &pendiente
			}
			if err := model.Create(ctx, &pago); err != nil {
				return err
			}
			pagos = append(pagos, pago)
		}
		for _, r := range recojos {
			r.NotaVentaId, r.Fecha = nota.ID, ahora
			if err := model.Create(ctx, &r); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return NotaVentaRespuesta{}, err
	}

	// Los recojos no mueven stock aquí: quedan pendientes hasta que el encargado los verifique. Con el stock ya
	// descontado (la venta de verdad nació) se postean los cobros.
	err = db.Transaction(ctx, func(ctx context.Context) error {
		documento, err := InventarioSalidaVenta(ctx, nota, detalle, usuarioID)
		if err != nil {
			return err
		}
		nota.DocumentoInventarioId = &documento.ID
		if err := model.Save(ctx, &nota); err != nil {
			return err
		}
		for i := range pagos {
			if err := ventaPostearCobro(ctx, &pagos[i], usuarioID); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return NotaVentaRespuesta{}, ventaAnularPorFallo(ctx, nota.ID, err)
	}

	creada, err := NotaVenta(ctx, nota.ID)
	if err != nil {
		return creada, err
	}
	tiemporeal.Avisar("notasventa", "creado", creada)
	return creada, nil
}

// ventaAnularPorFallo deja la nota Anulada (sin documento de inventario) cuando su salida de stock no se pudo
// hacer, y devuelve el error original.
func ventaAnularPorFallo(ctx context.Context, id int64, causa error) error {
	notas, err := db.Select[models.NotaVenta](ctx, "select * from NotasVenta where Id = ?", id)
	if err != nil || len(notas) == 0 {
		return causa
	}
	nota := notas[0]
	nota.Estado, nota.DocumentoInventarioId = models.NotaVentaAnulada, nil
	_ = model.Save(ctx, &nota)
	return causa
}

// ------------------------------------------------------------------ Editar

// EditarNotaVenta corrige una venta confirmada. El stock que había salido se devuelve (como una anulación) y
// se vuelve a descontar con las cantidades corregidas. Lo que se le quita a la venta no se borra: se registra
// como devolución, y la venta solo baja cuando esa devolución se aprueba.
func EditarNotaVenta(ctx context.Context, id int64, d NotaVentaDatos) (NotaVentaRespuesta, error) {
	if err := d.validar(); err != nil {
		return NotaVentaRespuesta{}, err
	}
	v, err := ventaCargarNotaAcotada(ctx, id)
	if err != nil {
		return NotaVentaRespuesta{}, err
	}
	nota := v.Nota
	if nota.Estado == models.NotaVentaAnulada {
		return NotaVentaRespuesta{}, errores.Invalido("Esta nota de venta está anulada: no se puede editar.")
	}
	if err := ventaAlmacenActivo(ctx, d.AlmacenID); err != nil {
		return NotaVentaRespuesta{}, err
	}

	detalle := append([]LineaVentaDatos(nil), d.Detalle...)
	devueltas, detalle := ventaRecortes(v.Detalle, detalle)
	lineas, err := ventaResolverLineas(ctx, map[int64]*ventaProducto{}, detalle, 0)
	if err != nil {
		return NotaVentaRespuesta{}, err
	}
	nuevoTotal := ventaCero()
	for _, l := range lineas {
		if !l.Anulado {
			nuevoTotal = nuevoTotal.Mas(l.CantidadPresentacion.Por(l.PrecioPresentacion))
		}
	}
	nuevoTotal = nuevoTotal.Redondear(2)
	pagado := v.Pagado()
	if nuevoTotal.Cmp(pagado.Menos(net.D("0.001")).Decimal) < 0 {
		return NotaVentaRespuesta{}, errores.Invalido("El nuevo total (S/ %s) queda por debajo de lo ya cobrado (S/ %s). Anula o corrige el pago primero.",
			nuevoTotal.String(), pagado.String())
	}
	if nota.ClienteId != d.ClienteID {
		if err := ventaExigirClienteDeMiRuta(ctx, d.ClienteID, "fact.notaventa"); err != nil {
			return NotaVentaRespuesta{}, err
		}
	}

	usuarioID := ventaActor(ctx)
	// La devolución se registra antes de tocar nada: si pide más de lo que queda, la edición entera se corta.
	if len(devueltas) > 0 {
		if VentaCrearDevolucion == nil {
			return NotaVentaRespuesta{}, errores.Invalido("Quitar mercadería de una venta se registra como devolución, y las devoluciones todavía no están disponibles.")
		}
		if err := VentaCrearDevolucion(ctx, id, "Quitado al editar la venta", devueltas, usuarioID); err != nil {
			return NotaVentaRespuesta{}, err
		}
	}

	err = db.Transaction(ctx, func(ctx context.Context) error {
		if nota.DocumentoInventarioId != nil {
			if _, err := InventarioAnularDocumento(ctx, *nota.DocumentoInventarioId, usuarioID); err != nil {
				return err
			}
		}
		nota.ClienteId, nota.AlmacenId, nota.Observacion = d.ClienteID, d.AlmacenID, limpiar(d.Observacion)
		if err := model.Save(ctx, &nota); err != nil {
			return err
		}
		return ventaReemplazarDetalleNota(ctx, v.Detalle, lineas, id)
	})
	if err != nil {
		return NotaVentaRespuesta{}, err
	}

	err = db.Transaction(ctx, func(ctx context.Context) error {
		actual, err := VentaCargarNota(ctx, id)
		if err != nil {
			return err
		}
		documento, err := InventarioSalidaVenta(ctx, actual.Nota, actual.Detalle, usuarioID)
		if err != nil {
			return err
		}
		actual.Nota.DocumentoInventarioId = &documento.ID
		return model.Save(ctx, &actual.Nota)
	})
	if err != nil {
		// Igual que al crearla: si el nuevo descuento no se puede hacer, la nota no queda a medias — se anula.
		return NotaVentaRespuesta{}, ventaAnularPorFallo(ctx, id, err)
	}

	resultado, err := NotaVenta(ctx, id)
	if err != nil {
		return resultado, err
	}
	tiemporeal.Avisar("notasventa", "actualizada", resultado)
	return resultado, nil
}

// ventaRecortes es lo que la edición quiere quitarle a la venta: bajas de cantidad y líneas que dejan de venir.
// Se devuelven como líneas de devolución y el detalle queda como estaba en esas líneas (la venta guarda lo que
// el cliente se llevó hasta que alguien apruebe la devolución).
func ventaRecortes(actuales []models.NotaVentaDetalle, detalle []LineaVentaDatos) ([]VentaLineaDevolucion, []LineaVentaDatos) {
	previas := map[int64]models.NotaVentaDetalle{}
	for _, d := range actuales {
		if !d.Anulado {
			previas[d.ID] = d
		}
	}
	var recortes []VentaLineaDevolucion
	enviadas := map[int64]bool{}
	for i := range detalle {
		linea := &detalle[i]
		if linea.ID == nil {
			continue
		}
		enviadas[*linea.ID] = true
		antes, ok := previas[*linea.ID]
		if !ok {
			continue
		}
		pedida := linea.Cantidad
		if linea.Anulado {
			pedida = ventaCero()
		}
		recorte := antes.CantidadPresentacion.Menos(pedida)
		if recorte.Cmp(net.D("0.0001").Decimal) <= 0 {
			continue
		}
		recortes = append(recortes, VentaLineaDevolucion{NotaVentaDetalleID: antes.ID, Cantidad: recorte, ReingresaStock: true})
		linea.Cantidad, linea.Anulado = antes.CantidadPresentacion, false
	}
	// Quitar la fila entera es lo mismo que bajarla a cero: el formulario simplemente deja de mandarla.
	for _, antes := range actuales {
		if antes.Anulado || enviadas[antes.ID] {
			continue
		}
		recortes = append(recortes, VentaLineaDevolucion{NotaVentaDetalleID: antes.ID, Cantidad: antes.CantidadPresentacion, ReingresaStock: true})
		id := antes.ID
		detalle = append(detalle, LineaVentaDatos{ID: &id, ProductoID: antes.ProductoId, PresentacionID: antes.PresentacionId,
			Cantidad: antes.CantidadPresentacion, PrecioUnitario: antes.PrecioPresentacion})
	}
	return recortes, detalle
}

// ventaReemplazarDetalleNota es ReemplazarDetalleNotaVentaAsync: como en el pedido, la línea existente cambia
// producto, presentación, cantidades, precio por unidad y anulación; la que ya no viene queda anulada.
func ventaReemplazarDetalleNota(ctx context.Context, actuales []models.NotaVentaDetalle, lineas []models.PedidoDetalle, notaID int64) error {
	porID := map[int64]*models.NotaVentaDetalle{}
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
		nueva := models.NotaVentaDetalle{NotaVentaId: notaID, ProductoId: l.ProductoId, PresentacionId: l.PresentacionId,
			CantidadPresentacion: l.CantidadPresentacion, Cantidad: l.Cantidad, PrecioUnitario: l.PrecioUnitario,
			PrecioPresentacion: l.PrecioPresentacion, AfectoIgv: l.AfectoIgv, Anulado: l.Anulado}
		if err := model.Create(ctx, &nueva); err != nil {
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

// ------------------------------------------------------------------ Anular

func AnularNotaVenta(ctx context.Context, id int64) error {
	v, err := ventaCargarNotaAcotada(ctx, id)
	if err != nil {
		return err
	}
	nota := v.Nota
	if nota.Estado == models.NotaVentaAnulada {
		return errores.Invalido("Esta nota de venta ya está anulada.")
	}
	usuarioID := ventaActor(ctx)
	var reabierto *int64
	err = db.Transaction(ctx, func(ctx context.Context) error {
		// Un cobro rechazado se le iba a descontar a quien lo cobró: sin venta ya no debe nada.
		for _, p := range v.Pagos {
			if !p.Anulado && p.EstadoVerificacion != nil && *p.EstadoVerificacion == CobroVerificacionRechazado {
				if err := ventaLiberarDescuento(ctx, p.ID); err != nil {
					return err
				}
			}
		}
		// Si el descuento de stock nunca llegó a completarse, no hay nada que revertir.
		if nota.DocumentoInventarioId != nil {
			if _, err := InventarioAnularDocumento(ctx, *nota.DocumentoInventarioId, usuarioID); err != nil {
				return err
			}
		}
		// Los recojos verificados entraron como su propio documento y se revierten aparte; los pendientes no
		// tocaron stock y solo se cierran.
		for i := range v.Recojos {
			r := &v.Recojos[i]
			if r.Estado == models.RecojoAnulado {
				continue
			}
			if r.Estado == models.RecojoVerificado && r.DocumentoInventarioId != nil {
				if _, err := InventarioAnularDocumento(ctx, *r.DocumentoInventarioId, usuarioID); err != nil {
					return err
				}
			}
			r.Estado = models.RecojoAnulado
			if err := model.Save(ctx, r); err != nil {
				return err
			}
		}
		// Los cobros que habían entrado a una cuenta se reversan: la venta se está deshaciendo.
		for i := range v.Pagos {
			p := &v.Pagos[i]
			if p.Anulado || p.MovimientoCuentaId == nil {
				continue
			}
			if err := ventaReversarCobro(ctx, p, usuarioID); err != nil {
				return err
			}
			if err := model.Save(ctx, p); err != nil {
				return err
			}
		}
		nota.Estado = models.NotaVentaAnulada
		if err := model.Save(ctx, &nota); err != nil {
			return err
		}
		// Lo que esa venta dejó sin entregar ya no cuenta: al rehacerla nacerán las novedades nuevas.
		if err := ventaAnularNovedades(ctx, "NotaVentaId = ?", id); err != nil {
			return err
		}
		// El pedido del que salió vuelve a quedar disponible para convertirse.
		if nota.PedidoId != nil {
			pedidos, err := db.Select[models.Pedido](ctx, "select * from Pedidos where Id = ?", *nota.PedidoId)
			if err != nil {
				return err
			}
			if len(pedidos) > 0 && pedidos[0].Estado == PedidoConfirmado {
				pedido := pedidos[0]
				pedido.Estado = PedidoPendiente
				if err := model.Save(ctx, &pedido); err != nil {
					return err
				}
				reabierto = &pedido.ID
			}
		}
		return nil
	})
	if err != nil {
		return err
	}
	if reabierto != nil {
		if lista, err := ventaPedidos(ctx, "p.Id = ?", []any{*reabierto}, false); err == nil && len(lista) > 0 {
			tiemporeal.Avisar("pedidos", "reabierto", lista[0])
		}
	}
	if anulada, err := VentaNotaRespuesta(ctx, id, false); err == nil {
		tiemporeal.Avisar("notasventa", "anulada", anulada)
	}
	return nil
}

// ------------------------------------------------------------------ Recojos

func RecojosPendientes(ctx context.Context) ([]RecojoPendienteRespuesta, error) {
	filas, err := db.Select[RecojoPendienteRespuesta](ctx, `select r.Id, r.Fecha, r.NotaVentaId,
		coalesce(n.Numero, '') as NotaVenta, coalesce(cl.Nombre, '') as Cliente, r.ProductoId,
		coalesce(pr.Nombre, '') as Producto, ps.Nombre as Presentacion, coalesce(um.Codigo, '') as UnidadBase,
		r.CantidadPresentacion, coalesce(mo.Nombre, '') as Motivo, r.Observacion, u.Nombre as Usuario, r.Importe
		from RecojosVenta r left join NotasVenta n on n.Id = r.NotaVentaId left join Clientes cl on cl.Id = n.ClienteId
		left join Productos pr on pr.Id = r.ProductoId left join UnidadesMedida um on um.Id = pr.UnidadBaseId
		left join ProductoPresentaciones ps on ps.Id = r.PresentacionId left join MotivosNovedad mo on mo.Id = r.MotivoId
		left join Usuarios u on u.Id = r.UsuarioId where r.Estado = ? order by r.Fecha`, models.RecojoPendiente)
	return ventaVacio(filas), err
}

// VerificarRecojo: el encargado cuenta lo que volvió y dice a qué almacén entra; recién aquí el recojo suma stock.
func VerificarRecojo(ctx context.Context, recojoID int64, d VerificarRecojoDatos) (NotaVentaRespuesta, error) {
	if err := errores.Validar(errores.Si(d.AlmacenID <= 0, "Elige a qué almacén entra lo recogido")); err != nil {
		return NotaVentaRespuesta{}, err
	}
	recojos, err := db.Select[models.RecojoVenta](ctx, "select * from RecojosVenta where Id = ?", recojoID)
	if err != nil {
		return NotaVentaRespuesta{}, err
	}
	if len(recojos) == 0 {
		return NotaVentaRespuesta{}, errores.NoEncontrado("No existe el recojo %d", recojoID)
	}
	recojo := recojos[0]
	switch recojo.Estado {
	case models.RecojoPendiente:
	case models.RecojoAnulado:
		return NotaVentaRespuesta{}, errores.Invalido("Este recojo está anulado: ya no se verifica.")
	default:
		return NotaVentaRespuesta{}, errores.Invalido("Este recojo ya se verificó.")
	}
	usuarioID := ventaActor(ctx)
	err = db.Transaction(ctx, func(ctx context.Context) error {
		numero, err := db.Select[string](ctx, "select Numero from NotasVenta where Id = ?", recojo.NotaVentaId)
		if err != nil {
			return err
		}
		numeroNota := ""
		if len(numero) > 0 {
			numeroNota = numero[0]
		}
		almacenID := d.AlmacenID
		recojo.AlmacenId = &almacenID
		documento, err := InventarioRecojo(ctx, recojo, numeroNota, usuarioID)
		if err != nil {
			return err
		}
		ahora := net.Ahora()
		recojo.DocumentoInventarioId, recojo.Estado = &documento.ID, models.RecojoVerificado
		recojo.VerificadoPorId, recojo.VerificadoEn = usuarioID, &ahora
		return model.Save(ctx, &recojo)
	})
	if err != nil {
		return NotaVentaRespuesta{}, err
	}
	respuesta, err := ventaNotaRespuesta(ctx, recojo.NotaVentaId, false)
	if err != nil {
		return respuesta, err
	}
	tiemporeal.Avisar("notasventa", "actualizada", respuesta)
	return respuesta, nil
}

// ------------------------------------------------------------------ Pagos

// ventaTotalBruto es la cuenta con la que .NET valida un abono: todas las líneas de la nota, a centavos.
func ventaTotalBruto(v VentaNota) net.Decimal {
	total := ventaCero()
	for _, d := range v.Detalle {
		total = total.Mas(d.CantidadPresentacion.Por(d.PrecioPresentacion))
	}
	return total.Redondear(2)
}

// RegistrarPagoVenta suma un abono a la nota; no se acepta si ya está saldada o si pasa el saldo pendiente.
func RegistrarPagoVenta(ctx context.Context, id int64, d PagoVentaDatos) (NotaVentaRespuesta, error) {
	if err := errores.Validar(d.problemas()...); err != nil {
		return NotaVentaRespuesta{}, err
	}
	v, err := ventaCargarNotaAcotada(ctx, id)
	if err != nil {
		return NotaVentaRespuesta{}, err
	}
	if v.Nota.Estado == models.NotaVentaAnulada {
		return NotaVentaRespuesta{}, errores.Invalido("Esta nota de venta está anulada: no se le pueden registrar pagos.")
	}
	saldo := ventaTotalBruto(v).Menos(v.Pagado())
	if saldo.Signo() <= 0 {
		return NotaVentaRespuesta{}, errores.Invalido("Esta nota de venta ya está pagada por completo.")
	}
	if d.Monto.Cmp(saldo.Decimal) > 0 {
		return NotaVentaRespuesta{}, errores.Invalido("El abono (S/ %s) supera el saldo pendiente (S/ %s).", d.Monto.String(), saldo.String())
	}
	usuarioID := ventaActor(ctx)
	numero, err := ventaPuedeCobrar(ctx, d, usuarioID, nil)
	if err != nil {
		return NotaVentaRespuesta{}, err
	}
	err = db.Transaction(ctx, func(ctx context.Context) error {
		pago := models.PagoVenta{NotaVentaId: id, MetodoPagoId: d.MetodoPagoID, Monto: d.Monto, Fecha: net.Ahora(),
			UsuarioId: usuarioID, NumeroOperacion: numero}
		if numero != nil {
			pendiente := CobroVerificacionPendiente
			pago.EstadoVerificacion = &pendiente
		}
		if err := model.Create(ctx, &pago); err != nil {
			return err
		}
		return ventaPostearCobro(ctx, &pago, usuarioID)
	})
	if err != nil {
		return NotaVentaRespuesta{}, err
	}
	return ventaAvisarPago(ctx, id)
}

func ventaAvisarPago(ctx context.Context, id int64) (NotaVentaRespuesta, error) {
	actualizada, err := NotaVenta(ctx, id)
	if err != nil {
		return actualizada, err
	}
	tiemporeal.Avisar("notasventa", "pago", actualizada)
	return actualizada, nil
}

func ventaPagoDe(v VentaNota, pagoID int64) *models.PagoVenta {
	for i := range v.Pagos {
		if v.Pagos[i].ID == pagoID {
			return &v.Pagos[i]
		}
	}
	return nil
}

func EditarPagoVenta(ctx context.Context, id, pagoID int64, d PagoVentaDatos) (NotaVentaRespuesta, error) {
	if err := errores.Validar(d.problemas()...); err != nil {
		return NotaVentaRespuesta{}, err
	}
	v, err := ventaCargarNotaAcotada(ctx, id)
	if err != nil {
		return NotaVentaRespuesta{}, err
	}
	if v.Nota.Estado == models.NotaVentaAnulada {
		return NotaVentaRespuesta{}, errores.Invalido("Esta nota de venta está anulada: no se le pueden editar pagos.")
	}
	pago := ventaPagoDe(v, pagoID)
	if pago == nil {
		return NotaVentaRespuesta{}, errores.NoEncontrado("Esta nota de venta no tiene el pago %d", pagoID)
	}
	if pago.Anulado {
		return NotaVentaRespuesta{}, errores.Invalido("Este pago está anulado: no se puede editar.")
	}
	if pago.EstadoVerificacion != nil && *pago.EstadoVerificacion == CobroVerificacionRechazado {
		return NotaVentaRespuesta{}, errores.Invalido("Este cobro se rechazó al buscarlo en el banco: no se puede editar. Si el cliente no pagó, anúlalo.")
	}
	total := ventaTotalBruto(v)
	pagadoSinEste := ventaCero()
	for _, p := range v.Pagos {
		if p.ID != pagoID && !p.Anulado {
			pagadoSinEste = pagadoSinEste.Mas(p.Monto)
		}
	}
	pagadoSinEste = pagadoSinEste.Redondear(2)
	if pagadoSinEste.Mas(d.Monto).Cmp(total.Mas(net.D("0.001")).Decimal) > 0 {
		return NotaVentaRespuesta{}, errores.Invalido("Ese cambio deja lo pagado en S/ %s, más que el total de la venta (S/ %s).",
			pagadoSinEste.Mas(d.Monto).String(), total.String())
	}
	usuarioID := ventaActor(ctx)
	numero, err := ventaPuedeCobrar(ctx, d, usuarioID, &pago.ID)
	if err != nil {
		return NotaVentaRespuesta{}, err
	}
	err = db.Transaction(ctx, func(ctx context.Context) error {
		// Lo que ya había entrado a una cuenta se reversa: el monto o el método pueden haber cambiado.
		if err := ventaReversarCobro(ctx, pago, usuarioID); err != nil {
			return err
		}
		cambio := pago.MetodoPagoId != d.MetodoPagoID || !pago.Monto.Equal(d.Monto.Decimal) || !ventaMismoTexto(pago.NumeroOperacion, numero)
		pago.MetodoPagoId, pago.Monto, pago.NumeroOperacion = d.MetodoPagoID, d.Monto, numero
		switch {
		case numero == nil:
			pago.EstadoVerificacion, pago.VerificadoPorId, pago.VerificadoEn = nil, nil, nil
		case cambio || pago.EstadoVerificacion == nil:
			pendiente := CobroVerificacionPendiente
			pago.EstadoVerificacion, pago.VerificadoPorId, pago.VerificadoEn = &pendiente, nil, nil
		}
		if err := model.Save(ctx, pago); err != nil {
			return err
		}
		return ventaPostearCobro(ctx, pago, usuarioID)
	})
	if err != nil {
		return NotaVentaRespuesta{}, err
	}
	return ventaAvisarPago(ctx, id)
}

func ventaMismoTexto(a, b *string) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	return *a == *b
}

// AnularPagoVenta: el pago se conserva en el historial pero deja de contar; su monto vuelve al saldo.
func AnularPagoVenta(ctx context.Context, id, pagoID int64) (NotaVentaRespuesta, error) {
	v, err := ventaCargarNotaAcotada(ctx, id)
	if err != nil {
		return NotaVentaRespuesta{}, err
	}
	if v.Nota.Estado == models.NotaVentaAnulada {
		return NotaVentaRespuesta{}, errores.Invalido("Esta nota de venta está anulada: no se le pueden anular pagos.")
	}
	pago := ventaPagoDe(v, pagoID)
	if pago == nil {
		return NotaVentaRespuesta{}, errores.NoEncontrado("Esta nota de venta no tiene el pago %d", pagoID)
	}
	if pago.Anulado {
		return NotaVentaRespuesta{}, errores.Invalido("Este pago ya está anulado.")
	}
	usuarioID := ventaActor(ctx)
	err = db.Transaction(ctx, func(ctx context.Context) error {
		// Rechazado y anulado es que el cliente no pagó: el trabajador ya no debe nada.
		if pago.EstadoVerificacion != nil && *pago.EstadoVerificacion == CobroVerificacionRechazado {
			if err := ventaLiberarDescuento(ctx, pago.ID); err != nil {
				return err
			}
		}
		pago.Anulado = true
		if err := ventaReversarCobro(ctx, pago, usuarioID); err != nil {
			return err
		}
		return model.Save(ctx, pago)
	})
	if err != nil {
		return NotaVentaRespuesta{}, err
	}
	return ventaAvisarPago(ctx, id)
}
