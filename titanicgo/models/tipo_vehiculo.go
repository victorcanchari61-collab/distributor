// Code generated from the distributor schema. Edit freely: it is not regenerated.

package models

import (
	"strconv"

	"app/support/net"
)

type TipoVehiculo struct {
	ID                    int64        `json:"id" db:"Id"`
	Nombre                string       `json:"nombre" db:"Nombre"`
	Descripcion           *string      `json:"descripcion" db:"Descripcion"`
	CapacidadKgReferencia *net.Decimal `json:"capacidadKgReferencia" db:"CapacidadKgReferencia"`
	Activo                bool         `json:"activo" db:"Activo"`
	FechaCreacion         net.Fecha    `json:"fechaCreacion" db:"FechaCreacion"`
}

func (TipoVehiculo) TableName() string { return "TiposVehiculo" }

// Entidad es el nombre con el que la auditoría registra este modelo (el de la clase en .NET).
func (TipoVehiculo) Entidad() string { return "TipoVehiculo" }

func (m TipoVehiculo) Clave() string { return strconv.FormatInt(m.ID, 10) }
