// Code generated from the distributor schema. Edit freely: it is not regenerated.

package models

import (
	"strconv"

	"app/support/net"
)

type Ruta struct {
	ID            int64     `json:"id" db:"Id"`
	Nombre        string    `json:"nombre" db:"Nombre"`
	Activo        bool      `json:"activo" db:"Activo"`
	FechaCreacion net.Fecha `json:"fechaCreacion" db:"FechaCreacion"`
}

func (Ruta) TableName() string { return "Rutas" }

// Entidad es el nombre con el que la auditoría registra este modelo (el de la clase en .NET).
func (Ruta) Entidad() string { return "Ruta" }

func (m Ruta) Clave() string { return strconv.FormatInt(m.ID, 10) }
