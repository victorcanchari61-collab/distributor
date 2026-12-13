// Code generated from the distributor schema. Edit freely: it is not regenerated.

package models

import (
	"strconv"

	"app/support/net"
)

type OrdenCompra struct {
	ID                int64      `json:"id" db:"Id"`
	Numero            string     `json:"numero" db:"Numero"`
	ProveedorId       int64      `json:"proveedorId" db:"ProveedorId"`
	Fecha             net.Fecha  `json:"fecha" db:"Fecha"`
	FechaEsperada     *net.Fecha `json:"fechaEsperada" db:"FechaEsperada"`
	Estado            string     `json:"estado" db:"Estado"`
	Observacion       *string    `json:"observacion" db:"Observacion"`
	UsuarioId         *int64     `json:"usuarioId" db:"UsuarioId"`
	FechaCreacion     net.Fecha  `json:"fechaCreacion" db:"FechaCreacion"`
	SolicitudCompraId *int64     `json:"solicitudCompraId" db:"SolicitudCompraId"`
}

func (OrdenCompra) TableName() string { return "OrdenesCompra" }

// Entidad es el nombre con el que la auditoría registra este modelo (el de la clase en .NET).
func (OrdenCompra) Entidad() string { return "OrdenCompra" }

func (m OrdenCompra) Clave() string { return strconv.FormatInt(m.ID, 10) }
