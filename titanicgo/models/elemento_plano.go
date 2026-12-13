// Code generated from the distributor schema. Edit freely: it is not regenerated.

package models

import (
	"strconv"

	"app/support/net"
)

type ElementoPlano struct {
	ID            int64     `json:"id" db:"Id"`
	AlmacenId     int64     `json:"almacenId" db:"AlmacenId"`
	PisoId        *int64    `json:"pisoId" db:"PisoId"`
	Tipo          string    `json:"tipo" db:"Tipo"`
	Nombre        string    `json:"nombre" db:"Nombre"`
	X             int64     `json:"x" db:"X"`
	Y             int64     `json:"y" db:"Y"`
	Ancho         int64     `json:"ancho" db:"Ancho"`
	Alto          int64     `json:"alto" db:"Alto"`
	FechaCreacion net.Fecha `json:"fechaCreacion" db:"FechaCreacion"`
	HastaPisoId   *int64    `json:"hastaPisoId" db:"HastaPisoId"`
}

func (ElementoPlano) TableName() string { return "ElementosPlano" }

// Entidad es el nombre con el que la auditoría registra este modelo (el de la clase en .NET).
func (ElementoPlano) Entidad() string { return "ElementoPlano" }

func (m ElementoPlano) Clave() string { return strconv.FormatInt(m.ID, 10) }
