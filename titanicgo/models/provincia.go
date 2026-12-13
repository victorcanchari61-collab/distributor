// Code generated from the distributor schema. Edit freely: it is not regenerated.

package models

import (
	"strconv"
)

type Provincia struct {
	ID             int64  `json:"id" db:"Id"`
	Codigo         string `json:"codigo" db:"Codigo"`
	Nombre         string `json:"nombre" db:"Nombre"`
	DepartamentoId int64  `json:"departamentoId" db:"DepartamentoId"`
}

func (Provincia) TableName() string { return "Provincias" }

// Entidad es el nombre con el que la auditoría registra este modelo (el de la clase en .NET).
func (Provincia) Entidad() string { return "Provincia" }

func (m Provincia) Clave() string { return strconv.FormatInt(m.ID, 10) }
