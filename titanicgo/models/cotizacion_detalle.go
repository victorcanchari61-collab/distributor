// Code generated from the distributor schema. Edit freely: it is not regenerated.

package models

import (
	"strconv"

	"app/support/net"
)

type CotizacionDetalle struct {
	ID                 int64       `json:"id" db:"Id"`
	CotizacionId       int64       `json:"cotizacionId" db:"CotizacionId"`
	ProductoId         int64       `json:"productoId" db:"ProductoId"`
	PresentacionId     int64       `json:"presentacionId" db:"PresentacionId"`
	Cantidad           net.Decimal `json:"cantidad" db:"Cantidad"`
	PrecioPresentacion net.Decimal `json:"precioPresentacion" db:"PrecioPresentacion"`
	Subtotal           net.Decimal `json:"subtotal" db:"Subtotal"`
}

func (CotizacionDetalle) TableName() string { return "CotizacionDetalle" }

// Entidad es el nombre con el que la auditoría registra este modelo (el de la clase en .NET).
func (CotizacionDetalle) Entidad() string { return "CotizacionDetalle" }

func (m CotizacionDetalle) Clave() string { return strconv.FormatInt(m.ID, 10) }
