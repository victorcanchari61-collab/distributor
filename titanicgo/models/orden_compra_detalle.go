// Code generated from the distributor schema. Edit freely: it is not regenerated.

package models

import (
	"strconv"

	"app/support/net"
)

type OrdenCompraDetalle struct {
	ID                   int64       `json:"id" db:"Id"`
	OrdenCompraId        int64       `json:"ordenCompraId" db:"OrdenCompraId"`
	ProductoId           int64       `json:"productoId" db:"ProductoId"`
	PresentacionId       *int64      `json:"presentacionId" db:"PresentacionId"`
	CantidadPresentacion net.Decimal `json:"cantidadPresentacion" db:"CantidadPresentacion"`
	Cantidad             net.Decimal `json:"cantidad" db:"Cantidad"`
	CostoUnitario        net.Decimal `json:"costoUnitario" db:"CostoUnitario"`
}

func (OrdenCompraDetalle) TableName() string { return "OrdenCompraDetalle" }

// Entidad es el nombre con el que la auditoría registra este modelo (el de la clase en .NET).
func (OrdenCompraDetalle) Entidad() string { return "OrdenCompraDetalle" }

func (m OrdenCompraDetalle) Clave() string { return strconv.FormatInt(m.ID, 10) }
