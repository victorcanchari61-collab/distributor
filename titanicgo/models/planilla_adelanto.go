// Code generated from the distributor schema. Edit freely: it is not regenerated.

package models

import (
	"strconv"

	"app/support/net"
)

type PlanillaAdelanto struct {
	ID                 int64       `json:"id" db:"Id"`
	PlanillaDetalleId  int64       `json:"planillaDetalleId" db:"PlanillaDetalleId"`
	AdelantoEmpleadoId int64       `json:"adelantoEmpleadoId" db:"AdelantoEmpleadoId"`
	Monto              net.Decimal `json:"monto" db:"Monto"`
}

func (PlanillaAdelanto) TableName() string { return "PlanillaAdelantos" }

// Entidad es el nombre con el que la auditoría registra este modelo (el de la clase en .NET).
func (PlanillaAdelanto) Entidad() string { return "PlanillaAdelanto" }

func (m PlanillaAdelanto) Clave() string { return strconv.FormatInt(m.ID, 10) }
