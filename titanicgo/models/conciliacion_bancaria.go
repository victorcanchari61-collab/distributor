// Code generated from the distributor schema. Edit freely: it is not regenerated.

package models

import (
	"strconv"

	"app/support/net"
)

type ConciliacionBancaria struct {
	ID                 int64       `json:"id" db:"Id"`
	CuentaFinancieraId int64       `json:"cuentaFinancieraId" db:"CuentaFinancieraId"`
	Fecha              net.Fecha   `json:"fecha" db:"Fecha"`
	SaldoExtracto      net.Decimal `json:"saldoExtracto" db:"SaldoExtracto"`
	SaldoContable      net.Decimal `json:"saldoContable" db:"SaldoContable"`
	Observacion        *string     `json:"observacion" db:"Observacion"`
	Estado             string      `json:"estado" db:"Estado"`
	UsuarioId          *int64      `json:"usuarioId" db:"UsuarioId"`
	FechaCreacion      net.Fecha   `json:"fechaCreacion" db:"FechaCreacion"`
}

func (ConciliacionBancaria) TableName() string { return "ConciliacionesBancarias" }

// Entidad es el nombre con el que la auditoría registra este modelo (el de la clase en .NET).
func (ConciliacionBancaria) Entidad() string { return "ConciliacionBancaria" }

func (m ConciliacionBancaria) Clave() string { return strconv.FormatInt(m.ID, 10) }
