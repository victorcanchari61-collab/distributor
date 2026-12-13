// Code generated from the distributor schema. Edit freely: it is not regenerated.

package models

import (
	"strconv"

	"app/support/net"
)

type NotaVenta struct {
	ID                    int64     `json:"id" db:"Id"`
	Numero                string    `json:"numero" db:"Numero"`
	ClienteId             int64     `json:"clienteId" db:"ClienteId"`
	PedidoId              *int64    `json:"pedidoId" db:"PedidoId"`
	AlmacenId             int64     `json:"almacenId" db:"AlmacenId"`
	Fecha                 net.Fecha `json:"fecha" db:"Fecha"`
	Estado                string    `json:"estado" db:"Estado"`
	FormaPago             string    `json:"formaPago" db:"FormaPago"`
	Observacion           *string   `json:"observacion" db:"Observacion"`
	UsuarioId             *int64    `json:"usuarioId" db:"UsuarioId"`
	DocumentoInventarioId *int64    `json:"documentoInventarioId" db:"DocumentoInventarioId"`
	FechaCreacion         net.Fecha `json:"fechaCreacion" db:"FechaCreacion"`
	SoloComprobante       bool      `json:"soloComprobante" db:"SoloComprobante"`
}

func (NotaVenta) TableName() string { return "NotasVenta" }

// Entidad es el nombre con el que la auditoría registra este modelo (el de la clase en .NET).
func (NotaVenta) Entidad() string { return "NotaVenta" }

func (m NotaVenta) Clave() string { return strconv.FormatInt(m.ID, 10) }
