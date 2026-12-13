// Code generated from the distributor schema. Edit freely: it is not regenerated.

package models

import (
	"strconv"

	"app/support/net"
)

type ClienteFavorito struct {
	ID             int64     `json:"id" db:"Id"`
	ClienteId      int64     `json:"clienteId" db:"ClienteId"`
	ProductoId     int64     `json:"productoId" db:"ProductoId"`
	Fecha          net.Fecha `json:"fecha" db:"Fecha"`
	PresentacionId int64     `json:"presentacionId" db:"PresentacionId"`
}

func (ClienteFavorito) TableName() string { return "ClienteFavoritos" }

// Entidad es el nombre con el que la auditoría registra este modelo (el de la clase en .NET).
func (ClienteFavorito) Entidad() string { return "ClienteFavorito" }

func (m ClienteFavorito) Clave() string { return strconv.FormatInt(m.ID, 10) }
