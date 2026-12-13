// Code generated from the distributor schema. Edit freely: it is not regenerated.

package models

import (
	"strconv"

	"app/support/net"
)

type MovimientoCuenta struct {
	ID                 int64       `json:"id" db:"Id"`
	CuentaFinancieraId int64       `json:"cuentaFinancieraId" db:"CuentaFinancieraId"`
	Tipo               string      `json:"tipo" db:"Tipo"`
	Monto              net.Decimal `json:"monto" db:"Monto"`
	SaldoResultante    net.Decimal `json:"saldoResultante" db:"SaldoResultante"`
	Fecha              net.Fecha   `json:"fecha" db:"Fecha"`
	DocumentoOrigen    string      `json:"documentoOrigen" db:"DocumentoOrigen"`
	OrigenId           *int64      `json:"origenId" db:"OrigenId"`
	MovimientoOrigenId *int64      `json:"movimientoOrigenId" db:"MovimientoOrigenId"`
	UsuarioId          *int64      `json:"usuarioId" db:"UsuarioId"`
	Observacion        *string     `json:"observacion" db:"Observacion"`
}

func (MovimientoCuenta) TableName() string { return "MovimientosCuenta" }

// Entidad es el nombre con el que la auditoría registra este modelo (el de la clase en .NET).
func (MovimientoCuenta) Entidad() string { return "MovimientoCuenta" }

func (m MovimientoCuenta) Clave() string { return strconv.FormatInt(m.ID, 10) }
