// Code generated from the distributor schema. Edit freely: it is not regenerated.

package models

import (
	"strconv"

	"app/support/net"
)

type SolicitudCompra struct {
	ID             int64      `json:"id" db:"Id"`
	Numero         string     `json:"numero" db:"Numero"`
	AlmacenId      int64      `json:"almacenId" db:"AlmacenId"`
	Fecha          net.Fecha  `json:"fecha" db:"Fecha"`
	Urgencia       string     `json:"urgencia" db:"Urgencia"`
	Estado         string     `json:"estado" db:"Estado"`
	Observacion    *string    `json:"observacion" db:"Observacion"`
	MotivoRechazo  *string    `json:"motivoRechazo" db:"MotivoRechazo"`
	UsuarioId      *int64     `json:"usuarioId" db:"UsuarioId"`
	FechaCreacion  net.Fecha  `json:"fechaCreacion" db:"FechaCreacion"`
	FechaRespuesta *net.Fecha `json:"fechaRespuesta" db:"FechaRespuesta"`
}

func (SolicitudCompra) TableName() string { return "SolicitudesCompra" }

// Entidad es el nombre con el que la auditoría registra este modelo (el de la clase en .NET).
func (SolicitudCompra) Entidad() string { return "SolicitudCompra" }

func (m SolicitudCompra) Clave() string { return strconv.FormatInt(m.ID, 10) }
