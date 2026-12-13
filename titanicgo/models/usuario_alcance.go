// Code generated from the distributor schema. Edit freely: it is not regenerated.

package models

import (
	"strconv"

	"app/support/net"
)

type UsuarioAlcance struct {
	ID             int64     `json:"id" db:"Id"`
	UsuarioId      int64     `json:"usuarioId" db:"UsuarioId"`
	Submodulo      string    `json:"submodulo" db:"Submodulo"`
	Alcance        string    `json:"alcance" db:"Alcance"`
	ConcedidoPorId *int64    `json:"concedidoPorId" db:"ConcedidoPorId"`
	ConcedidoEn    net.Fecha `json:"concedidoEn" db:"ConcedidoEn"`
}

func (UsuarioAlcance) TableName() string { return "UsuarioAlcances" }

// Entidad es el nombre con el que la auditoría registra este modelo (el de la clase en .NET).
func (UsuarioAlcance) Entidad() string { return "UsuarioAlcance" }

func (m UsuarioAlcance) Clave() string { return strconv.FormatInt(m.ID, 10) }
