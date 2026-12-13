// Code generated from the distributor schema. Edit freely: it is not regenerated.

package models

import (
	"strconv"

	"app/support/net"
)

type GastoRecurrente struct {
	ID                         int64       `json:"id" db:"Id"`
	Nombre                     string      `json:"nombre" db:"Nombre"`
	MotivoGastoId              int64       `json:"motivoGastoId" db:"MotivoGastoId"`
	MontoEstimado              net.Decimal `json:"montoEstimado" db:"MontoEstimado"`
	DiaVencimiento             int64       `json:"diaVencimiento" db:"DiaVencimiento"`
	CuentaFinancieraSugeridaId *int64      `json:"cuentaFinancieraSugeridaId" db:"CuentaFinancieraSugeridaId"`
	Activo                     bool        `json:"activo" db:"Activo"`
	FechaCreacion              net.Fecha   `json:"fechaCreacion" db:"FechaCreacion"`
}

func (GastoRecurrente) TableName() string { return "GastosRecurrentes" }

// Entidad es el nombre con el que la auditoría registra este modelo (el de la clase en .NET).
func (GastoRecurrente) Entidad() string { return "GastoRecurrente" }

func (m GastoRecurrente) Clave() string { return strconv.FormatInt(m.ID, 10) }
