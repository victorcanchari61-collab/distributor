// Code generated from the distributor schema. Edit freely: it is not regenerated.

package models

import (
	"strconv"

	"app/support/net"
)

type AdelantoEmpleado struct {
	ID                 int64        `json:"id" db:"Id"`
	EmpleadoId         int64        `json:"empleadoId" db:"EmpleadoId"`
	Fecha              net.Fecha    `json:"fecha" db:"Fecha"`
	Monto              net.Decimal  `json:"monto" db:"Monto"`
	DescontarDesde     net.Fecha    `json:"descontarDesde" db:"DescontarDesde"`
	CuotaSemanal       *net.Decimal `json:"cuotaSemanal" db:"CuotaSemanal"`
	MontoDescontado    net.Decimal  `json:"montoDescontado" db:"MontoDescontado"`
	Estado             string       `json:"estado" db:"Estado"`
	CuentaFinancieraId int64        `json:"cuentaFinancieraId" db:"CuentaFinancieraId"`
	MovimientoCuentaId *int64       `json:"movimientoCuentaId" db:"MovimientoCuentaId"`
	Observacion        *string      `json:"observacion" db:"Observacion"`
	UsuarioId          *int64       `json:"usuarioId" db:"UsuarioId"`
	FechaCreacion      net.Fecha    `json:"fechaCreacion" db:"FechaCreacion"`
}

func (AdelantoEmpleado) TableName() string { return "AdelantosEmpleado" }

// Entidad es el nombre con el que la auditoría registra este modelo (el de la clase en .NET).
func (AdelantoEmpleado) Entidad() string { return "AdelantoEmpleado" }

func (m AdelantoEmpleado) Clave() string { return strconv.FormatInt(m.ID, 10) }
