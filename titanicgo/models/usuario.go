// Code generated from the distributor schema. Edit freely: it is not regenerated.

package models

import (
	"strconv"

	"app/support/net"
)

type Usuario struct {
	ID            int64     `json:"id" db:"Id"`
	Nombre        string    `json:"nombre" db:"Nombre"`
	Email         *string   `json:"email" db:"Email"`
	PasswordHash  string    `json:"-" db:"PasswordHash"`
	RolId         int64     `json:"rolId" db:"RolId"`
	Activo        bool      `json:"activo" db:"Activo"`
	FechaCreacion net.Fecha `json:"fechaCreacion" db:"FechaCreacion"`
	Dni           *string   `json:"dni" db:"Dni"`
	Foto          *string   `json:"foto" db:"Foto"`
	Telefono      *string   `json:"telefono" db:"Telefono"`
	EmpleadoId    *int64    `json:"empleadoId" db:"EmpleadoId"`
	NombreUsuario *string   `json:"nombreUsuario" db:"NombreUsuario"`
}

func (Usuario) TableName() string { return "Usuarios" }

// Entidad es el nombre con el que la auditoría registra este modelo (el de la clase en .NET).
func (Usuario) Entidad() string { return "Usuario" }

func (m Usuario) Clave() string { return strconv.FormatInt(m.ID, 10) }
