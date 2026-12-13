// Code generated from the distributor schema. Edit freely: it is not regenerated.

package models

import (
	"strconv"

	"app/support/net"
)

type MotivoGasto struct {
	ID            int64     `json:"id" db:"Id"`
	Nombre        string    `json:"nombre" db:"Nombre"`
	Descripcion   *string   `json:"descripcion" db:"Descripcion"`
	Activo        bool      `json:"activo" db:"Activo"`
	FechaCreacion net.Fecha `json:"fechaCreacion" db:"FechaCreacion"`
	Origen        string    `json:"origen" db:"Origen"`
	Tipo          string    `json:"tipo" db:"Tipo"`
	EsSistema     bool      `json:"esSistema" db:"EsSistema"`
}

func (MotivoGasto) TableName() string { return "MotivosGasto" }

// Entidad es el nombre con el que la auditoría registra este modelo (el de la clase en .NET).
func (MotivoGasto) Entidad() string { return "MotivoGasto" }

func (m MotivoGasto) Clave() string { return strconv.FormatInt(m.ID, 10) }
