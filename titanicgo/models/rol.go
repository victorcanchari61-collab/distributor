// Code generated from the distributor schema. Edit freely: it is not regenerated.

package models

import (
	"strconv"

	"app/support/net"
)

type Rol struct {
	ID            int64     `json:"id" db:"Id"`
	Nombre        string    `json:"nombre" db:"Nombre"`
	Descripcion   *string   `json:"descripcion" db:"Descripcion"`
	Activo        bool      `json:"activo" db:"Activo"`
	DelSistema    bool      `json:"delSistema" db:"DelSistema"`
	FechaCreacion net.Fecha `json:"fechaCreacion" db:"FechaCreacion"`
}

func (Rol) TableName() string { return "Roles" }

// Entidad es el nombre con el que la auditoría registra este modelo (el de la clase en .NET).
func (Rol) Entidad() string { return "Rol" }

func (m Rol) Clave() string { return strconv.FormatInt(m.ID, 10) }
