// Code generated from the distributor schema. Edit freely: it is not regenerated.

package models

import (
	"strconv"

	"app/support/net"
)

type DeudaAnteriorPago struct {
	ID                 int64       `json:"id" db:"Id"`
	DeudaAnteriorId    int64       `json:"deudaAnteriorId" db:"DeudaAnteriorId"`
	Fecha              net.Fecha   `json:"fecha" db:"Fecha"`
	Monto              net.Decimal `json:"monto" db:"Monto"`
	Metodo             string      `json:"metodo" db:"Metodo"`
	DelSistemaAnterior bool        `json:"delSistemaAnterior" db:"DelSistemaAnterior"`
	MetodoPagoId       *int64      `json:"metodoPagoId" db:"MetodoPagoId"`
	MovimientoCuentaId *int64      `json:"movimientoCuentaId" db:"MovimientoCuentaId"`
	DesdeBoveda        bool        `json:"desdeBoveda" db:"DesdeBoveda"`
	Nota               *string     `json:"nota" db:"Nota"`
	UsuarioId          *int64      `json:"usuarioId" db:"UsuarioId"`
	Anulado            bool        `json:"anulado" db:"Anulado"`
}

func (DeudaAnteriorPago) TableName() string { return "DeudaAnteriorPagos" }

// Entidad es el nombre con el que la auditoría registra este modelo (el de la clase en .NET).
func (DeudaAnteriorPago) Entidad() string { return "DeudaAnteriorPago" }

func (m DeudaAnteriorPago) Clave() string { return strconv.FormatInt(m.ID, 10) }
