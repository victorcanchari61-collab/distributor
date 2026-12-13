// Code generated from the distributor schema. Edit freely: it is not regenerated.

package models

import (
	"strconv"
)

type UsuarioRol struct {
	UsuarioId int64 `json:"usuarioId" db:"UsuarioId"`
	RolId     int64 `json:"rolId" db:"RolId"`
}

func (UsuarioRol) TableName() string { return "UsuarioRoles" }

// Entidad es el nombre con el que la auditoría registra este modelo (el de la clase en .NET).
func (UsuarioRol) Entidad() string { return "UsuarioRol" }

func (m UsuarioRol) Clave() string {
	return strconv.FormatInt(m.UsuarioId, 10) + "/" + strconv.FormatInt(m.RolId, 10)
}
