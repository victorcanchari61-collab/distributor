// Code generated from the distributor schema. Edit freely: it is not regenerated.

package models

import (
	"strconv"

	"app/support/net"
)

type DeudaAnteriorDetalle struct {
	ID              int64       `json:"id" db:"Id"`
	DeudaAnteriorId int64       `json:"deudaAnteriorId" db:"DeudaAnteriorId"`
	Producto        string      `json:"producto" db:"Producto"`
	Unidad          *string     `json:"unidad" db:"Unidad"`
	Cantidad        net.Decimal `json:"cantidad" db:"Cantidad"`
	Precio          net.Decimal `json:"precio" db:"Precio"`
	Subtotal        net.Decimal `json:"subtotal" db:"Subtotal"`
}

func (DeudaAnteriorDetalle) TableName() string { return "DeudaAnteriorDetalle" }

// Entidad es el nombre con el que la auditoría registra este modelo (el de la clase en .NET).
func (DeudaAnteriorDetalle) Entidad() string { return "DeudaAnteriorDetalle" }

func (m DeudaAnteriorDetalle) Clave() string { return strconv.FormatInt(m.ID, 10) }
