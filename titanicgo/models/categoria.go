// Code generated from the distributor schema. Edit freely: it is not regenerated.

package models

import (
	"strconv"

	"app/support/net"
)

type Categoria struct {
	ID            int64     `json:"id" db:"Id"`
	Nombre        string    `json:"nombre" db:"Nombre"`
	Descripcion   *string   `json:"descripcion" db:"Descripcion"`
	Activo        bool      `json:"activo" db:"Activo"`
	FechaCreacion net.Fecha `json:"fechaCreacion" db:"FechaCreacion"`
}

func (Categoria) TableName() string { return "Categorias" }

// Entidad es el nombre con el que la auditoría registra este modelo (el de la clase en .NET).
func (Categoria) Entidad() string { return "Categoria" }

func (m Categoria) Clave() string { return strconv.FormatInt(m.ID, 10) }
