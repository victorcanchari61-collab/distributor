// Code generated from the distributor schema. Edit freely: it is not regenerated.

package models

import (
	"strconv"

	"app/support/net"
)

type ResultadoRevision struct {
	ID            int64     `json:"id" db:"Id"`
	Nombre        string    `json:"nombre" db:"Nombre"`
	Descripcion   *string   `json:"descripcion" db:"Descripcion"`
	VolvioTodo    bool      `json:"volvioTodo" db:"VolvioTodo"`
	Activo        bool      `json:"activo" db:"Activo"`
	FechaCreacion net.Fecha `json:"fechaCreacion" db:"FechaCreacion"`
}

func (ResultadoRevision) TableName() string { return "ResultadosRevision" }

// Entidad es el nombre con el que la auditoría registra este modelo (el de la clase en .NET).
func (ResultadoRevision) Entidad() string { return "ResultadoRevision" }

func (m ResultadoRevision) Clave() string { return strconv.FormatInt(m.ID, 10) }
