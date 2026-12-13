// Code generated from the distributor schema. Edit freely: it is not regenerated.

package models

import (
	"strconv"

	"app/support/net"
)

type NotaVentaDetalle struct {
	ID                   int64       `json:"id" db:"Id"`
	NotaVentaId          int64       `json:"notaVentaId" db:"NotaVentaId"`
	ProductoId           int64       `json:"productoId" db:"ProductoId"`
	PresentacionId       *int64      `json:"presentacionId" db:"PresentacionId"`
	CantidadPresentacion net.Decimal `json:"cantidadPresentacion" db:"CantidadPresentacion"`
	Cantidad             net.Decimal `json:"cantidad" db:"Cantidad"`
	PrecioUnitario       net.Decimal `json:"precioUnitario" db:"PrecioUnitario"`
	Anulado              bool        `json:"anulado" db:"Anulado"`
	PrecioPresentacion   net.Decimal `json:"precioPresentacion" db:"PrecioPresentacion"`
	AfectoIgv            bool        `json:"afectoIgv" db:"AfectoIgv"`
}

func (NotaVentaDetalle) TableName() string { return "NotaVentaDetalle" }

// Entidad es el nombre con el que la auditoría registra este modelo (el de la clase en .NET).
func (NotaVentaDetalle) Entidad() string { return "NotaVentaDetalle" }

func (m NotaVentaDetalle) Clave() string { return strconv.FormatInt(m.ID, 10) }
