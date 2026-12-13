// Code generated from the distributor schema. Edit freely: it is not regenerated.

package models

import (
	"strconv"

	"app/support/net"
)

type UnidadMedida struct {
	ID            int64     `json:"id" db:"Id"`
	Codigo        string    `json:"codigo" db:"Codigo"`
	Nombre        string    `json:"nombre" db:"Nombre"`
	Tipo          string    `json:"tipo" db:"Tipo"`
	Fraccionable  bool      `json:"fraccionable" db:"Fraccionable"`
	Activo        bool      `json:"activo" db:"Activo"`
	DelSistema    bool      `json:"delSistema" db:"DelSistema"`
	FechaCreacion net.Fecha `json:"fechaCreacion" db:"FechaCreacion"`
}

func (UnidadMedida) TableName() string { return "UnidadesMedida" }

// Entidad es el nombre con el que la auditoría registra este modelo (el de la clase en .NET).
func (UnidadMedida) Entidad() string { return "UnidadMedida" }

func (m UnidadMedida) Clave() string { return strconv.FormatInt(m.ID, 10) }
