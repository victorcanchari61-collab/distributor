// Code generated from the distributor schema. Edit freely: it is not regenerated.

package models

import (
	"strconv"

	"app/support/net"
)

type AccesoCliente struct {
	ID              int64      `json:"id" db:"Id"`
	ClienteId       int64      `json:"clienteId" db:"ClienteId"`
	Usuario         *string    `json:"usuario" db:"Usuario"`
	PasswordHash    *string    `json:"-" db:"PasswordHash"`
	Activo          bool       `json:"activo" db:"Activo"`
	TokenHash       *string    `json:"-" db:"TokenHash"`
	TokenTipo       *string    `json:"tokenTipo" db:"TokenTipo"`
	TokenExpira     *net.Fecha `json:"tokenExpira" db:"TokenExpira"`
	VersionSesion   int64      `json:"versionSesion" db:"VersionSesion"`
	FechaInvitacion *net.Fecha `json:"fechaInvitacion" db:"FechaInvitacion"`
	InvitadoPorId   *int64     `json:"invitadoPorId" db:"InvitadoPorId"`
	FechaActivacion *net.Fecha `json:"fechaActivacion" db:"FechaActivacion"`
	UltimoIngreso   *net.Fecha `json:"ultimoIngreso" db:"UltimoIngreso"`
	FechaCreacion   net.Fecha  `json:"fechaCreacion" db:"FechaCreacion"`
}

func (AccesoCliente) TableName() string { return "AccesosCliente" }

// Entidad es el nombre con el que la auditoría registra este modelo (el de la clase en .NET).
func (AccesoCliente) Entidad() string { return "AccesoCliente" }

func (m AccesoCliente) Clave() string { return strconv.FormatInt(m.ID, 10) }
