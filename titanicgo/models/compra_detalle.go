// Code generated from the distributor schema. Edit freely: it is not regenerated.

package models

import (
	"strconv"

	"app/support/net"
)

type CompraDetalle struct {
	ID                   int64       `json:"id" db:"Id"`
	CompraId             int64       `json:"compraId" db:"CompraId"`
	ProductoId           int64       `json:"productoId" db:"ProductoId"`
	PresentacionId       *int64      `json:"presentacionId" db:"PresentacionId"`
	CantidadPresentacion net.Decimal `json:"cantidadPresentacion" db:"CantidadPresentacion"`
	Cantidad             net.Decimal `json:"cantidad" db:"Cantidad"`
	CostoUnitario        net.Decimal `json:"costoUnitario" db:"CostoUnitario"`
	CantidadRecibida     net.Decimal `json:"cantidadRecibida" db:"CantidadRecibida"`
}

func (CompraDetalle) TableName() string { return "CompraDetalle" }

// Entidad es el nombre con el que la auditoría registra este modelo (el de la clase en .NET).
func (CompraDetalle) Entidad() string { return "CompraDetalle" }

func (m CompraDetalle) Clave() string { return strconv.FormatInt(m.ID, 10) }
