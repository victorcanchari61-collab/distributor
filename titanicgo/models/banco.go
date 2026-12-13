// Code generated from the distributor schema. Edit freely: it is not regenerated.

package models

import (
	"strconv"

	"app/support/net"
)

type Banco struct {
	ID            int64     `json:"id" db:"Id"`
	Nombre        string    `json:"nombre" db:"Nombre"`
	Activo        bool      `json:"activo" db:"Activo"`
	FechaCreacion net.Fecha `json:"fechaCreacion" db:"FechaCreacion"`
}

func (Banco) TableName() string { return "Bancos" }

// Entidad es el nombre con el que la auditoría registra este modelo (el de la clase en .NET).
func (Banco) Entidad() string { return "Banco" }

func (m Banco) Clave() string { return strconv.FormatInt(m.ID, 10) }
