// Code generated from the distributor schema. Edit freely: it is not regenerated.

package models

import (
	"strconv"

	"app/support/net"
)

type MotivoMovimiento struct {
	ID            int64     `json:"id" db:"Id"`
	Codigo        string    `json:"codigo" db:"Codigo"`
	Nombre        string    `json:"nombre" db:"Nombre"`
	Tipo          string    `json:"tipo" db:"Tipo"`
	DelSistema    bool      `json:"delSistema" db:"DelSistema"`
	PideCosto     bool      `json:"pideCosto" db:"PideCosto"`
	Activo        bool      `json:"activo" db:"Activo"`
	FechaCreacion net.Fecha `json:"fechaCreacion" db:"FechaCreacion"`
}

func (MotivoMovimiento) TableName() string { return "MotivosMovimiento" }

// Entidad es el nombre con el que la auditoría registra este modelo (el de la clase en .NET).
func (MotivoMovimiento) Entidad() string { return "MotivoMovimiento" }

func (m MotivoMovimiento) Clave() string { return strconv.FormatInt(m.ID, 10) }
