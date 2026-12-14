package servicios

import (
	"context"
	"slices"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/support/net"
)

// planillaEnCurso es una planilla leída para cambiarla, con sus líneas en el orden en que se crearon.
type planillaEnCurso struct {
	models.PlanillaSemanal
	detalle  []*models.PlanillaDetalle
	guardado map[int64]models.PlanillaDetalle // cada línea como está en la base, para reescribir solo las que cambian
}

// semanaDatos son la asistencia vigente y los feriados de una semana (lunes a domingo).
type semanaDatos struct {
	asistencias []models.Asistencia
	feriados    []models.Feriado
}

func (s semanaDatos) de(empleadoID int64) []models.Asistencia {
	var suyas []models.Asistencia
	for _, a := range s.asistencias {
		if a.EmpleadoId == empleadoID {
			suyas = append(suyas, a)
		}
	}
	return suyas
}

// faltanteDe es un faltante pendiente con el empleado al que se le descuenta (el faltante es de un usuario).
type faltanteDe struct {
	empleadoID int64
	descuento  *models.DescuentoFaltante
}

// planillaBloquear toma la fila de la planilla hasta que termine la transacción: quien llegue después espera aquí.
func planillaBloquear(ctx context.Context, id int64) error {
	_, err := db.Select[int64](ctx, "select Id from PlanillasSemanales where Id = ? for update", id)
	return err
}

// planillaLeer lee la planilla con su detalle; se lee después de bloquearla, con lectura bloqueante para traer lo
// último que guardó quien la tenía tomada. nil si no existe.
func planillaLeer(ctx context.Context, id int64) (*planillaEnCurso, error) {
	planillas, err := db.Select[models.PlanillaSemanal](ctx,
		"select * from PlanillasSemanales where Id = ? for update", id)
	if err != nil || len(planillas) == 0 {
		return nil, err
	}
	detalles, err := db.Select[models.PlanillaDetalle](ctx,
		"select * from PlanillaDetalles where PlanillaSemanalId = ? order by Id for update", id)
	if err != nil {
		return nil, err
	}
	p := &planillaEnCurso{PlanillaSemanal: planillas[0], guardado: map[int64]models.PlanillaDetalle{}}
	for i := range detalles {
		p.detalle = append(p.detalle, &detalles[i])
		p.guardado[detalles[i].ID] = detalles[i]
	}
	return p, nil
}

// planillaRecalcular rehace cada línea con lo que hay ahora (quién entra, su asistencia, los feriados, sus
// faltantes y adelantos), conserva los bonos y descuentos a mano y lo guarda. Devuelve si algo de lo que se paga
// cambió.
func planillaRecalcular(ctx context.Context, p *planillaEnCurso) (bool, error) {
	lunes, domingo := p.Desde.Time, p.Hasta.Time
	antes := planillaHuella(p.detalle)

	// Por sus fechas y no solo por estar activo: quien cesó a mitad de semana y ya se desactivó cobra los días que
	// trabajó. Desactivado sin fecha de cese no entra: no se sabe hasta cuándo.
	empleados, err := db.Select[models.Empleado](ctx, `select * from Empleados
		where (Activo = 1 or FechaCese is not null) and SueldoSemanal > 0
			and (FechaIngreso is null or FechaIngreso <= ?) and (FechaCese is null or FechaCese >= ?)
		order by Id`, net.Fecha{Time: domingo}, net.Fecha{Time: lunes})
	if err != nil {
		return false, err
	}
	ids := make([]int64, len(empleados))
	for i, e := range empleados {
		ids[i] = e.ID
	}

	semana, err := planillaDatosSemana(ctx, ids, lunes)
	if err != nil {
		return false, err
	}
	faltantes, err := planillaFaltantes(ctx, ids, false)
	if err != nil {
		return false, err
	}
	pendientes := map[int64]net.Decimal{}
	for _, f := range faltantes {
		previo, ok := pendientes[f.empleadoID]
		if !ok {
			previo = net.DeEntero(0)
		}
		pendientes[f.empleadoID] = previo.Mas(faltanteSaldo(f.descuento))
	}
	adelantos, err := planillaAdelantos(ctx, ids, false)
	if err != nil {
		return false, err
	}

	// Quien ya no entra (se le quitó el sueldo, cesó) sale de la planilla.
	var quedan []*models.PlanillaDetalle
	for _, d := range p.detalle {
		if slices.Contains(ids, d.EmpleadoId) {
			quedan = append(quedan, d)
			continue
		}
		if err := model.Delete(ctx, d); err != nil {
			return false, err
		}
	}
	p.detalle = quedan

	for _, e := range empleados {
		var detalle *models.PlanillaDetalle
		for _, d := range p.detalle {
			if d.EmpleadoId == e.ID {
				detalle = d
				break
			}
		}
		nuevo := detalle == nil
		if nuevo {
			detalle = &models.PlanillaDetalle{PlanillaSemanalId: p.ID, EmpleadoId: e.ID,
				Bonos: net.DeEntero(0), OtrosDescuentos: net.DeEntero(0)}
			p.detalle = append(p.detalle, detalle)
		}

		planillaCalcular(detalle, e, lunes, semana.de(e.ID), semana.feriados)
		pendiente, ok := pendientes[e.ID]
		if !ok {
			pendiente = net.DeEntero(0)
		}
		detalle.DescuentoFaltantes = planillaMenor(pendiente, planillaCosto(*detalle))
		suyos := []*models.AdelantoEmpleado{}
		for _, a := range adelantos {
			if a.EmpleadoId == e.ID {
				suyos = append(suyos, a)
			}
		}
		planillaCalcularAdelantos(detalle, suyos, lunes)
		planillaNormalizar(detalle)

		switch {
		case nuevo:
			if err := model.Create(ctx, detalle); err != nil {
				return false, err
			}
		case !planillaIguales(p.guardado[detalle.ID], *detalle):
			if err := model.Save(ctx, detalle); err != nil {
				return false, err
			}
		}
		p.guardado[detalle.ID] = *detalle
	}

	return !slices.Equal(planillaHuella(p.detalle), antes), nil
}

// planillaHuella es lo que cuenta de cada línea para saber si un recálculo cambió lo que se paga.
func planillaHuella(detalle []*models.PlanillaDetalle) []string {
	orden := slices.Clone(detalle)
	slices.SortStableFunc(orden, func(a, b *models.PlanillaDetalle) int { return int(a.EmpleadoId - b.EmpleadoId) })
	huella := make([]string, len(orden))
	for i, d := range orden {
		huella[i] = net.DeEntero(d.EmpleadoId).String() + "|" + d.SueldoSemanal.Round(2).String() + "|" +
			net.DeEntero(d.DiasNoPagados).String() + "|" + net.DeEntero(d.DiasSinMarcar).String() + "|" +
			d.DescuentoInasistencias.Round(2).String() + "|" + d.ExtraFeriados.Round(2).String() + "|" +
			d.DescuentoFaltantes.Round(2).String() + "|" + d.DescuentoAdelantos.Round(2).String()
	}
	return huella
}

// planillaIguales dice si una línea quedó con los mismos valores (para no reescribirla ni auditarla en vano).
func planillaIguales(a, b models.PlanillaDetalle) bool {
	iguales := func(x, y net.Decimal) bool { return x.Cmp(y.Decimal) == 0 }
	manual := (a.AdelantosManual == nil) == (b.AdelantosManual == nil) &&
		(a.AdelantosManual == nil || iguales(*a.AdelantosManual, *b.AdelantosManual))
	nota := (a.NotaAjuste == nil) == (b.NotaAjuste == nil) && (a.NotaAjuste == nil || *a.NotaAjuste == *b.NotaAjuste)
	return manual && nota && a.DiasNoPagados == b.DiasNoPagados && a.DiasSinMarcar == b.DiasSinMarcar &&
		iguales(a.SueldoSemanal, b.SueldoSemanal) && iguales(a.DescuentoInasistencias, b.DescuentoInasistencias) &&
		iguales(a.ExtraFeriados, b.ExtraFeriados) && iguales(a.Bonos, b.Bonos) &&
		iguales(a.OtrosDescuentos, b.OtrosDescuentos) && iguales(a.DescuentoFaltantes, b.DescuentoFaltantes) &&
		iguales(a.AdelantosSaldo, b.AdelantosSaldo) && iguales(a.AdelantosSugerido, b.AdelantosSugerido) &&
		iguales(a.DescuentoAdelantos, b.DescuentoAdelantos)
}

// planillaNormalizar deja los montos con los dos decimales de su columna, como quedan al volver a leerlos.
func planillaNormalizar(d *models.PlanillaDetalle) {
	for _, m := range []*net.Decimal{&d.SueldoSemanal, &d.DescuentoInasistencias, &d.ExtraFeriados, &d.Bonos,
		&d.OtrosDescuentos, &d.DescuentoFaltantes, &d.AdelantosSaldo, &d.AdelantosSugerido, &d.DescuentoAdelantos} {
		*m = planillaDos(*m)
	}
	if d.AdelantosManual != nil {
		v := planillaDos(*d.AdelantosManual)
		d.AdelantosManual = &v
	}
}

func planillaDos(v net.Decimal) net.Decimal { return net.Decimal{Decimal: v.Redondear(2).Round(2)} }

func planillaMenor(a, b net.Decimal) net.Decimal {
	if a.Cmp(b.Decimal) < 0 {
		return a
	}
	return b
}

func planillaMayor(a, b net.Decimal) net.Decimal {
	if a.Cmp(b.Decimal) >= 0 {
		return a
	}
	return b
}

func faltanteSaldo(d *models.DescuentoFaltante) net.Decimal { return d.Monto.Menos(d.MontoAplicado) }

func adelantoSaldo(a *models.AdelantoEmpleado) net.Decimal { return a.Monto.Menos(a.MontoDescontado) }

// planillaDatosSemana son la asistencia vigente de esos empleados y los feriados de esa semana.
func planillaDatosSemana(ctx context.Context, empleadoIDs []int64, lunes time.Time) (semanaDatos, error) {
	fin := lunes.AddDate(0, 0, 7)
	var s semanaDatos
	if len(empleadoIDs) > 0 {
		asistencias, err := db.Select[models.Asistencia](ctx, `select * from Asistencias
			where Anulado = 0 and EmpleadoId in (?) and Fecha >= ? and Fecha < ? order by Id`,
			db.In(empleadoIDs), net.Fecha{Time: lunes}, net.Fecha{Time: fin})
		if err != nil {
			return s, err
		}
		s.asistencias = asistencias
	}
	feriados, err := db.Select[models.Feriado](ctx,
		"select * from Feriados where Fecha >= ? and Fecha < ? order by Id", net.Fecha{Time: lunes}, net.Fecha{Time: fin})
	s.feriados = feriados
	return s, err
}

// planillaFaltantes son los faltantes pendientes de esos empleados, del más viejo al más nuevo. Con bloquear, se
// leen tomados porque el pago los va a descontar.
func planillaFaltantes(ctx context.Context, empleadoIDs []int64, bloquear bool) ([]faltanteDe, error) {
	if len(empleadoIDs) == 0 {
		return nil, nil
	}
	type usuarioDe struct {
		ID         int64 `db:"Id"`
		EmpleadoID int64 `db:"EmpleadoId"`
	}
	usuarios, err := db.Select[usuarioDe](ctx,
		"select Id, EmpleadoId from Usuarios where EmpleadoId in (?)", db.In(empleadoIDs))
	if err != nil || len(usuarios) == 0 {
		return nil, err
	}
	empleadoDe := map[int64]int64{}
	usuarioIDs := make([]int64, len(usuarios))
	for i, u := range usuarios {
		empleadoDe[u.ID] = u.EmpleadoID
		usuarioIDs[i] = u.ID
	}
	consulta := "select * from DescuentosFaltante where Estado = ? and UsuarioId in (?) order by Id"
	if bloquear {
		consulta += " for update"
	}
	descuentos, err := db.Select[models.DescuentoFaltante](ctx, consulta, DescuentoPendiente, db.In(usuarioIDs))
	if err != nil {
		return nil, err
	}
	lista := make([]faltanteDe, len(descuentos))
	for i := range descuentos {
		lista[i] = faltanteDe{empleadoID: empleadoDe[descuentos[i].UsuarioId], descuento: &descuentos[i]}
	}
	return lista, nil
}

// planillaAdelantos son los adelantos con saldo de esos empleados, del más viejo al más nuevo.
func planillaAdelantos(ctx context.Context, empleadoIDs []int64, bloquear bool) ([]*models.AdelantoEmpleado, error) {
	if len(empleadoIDs) == 0 {
		return nil, nil
	}
	consulta := "select * from AdelantosEmpleado where Estado = ? and EmpleadoId in (?) order by Fecha, Id"
	if bloquear {
		consulta += " for update"
	}
	adelantos, err := db.Select[models.AdelantoEmpleado](ctx, consulta, AdelantoPendiente, db.In(empleadoIDs))
	if err != nil {
		return nil, err
	}
	lista := make([]*models.AdelantoEmpleado, len(adelantos))
	for i := range adelantos {
		lista[i] = &adelantos[i]
	}
	return lista, nil
}

// planillaFueraDeContrato dice si ese día todavía no había entrado, o ya había cesado.
func planillaFueraDeContrato(e models.Empleado, dia time.Time) bool {
	if e.FechaIngreso != nil && dia.Before(planillaDia(e.FechaIngreso.Time)) {
		return true
	}
	return e.FechaCese != nil && dia.After(planillaDia(e.FechaCese.Time))
}

func planillaDia(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
}

func planillaEsFeriado(feriados []models.Feriado, dia time.Time) bool {
	return slices.ContainsFunc(feriados, func(f models.Feriado) bool { return planillaDia(f.Fecha.Time).Equal(dia) })
}

// planillaEstadoDel es la marca de asistencia de ese día; vacío si no hay.
func planillaEstadoDel(asistencias []models.Asistencia, dia time.Time) string {
	for _, a := range asistencias {
		if planillaDia(a.Fecha.Time).Equal(dia) {
			return a.Estado
		}
	}
	return ""
}

// planillaDiasSinMarcar son los días de lunes a sábado, dentro de su contrato y que no son feriado, sin marca.
func planillaDiasSinMarcar(e models.Empleado, lunes time.Time, asistencias []models.Asistencia,
	feriados []models.Feriado) []time.Time {
	var dias []time.Time
	for i := range diasLaborables {
		dia := lunes.AddDate(0, 0, i)
		if planillaFueraDeContrato(e, dia) || planillaEsFeriado(feriados, dia) {
			continue
		}
		if !slices.ContainsFunc(asistencias, func(a models.Asistencia) bool { return planillaDia(a.Fecha.Time).Equal(dia) }) {
			dias = append(dias, dia)
		}
	}
	return dias
}

// planillaCalcular es el sueldo menos los días de lunes a sábado que no se pagan (fuera de su contrato, falta o
// permiso), más lo extra por feriados trabajados (se pagan doble). Un feriado no descuenta: es no laborable pero
// pagado, siempre que ese día ya trabajara aquí.
func planillaCalcular(d *models.PlanillaDetalle, e models.Empleado, lunes time.Time, asistencias []models.Asistencia,
	feriados []models.Feriado) {
	sueldo := net.DeEntero(0)
	if e.SueldoSemanal != nil {
		sueldo = *e.SueldoSemanal
	}
	valorDia := net.Decimal{Decimal: sueldo.Div(net.DeEntero(diasLaborables).Decimal, 24)}

	noPagados := int64(0)
	for i := range diasLaborables {
		dia := lunes.AddDate(0, 0, i)
		// El contrato va primero: un feriado de antes de que entrara tampoco se le paga.
		if planillaFueraDeContrato(e, dia) {
			noPagados++
			continue
		}
		if planillaEsFeriado(feriados, dia) {
			continue
		}
		if estado := planillaEstadoDel(asistencias, dia); estado == asistenciaFalta || estado == asistenciaPermiso {
			noPagados++
		}
	}

	// Si el feriado cae de lunes a sábado, el sueldo ya incluye ese día y se suma uno más; si cae domingo, que no
	// está en el sueldo, se suman los dos.
	extra := net.DeEntero(0)
	for _, f := range feriados {
		dia := planillaDia(f.Fecha.Time)
		if planillaFueraDeContrato(e, dia) {
			continue
		}
		if estado := planillaEstadoDel(asistencias, dia); estado == asistenciaPresente || estado == asistenciaTardanza {
			veces := int64(2)
			if int(dia.Sub(lunes).Hours()/24) < diasLaborables {
				veces = 1
			}
			extra = extra.Mas(valorDia.Por(net.DeEntero(veces)))
		}
	}

	d.SueldoSemanal = sueldo
	d.DiasNoPagados = noPagados
	d.DiasSinMarcar = int64(len(planillaDiasSinMarcar(e, lunes, asistencias, feriados)))
	d.DescuentoInasistencias = valorDia.Por(net.DeEntero(noPagados)).Redondear(2)
	d.ExtraFeriados = extra.Redondear(2)
}

// planillaCalcularAdelantos es cuánto descontarle de sus adelantos esta semana: lo que le toca (todo, o la cuota,
// de los que ya empezaron a descontarse) salvo que se haya puesto otro monto a mano; nunca más de lo que debe, ni
// más de lo que le queda por cobrar después de los faltantes.
func planillaCalcularAdelantos(d *models.PlanillaDetalle, suyos []*models.AdelantoEmpleado, lunes time.Time) {
	saldo, sugerido := net.DeEntero(0), net.DeEntero(0)
	for _, a := range suyos {
		saldo = saldo.Mas(adelantoSaldo(a))
		if !a.DescontarDesde.After(lunes) {
			tope := adelantoSaldo(a)
			if a.CuotaSemanal != nil {
				tope = *a.CuotaSemanal
			}
			sugerido = sugerido.Mas(planillaMenor(tope, adelantoSaldo(a)))
		}
	}
	d.AdelantosSaldo, d.AdelantosSugerido = saldo, sugerido

	pedido := sugerido
	if d.AdelantosManual != nil {
		pedido = *d.AdelantosManual
	}
	pedido = planillaMenor(pedido, saldo)
	disponible := planillaMayor(net.DeEntero(0), planillaCosto(*d).Menos(d.DescuentoFaltantes))
	d.DescuentoAdelantos = planillaMenor(pedido, disponible)
}

// planillaAplicarAdelantos reparte lo que se descuenta entre sus adelantos: primero lo que a cada uno le toca esta
// semana, del más viejo al más nuevo; si se ajustó para descontar más, lo que sobra sale de los más viejos.
// Devuelve las aplicaciones en el orden en que se hicieron, y deja en la línea lo aplicado.
func planillaAplicarAdelantos(d *models.PlanillaDetalle, suyos []*models.AdelantoEmpleado,
	lunes time.Time) []*models.PlanillaAdelanto {
	porAplicar := d.DescuentoAdelantos
	var aplicaciones []*models.PlanillaAdelanto

	aplicar := func(a *models.AdelantoEmpleado, tope net.Decimal) {
		monto := planillaMenor(planillaMenor(tope, adelantoSaldo(a)), porAplicar)
		if monto.Signo() <= 0 {
			return
		}
		a.MontoDescontado = a.MontoDescontado.Mas(monto)
		if adelantoSaldo(a).Signo() <= 0 {
			a.Estado = AdelantoDescontado
		}
		var aplicacion *models.PlanillaAdelanto
		for _, x := range aplicaciones {
			if x.AdelantoEmpleadoId == a.ID {
				aplicacion = x
			}
		}
		if aplicacion == nil {
			aplicaciones = append(aplicaciones, &models.PlanillaAdelanto{PlanillaDetalleId: d.ID,
				AdelantoEmpleadoId: a.ID, Monto: monto})
		} else {
			aplicacion.Monto = aplicacion.Monto.Mas(monto)
		}
		porAplicar = porAplicar.Menos(monto)
	}

	for _, a := range suyos {
		if !a.DescontarDesde.After(lunes) {
			tope := adelantoSaldo(a)
			if a.CuotaSemanal != nil {
				tope = *a.CuotaSemanal
			}
			aplicar(a, tope)
		}
	}
	for _, a := range suyos {
		aplicar(a, adelantoSaldo(a))
	}
	d.DescuentoAdelantos = d.DescuentoAdelantos.Menos(porAplicar)
	return aplicaciones
}
