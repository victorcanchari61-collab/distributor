// Code generated from the distributor schema. Edit freely: it is not regenerated.

package models

import (
	"strconv"

	"app/support/net"
)

type PagoVenta struct {
	ID                      int64       `json:"id" db:"Id"`
	NotaVentaId             int64       `json:"notaVentaId" db:"NotaVentaId"`
	MetodoPagoId            int64       `json:"metodoPagoId" db:"MetodoPagoId"`
	Monto                   net.Decimal `json:"monto" db:"Monto"`
	Fecha                   net.Fecha   `json:"fecha" db:"Fecha"`
	UsuarioId               *int64      `json:"usuarioId" db:"UsuarioId"`
	Anulado                 bool        `json:"anulado" db:"Anulado"`
	MovimientoCuentaId      *int64      `json:"movimientoCuentaId" db:"MovimientoCuentaId"`
	EstadoVerificacion      *string     `json:"estadoVerificacion" db:"EstadoVerificacion"`
	NumeroOperacion         *string     `json:"numeroOperacion" db:"NumeroOperacion"`
	ObservacionVerificacion *string     `json:"observacionVerificacion" db:"ObservacionVerificacion"`
	VerificadoEn            *net.Fecha  `json:"verificadoEn" db:"VerificadoEn"`
	VerificadoPorId         *int64      `json:"verificadoPorId" db:"VerificadoPorId"`
}

func (PagoVenta) TableName() string { return "PagoVenta" }

// Entidad es el nombre con el que la auditoría registra este modelo (el de la clase en .NET).
func (PagoVenta) Entidad() string { return "PagoVenta" }

func (m PagoVenta) Clave() string { return strconv.FormatInt(m.ID, 10) }
