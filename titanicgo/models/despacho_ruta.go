// Code generated from the distributor schema. Edit freely: it is not regenerated.

package models

import (
	"strconv"
)

type DespachoRuta struct {
	ID         int64 `json:"id" db:"Id"`
	DespachoId int64 `json:"despachoId" db:"DespachoId"`
	RutaId     int64 `json:"rutaId" db:"RutaId"`
}

func (DespachoRuta) TableName() string { return "DespachoRutas" }

// Entidad es el nombre con el que la auditoría registra este modelo (el de la clase en .NET).
func (DespachoRuta) Entidad() string { return "DespachoRuta" }

func (m DespachoRuta) Clave() string { return strconv.FormatInt(m.ID, 10) }
