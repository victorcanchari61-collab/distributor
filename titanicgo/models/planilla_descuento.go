// Code generated from the distributor schema. Edit freely: it is not regenerated.

package models

import (
	"strconv"

	"app/support/net"
)

type PlanillaDescuento struct {
	ID                  int64       `json:"id" db:"Id"`
	PlanillaDetalleId   int64       `json:"planillaDetalleId" db:"PlanillaDetalleId"`
	DescuentoFaltanteId int64       `json:"descuentoFaltanteId" db:"DescuentoFaltanteId"`
	Monto               net.Decimal `json:"monto" db:"Monto"`
}

func (PlanillaDescuento) TableName() string { return "PlanillaDescuentos" }

// Entidad es el nombre con el que la auditoría registra este modelo (el de la clase en .NET).
func (PlanillaDescuento) Entidad() string { return "PlanillaDescuento" }

func (m PlanillaDescuento) Clave() string { return strconv.FormatInt(m.ID, 10) }
