// Code generated from the distributor schema. Edit freely: it is not regenerated.

package models

import (
	"strconv"

	"app/support/net"
)

type ListaPrecio struct {
	ID               int64     `json:"id" db:"Id"`
	Nombre           string    `json:"nombre" db:"Nombre"`
	Descripcion      *string   `json:"descripcion" db:"Descripcion"`
	EsPredeterminada bool      `json:"esPredeterminada" db:"EsPredeterminada"`
	Activo           bool      `json:"activo" db:"Activo"`
	FechaCreacion    net.Fecha `json:"fechaCreacion" db:"FechaCreacion"`
}

func (ListaPrecio) TableName() string { return "ListasPrecio" }

// Entidad es el nombre con el que la auditoría registra este modelo (el de la clase en .NET).
func (ListaPrecio) Entidad() string { return "ListaPrecio" }

func (m ListaPrecio) Clave() string { return strconv.FormatInt(m.ID, 10) }
