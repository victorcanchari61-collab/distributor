// Code generated from the distributor schema. Edit freely: it is not regenerated.

package models

import (
	"strconv"
)

type Distrito struct {
	ID          int64  `json:"id" db:"Id"`
	Codigo      string `json:"codigo" db:"Codigo"`
	Nombre      string `json:"nombre" db:"Nombre"`
	ProvinciaId int64  `json:"provinciaId" db:"ProvinciaId"`
}

func (Distrito) TableName() string { return "Distritos" }

// Entidad es el nombre con el que la auditoría registra este modelo (el de la clase en .NET).
func (Distrito) Entidad() string { return "Distrito" }

func (m Distrito) Clave() string { return strconv.FormatInt(m.ID, 10) }
