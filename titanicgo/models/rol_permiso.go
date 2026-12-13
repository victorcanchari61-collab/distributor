// Code generated from the distributor schema. Edit freely: it is not regenerated.

package models

import (
	"strconv"

	"app/support/net"
)

type RolPermiso struct {
	ID        int64     `json:"id" db:"Id"`
	RolId     int64     `json:"rolId" db:"RolId"`
	Accion    string    `json:"accion" db:"Accion"`
	Submodulo string    `json:"submodulo" db:"Submodulo"`
	HoraDesde *net.Hora `json:"horaDesde" db:"HoraDesde"`
	HoraHasta *net.Hora `json:"horaHasta" db:"HoraHasta"`
}

func (RolPermiso) TableName() string { return "RolPermisos" }

// Entidad es el nombre con el que la auditoría registra este modelo (el de la clase en .NET).
func (RolPermiso) Entidad() string { return "RolPermiso" }

func (m RolPermiso) Clave() string { return strconv.FormatInt(m.ID, 10) }
