// Code generated from the distributor schema. Edit freely: it is not regenerated.

package models

import (
	"strconv"

	"app/support/net"
)

type PrestamoDetalle struct {
	ID                   int64       `json:"id" db:"Id"`
	PrestamoId           int64       `json:"prestamoId" db:"PrestamoId"`
	ProductoId           int64       `json:"productoId" db:"ProductoId"`
	PresentacionId       *int64      `json:"presentacionId" db:"PresentacionId"`
	CantidadPresentacion net.Decimal `json:"cantidadPresentacion" db:"CantidadPresentacion"`
	Cantidad             net.Decimal `json:"cantidad" db:"Cantidad"`
	CantidadDevuelta     net.Decimal `json:"cantidadDevuelta" db:"CantidadDevuelta"`
	MovimientoId         int64       `json:"movimientoId" db:"MovimientoId"`
}

func (PrestamoDetalle) TableName() string { return "PrestamoDetalle" }

// Entidad es el nombre con el que la auditoría registra este modelo (el de la clase en .NET).
func (PrestamoDetalle) Entidad() string { return "PrestamoDetalle" }

func (m PrestamoDetalle) Clave() string { return strconv.FormatInt(m.ID, 10) }
