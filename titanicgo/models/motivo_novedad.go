// Code generated from the distributor schema. Edit freely: it is not regenerated.

package models

import (
	"strconv"

	"app/support/net"
)

type MotivoNovedad struct {
	ID               int64     `json:"id" db:"Id"`
	Nombre           string    `json:"nombre" db:"Nombre"`
	Descripcion      *string   `json:"descripcion" db:"Descripcion"`
	RegresaAlAlmacen bool      `json:"regresaAlAlmacen" db:"RegresaAlAlmacen"`
	Activo           bool      `json:"activo" db:"Activo"`
	FechaCreacion    net.Fecha `json:"fechaCreacion" db:"FechaCreacion"`
}

func (MotivoNovedad) TableName() string { return "MotivosNovedad" }

// Entidad es el nombre con el que la auditoría registra este modelo (el de la clase en .NET).
func (MotivoNovedad) Entidad() string { return "MotivoNovedad" }

func (m MotivoNovedad) Clave() string { return strconv.FormatInt(m.ID, 10) }
