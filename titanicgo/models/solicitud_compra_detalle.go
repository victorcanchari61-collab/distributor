// Code generated from the distributor schema. Edit freely: it is not regenerated.

package models

import (
	"strconv"

	"app/support/net"
)

type SolicitudCompraDetalle struct {
	ID                   int64       `json:"id" db:"Id"`
	SolicitudCompraId    int64       `json:"solicitudCompraId" db:"SolicitudCompraId"`
	ProductoId           int64       `json:"productoId" db:"ProductoId"`
	PresentacionId       *int64      `json:"presentacionId" db:"PresentacionId"`
	CantidadPresentacion net.Decimal `json:"cantidadPresentacion" db:"CantidadPresentacion"`
	Cantidad             net.Decimal `json:"cantidad" db:"Cantidad"`
	Nota                 *string     `json:"nota" db:"Nota"`
}

func (SolicitudCompraDetalle) TableName() string { return "SolicitudCompraDetalle" }

// Entidad es el nombre con el que la auditoría registra este modelo (el de la clase en .NET).
func (SolicitudCompraDetalle) Entidad() string { return "SolicitudCompraDetalle" }

func (m SolicitudCompraDetalle) Clave() string { return strconv.FormatInt(m.ID, 10) }
