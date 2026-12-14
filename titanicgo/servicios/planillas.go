package servicios

// La planilla semanal de RR. HH. (PlanillaService en .NET): lo que cobra cada trabajador en una semana de lunes a
// domingo, armada desde su sueldo, la asistencia, los feriados, los faltantes de caja y los adelantos.

import (
	"context"
	"slices"
	"strings"
	"time"

	"go.laravel.com/db"
	"golang.org/x/text/collate"
	"golang.org/x/text/language"

	"app/models"
	"app/support/errores"
	"app/support/net"
)

// EstadoPlanilla de .NET.
const (
	PlanillaBorrador = "BORRADOR"
	PlanillaPagada   = "PAGADA"
	PlanillaAnulada  = "ANULADA"
)

// diasLaborables son lunes a sábado: el sueldo semanal paga estos días, así que uno vale un sexto.
const diasLaborables = 6

// categoriaPlanilla es CategoriaSistema.Planilla: el motivo de gasto con el que sale el pago.
const categoriaPlanilla = 6

type PlanillaRespuesta struct {
	ID                 int64                      `json:"id"`
	Desde              net.Fecha                  `json:"desde"`
	Hasta              net.Fecha                  `json:"hasta"`
	Estado             string                     `json:"estado"`
	CuentaFinancieraID *int64                     `json:"cuentaFinancieraId"`
	CuentaFinanciera   *string                    `json:"cuentaFinanciera"`
	FechaPago          *net.Fecha                 `json:"fechaPago"`
	TotalCostoLaboral  net.Decimal                `json:"totalCostoLaboral"`
	TotalFaltantes     net.Decimal                `json:"totalFaltantes"`
	TotalAdelantos     net.Decimal                `json:"totalAdelantos"`
	TotalNeto          net.Decimal                `json:"totalNeto"`
	FechasSinMarcar    []net.Fecha                `json:"fechasSinMarcar"`
	Detalle            []PlanillaDetalleRespuesta `json:"detalle"`
}

type PlanillaDetalleRespuesta struct {
	ID                     int64        `json:"id"`
	EmpleadoID             int64        `json:"empleadoId"`
	Empleado               string       `json:"empleado"`
	Documento              *string      `json:"documento"`
	Cargo                  *string      `json:"cargo"`
	SueldoSemanal          net.Decimal  `json:"sueldoSemanal"`
	DiasNoPagados          int64        `json:"diasNoPagados"`
	DiasSinMarcar          int64        `json:"diasSinMarcar"`
	DescuentoInasistencias net.Decimal  `json:"descuentoInasistencias"`
	ExtraFeriados          net.Decimal  `json:"extraFeriados"`
	Bonos                  net.Decimal  `json:"bonos"`
	OtrosDescuentos        net.Decimal  `json:"otrosDescuentos"`
	NotaAjuste             *string      `json:"notaAjuste"`
	DescuentoFaltantes     net.Decimal  `json:"descuentoFaltantes"`
	DescuentoAdelantos     net.Decimal  `json:"descuentoAdelantos"`
	AdelantosSugerido      net.Decimal  `json:"adelantosSugerido"`
	AdelantosManual        *net.Decimal `json:"adelantosManual"`
	AdelantosSaldo         net.Decimal  `json:"adelantosSaldo"`
	CostoLaboral           net.Decimal  `json:"costoLaboral"`
	Neto                   net.Decimal  `json:"neto"`
}

type PlanillaResumen struct {
	ID        int64       `json:"id" db:"Id"`
	Desde     net.Fecha   `json:"desde" db:"Desde"`
	Hasta     net.Fecha   `json:"hasta" db:"Hasta"`
	Estado    string      `json:"estado" db:"Estado"`
	Empleados int64       `json:"empleados" db:"Empleados"`
	TotalNeto net.Decimal `json:"totalNeto" db:"TotalNeto"`
	FechaPago *net.Fecha  `json:"fechaPago" db:"FechaPago"`
}

// PlanillaSemana es la planilla vigente de la semana de esa fecha; nil si todavía no se armó.
func PlanillaSemana(ctx context.Context, fecha time.Time) (*PlanillaRespuesta, error) {
	ids, err := db.Select[int64](ctx,
		"select Id from PlanillasSemanales where Desde = ? and Estado <> ? order by Id limit 1",
		net.Fecha{Time: planillaLunes(fecha)}, PlanillaAnulada)
	if err != nil || len(ids) == 0 {
		return nil, err
	}
	p, err := PlanillaObtener(ctx, ids[0])
	if err != nil {
		return nil, err
	}
	return &p, nil
}

// PlanillaHistorial cuenta y suma en la base; el neto va con la misma cuenta que el de cada línea (el costo
// laboral sin bajar de cero, menos faltantes y adelantos).
func PlanillaHistorial(ctx context.Context) ([]PlanillaResumen, error) {
	lista, err := db.Select[PlanillaResumen](ctx, `select p.Id, p.Desde, p.Hasta, p.Estado,
			(select count(*) from PlanillaDetalles d where d.PlanillaSemanalId = p.Id) as Empleados,
			coalesce((select sum(
				case when d.SueldoSemanal - d.DescuentoInasistencias + d.ExtraFeriados + d.Bonos - d.OtrosDescuentos > 0
					then d.SueldoSemanal - d.DescuentoInasistencias + d.ExtraFeriados + d.Bonos - d.OtrosDescuentos
					else 0 end - d.DescuentoFaltantes - d.DescuentoAdelantos)
				from PlanillaDetalles d where d.PlanillaSemanalId = p.Id), 0) as TotalNeto,
			p.FechaPago
		from PlanillasSemanales p
		order by p.Desde desc, p.Id desc`)
	if lista == nil {
		lista = []PlanillaResumen{}
	}
	return lista, err
}

// PlanillaCuentas son las cuentas activas de las que puede salir el pago.
func PlanillaCuentas(ctx context.Context) ([]CuentaDestino, error) {
	lista, err := db.Select[CuentaDestino](ctx, `select Id, Nombre, Naturaleza,
			(Naturaleza = ? and UsuarioResponsableId is null) as EsBoveda
		from CuentasFinancieras where Activo = 1
		order by Naturaleza, Nombre`, CuentaNaturalezaCaja)
	if lista == nil {
		lista = []CuentaDestino{}
	}
	return lista, err
}

// PlanillaObtener es la planilla con su detalle y, en borrador, los días en que a alguien le falta su marca.
func PlanillaObtener(ctx context.Context, id int64) (PlanillaRespuesta, error) {
	planillas, err := db.Select[models.PlanillaSemanal](ctx, "select * from PlanillasSemanales where Id = ?", id)
	if err != nil {
		return PlanillaRespuesta{}, err
	}
	if len(planillas) == 0 {
		return PlanillaRespuesta{}, errores.NoEncontrado("No existe la planilla %d", id)
	}
	p := planillas[0]
	detalles, err := db.Select[models.PlanillaDetalle](ctx,
		"select * from PlanillaDetalles where PlanillaSemanalId = ? order by Id", id)
	if err != nil {
		return PlanillaRespuesta{}, err
	}
	empleados, err := planillaEmpleados(ctx, detalles)
	if err != nil {
		return PlanillaRespuesta{}, err
	}

	r := PlanillaRespuesta{
		ID: p.ID, Desde: p.Desde, Hasta: p.Hasta, Estado: p.Estado,
		CuentaFinancieraID: p.CuentaFinancieraId, FechaPago: p.FechaPago,
		TotalCostoLaboral: net.DeEntero(0), TotalFaltantes: net.DeEntero(0),
		TotalAdelantos: net.DeEntero(0), TotalNeto: net.DeEntero(0),
		FechasSinMarcar: []net.Fecha{}, Detalle: []PlanillaDetalleRespuesta{},
	}
	if p.CuentaFinancieraId != nil {
		nombres, err := db.Select[string](ctx, "select Nombre from CuentasFinancieras where Id = ?", *p.CuentaFinancieraId)
		if err != nil {
			return PlanillaRespuesta{}, err
		}
		if len(nombres) > 0 {
			r.CuentaFinanciera = &nombres[0]
		}
	}

	orden := slices.Clone(detalles)
	cultura := collate.New(language.Spanish)
	slices.SortStableFunc(orden, func(a, b models.PlanillaDetalle) int {
		ea, eb := empleados[a.EmpleadoId], empleados[b.EmpleadoId]
		if c := cultura.CompareString(ea.Apellidos, eb.Apellidos); c != 0 {
			return c
		}
		return cultura.CompareString(ea.Nombres, eb.Nombres)
	})
	for _, d := range orden {
		e := empleados[d.EmpleadoId]
		var documento *string
		if e.ID != 0 {
			documento = &e.Documento
		}
		fila := PlanillaDetalleRespuesta{
			ID: d.ID, EmpleadoID: d.EmpleadoId, Empleado: planillaNombre(e), Documento: documento, Cargo: e.Cargo,
			SueldoSemanal: d.SueldoSemanal, DiasNoPagados: d.DiasNoPagados, DiasSinMarcar: d.DiasSinMarcar,
			DescuentoInasistencias: d.DescuentoInasistencias, ExtraFeriados: d.ExtraFeriados,
			Bonos: d.Bonos, OtrosDescuentos: d.OtrosDescuentos, NotaAjuste: d.NotaAjuste,
			DescuentoFaltantes: d.DescuentoFaltantes, DescuentoAdelantos: d.DescuentoAdelantos,
			AdelantosSugerido: d.AdelantosSugerido, AdelantosManual: d.AdelantosManual,
			AdelantosSaldo: d.AdelantosSaldo, CostoLaboral: planillaCosto(d), Neto: planillaNeto(d),
		}
		r.Detalle = append(r.Detalle, fila)
		r.TotalCostoLaboral = r.TotalCostoLaboral.Mas(fila.CostoLaboral)
		r.TotalFaltantes = r.TotalFaltantes.Mas(fila.DescuentoFaltantes)
		r.TotalAdelantos = r.TotalAdelantos.Mas(fila.DescuentoAdelantos)
		r.TotalNeto = r.TotalNeto.Mas(fila.Neto)
	}

	if p.Estado != PlanillaBorrador || len(detalles) == 0 {
		return r, nil
	}
	ids := make([]int64, len(detalles))
	for i, d := range detalles {
		ids[i] = d.EmpleadoId
	}
	semana, err := planillaDatosSemana(ctx, ids, p.Desde.Time)
	if err != nil {
		return PlanillaRespuesta{}, err
	}
	var dias []time.Time
	for _, d := range detalles {
		e, ok := empleados[d.EmpleadoId]
		if !ok {
			continue
		}
		for _, dia := range planillaDiasSinMarcar(e, p.Desde.Time, semana.de(d.EmpleadoId), semana.feriados) {
			if !slices.ContainsFunc(dias, dia.Equal) {
				dias = append(dias, dia)
			}
		}
	}
	slices.SortFunc(dias, func(a, b time.Time) int { return a.Compare(b) })
	for _, dia := range dias {
		r.FechasSinMarcar = append(r.FechasSinMarcar, net.Fecha{Time: dia})
	}
	return r, nil
}

// planillaEmpleados son los empleados de esas líneas, por id.
func planillaEmpleados(ctx context.Context, detalles []models.PlanillaDetalle) (map[int64]models.Empleado, error) {
	porID := map[int64]models.Empleado{}
	if len(detalles) == 0 {
		return porID, nil
	}
	ids := make([]int64, len(detalles))
	for i, d := range detalles {
		ids[i] = d.EmpleadoId
	}
	lista, err := db.Select[models.Empleado](ctx, "select * from Empleados where Id in (?)", db.In(ids))
	for _, e := range lista {
		porID[e.ID] = e
	}
	return porID, err
}

// planillaNombre es Empleado.NombreCompleto.
func planillaNombre(e models.Empleado) string {
	if e.ID == 0 {
		return ""
	}
	return strings.TrimSpace(e.Nombres + " " + e.Apellidos)
}

// planillaCosto es PlanillaDetalle.CostoLaboral: lo que cuesta su semana, sin bajar de cero. Math.Max(0, x) de
// .NET devuelve el 0 literal (sin decimales) cuando x no pasa de cero.
func planillaCosto(d models.PlanillaDetalle) net.Decimal {
	x := d.SueldoSemanal.Menos(d.DescuentoInasistencias).Mas(d.ExtraFeriados).Mas(d.Bonos).Menos(d.OtrosDescuentos)
	if x.Signo() > 0 {
		return x
	}
	return net.DeEntero(0)
}

// planillaNeto es lo que recibe en mano: el costo menos lo que se le descuenta.
func planillaNeto(d models.PlanillaDetalle) net.Decimal {
	return planillaCosto(d).Menos(d.DescuentoFaltantes).Menos(d.DescuentoAdelantos)
}

// planillaLunes es el lunes de la semana de esa fecha.
func planillaLunes(fecha time.Time) time.Time {
	dia := time.Date(fecha.Year(), fecha.Month(), fecha.Day(), 0, 0, 0, 0, time.UTC)
	return dia.AddDate(0, 0, -((int(dia.Weekday()) + 6) % 7))
}
