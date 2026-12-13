// Code generated from the distributor schema. Edit freely: it is not regenerated.

package models

import (
	"strconv"

	"app/support/net"
)

type ConsumoCapa struct {
	ID            int64       `json:"id" db:"Id"`
	MovimientoId  int64       `json:"movimientoId" db:"MovimientoId"`
	CapaId        int64       `json:"capaId" db:"CapaId"`
	Cantidad      net.Decimal `json:"cantidad" db:"Cantidad"`
	CostoUnitario net.Decimal `json:"costoUnitario" db:"CostoUnitario"`
}

func (ConsumoCapa) TableName() string { return "ConsumosCapa" }

// Entidad es el nombre con el que la auditoría registra este modelo (el de la clase en .NET).
func (ConsumoCapa) Entidad() string { return "ConsumoCapa" }

func (m ConsumoCapa) Clave() string { return strconv.FormatInt(m.ID, 10) }
