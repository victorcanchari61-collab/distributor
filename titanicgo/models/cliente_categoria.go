// Code generated from the distributor schema. Edit freely: it is not regenerated.

package models

import (
	"strconv"

	"app/support/net"
)

type ClienteCategoria struct {
	ID        int64       `json:"id" db:"Id"`
	CalculoId int64       `json:"calculoId" db:"CalculoId"`
	ClienteId int64       `json:"clienteId" db:"ClienteId"`
	Codigo    string      `json:"codigo" db:"Codigo"`
	Monto     net.Decimal `json:"monto" db:"Monto"`
}

func (ClienteCategoria) TableName() string { return "ClientesCategoria" }

// Entidad es el nombre con el que la auditoría registra este modelo (el de la clase en .NET).
func (ClienteCategoria) Entidad() string { return "ClienteCategoria" }

func (m ClienteCategoria) Clave() string { return strconv.FormatInt(m.ID, 10) }
