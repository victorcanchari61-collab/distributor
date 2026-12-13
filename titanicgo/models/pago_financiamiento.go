// Code generated from the distributor schema. Edit freely: it is not regenerated.

package models

import (
	"strconv"

	"app/support/net"
)

type PagoFinanciamiento struct {
	ID                 int64       `json:"id" db:"Id"`
	FinanciamientoId   int64       `json:"financiamientoId" db:"FinanciamientoId"`
	Fecha              net.Fecha   `json:"fecha" db:"Fecha"`
	Monto              net.Decimal `json:"monto" db:"Monto"`
	CuentaFinancieraId int64       `json:"cuentaFinancieraId" db:"CuentaFinancieraId"`
	MovimientoCuentaId *int64      `json:"movimientoCuentaId" db:"MovimientoCuentaId"`
	Anulado            bool        `json:"anulado" db:"Anulado"`
	UsuarioId          *int64      `json:"usuarioId" db:"UsuarioId"`
	Observacion        *string     `json:"observacion" db:"Observacion"`
}

func (PagoFinanciamiento) TableName() string { return "PagosFinanciamiento" }

// Entidad es el nombre con el que la auditoría registra este modelo (el de la clase en .NET).
func (PagoFinanciamiento) Entidad() string { return "PagoFinanciamiento" }

func (m PagoFinanciamiento) Clave() string { return strconv.FormatInt(m.ID, 10) }
