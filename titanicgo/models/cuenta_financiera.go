// Code generated from the distributor schema. Edit freely: it is not regenerated.

package models

import (
	"strconv"

	"app/support/net"
)

type CuentaFinanciera struct {
	ID                   int64       `json:"id" db:"Id"`
	Nombre               string      `json:"nombre" db:"Nombre"`
	Naturaleza           string      `json:"naturaleza" db:"Naturaleza"`
	NumeroCuenta         *string     `json:"numeroCuenta" db:"NumeroCuenta"`
	Cci                  *string     `json:"cci" db:"Cci"`
	Titular              *string     `json:"titular" db:"Titular"`
	SaldoActual          net.Decimal `json:"saldoActual" db:"SaldoActual"`
	Activo               bool        `json:"activo" db:"Activo"`
	FechaCreacion        net.Fecha   `json:"fechaCreacion" db:"FechaCreacion"`
	UsuarioResponsableId *int64      `json:"usuarioResponsableId" db:"UsuarioResponsableId"`
	BancoId              *int64      `json:"bancoId" db:"BancoId"`
}

func (CuentaFinanciera) TableName() string { return "CuentasFinancieras" }

// Entidad es el nombre con el que la auditoría registra este modelo (el de la clase en .NET).
func (CuentaFinanciera) Entidad() string { return "CuentaFinanciera" }

func (m CuentaFinanciera) Clave() string { return strconv.FormatInt(m.ID, 10) }
