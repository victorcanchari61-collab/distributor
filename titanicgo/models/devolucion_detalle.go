// Code generated from the distributor schema. Edit freely: it is not regenerated.

package models

import (
	"strconv"

	"app/support/net"
)

type DevolucionDetalle struct {
	ID                   int64       `json:"id" db:"Id"`
	DevolucionId         int64       `json:"devolucionId" db:"DevolucionId"`
	NotaVentaDetalleId   int64       `json:"notaVentaDetalleId" db:"NotaVentaDetalleId"`
	CantidadPresentacion net.Decimal `json:"cantidadPresentacion" db:"CantidadPresentacion"`
	Cantidad             net.Decimal `json:"cantidad" db:"Cantidad"`
	PrecioUnitario       net.Decimal `json:"precioUnitario" db:"PrecioUnitario"`
	ReingresaStock       bool        `json:"reingresaStock" db:"ReingresaStock"`
}

func (DevolucionDetalle) TableName() string { return "DevolucionDetalles" }

// Entidad es el nombre con el que la auditoría registra este modelo (el de la clase en .NET).
func (DevolucionDetalle) Entidad() string { return "DevolucionDetalle" }

func (m DevolucionDetalle) Clave() string { return strconv.FormatInt(m.ID, 10) }
