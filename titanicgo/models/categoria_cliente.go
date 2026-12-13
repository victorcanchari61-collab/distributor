// Code generated from the distributor schema. Edit freely: it is not regenerated.

package models

import (
	"strconv"

	"app/support/net"
)

type CategoriaCliente struct {
	ID     int64       `json:"id" db:"Id"`
	Codigo string      `json:"codigo" db:"Codigo"`
	Nombre string      `json:"nombre" db:"Nombre"`
	Color  string      `json:"color" db:"Color"`
	Desde  net.Decimal `json:"desde" db:"Desde"`
}

func (CategoriaCliente) TableName() string { return "CategoriasCliente" }

// Entidad es el nombre con el que la auditoría registra este modelo (el de la clase en .NET).
func (CategoriaCliente) Entidad() string { return "CategoriaCliente" }

func (m CategoriaCliente) Clave() string { return strconv.FormatInt(m.ID, 10) }
