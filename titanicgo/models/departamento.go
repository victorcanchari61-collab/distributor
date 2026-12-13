// Code generated from the distributor schema. Edit freely: it is not regenerated.

package models

import (
	"strconv"
)

type Departamento struct {
	ID     int64  `json:"id" db:"Id"`
	Codigo string `json:"codigo" db:"Codigo"`
	Nombre string `json:"nombre" db:"Nombre"`
}

func (Departamento) TableName() string { return "Departamentos" }

// Entidad es el nombre con el que la auditoría registra este modelo (el de la clase en .NET).
func (Departamento) Entidad() string { return "Departamento" }

func (m Departamento) Clave() string { return strconv.FormatInt(m.ID, 10) }
