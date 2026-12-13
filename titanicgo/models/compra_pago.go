// Code generated from the distributor schema. Edit freely: it is not regenerated.

package models

import (
	"strconv"

	"app/support/net"
)

type CompraPago struct {
	ID                 int64       `json:"id" db:"Id"`
	CompraId           int64       `json:"compraId" db:"CompraId"`
	MetodoPagoId       *int64      `json:"metodoPagoId" db:"MetodoPagoId"`
	Monto              net.Decimal `json:"monto" db:"Monto"`
	Anulado            bool        `json:"anulado" db:"Anulado"`
	Fecha              net.Fecha   `json:"fecha" db:"Fecha"`
	UsuarioId          *int64      `json:"usuarioId" db:"UsuarioId"`
	MovimientoCuentaId *int64      `json:"movimientoCuentaId" db:"MovimientoCuentaId"`
	DesdeBoveda        bool        `json:"desdeBoveda" db:"DesdeBoveda"`
	SaldoFavor         bool        `json:"saldoFavor" db:"SaldoFavor"`
}

func (CompraPago) TableName() string { return "CompraPago" }

// Entidad es el nombre con el que la auditoría registra este modelo (el de la clase en .NET).
func (CompraPago) Entidad() string { return "CompraPago" }

func (m CompraPago) Clave() string { return strconv.FormatInt(m.ID, 10) }
