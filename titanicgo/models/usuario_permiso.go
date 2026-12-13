// Code generated from the distributor schema. Edit freely: it is not regenerated.

package models

import (
	"strconv"

	"app/support/net"
)

type UsuarioPermiso struct {
	ID            int64      `json:"id" db:"Id"`
	UsuarioId     int64      `json:"usuarioId" db:"UsuarioId"`
	Submodulo     string     `json:"submodulo" db:"Submodulo"`
	Accion        string     `json:"accion" db:"Accion"`
	Alcance       int64      `json:"alcance" db:"Alcance"`
	ExpiraEn      *net.Fecha `json:"expiraEn" db:"ExpiraEn"`
	Usos          int64      `json:"usos" db:"Usos"`
	OtorgadoPorId *int64     `json:"otorgadoPorId" db:"OtorgadoPorId"`
	Motivo        *string    `json:"motivo" db:"Motivo"`
	FechaOtorgado net.Fecha  `json:"fechaOtorgado" db:"FechaOtorgado"`
	Revocado      bool       `json:"revocado" db:"Revocado"`
}

func (UsuarioPermiso) TableName() string { return "UsuarioPermisos" }

// Entidad es el nombre con el que la auditoría registra este modelo (el de la clase en .NET).
func (UsuarioPermiso) Entidad() string { return "UsuarioPermiso" }

func (m UsuarioPermiso) Clave() string { return strconv.FormatInt(m.ID, 10) }
