// Code generated from the distributor schema. Edit freely: it is not regenerated.

package models

import (
	"strconv"

	"app/support/net"
)

type Feriado struct {
	ID            int64     `json:"id" db:"Id"`
	Fecha         net.Fecha `json:"fecha" db:"Fecha"`
	Nombre        string    `json:"nombre" db:"Nombre"`
	FechaCreacion net.Fecha `json:"fechaCreacion" db:"FechaCreacion"`
}

func (Feriado) TableName() string { return "Feriados" }

// Entidad es el nombre con el que la auditoría registra este modelo (el de la clase en .NET).
func (Feriado) Entidad() string { return "Feriado" }

func (m Feriado) Clave() string { return strconv.FormatInt(m.ID, 10) }
