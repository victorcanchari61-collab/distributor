// Code generated from the distributor schema. Edit freely: it is not regenerated.

package models

import (
	"strconv"

	"app/support/net"
)

type CalculoCategorizacion struct {
	ID            int64     `json:"id" db:"Id"`
	Ciclo         string    `json:"ciclo" db:"Ciclo"`
	EvaluadoDesde net.Fecha `json:"evaluadoDesde" db:"EvaluadoDesde"`
	EvaluadoHasta net.Fecha `json:"evaluadoHasta" db:"EvaluadoHasta"`
	VigenteDesde  net.Fecha `json:"vigenteDesde" db:"VigenteDesde"`
	VigenteHasta  net.Fecha `json:"vigenteHasta" db:"VigenteHasta"`
	CalculadoEn   net.Fecha `json:"calculadoEn" db:"CalculadoEn"`
	Automatico    bool      `json:"automatico" db:"Automatico"`
	UsuarioId     *int64    `json:"usuarioId" db:"UsuarioId"`
	Clientes      int64     `json:"clientes" db:"Clientes"`
}

func (CalculoCategorizacion) TableName() string { return "CalculosCategorizacion" }

// Entidad es el nombre con el que la auditoría registra este modelo (el de la clase en .NET).
func (CalculoCategorizacion) Entidad() string { return "CalculoCategorizacion" }

func (m CalculoCategorizacion) Clave() string { return strconv.FormatInt(m.ID, 10) }
