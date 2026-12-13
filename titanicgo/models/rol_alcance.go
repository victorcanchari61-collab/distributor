// Code generated from the distributor schema. Edit freely: it is not regenerated.

package models

import (
	"strconv"
)

type RolAlcance struct {
	ID        int64  `json:"id" db:"Id"`
	RolId     int64  `json:"rolId" db:"RolId"`
	Submodulo string `json:"submodulo" db:"Submodulo"`
	Alcance   string `json:"alcance" db:"Alcance"`
}

func (RolAlcance) TableName() string { return "RolAlcances" }

// Entidad es el nombre con el que la auditoría registra este modelo (el de la clase en .NET).
func (RolAlcance) Entidad() string { return "RolAlcance" }

func (m RolAlcance) Clave() string { return strconv.FormatInt(m.ID, 10) }
