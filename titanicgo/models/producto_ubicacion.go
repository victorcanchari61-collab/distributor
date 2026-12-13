// Code generated from the distributor schema. Edit freely: it is not regenerated.

package models

import (
	"strconv"

	"app/support/net"
)

type ProductoUbicacion struct {
	ID            int64     `json:"id" db:"Id"`
	ProductoId    int64     `json:"productoId" db:"ProductoId"`
	UbicacionId   int64     `json:"ubicacionId" db:"UbicacionId"`
	FechaCreacion net.Fecha `json:"fechaCreacion" db:"FechaCreacion"`
}

func (ProductoUbicacion) TableName() string { return "ProductosUbicacion" }

// Entidad es el nombre con el que la auditoría registra este modelo (el de la clase en .NET).
func (ProductoUbicacion) Entidad() string { return "ProductoUbicacion" }

func (m ProductoUbicacion) Clave() string { return strconv.FormatInt(m.ID, 10) }
