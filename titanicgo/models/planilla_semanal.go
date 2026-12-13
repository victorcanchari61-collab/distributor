// Code generated from the distributor schema. Edit freely: it is not regenerated.

package models

import (
	"strconv"

	"app/support/net"
)

type PlanillaSemanal struct {
	ID                 int64      `json:"id" db:"Id"`
	Desde              net.Fecha  `json:"desde" db:"Desde"`
	Hasta              net.Fecha  `json:"hasta" db:"Hasta"`
	Estado             string     `json:"estado" db:"Estado"`
	CuentaFinancieraId *int64     `json:"cuentaFinancieraId" db:"CuentaFinancieraId"`
	FechaPago          *net.Fecha `json:"fechaPago" db:"FechaPago"`
	UsuarioId          *int64     `json:"usuarioId" db:"UsuarioId"`
	FechaCreacion      net.Fecha  `json:"fechaCreacion" db:"FechaCreacion"`
}

func (PlanillaSemanal) TableName() string { return "PlanillasSemanales" }

// Entidad es el nombre con el que la auditoría registra este modelo (el de la clase en .NET).
func (PlanillaSemanal) Entidad() string { return "PlanillaSemanal" }

func (m PlanillaSemanal) Clave() string { return strconv.FormatInt(m.ID, 10) }
