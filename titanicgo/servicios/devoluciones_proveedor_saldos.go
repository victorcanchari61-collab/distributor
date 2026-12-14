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

// CobroSaldoProveedorDatos es la plata de un saldo a favor que el proveedor devolvió: entra a una caja o banco.
type CobroSaldoProveedorDatos struct {
	Monto        net.Decimal `json:"monto"`
	MetodoPagoID int64       `json:"metodoPagoId"`
	DesdeBoveda  bool        `json:"desdeBoveda"`
	Observacion  *string     `json:"observacion"`
}

// AplicarSaldoProveedorDatos es cuánto del saldo a favor se usa para pagar otra compra del mismo proveedor.
type AplicarSaldoProveedorDatos struct {
	Monto net.Decimal `json:"monto"`
}

// CobrarSaldoProveedor registra que el proveedor devolvió plata del saldo a favor. El efectivo entra a la caja de
// quien lo recibe (o a la Bóveda); lo demás, a la cuenta del método. Igual que un pago a proveedor, pero al revés.
func CobrarSaldoProveedor(ctx context.Context, proveedorID int64, d CobroSaldoProveedorDatos) (MovimientoSaldoProveedorRespuesta, error) {
	if err := errores.Validar(
		errores.Si(d.Monto.Signo() <= 0, "El monto debe ser mayor que cero"),
		errores.Si(d.MetodoPagoID <= 0, "Elige con qué devolvió la plata"),
		catalogoMaximoNulo("Observacion", d.Observacion, 250),
	); err != nil {
		return MovimientoSaldoProveedorRespuesta{}, err
	}

	var cobroID int64
	err := db.Transaction(ctx, func(ctx context.Context) error {
		saldo, err := SaldoFavorProveedor(ctx, proveedorID)
		if err != nil {
			return err
		}
		if saldo.Signo() <= 0 {
			return errores.Invalido("Este proveedor no tiene saldo a favor.")
		}
		if d.Monto.Cmp(saldo.Decimal) > 0 {
			return errores.Invalido("El proveedor debe S/ %s: no se puede registrar que devolvió más que eso.", CuentaSoles(saldo))
		}

		metodo, err := FinanzasMetodoPago(ctx, d.MetodoPagoID)
		if err != nil {
			return err
		}
		actor := compraActor(ctx)
		var cuentaID int64
		switch {
		case metodo.Tipo == MetodoEfectivo && d.DesdeBoveda:
			boveda, err := CuentaExigirBoveda(ctx)
			if err != nil {
				return err
			}
			cuentaID = boveda.ID
		case metodo.Tipo == MetodoEfectivo:
			var caja *models.CuentaFinanciera
			if actor != nil {
				if caja, err = CuentaCajaDeUsuario(ctx, *actor); err != nil {
					return err
				}
			}
			if caja == nil {
				return errores.Invalido("No tienes una caja asignada: no puedes recibir efectivo. Elige la Bóveda u otro método.")
			}
			cuentaID = caja.ID
		default:
			if metodo.CuentaFinancieraID == nil {
				return errores.Invalido("El método %s no tiene una cuenta asignada: elígela en Finanzas > Métodos de pago.", metodo.Nombre)
			}
			cuentaID = *metodo.CuentaFinancieraID
		}

		metodoID := metodo.ID
		cobro := models.MovimientoSaldoProveedor{ProveedorId: proveedorID, Tipo: SaldoProveedorCobrado,
			Monto: d.Monto.Redondear(2), Fecha: net.Ahora(), MetodoPagoId: &metodoID,
			Observacion: limpiar(d.Observacion), UsuarioId: actor}
		fecha := cobro.Fecha
		if err := model.Create(ctx, &cobro); err != nil {
			return err
		}
		cobroID = cobro.ID

		origen := cobro.ID
		observacion := "Saldo a favor devuelto por un proveedor"
		ingreso, err := CuentaPostear(ctx, CuentaAsiento{CuentaID: cuentaID, Tipo: CuentaIngreso, Monto: cobro.Monto,
			DocumentoOrigen: CuentaOrigenCobroProveedor, OrigenID: &origen, UsuarioID: actor, Fecha: &fecha,
			Observacion: &observacion})
		if err != nil {
			return err
		}
		cobro.MovimientoCuentaId = &ingreso.ID
		return model.Save(ctx, &cobro)
	})
	if err != nil {
		return MovimientoSaldoProveedorRespuesta{}, err
	}

	tiemporeal.Avisar("saldosproveedor", "cambio", devolucionAvisoProveedor{proveedorID})
	movimientos, err := devolucionMovimientos(ctx, "m.Id = ?", cobroID)
	if err != nil || len(movimientos) == 0 {
		return MovimientoSaldoProveedorRespuesta{}, err
	}
	return movimientos[0], nil
}

// AnularCobroSaldoProveedor deshace un cobro registrado por error: la plata sale de la cuenta y vuelve al saldo.
func AnularCobroSaldoProveedor(ctx context.Context, movimientoID int64) error {
	var proveedorID int64
	err := db.Transaction(ctx, func(ctx context.Context) error {
		cobros, err := db.Select[models.MovimientoSaldoProveedor](ctx,
			"select * from MovimientosSaldoProveedor where Id = ?", movimientoID)
		if err != nil {
			return err
		}
		if len(cobros) == 0 {
			return errores.NoEncontrado("No existe el movimiento %d", movimientoID)
		}
		cobro := cobros[0]
		proveedorID = cobro.ProveedorId
		if cobro.Tipo != SaldoProveedorCobrado {
			return errores.Invalido("Solo se anula aquí un cobro. Lo generado se anula con su devolución; lo usado, anulando ese pago.")
		}
		if cobro.Anulado {
			return errores.Invalido("Este cobro ya está anulado.")
		}
		if cobro.MovimientoCuentaId != nil {
			if _, err := CuentaReversar(ctx, *cobro.MovimientoCuentaId, compraActor(ctx)); err != nil {
				return err
			}
			cobro.MovimientoCuentaId = nil
		}
		cobro.Anulado = true
		return model.Save(ctx, &cobro)
	})
	if err != nil {
		return err
	}
	tiemporeal.Avisar("saldosproveedor", "cambio", devolucionAvisoProveedor{proveedorID})
	return nil
}

// AplicarSaldoProveedor paga (en parte o todo) una compra con el saldo a favor que se tiene con su proveedor.
func AplicarSaldoProveedor(ctx context.Context, compraID int64, d AplicarSaldoProveedorDatos) (CompraRespuesta, error) {
	if err := errores.Validar(errores.Si(d.Monto.Signo() <= 0, "El monto debe ser mayor que cero")); err != nil {
		return CompraRespuesta{}, err
	}

	var (
		proveedorID int64
		frescas     = map[int64]net.Fecha{}
	)
	err := db.Transaction(ctx, func(ctx context.Context) error {
		compra, err := compraOError(ctx, compraID)
		if err != nil {
			return err
		}
		proveedorID = compra.ProveedorId
		if compra.Estado == EstadoCompraAnulada {
			return errores.Invalido("Esta compra está anulada: no se le pueden registrar pagos.")
		}
		total, pagado, err := compraTotales(ctx, compraID, 0)
		if err != nil {
			return err
		}
		deuda := total.Menos(pagado)
		if deuda.Signo() <= 0 {
			return errores.Invalido("Esta compra ya está pagada por completo.")
		}
		monto := d.Monto.Redondear(2)
		if monto.Cmp(deuda.Decimal) > 0 {
			return errores.Invalido("A esta compra le faltan S/ %s: no se puede aplicar más que eso.", CuentaSoles(deuda))
		}
		saldo, err := SaldoFavorProveedor(ctx, compra.ProveedorId)
		if err != nil {
			return err
		}
		if monto.Cmp(saldo.Decimal) > 0 {
			return errores.Invalido("El saldo a favor con este proveedor es de S/ %s.", CuentaSoles(saldo))
		}

		actor := compraActor(ctx)
		pago := models.CompraPago{CompraId: compraID, SaldoFavor: true, Monto: monto, Fecha: net.Ahora(), UsuarioId: actor}
		fecha := pago.Fecha
		if err := model.Create(ctx, &pago); err != nil {
			return err
		}
		frescas[pago.ID] = fecha

		pagoID := pago.ID
		uso := models.MovimientoSaldoProveedor{ProveedorId: compra.ProveedorId, Tipo: SaldoProveedorAplicado,
			Monto: monto, Fecha: fecha, CompraPagoId: &pagoID, UsuarioId: actor}
		return model.Create(ctx, &uso)
	})
	if err != nil {
		return CompraRespuesta{}, err
	}

	actualizada, err := CompraDetallada(ctx, compraID)
	if err != nil {
		return actualizada, err
	}
	compraFechasFrescas(&actualizada, frescas)
	tiemporeal.Avisar("compras", "pago", actualizada)
	tiemporeal.Avisar("saldosproveedor", "cambio", devolucionAvisoProveedor{proveedorID})
	return actualizada, nil
}
