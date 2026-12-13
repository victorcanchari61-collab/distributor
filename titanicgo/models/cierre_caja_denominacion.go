// Code generated from the distributor schema. Edit freely: it is not regenerated.

package models

import (
	"strconv"

	"app/support/net"
)

type CierreCajaDenominacion struct {
	ID           int64       `json:"id" db:"Id"`
	CierreCajaId int64       `json:"cierreCajaId" db:"CierreCajaId"`
	Valor        net.Decimal `json:"valor" db:"Valor"`
	Cantidad     int64       `json:"cantidad" db:"Cantidad"`
}

func (CierreCajaDenominacion) TableName() string { return "CierreCajaDenominaciones" }

// Entidad es el nombre con el que la auditoría registra este modelo (el de la clase en .NET).
func (CierreCajaDenominacion) Entidad() string { return "CierreCajaDenominacion" }

func (m CierreCajaDenominacion) Clave() string { return strconv.FormatInt(m.ID, 10) }
