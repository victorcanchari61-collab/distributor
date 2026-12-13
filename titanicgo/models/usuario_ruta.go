// Code generated from the distributor schema. Edit freely: it is not regenerated.

package models

import (
	"strconv"
)

type UsuarioRuta struct {
	UsuarioId int64 `json:"usuarioId" db:"UsuarioId"`
	RutaId    int64 `json:"rutaId" db:"RutaId"`
}

func (UsuarioRuta) TableName() string { return "UsuarioRutas" }

// Entidad es el nombre con el que la auditoría registra este modelo (el de la clase en .NET).
func (UsuarioRuta) Entidad() string { return "UsuarioRuta" }

func (m UsuarioRuta) Clave() string {
	return strconv.FormatInt(m.UsuarioId, 10) + "/" + strconv.FormatInt(m.RutaId, 10)
}
