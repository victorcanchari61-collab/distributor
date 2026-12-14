package servicios

import (
	"context"
	"slices"
	"strings"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/support/errores"
	"app/support/net"
	"app/support/zona"
	"app/tiemporeal"
)

type GenerarPlanillaDatos struct {
	Semana net.Fecha `json:"semana"`
}

type AjustePlanillaDatos struct {
	Bonos           net.Decimal  `json:"bonos"`
	OtrosDescuentos net.Decimal  `json:"otrosDescuentos"`
	Nota            *string      `json:"nota"`
	Adelantos       *net.Decimal `json:"adelantos"`
}

type PagarPlanillaDatos struct {
	CuentaFinancieraID int64 `json:"cuentaFinancieraId"`
	ConDiasSinMarcar   bool  `json:"conDiasSinMarcar"`
}

type avisoPlanilla struct {
	ID int64 `json:"id"`
}

func planillaUsuario(ctx context.Context) *int64 {
	if u := models.UsuarioActual(ctx); u != nil {
		return &u.ID
	}
	return nil
}

func init() {
	PlanillaCambiarDias = planillaPorDias
	PlanillaCambiarAdelantos = planillaPorAdelantos
}

// GenerarPlanilla arma (o rehace) la planilla de la semana de esa fecha.
func GenerarPlanilla(ctx context.Context, d GenerarPlanillaDatos) (PlanillaRespuesta, error) {
	if d.Semana.IsZero() {
		return PlanillaRespuesta{}, errores.Invalido("Indica la semana")
	}
	lunes := planillaLunes(d.Semana.Time)
	// Una semana que no empezó no tiene asistencia: se pagaría completa sin que nadie haya trabajado.
	if lunes.After(zona.Hoy()) {
		return PlanillaRespuesta{}, errores.Invalido(
			"Esa semana todavía no empieza: su planilla se arma desde el lunes %s", lunes.Format("02/01"))
	}

	var id int64
	err := db.Transaction(ctx, func(ctx context.Context) error {
		// Lectura bloqueante desde el principio: así lo que se lea después es lo último confirmado.
		ids, err := db.Select[int64](ctx,
			"select Id from PlanillasSemanales where Desde = ? and Estado <> ? order by Id limit 1 for update",
			net.Fecha{Time: lunes}, PlanillaAnulada)
		if err != nil {
			return err
		}
		var p *planillaEnCurso
		if len(ids) > 0 {
			if p, err = planillaLeer(ctx, ids[0]); err != nil {
				return err
			}
		}
		if p != nil && p.Estado == PlanillaPagada {
			return errores.Invalido("Esa semana ya está pagada: anúlala si hay que volver a calcularla")
		}
		if p == nil {
			nueva := models.PlanillaSemanal{Desde: net.Fecha{Time: lunes}, Hasta: net.Fecha{Time: lunes.AddDate(0, 0, 6)},
				Estado: PlanillaBorrador, UsuarioId: planillaUsuario(ctx), FechaCreacion: net.Ahora()}
			if err := model.Create(ctx, &nueva); err != nil {
				if db.IsUniqueViolation(err) {
					return errores.Conflicto("Otra persona acaba de armar la planilla de esta semana: vuelve a cargarla")
				}
				return err
			}
			p = &planillaEnCurso{PlanillaSemanal: nueva, guardado: map[int64]models.PlanillaDetalle{}}
		}
		if _, err := planillaRecalcular(ctx, p); err != nil {
			return err
		}
		id = p.ID
		return db.AfterCommit(ctx, func(context.Context) error {
			tiemporeal.Avisar("planillas", "generada", avisoPlanilla{p.ID})
			return nil
		})
	})
	if err != nil {
		return PlanillaRespuesta{}, err
	}
	return PlanillaObtener(ctx, id)
}

// AjustarPlanilla pone los bonos, descuentos a mano y adelantos de una línea, y rehace la planilla.
func AjustarPlanilla(ctx context.Context, detalleID int64, d AjustePlanillaDatos) (PlanillaRespuesta, error) {
	if err := errores.Validar(
		errores.Si(d.Bonos.Signo() < 0, "El bono no puede ser negativo"),
		errores.Si(d.OtrosDescuentos.Signo() < 0, "El descuento no puede ser negativo"),
		catalogoMaximoNulo("Nota", d.Nota, 250),
		errores.Si(d.Adelantos != nil && d.Adelantos.Signo() < 0, "El descuento de adelantos no puede ser negativo"),
	); err != nil {
		return PlanillaRespuesta{}, err
	}

	planillaIDs, err := db.Select[int64](ctx, "select PlanillaSemanalId from PlanillaDetalles where Id = ?", detalleID)
	if err != nil {
		return PlanillaRespuesta{}, err
	}
	if len(planillaIDs) == 0 {
		return PlanillaRespuesta{}, errores.NoEncontrado("No existe la línea de planilla %d", detalleID)
	}
	planillaID := planillaIDs[0]

	err = db.Transaction(ctx, func(ctx context.Context) error {
		if err := planillaBloquear(ctx, planillaID); err != nil {
			return err
		}
		// Se lee después de bloquear: un recálculo pudo sacarlo de la planilla mientras tanto.
		p, err := planillaLeer(ctx, planillaID)
		if err != nil {
			return err
		}
		var detalle *models.PlanillaDetalle
		for _, x := range p.detalle {
			if x.ID == detalleID {
				detalle = x
			}
		}
		if detalle == nil {
			return errores.NoEncontrado("Ese empleado ya no está en la planilla: vuelve a cargarla")
		}
		if p.Estado != PlanillaBorrador {
			return errores.Invalido("Solo se ajusta una planilla que todavía no se pagó")
		}

		detalle.Bonos = d.Bonos.Redondear(2)
		detalle.OtrosDescuentos = d.OtrosDescuentos.Redondear(2)
		detalle.NotaAjuste = nil
		if d.Nota != nil && strings.TrimSpace(*d.Nota) != "" {
			nota := strings.TrimSpace(*d.Nota)
			detalle.NotaAjuste = &nota
		}
		detalle.AdelantosManual = nil
		if d.Adelantos != nil {
			v := d.Adelantos.Redondear(2)
			detalle.AdelantosManual = &v
		}
		// Los faltantes y adelantos dependen de lo que cobra: se rehace con los ajustes nuevos.
		if _, err := planillaRecalcular(ctx, p); err != nil {
			return err
		}
		return db.AfterCommit(ctx, func(context.Context) error {
			tiemporeal.Avisar("planillas", "ajustada", struct {
				PlanillaSemanalID int64 `json:"planillaSemanalId"`
			}{planillaID})
			return nil
		})
	})
	if err != nil {
		return PlanillaRespuesta{}, err
	}
	return PlanillaObtener(ctx, planillaID)
}

// PagarPlanilla paga la planilla desde una cuenta: sale el costo laboral de cada uno como gasto de planilla y
// vuelve a la cuenta lo descontado por faltantes y adelantos.
func PagarPlanilla(ctx context.Context, id int64, d PagarPlanillaDatos) (PlanillaRespuesta, error) {
	if err := errores.Validar(errores.Si(d.CuentaFinancieraID <= 0, "Elige de qué cuenta sale el pago")); err != nil {
		return PlanillaRespuesta{}, err
	}
	cuentas, err := db.Select[models.CuentaFinanciera](ctx, "select * from CuentasFinancieras where Id = ?",
		d.CuentaFinancieraID)
	if err != nil {
		return PlanillaRespuesta{}, err
	}
	if len(cuentas) == 0 {
		return PlanillaRespuesta{}, errores.NoEncontrado("No existe la cuenta %d", d.CuentaFinancieraID)
	}
	cuenta := cuentas[0]
	if !cuenta.Activo {
		return PlanillaRespuesta{}, errores.Invalido("Esa cuenta está desactivada")
	}
	usuarioID := planillaUsuario(ctx)

	recalculada := false
	err = db.Transaction(ctx, func(ctx context.Context) error {
		// Bloqueada hasta terminar: si la pagan a la vez desde la web y el celular (o se reintenta por un corte), la
		// segunda espera aquí y después la encuentra ya pagada, en vez de pagar otra vez a todos.
		if err := planillaBloquear(ctx, id); err != nil {
			return err
		}
		p, err := planillaLeer(ctx, id)
		if err != nil {
			return err
		}
		if p == nil {
			return errores.NoEncontrado("No existe la planilla %d", id)
		}
		if p.Estado != PlanillaBorrador {
			if p.Estado == PlanillaPagada {
				return errores.Invalido("Esta planilla ya está pagada")
			}
			return errores.Invalido("Esta planilla está anulada")
		}

		// Se paga con lo que hay ahora: si cambió algo desde que se armó, se recalcula y no se paga, porque quien
		// paga tiene que ver primero los montos nuevos. El recálculo sí queda guardado.
		cambio, err := planillaRecalcular(ctx, p)
		if err != nil {
			return err
		}
		if cambio {
			recalculada = true
			return db.AfterCommit(ctx, func(context.Context) error {
				tiemporeal.Avisar("planillas", "recalculada", avisoPlanilla{p.ID})
				return nil
			})
		}

		if len(p.detalle) == 0 {
			return errores.Invalido("La planilla no tiene a nadie a quien pagar")
		}
		sinMarcar, neto := int64(0), net.DeEntero(0)
		for _, x := range p.detalle {
			sinMarcar += x.DiasSinMarcar
			neto = neto.Mas(planillaNeto(*x))
		}
		if sinMarcar > 0 && !d.ConDiasSinMarcar {
			return errores.Invalido("Falta marcar %d día(s) de asistencia en esta semana y se pagarían como trabajados. "+
				"Pasa lista primero, o confirma que quieres pagar igual.", sinMarcar)
		}

		// De la cuenta sale el neto (el costo completo sale y lo descontado vuelve): ese tiene que estar.
		if err := CuentaExigirSaldo(ctx, cuenta.ID, neto); err != nil {
			return err
		}

		ahora := net.Ahora()
		semana := p.Desde.Format("02/01") + " al " + p.Hasta.Format("02/01")
		empleadoIDs := make([]int64, len(p.detalle))
		for i, x := range p.detalle {
			empleadoIDs[i] = x.EmpleadoId
		}
		empleados, err := planillaEmpleados(ctx, derefDetalles(p.detalle))
		if err != nil {
			return err
		}
		// Los faltantes se vuelven a leer al pagar: un cierre pudo anularse mientras la planilla estaba en borrador.
		faltantes, err := planillaFaltantes(ctx, empleadoIDs, true)
		if err != nil {
			return err
		}
		adelantos, err := planillaAdelantos(ctx, empleadoIDs, true)
		if err != nil {
			return err
		}

		for _, detalle := range p.detalle {
			empleado := planillaNombre(empleados[detalle.EmpleadoId])
			costo := planillaCosto(*detalle)

			if costo.Signo() > 0 {
				descripcion := "Planilla del " + semana + ": " + empleado
				movimiento, err := CrearMovimientoOperativo(ctx, MovimientoOperativoDatos{
					CuentaFinancieraID: cuenta.ID, Tipo: OperativoEgreso, MotivoGastoID: categoriaPlanilla,
					Monto: costo, Fecha: &ahora, Descripcion: &descripcion,
				}, usuarioID, true)
				if err != nil {
					return err
				}
				detalle.MovimientoOperativoId = &movimiento.ID
			}

			// Se descuenta hasta lo que le toca cobrar: lo que no alcance queda pendiente para la semana siguiente.
			// Primero los faltantes más viejos.
			pendiente := net.DeEntero(0)
			for _, f := range faltantes {
				if f.empleadoID == detalle.EmpleadoId {
					pendiente = pendiente.Mas(faltanteSaldo(f.descuento))
				}
			}
			porAplicar := planillaMenor(pendiente, costo)
			aplicado := net.DeEntero(0)
			for _, f := range faltantes {
				if f.empleadoID != detalle.EmpleadoId {
					continue
				}
				if aplicado.Cmp(porAplicar.Decimal) >= 0 {
					break
				}
				monto := planillaMenor(faltanteSaldo(f.descuento), porAplicar.Menos(aplicado))
				if monto.Signo() <= 0 {
					continue
				}
				f.descuento.MontoAplicado = f.descuento.MontoAplicado.Mas(monto)
				if faltanteSaldo(f.descuento).Signo() <= 0 {
					f.descuento.Estado = DescuentoDescontado
				}
				if err := model.Save(ctx, f.descuento); err != nil {
					return err
				}
				aplicacion := models.PlanillaDescuento{PlanillaDetalleId: detalle.ID, DescuentoFaltanteId: f.descuento.ID,
					Monto: monto}
				if err := model.Create(ctx, &aplicacion); err != nil {
					return err
				}
				aplicado = aplicado.Mas(monto)
			}
			detalle.DescuentoFaltantes = planillaDos(aplicado)

			if aplicado.Signo() > 0 {
				// El pago sale por el costo laboral completo y lo descontado vuelve a la misma cuenta: lo que baja de
				// verdad es el neto.
				obs := "Faltante de caja descontado a " + empleado
				recupero, err := CuentaPostear(ctx, CuentaAsiento{CuentaID: cuenta.ID, Tipo: CuentaIngreso, Monto: aplicado,
					DocumentoOrigen: CuentaOrigenRecuperoFaltante, OrigenID: &detalle.ID, UsuarioID: usuarioID,
					Fecha: &ahora, Observacion: &obs})
				if err != nil {
					return err
				}
				detalle.MovimientoRecuperoId = &recupero.ID
			}

			var suyos []*models.AdelantoEmpleado
			for _, a := range adelantos {
				if a.EmpleadoId == detalle.EmpleadoId {
					suyos = append(suyos, a)
				}
			}
			aplicaciones := planillaAplicarAdelantos(detalle, suyos, p.Desde.Time)
			for _, a := range suyos {
				if slices.ContainsFunc(aplicaciones, func(x *models.PlanillaAdelanto) bool { return x.AdelantoEmpleadoId == a.ID }) {
					if err := model.Save(ctx, a); err != nil {
						return err
					}
				}
			}
			for _, aplicacion := range aplicaciones {
				if err := model.Create(ctx, aplicacion); err != nil {
					return err
				}
			}
			detalle.DescuentoAdelantos = planillaDos(detalle.DescuentoAdelantos)
			if detalle.DescuentoAdelantos.Signo() > 0 {
				// Igual que el faltante: el pago sale completo y lo descontado vuelve a la cuenta.
				obs := "Adelanto descontado a " + empleado
				recupero, err := CuentaPostear(ctx, CuentaAsiento{CuentaID: cuenta.ID, Tipo: CuentaIngreso,
					Monto: detalle.DescuentoAdelantos, DocumentoOrigen: CuentaOrigenRecuperoAdelanto, OrigenID: &detalle.ID,
					UsuarioID: usuarioID, Fecha: &ahora, Observacion: &obs})
				if err != nil {
					return err
				}
				detalle.MovimientoAdelantoId = &recupero.ID
			}
			if err := model.Save(ctx, detalle); err != nil {
				return err
			}
		}

		p.Estado = PlanillaPagada
		p.CuentaFinancieraId = &cuenta.ID
		p.FechaPago = &ahora
		if err := model.Save(ctx, &p.PlanillaSemanal); err != nil {
			return err
		}
		return db.AfterCommit(ctx, func(context.Context) error {
			tiemporeal.Avisar("planillas", "pagada", avisoPlanilla{p.ID})
			tiemporeal.Avisar("cierrescaja", "descontado", avisoPlanilla{p.ID})
			tiemporeal.Avisar("adelantos", "descontado", avisoPlanilla{p.ID})
			tiemporeal.Avisar("cuentasfinancieras", "movimiento", avisoPlanilla{cuenta.ID})
			return nil
		})
	})
	if err != nil {
		return PlanillaRespuesta{}, err
	}
	if recalculada {
		return PlanillaRespuesta{}, errores.Invalido(
			"La planilla cambió desde que la armaste (asistencia, feriados, sueldos, faltantes o adelantos). " +
				"Ya está recalculada: revisa los montos y vuelve a pagar.")
	}
	return PlanillaObtener(ctx, id)
}

func derefDetalles(detalle []*models.PlanillaDetalle) []models.PlanillaDetalle {
	lista := make([]models.PlanillaDetalle, len(detalle))
	for i, d := range detalle {
		lista[i] = *d
	}
	return lista
}

// AnularPlanilla deja la planilla sin efecto; si estaba pagada, revierte el pago y vuelve a deberse lo descontado.
func AnularPlanilla(ctx context.Context, id int64) (PlanillaRespuesta, error) {
	usuarioID := planillaUsuario(ctx)
	err := db.Transaction(ctx, func(ctx context.Context) error {
		// Bloqueada: no se anula mientras otro la está pagando, ni dos veces a la vez.
		if err := planillaBloquear(ctx, id); err != nil {
			return err
		}
		p, err := planillaLeer(ctx, id)
		if err != nil {
			return err
		}
		if p == nil {
			return errores.NoEncontrado("No existe la planilla %d", id)
		}
		if p.Estado == PlanillaAnulada {
			return errores.Invalido("Esta planilla ya está anulada")
		}

		if p.Estado == PlanillaPagada {
			for _, detalle := range p.detalle {
				if detalle.MovimientoOperativoId != nil {
					if _, err := AnularMovimientoOperativo(ctx, *detalle.MovimientoOperativoId, usuarioID, true); err != nil {
						return err
					}
				}
				if detalle.MovimientoRecuperoId != nil {
					if _, err := CuentaReversar(ctx, *detalle.MovimientoRecuperoId, usuarioID); err != nil {
						return err
					}
				}
				if err := planillaRevertirFaltantes(ctx, detalle.ID); err != nil {
					return err
				}
				if detalle.MovimientoAdelantoId != nil {
					if _, err := CuentaReversar(ctx, *detalle.MovimientoAdelantoId, usuarioID); err != nil {
						return err
					}
				}
				// Lo descontado vuelve a deberse: se le pagó de más al anular.
				if err := planillaRevertirAdelantos(ctx, detalle.ID); err != nil {
					return err
				}
			}
		}

		p.Estado = PlanillaAnulada
		if err := model.Save(ctx, &p.PlanillaSemanal); err != nil {
			return err
		}
		return db.AfterCommit(ctx, func(context.Context) error {
			tiemporeal.Avisar("planillas", "anulada", avisoPlanilla{p.ID})
			tiemporeal.Avisar("cierrescaja", "descuentoRevertido", avisoPlanilla{p.ID})
			tiemporeal.Avisar("adelantos", "descuentoRevertido", avisoPlanilla{p.ID})
			return nil
		})
	})
	if err != nil {
		return PlanillaRespuesta{}, err
	}
	return PlanillaObtener(ctx, id)
}

func planillaRevertirFaltantes(ctx context.Context, detalleID int64) error {
	aplicaciones, err := db.Select[models.PlanillaDescuento](ctx,
		"select * from PlanillaDescuentos where PlanillaDetalleId = ? order by Id", detalleID)
	if err != nil {
		return err
	}
	for i := range aplicaciones {
		descuentos, err := db.Select[models.DescuentoFaltante](ctx,
			"select * from DescuentosFaltante where Id = ? for update", aplicaciones[i].DescuentoFaltanteId)
		if err != nil {
			return err
		}
		if len(descuentos) > 0 {
			descuento := descuentos[0]
			descuento.MontoAplicado = descuento.MontoAplicado.Menos(aplicaciones[i].Monto)
			if descuento.Estado == DescuentoDescontado {
				descuento.Estado = DescuentoPendiente
			}
			if err := model.Save(ctx, &descuento); err != nil {
				return err
			}
		}
		if err := model.Delete(ctx, &aplicaciones[i]); err != nil {
			return err
		}
	}
	return nil
}

func planillaRevertirAdelantos(ctx context.Context, detalleID int64) error {
	aplicaciones, err := db.Select[models.PlanillaAdelanto](ctx,
		"select * from PlanillaAdelantos where PlanillaDetalleId = ? order by Id", detalleID)
	if err != nil {
		return err
	}
	for i := range aplicaciones {
		adelantos, err := db.Select[models.AdelantoEmpleado](ctx,
			"select * from AdelantosEmpleado where Id = ? for update", aplicaciones[i].AdelantoEmpleadoId)
		if err != nil {
			return err
		}
		if len(adelantos) > 0 {
			adelanto := adelantos[0]
			adelanto.MontoDescontado = adelanto.MontoDescontado.Menos(aplicaciones[i].Monto)
			if adelanto.Estado == AdelantoDescontado {
				adelanto.Estado = AdelantoPendiente
			}
			if err := model.Save(ctx, &adelanto); err != nil {
				return err
			}
		}
		if err := model.Delete(ctx, &aplicaciones[i]); err != nil {
			return err
		}
	}
	return nil
}

// planillaPorDias corre un cambio de asistencia o feriados con las planillas de esas semanas bloqueadas: si
// alguna ya está pagada lo rechaza (dejaría de cuadrar con la asistencia que pagó); las de borrador se ponen al día
// solas.
func planillaPorDias(ctx context.Context, dias []time.Time, cambio func(ctx context.Context) error) error {
	var semanas []net.Fecha
	for _, dia := range dias {
		lunes := planillaLunes(dia)
		if !slices.ContainsFunc(semanas, func(s net.Fecha) bool { return s.Equal(lunes) }) {
			semanas = append(semanas, net.Fecha{Time: lunes})
		}
	}

	var recalculadas []int64
	err := db.Transaction(ctx, func(ctx context.Context) error {
		var ids []int64
		if len(semanas) > 0 {
			var err error
			ids, err = db.Select[int64](ctx,
				"select Id from PlanillasSemanales where Desde in (?) and Estado <> ? order by Id",
				db.In(semanas), PlanillaAnulada)
			if err != nil {
				return err
			}
		}
		// Bloqueadas en orden, así dos cambios no se traban entre sí.
		var planillas []*planillaEnCurso
		for _, id := range ids {
			if err := planillaBloquear(ctx, id); err != nil {
				return err
			}
		}
		for _, id := range ids {
			p, err := planillaLeer(ctx, id)
			if err != nil {
				return err
			}
			if p != nil {
				planillas = append(planillas, p)
			}
		}
		for _, p := range planillas {
			if p.Estado == PlanillaPagada {
				return errores.Invalido("La semana del %s al %s ya está pagada: "+
					"anula su planilla si hay que corregir la asistencia o los feriados de esos días",
					p.Desde.Format("02/01"), p.Hasta.Format("02/01"))
			}
		}

		if err := cambio(ctx); err != nil {
			return err
		}

		// El borrador se pone al día solo: quien lo mira ve los montos nuevos sin tener que recalcular.
		for _, p := range planillas {
			if _, err := planillaRecalcular(ctx, p); err != nil {
				return err
			}
			recalculadas = append(recalculadas, p.ID)
		}
		return db.AfterCommit(ctx, func(context.Context) error {
			for _, id := range recalculadas {
				tiemporeal.Avisar("planillas", "recalculada", avisoPlanilla{id})
			}
			return nil
		})
	})
	return err
}

// planillaPorAdelantos corre un cambio de adelantos con los borradores bloqueados (nadie paga uno con el
// adelanto a medias) y los recalcula.
func planillaPorAdelantos(ctx context.Context, cambio func(ctx context.Context) error) error {
	var recalculadas []int64
	return db.Transaction(ctx, func(ctx context.Context) error {
		ids, err := db.Select[int64](ctx, "select Id from PlanillasSemanales where Estado = ? order by Id", PlanillaBorrador)
		if err != nil {
			return err
		}
		for _, id := range ids {
			if err := planillaBloquear(ctx, id); err != nil {
				return err
			}
		}

		if err := cambio(ctx); err != nil {
			return err
		}

		// Releídos tras el bloqueo: uno pudo pagarse mientras se esperaba, y ese ya no se toca.
		for _, id := range ids {
			p, err := planillaLeer(ctx, id)
			if err != nil {
				return err
			}
			if p == nil || p.Estado != PlanillaBorrador {
				continue
			}
			if _, err := planillaRecalcular(ctx, p); err != nil {
				return err
			}
			recalculadas = append(recalculadas, p.ID)
		}
		return db.AfterCommit(ctx, func(context.Context) error {
			for _, id := range recalculadas {
				tiemporeal.Avisar("planillas", "recalculada", avisoPlanilla{id})
			}
			return nil
		})
	})
}
