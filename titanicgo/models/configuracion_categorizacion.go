// Code generated from the distributor schema. Edit freely: it is not regenerated.

package models

import (
	"strconv"

	"app/support/net"
)

type ConfiguracionCategorizacion struct {
	ID            int64     `json:"id" db:"Id"`
	Ciclo         string    `json:"ciclo" db:"Ciclo"`
	ActualizadoEn net.Fecha `json:"actualizadoEn" db:"ActualizadoEn"`
	UsuarioId     *int64    `json:"usuarioId" db:"UsuarioId"`
}

func (ConfiguracionCategorizacion) TableName() string { return "ConfiguracionCategorizacion" }

// Entidad es el nombre con el que la auditoría registra este modelo (el de la clase en .NET).
func (ConfiguracionCategorizacion) Entidad() string { return "ConfiguracionCategorizacion" }

func (m ConfiguracionCategorizacion) Clave() string { return strconv.FormatInt(m.ID, 10) }
