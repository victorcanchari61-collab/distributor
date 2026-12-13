// Code generated from the distributor schema. Edit freely: it is not regenerated.

package models

import (
	"strconv"

	"app/support/net"
)

type Compra struct {
	ID                int64     `json:"id" db:"Id"`
	Numero            string    `json:"numero" db:"Numero"`
	ProveedorId       int64     `json:"proveedorId" db:"ProveedorId"`
	OrdenCompraId     *int64    `json:"ordenCompraId" db:"OrdenCompraId"`
	Fecha             net.Fecha `json:"fecha" db:"Fecha"`
	Estado            string    `json:"estado" db:"Estado"`
	Observacion       *string   `json:"observacion" db:"Observacion"`
	UsuarioId         *int64    `json:"usuarioId" db:"UsuarioId"`
	FechaCreacion     net.Fecha `json:"fechaCreacion" db:"FechaCreacion"`
	FormaPago         string    `json:"formaPago" db:"FormaPago"`
	NumeroComprobante *string   `json:"numeroComprobante" db:"NumeroComprobante"`
	SerieComprobante  *string   `json:"serieComprobante" db:"SerieComprobante"`
	TipoComprobante   string    `json:"tipoComprobante" db:"TipoComprobante"`
}

func (Compra) TableName() string { return "Compras" }

// Entidad es el nombre con el que la auditoría registra este modelo (el de la clase en .NET).
func (Compra) Entidad() string { return "Compra" }

func (m Compra) Clave() string { return strconv.FormatInt(m.ID, 10) }
