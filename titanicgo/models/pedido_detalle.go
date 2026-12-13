// Code generated from the distributor schema. Edit freely: it is not regenerated.

package models

import (
	"strconv"

	"app/support/net"
)

type PedidoDetalle struct {
	ID                   int64       `json:"id" db:"Id"`
	PedidoId             int64       `json:"pedidoId" db:"PedidoId"`
	ProductoId           int64       `json:"productoId" db:"ProductoId"`
	PresentacionId       *int64      `json:"presentacionId" db:"PresentacionId"`
	CantidadPresentacion net.Decimal `json:"cantidadPresentacion" db:"CantidadPresentacion"`
	Cantidad             net.Decimal `json:"cantidad" db:"Cantidad"`
	PrecioUnitario       net.Decimal `json:"precioUnitario" db:"PrecioUnitario"`
	Anulado              bool        `json:"anulado" db:"Anulado"`
	PrecioPresentacion   net.Decimal `json:"precioPresentacion" db:"PrecioPresentacion"`
	AfectoIgv            bool        `json:"afectoIgv" db:"AfectoIgv"`
}

func (PedidoDetalle) TableName() string { return "PedidoDetalle" }

// Entidad es el nombre con el que la auditoría registra este modelo (el de la clase en .NET).
func (PedidoDetalle) Entidad() string { return "PedidoDetalle" }

func (m PedidoDetalle) Clave() string { return strconv.FormatInt(m.ID, 10) }
