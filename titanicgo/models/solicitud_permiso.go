// Code generated from the distributor schema. Edit freely: it is not regenerated.

package models

import (
	"strconv"

	"app/support/net"
)

type SolicitudPermiso struct {
	ID              int64      `json:"id" db:"Id"`
	UsuarioId       int64      `json:"usuarioId" db:"UsuarioId"`
	Submodulo       string     `json:"submodulo" db:"Submodulo"`
	Accion          string     `json:"accion" db:"Accion"`
	Motivo          *string    `json:"motivo" db:"Motivo"`
	Referencia      *string    `json:"referencia" db:"Referencia"`
	Estado          int64      `json:"estado" db:"Estado"`
	FechaSolicitud  net.Fecha  `json:"fechaSolicitud" db:"FechaSolicitud"`
	ResueltaPorId   *int64     `json:"resueltaPorId" db:"ResueltaPorId"`
	FechaResolucion *net.Fecha `json:"fechaResolucion" db:"FechaResolucion"`
	Respuesta       *string    `json:"respuesta" db:"Respuesta"`
	PermisoId       *int64     `json:"permisoId" db:"PermisoId"`
}

func (SolicitudPermiso) TableName() string { return "SolicitudesPermiso" }

// Entidad es el nombre con el que la auditoría registra este modelo (el de la clase en .NET).
func (SolicitudPermiso) Entidad() string { return "SolicitudPermiso" }

func (m SolicitudPermiso) Clave() string { return strconv.FormatInt(m.ID, 10) }
