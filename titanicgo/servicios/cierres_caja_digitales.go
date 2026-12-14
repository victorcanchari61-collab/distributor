package servicios

// El cuadre de lo que no pasa por la caja (CobroDigitalService en .NET). Un Yape o una transferencia entra
// directo al banco, así que cada cobro lleva su número de operación y queda PENDIENTE hasta que alguien lo
// busca en el banco: lo verifica o lo rechaza.

import (
	"context"
	"slices"
	"strings"
	"time"
	"unicode/utf16"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/support/errores"
	"app/support/net"
	"app/support/zona"
	"app/tiemporeal"
)

type RechazoCobroDatos struct {
	Observacion string `json:"observacion"`
}

type CobroDigital struct {
	ID              int64                       `json:"id" db:"Id"`
	Fecha           net.Fecha                   `json:"fecha" db:"Fecha"`
	NotaVentaID     int64                       `json:"notaVentaId" db:"NotaVentaId"`
	Documento       string                      `json:"documento" db:"Documento"`
	Cliente         *string                     `json:"cliente" db:"Cliente"`
	UsuarioID       *int64                      `json:"usuarioId" db:"UsuarioId"`
	Usuario         *string                     `json:"usuario" db:"Usuario"`
	MetodoPago      string                      `json:"metodoPago" db:"MetodoPago"`
	MetodoTipo      string                      `json:"metodoTipo" db:"MetodoTipo"`
	Cuenta          *string                     `json:"cuenta" db:"Cuenta"`
	NumeroOperacion *string                     `json:"numeroOperacion" db:"NumeroOperacion"`
	Monto           net.Decimal                 `json:"monto" db:"Monto"`
	Estado          string                      `json:"estado" db:"Estado"`
	VerificadoPor   *string                     `json:"verificadoPor" db:"VerificadoPor"`
	VerificadoEn    *net.Fecha                  `json:"verificadoEn" db:"VerificadoEn"`
	Observacion     *string                     `json:"observacion" db:"Observacion"`
	Descuento       *DescuentoFaltanteRespuesta `json:"descuento" db:"-"`
	SinEmpleado     bool                        `json:"sinEmpleado" db:"-"`
}

// cobroSelect lee los cobros con su venta, quién cobró y a qué cuenta fue: la del ingreso que dejó en el
// libro o, si ya se reversó (rechazado), la que tiene su método de pago.
const cobroSelect = `select p.Id, p.Fecha, p.NotaVentaId, coalesce(n.Numero, '') as Documento, cl.Nombre as Cliente,
	p.UsuarioId, u.Nombre as Usuario, coalesce(mp.Nombre, '') as MetodoPago, coalesce(mp.Tipo, '') as MetodoTipo,
	coalesce((select cm.Nombre from MovimientosCuenta mc join CuentasFinancieras cm on cm.Id = mc.CuentaFinancieraId
		where mc.Id = p.MovimientoCuentaId limit 1), cmp.Nombre) as Cuenta,
	p.NumeroOperacion, p.Monto, coalesce(p.EstadoVerificacion, '') as Estado, v.Nombre as VerificadoPor,
	p.VerificadoEn, p.ObservacionVerificacion as Observacion
	from PagoVenta p
	join NotasVenta n on n.Id = p.NotaVentaId
	left join Clientes cl on cl.Id = n.ClienteId
	left join Usuarios u on u.Id = p.UsuarioId
	left join MetodosPago mp on mp.Id = p.MetodoPagoId
	left join CuentasFinancieras cmp on cmp.Id = mp.CuentaFinancieraId
	left join Usuarios v on v.Id = p.VerificadoPorId`

// cobroVigentes son los cobros digitales que siguen valiendo: ni anulados ni de una venta anulada.
const cobroVigentes = cobroSelect + ` where p.EstadoVerificacion is not null and p.Anulado = 0 and n.Estado <> '` + models.NotaVentaAnulada + `'`

// CobrosDigitales son los del rango de días de Perú, más los pendientes de cualquier fecha: uno viejo sin
// verificar no puede perderse de vista solo porque cayó fuera de las fechas.
func CobrosDigitales(ctx context.Context, desde, hasta time.Time, soloDe *int64) ([]CobroDigital, error) {
	inicio := zona.AUtc(time.Date(desde.Year(), desde.Month(), desde.Day(), 0, 0, 0, 0, time.UTC))
	fin := zona.AUtc(time.Date(hasta.Year(), hasta.Month(), hasta.Day(), 0, 0, 0, 0, time.UTC).AddDate(0, 0, 1))
	sql, args := cobroVigentes, []any{}
	if soloDe != nil {
		sql += " and p.UsuarioId = ?"
		args = append(args, *soloDe)
	}
	sql += " and ((p.Fecha >= ? and p.Fecha < ?) or p.EstadoVerificacion = ?)"
	args = append(args, inicio, fin, CobroVerificacionPendiente)
	return cobrosDigitalesFilas(ctx, sql, args...)
}

func VerificarCobro(ctx context.Context, pagoID int64, usuarioID *int64, soloDe *int64) (CobroDigital, error) {
	pago, err := cobroVigente(ctx, pagoID, soloDe)
	if err != nil {
		return CobroDigital{}, err
	}
	if *pago.EstadoVerificacion != CobroVerificacionPendiente {
		if *pago.EstadoVerificacion == CobroVerificacionVerificado {
			return CobroDigital{}, errores.Invalido("Ese cobro ya está verificado")
		}
		return CobroDigital{}, errores.Invalido("Ese cobro ya se rechazó")
	}
	estado, ahora := CobroVerificacionVerificado, net.Ahora()
	pago.EstadoVerificacion, pago.VerificadoPorId, pago.VerificadoEn, pago.ObservacionVerificacion = &estado, usuarioID, &ahora, nil
	if err := model.Save(ctx, &pago); err != nil {
		return CobroDigital{}, err
	}
	cobroAvisar(pago, "verificado")
	return cobroDigital(ctx, pagoID)
}

func QuitarVerificacionCobro(ctx context.Context, pagoID int64, soloDe *int64) (CobroDigital, error) {
	pago, err := cobroVigente(ctx, pagoID, soloDe)
	if err != nil {
		return CobroDigital{}, err
	}
	if *pago.EstadoVerificacion != CobroVerificacionVerificado {
		return CobroDigital{}, errores.Invalido("Solo se puede quitar la verificación a un cobro verificado")
	}
	estado := CobroVerificacionPendiente
	pago.EstadoVerificacion, pago.VerificadoPorId, pago.VerificadoEn = &estado, nil, nil
	if err := model.Save(ctx, &pago); err != nil {
		return CobroDigital{}, err
	}
	cobroAvisar(pago, "pendiente")
	return cobroDigital(ctx, pagoID)
}

// RechazarCobro: la plata no está en el banco, así que el ingreso que dejó el cobro se reversa. La venta NO
// vuelve a quedar por cobrar: quien cobró dijo que el cliente pagó, así que ahora el que debe es él, igual que
// con un faltante de caja.
func RechazarCobro(ctx context.Context, pagoID int64, d RechazoCobroDatos, usuarioID *int64, soloDe *int64) (CobroDigital, error) {
	if err := errores.Validar(
		errores.Si(strings.TrimSpace(d.Observacion) == "", "Di por qué se rechaza: no apareció, llegó otro monto..."),
		errores.Si(len(utf16.Encode([]rune(d.Observacion))) > 250, "La observación es muy larga (máx. 250)"),
	); err != nil {
		return CobroDigital{}, err
	}
	pago, err := cobroVigente(ctx, pagoID, soloDe)
	if err != nil {
		return CobroDigital{}, err
	}
	if *pago.EstadoVerificacion != CobroVerificacionPendiente {
		if *pago.EstadoVerificacion == CobroVerificacionVerificado {
			return CobroDigital{}, errores.Invalido("Ese cobro está verificado: quítale la verificación primero")
		}
		return CobroDigital{}, errores.Invalido("Ese cobro ya se rechazó")
	}

	var r CobroDigital
	err = db.Transaction(ctx, func(ctx context.Context) error {
		if pago.MovimientoCuentaId != nil {
			if _, err := CuentaReversar(ctx, *pago.MovimientoCuentaId, usuarioID); err != nil {
				return err
			}
			pago.MovimientoCuentaId = nil
		}
		estado, ahora, observacion := CobroVerificacionRechazado, net.Ahora(), strings.TrimSpace(d.Observacion)
		pago.EstadoVerificacion, pago.VerificadoPorId, pago.VerificadoEn, pago.ObservacionVerificacion =
			&estado, usuarioID, &ahora, &observacion
		if err := model.Save(ctx, &pago); err != nil {
			return err
		}
		if pago.UsuarioId != nil {
			id := pago.ID
			descuento := models.DescuentoFaltante{PagoVentaId: &id, UsuarioId: *pago.UsuarioId, Monto: pago.Monto.Redondear(2),
				MontoAplicado: net.DeEntero(0), Estado: DescuentoPendiente}
			if err := model.Create(ctx, &descuento); err != nil {
				return err
			}
		}
		var err error
		if r, err = cobroDigital(ctx, pagoID); err != nil {
			return err
		}
		return db.AfterCommit(ctx, func(context.Context) error {
			cobroAvisar(pago, "rechazado")
			tiemporeal.Avisar("cuentasfinancieras", "cobroRechazado", struct {
				PagoID int64 `json:"pagoId"`
			}{pago.ID})
			return nil
		})
	})
	return r, err
}

// cobroVigente exige un cobro digital que siga valiendo. Para quien solo ve lo suyo, uno que cobró otro
// responde "no existe".
func cobroVigente(ctx context.Context, pagoID int64, soloDe *int64) (models.PagoVenta, error) {
	sql, args := "select * from PagoVenta where Id = ?", []any{pagoID}
	if soloDe != nil {
		sql += " and UsuarioId = ?"
		args = append(args, *soloDe)
	}
	pagos, err := db.Select[models.PagoVenta](ctx, sql, args...)
	if err != nil {
		return models.PagoVenta{}, err
	}
	if len(pagos) == 0 {
		return models.PagoVenta{}, errores.NoEncontrado("No existe el cobro %d", pagoID)
	}
	pago := pagos[0]
	if pago.EstadoVerificacion == nil {
		return pago, errores.Invalido("Ese cobro es en efectivo: se cuadra contando, en el cierre de caja")
	}
	estado, err := db.SelectOne[string](ctx, "select Estado from NotasVenta where Id = ?", pago.NotaVentaId)
	if err != nil {
		return pago, err
	}
	if pago.Anulado || estado == models.NotaVentaAnulada {
		return pago, errores.Invalido("Ese cobro está anulado")
	}
	return pago, nil
}

func cobroDigital(ctx context.Context, pagoID int64) (CobroDigital, error) {
	lista, err := cobrosDigitalesFilas(ctx, cobroSelect+" where p.Id = ?", pagoID)
	if err != nil {
		return CobroDigital{}, err
	}
	if len(lista) == 0 {
		return CobroDigital{}, errores.NoEncontrado("No existe el cobro %d", pagoID)
	}
	return lista[0], nil
}

// cobrosDigitalesFilas lee los cobros (del más nuevo al más viejo) y a los rechazados les pone el descuento
// que le quedó a quien cobró.
func cobrosDigitalesFilas(ctx context.Context, sql string, args ...any) ([]CobroDigital, error) {
	filas, err := db.Select[CobroDigital](ctx, sql+" order by p.Fecha desc, p.Id desc", args...)
	if err != nil {
		return nil, err
	}
	if filas == nil {
		filas = []CobroDigital{}
	}
	var rechazados []int64
	for _, f := range filas {
		if f.Estado == CobroVerificacionRechazado {
			rechazados = append(rechazados, f.ID)
		}
	}
	if len(rechazados) == 0 {
		return filas, nil
	}
	descuentos, err := db.Select[models.DescuentoFaltante](ctx,
		"select * from DescuentosFaltante where PagoVentaId in (?) order by Id", db.In(rechazados))
	if err != nil {
		return nil, err
	}
	var cobradores []int64
	for _, d := range descuentos {
		cobradores = append(cobradores, d.UsuarioId)
	}
	conEmpleado, err := usuariosConEmpleado(ctx, cobradores)
	if err != nil {
		return nil, err
	}
	for i := range filas {
		for _, d := range descuentos {
			if d.PagoVentaId == nil || *d.PagoVentaId != filas[i].ID {
				continue
			}
			filas[i].Descuento = descuentoRespuesta(d)
			filas[i].SinEmpleado = d.Estado != DescuentoAnulado && !slices.Contains(conEmpleado, d.UsuarioId)
			break
		}
	}
	return filas, nil
}

// cobroAvisar cambia la bandeja de verificación y el estado del cobro en su venta y en Mi Caja.
func cobroAvisar(pago models.PagoVenta, accion string) {
	tiemporeal.Avisar("cierrescaja", accion, struct {
		PagoID int64 `json:"pagoId"`
	}{pago.ID})
	tiemporeal.Avisar("notasventa", "pago", struct {
		NotaVentaID int64 `json:"notaVentaId"`
	}{pago.NotaVentaId})
}
