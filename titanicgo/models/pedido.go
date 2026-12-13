// Code generated from the distributor schema. Edit freely: it is not regenerated.

package models

import (
	"strconv"

	"app/support/net"
)

type Pedido struct {
	ID            int64     `json:"id" db:"Id"`
	Numero        string    `json:"numero" db:"Numero"`
	ClienteId     int64     `json:"clienteId" db:"ClienteId"`
	ListaPrecioId *int64    `json:"listaPrecioId" db:"ListaPrecioId"`
	Fecha         net.Fecha `json:"fecha" db:"Fecha"`
	Estado        string    `json:"estado" db:"Estado"`
	Observacion   *string   `json:"observacion" db:"Observacion"`
	UsuarioId     *int64    `json:"usuarioId" db:"UsuarioId"`
	FechaCreacion net.Fecha `json:"fechaCreacion" db:"FechaCreacion"`
	AlmacenId     *int64    `json:"almacenId" db:"AlmacenId"`
	ReservaStock  bool      `json:"reservaStock" db:"ReservaStock"`
	CondicionPago string    `json:"condicionPago" db:"CondicionPago"`
	CotizacionId  *int64    `json:"cotizacionId" db:"CotizacionId"`
}

func (Pedido) TableName() string { return "Pedidos" }

// Entidad es el nombre con el que la auditoría registra este modelo (el de la clase en .NET).
func (Pedido) Entidad() string { return "Pedido" }

func (m Pedido) Clave() string { return strconv.FormatInt(m.ID, 10) }
