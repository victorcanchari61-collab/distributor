// Code generated from the distributor schema. Edit freely: it is not regenerated.

package models

import (
	"strconv"

	"app/support/net"
)

type Mercado struct {
	ID            int64     `json:"id" db:"Id"`
	Nombre        string    `json:"nombre" db:"Nombre"`
	Activo        bool      `json:"activo" db:"Activo"`
	FechaCreacion net.Fecha `json:"fechaCreacion" db:"FechaCreacion"`
	Direccion     *string   `json:"direccion" db:"Direccion"`
	Distrito      *string   `json:"distrito" db:"Distrito"`
}

func (Mercado) TableName() string { return "Mercados" }

// Entidad es el nombre con el que la auditoría registra este modelo (el de la clase en .NET).
func (Mercado) Entidad() string { return "Mercado" }

func (m Mercado) Clave() string { return strconv.FormatInt(m.ID, 10) }
