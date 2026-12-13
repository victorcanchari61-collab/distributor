// Code generated from the distributor schema. Edit freely: it is not regenerated.

package models

import (
	"strconv"

	"app/support/net"
)

type PlanillaDetalle struct {
	ID                     int64        `json:"id" db:"Id"`
	PlanillaSemanalId      int64        `json:"planillaSemanalId" db:"PlanillaSemanalId"`
	EmpleadoId             int64        `json:"empleadoId" db:"EmpleadoId"`
	SueldoSemanal          net.Decimal  `json:"sueldoSemanal" db:"SueldoSemanal"`
	DiasNoPagados          int64        `json:"diasNoPagados" db:"DiasNoPagados"`
	DescuentoInasistencias net.Decimal  `json:"descuentoInasistencias" db:"DescuentoInasistencias"`
	ExtraFeriados          net.Decimal  `json:"extraFeriados" db:"ExtraFeriados"`
	Bonos                  net.Decimal  `json:"bonos" db:"Bonos"`
	OtrosDescuentos        net.Decimal  `json:"otrosDescuentos" db:"OtrosDescuentos"`
	NotaAjuste             *string      `json:"notaAjuste" db:"NotaAjuste"`
	DescuentoFaltantes     net.Decimal  `json:"descuentoFaltantes" db:"DescuentoFaltantes"`
	MovimientoOperativoId  *int64       `json:"movimientoOperativoId" db:"MovimientoOperativoId"`
	MovimientoRecuperoId   *int64       `json:"movimientoRecuperoId" db:"MovimientoRecuperoId"`
	DiasSinMarcar          int64        `json:"diasSinMarcar" db:"DiasSinMarcar"`
	AdelantosManual        *net.Decimal `json:"adelantosManual" db:"AdelantosManual"`
	AdelantosSaldo         net.Decimal  `json:"adelantosSaldo" db:"AdelantosSaldo"`
	AdelantosSugerido      net.Decimal  `json:"adelantosSugerido" db:"AdelantosSugerido"`
	DescuentoAdelantos     net.Decimal  `json:"descuentoAdelantos" db:"DescuentoAdelantos"`
	MovimientoAdelantoId   *int64       `json:"movimientoAdelantoId" db:"MovimientoAdelantoId"`
}

func (PlanillaDetalle) TableName() string { return "PlanillaDetalles" }

// Entidad es el nombre con el que la auditoría registra este modelo (el de la clase en .NET).
func (PlanillaDetalle) Entidad() string { return "PlanillaDetalle" }

func (m PlanillaDetalle) Clave() string { return strconv.FormatInt(m.ID, 10) }
