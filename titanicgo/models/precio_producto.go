// Code generated from the distributor schema. Edit freely: it is not regenerated.

package models

import (
	"strconv"

	"app/support/net"
)

type PrecioProducto struct {
	ID                 int64       `json:"id" db:"Id"`
	ListaPrecioId      int64       `json:"listaPrecioId" db:"ListaPrecioId"`
	PresentacionId     int64       `json:"presentacionId" db:"PresentacionId"`
	Precio             net.Decimal `json:"precio" db:"Precio"`
	CantidadMinima     net.Decimal `json:"cantidadMinima" db:"CantidadMinima"`
	Activo             bool        `json:"activo" db:"Activo"`
	FechaActualizacion net.Fecha   `json:"fechaActualizacion" db:"FechaActualizacion"`
}

func (PrecioProducto) TableName() string { return "Precios" }

// Entidad es el nombre con el que la auditoría registra este modelo (el de la clase en .NET).
func (PrecioProducto) Entidad() string { return "PrecioProducto" }

func (m PrecioProducto) Clave() string { return strconv.FormatInt(m.ID, 10) }
