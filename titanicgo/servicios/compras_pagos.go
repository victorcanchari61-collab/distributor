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

// RegistrarPagoCompra es un abono más: lo que no se cubrió al registrarla, se va pagando después.
func RegistrarPagoCompra(ctx context.Context, compraID int64, d PagoCompraDatos) (CompraRespuesta, error) {
	if err := errores.Validar(d.problemas()...); err != nil {
		return CompraRespuesta{}, err
	}
	compra, err := compraOError(ctx, compraID)
	if err != nil {
		return CompraRespuesta{}, err
	}
	if compra.Estado == EstadoCompraAnulada {
		return CompraRespuesta{}, errores.Invalido("Esta compra está anulada: no se le pueden registrar pagos.")
	}
	total, pagado, err := compraTotales(ctx, compraID, 0)
	if err != nil {
		return CompraRespuesta{}, err
	}
	saldo := total.Menos(pagado)
	if saldo.Signo() <= 0 {
		return CompraRespuesta{}, errores.Invalido("Esta compra ya está pagada por completo.")
	}
	if d.Monto.Cmp(saldo.Decimal) > 0 {
		return CompraRespuesta{}, errores.Invalido("El abono (S/ %s) supera el saldo pendiente (S/ %s).", d.Monto, saldo)
	}
	actor := compraActor(ctx)
	if err := compraValidarPuedePagar(ctx, []PagoCompraDatos{d}, actor); err != nil {
		return CompraRespuesta{}, err
	}

	var frescas map[int64]net.Fecha
	err = db.Transaction(ctx, func(ctx context.Context) error {
		var err error
		frescas, err = compraGuardarPagos(ctx, compra, []PagoCompraDatos{d}, actor)
		return err
	})
	if err != nil {
		return CompraRespuesta{}, err
	}
	return compraTrasPago(ctx, compraID, frescas)
}

// EditarPagoCompra corrige un abono. Si cambia la plata (método, monto o bóveda), el egreso anterior se
// devuelve y sale el nuevo.
func EditarPagoCompra(ctx context.Context, compraID, pagoID int64, d PagoCompraDatos) (CompraRespuesta, error) {
	if err := errores.Validar(d.problemas()...); err != nil {
		return CompraRespuesta{}, err
	}
	compra, err := compraOError(ctx, compraID)
	if err != nil {
		return CompraRespuesta{}, err
	}
	if compra.Estado == EstadoCompraAnulada {
		return CompraRespuesta{}, errores.Invalido("Esta compra está anulada: no se le pueden editar pagos.")
	}
	pago, err := compraPagoOError(ctx, compraID, pagoID)
	if err != nil {
		return CompraRespuesta{}, err
	}
	if pago.Anulado {
		return CompraRespuesta{}, errores.Invalido("Este pago está anulado: no se puede editar.")
	}
	if pago.SaldoFavor {
		return CompraRespuesta{}, errores.Invalido(
			"Un pago con saldo a favor no se edita: anúlalo (el monto vuelve al saldo) y vuelve a aplicarlo.")
	}

	// Sin redondear lo pagado, como .NET: el tope es el total con un milésimo de holgura.
	total, pagadoSinEste, err := compraTotales(ctx, compraID, pagoID)
	if err != nil {
		return CompraRespuesta{}, err
	}
	nuevoPagado := pagadoSinEste.Mas(d.Monto)
	if nuevoPagado.Cmp(total.Mas(net.D("0.001")).Decimal) > 0 {
		return CompraRespuesta{}, errores.Invalido(
			"Ese cambio deja lo pagado en S/ %s, más que el total de la compra (S/ %s).", nuevoPagado, total)
	}

	actor := compraActor(ctx)
	metodo := d.MetodoPagoID
	cambia := pago.MetodoPagoId == nil || *pago.MetodoPagoId != metodo || pago.Monto.Cmp(d.Monto.Decimal) != 0 ||
		pago.DesdeBoveda != d.DesdeBoveda
	err = db.Transaction(ctx, func(ctx context.Context) error {
		if cambia {
			pagador := pago.UsuarioId
			if pagador == nil {
				pagador = actor
			}
			if err := compraValidarPuedePagar(ctx, []PagoCompraDatos{d}, pagador); err != nil {
				return err
			}
			if err := compraReversarPago(ctx, &pago, actor); err != nil {
				return err
			}
		}
		pago.MetodoPagoId, pago.Monto, pago.DesdeBoveda = &metodo, d.Monto, d.DesdeBoveda
		if err := model.Save(ctx, &pago); err != nil {
			return err
		}
		if cambia {
			if err := compraPostearPago(ctx, &pago, compra.Numero, actor); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return CompraRespuesta{}, err
	}
	return compraTrasPago(ctx, compraID, nil)
}

// AnularPagoCompra: la plata vuelve a su cuenta (o el saldo a favor al proveedor) y el pago queda anulado.
func AnularPagoCompra(ctx context.Context, compraID, pagoID int64) (CompraRespuesta, error) {
	compra, err := compraOError(ctx, compraID)
	if err != nil {
		return CompraRespuesta{}, err
	}
	if compra.Estado == EstadoCompraAnulada {
		return CompraRespuesta{}, errores.Invalido("Esta compra está anulada: no se le pueden anular pagos.")
	}
	pago, err := compraPagoOError(ctx, compraID, pagoID)
	if err != nil {
		return CompraRespuesta{}, err
	}
	if pago.Anulado {
		return CompraRespuesta{}, errores.Invalido("Este pago ya está anulado.")
	}
	err = db.Transaction(ctx, func(ctx context.Context) error {
		if err := compraReversarPago(ctx, &pago, compraActor(ctx)); err != nil {
			return err
		}
		pago.Anulado = true
		return model.Save(ctx, &pago)
	})
	if err != nil {
		return CompraRespuesta{}, err
	}
	return compraTrasPago(ctx, compraID, nil)
}

func compraTrasPago(ctx context.Context, compraID int64, frescas map[int64]net.Fecha) (CompraRespuesta, error) {
	compra, err := CompraDetallada(ctx, compraID)
	if err != nil {
		return compra, err
	}
	compraFechasFrescas(&compra, frescas)
	tiemporeal.Avisar("compras", "pago", compra)
	return compra, nil
}

// compraTotales es el total de la compra y lo pagado vigente (sin el pago excluido), los dos a centavos. Se suman
// aquí y no en SQL para quedar con la misma escala que .NET (una suma vacía es 0, no 0.0000).
func compraTotales(ctx context.Context, compraID, sinPago int64) (net.Decimal, net.Decimal, error) {
	lineas, err := db.Select[models.CompraDetalle](ctx, "select * from CompraDetalle where CompraId = ?", compraID)
	if err != nil {
		return net.Decimal{}, net.Decimal{}, err
	}
	montos, err := db.Select[net.Decimal](ctx,
		"select Monto from CompraPago where CompraId = ? and Anulado = 0 and Id <> ?", compraID, sinPago)
	if err != nil {
		return net.Decimal{}, net.Decimal{}, err
	}
	total, pagado := net.DeEntero(0), net.DeEntero(0)
	for _, l := range lineas {
		total = total.Mas(l.Cantidad.Por(l.CostoUnitario))
	}
	for _, m := range montos {
		pagado = pagado.Mas(m)
	}
	return total.Redondear(2), pagado.Redondear(2), nil
}

func compraPagoOError(ctx context.Context, compraID, pagoID int64) (models.CompraPago, error) {
	pagos, err := db.Select[models.CompraPago](ctx, "select * from CompraPago where Id = ? and CompraId = ?", pagoID, compraID)
	if err != nil {
		return models.CompraPago{}, err
	}
	if len(pagos) == 0 {
		return models.CompraPago{}, errores.NoEncontrado("Esta compra no tiene el pago %d", pagoID)
	}
	return pagos[0], nil
}

// compraValidarPuedePagar revisa antes de guardar nada que cada pago tenga de qué cuenta salir: el efectivo
// sale de la caja de quien paga (o de la Bóveda) y lo demás de la cuenta del método.
func compraValidarPuedePagar(ctx context.Context, pagos []PagoCompraDatos, pagadorID *int64) error {
	type clave struct {
		metodo int64
		boveda bool
	}
	vistos := map[clave]bool{}
	for _, p := range pagos {
		k := clave{p.MetodoPagoID, p.DesdeBoveda}
		if vistos[k] {
			continue
		}
		vistos[k] = true
		metodo, err := compraMetodo(ctx, p.MetodoPagoID)
		if err != nil {
			return err
		}
		switch {
		case metodo.Tipo == MetodoEfectivo && p.DesdeBoveda:
			if _, err := CuentaExigirBoveda(ctx); err != nil {
				return err
			}
		case metodo.Tipo == MetodoEfectivo:
			var caja *models.CuentaFinanciera
			if pagadorID != nil {
				if caja, err = CuentaCajaDeUsuario(ctx, *pagadorID); err != nil {
					return err
				}
			}
			if caja == nil {
				return errores.Invalido("No tienes una caja asignada: no puedes pagar en efectivo. Pídele a un administrador que te cree una en Finanzas > Cajas.")
			}
		case metodo.CuentaFinancieraId == nil:
			return errores.Invalido("El método %s no tiene una cuenta asignada: elígela en Finanzas > Métodos de pago.", metodo.Nombre)
		}
	}
	return nil
}

func compraMetodo(ctx context.Context, id int64) (models.MetodoPago, error) {
	metodos, err := db.Select[models.MetodoPago](ctx, "select * from MetodosPago where Id = ?", id)
	if err != nil {
		return models.MetodoPago{}, err
	}
	if len(metodos) == 0 {
		return models.MetodoPago{}, errores.NoEncontrado("No existe el método de pago %d", id)
	}
	return metodos[0], nil
}

// compraPostearPago saca la plata del pago de su cuenta y lo enlaza con ese egreso.
func compraPostearPago(ctx context.Context, pago *models.CompraPago, numeroCompra string, actor *int64) error {
	if pago.SaldoFavor || pago.MetodoPagoId == nil {
		return nil
	}
	metodo, err := compraMetodo(ctx, *pago.MetodoPagoId)
	if err != nil {
		return err
	}
	var cuentaID int64
	switch {
	case metodo.Tipo == MetodoEfectivo && pago.DesdeBoveda:
		boveda, err := CuentaExigirBoveda(ctx)
		if err != nil {
			return err
		}
		cuentaID = boveda.ID
	case metodo.Tipo == MetodoEfectivo:
		pagador := pago.UsuarioId
		if pagador == nil {
			pagador = actor
		}
		if pagador == nil {
			return nil
		}
		caja, err := CuentaExigirCajaUsuario(ctx, *pagador)
		if err != nil {
			return err
		}
		cuentaID = caja.ID
	case metodo.CuentaFinancieraId != nil:
		cuentaID = *metodo.CuentaFinancieraId
	default:
		return nil
	}

	if err := CuentaExigirSaldo(ctx, cuentaID, pago.Monto); err != nil {
		return err
	}
	observacion := "Pago de la compra " + numeroCompra
	origen, fecha := pago.ID, pago.Fecha
	movimiento, err := CuentaPostear(ctx, CuentaAsiento{CuentaID: cuentaID, Tipo: CuentaEgreso, Monto: pago.Monto,
		DocumentoOrigen: CuentaOrigenPagoCompra, OrigenID: &origen, UsuarioID: actor, Fecha: &fecha, Observacion: &observacion})
	if err != nil {
		return err
	}
	pago.MovimientoCuentaId = &movimiento.ID
	return model.Save(ctx, pago)
}

// compraReversarPago devuelve la plata de un pago: el saldo a favor vuelve al proveedor y el egreso de la cuenta
// se reversa. No guarda el pago; quien llama decide qué más cambia.
func compraReversarPago(ctx context.Context, pago *models.CompraPago, actor *int64) error {
	if pago.SaldoFavor {
		usos, err := db.Select[models.MovimientoSaldoProveedor](ctx,
			"select * from MovimientosSaldoProveedor where CompraPagoId = ? and Anulado = 0 limit 1", pago.ID)
		if err != nil || len(usos) == 0 {
			return err
		}
		uso := usos[0]
		uso.Anulado = true
		if err := model.Save(ctx, &uso); err != nil {
			return err
		}
		aviso := struct {
			ProveedorID int64 `json:"proveedorId"`
		}{uso.ProveedorId}
		return db.AfterCommit(ctx, func(context.Context) error {
			tiemporeal.Avisar("saldosproveedor", "cambio", aviso)
			return nil
		})
	}
	if pago.MovimientoCuentaId == nil {
		return nil
	}
	if _, err := CuentaReversar(ctx, *pago.MovimientoCuentaId, actor); err != nil {
		return err
	}
	pago.MovimientoCuentaId = nil
	return nil
}
