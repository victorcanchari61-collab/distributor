// Code generated from the distributor schema. Edit freely: it is not regenerated.

package models

import (
	"strconv"

	"app/support/net"
)

type DocumentoInventario struct {
	ID                 int64     `json:"id" db:"Id"`
	Numero             string    `json:"numero" db:"Numero"`
	Tipo               string    `json:"tipo" db:"Tipo"`
	AlmacenId          int64     `json:"almacenId" db:"AlmacenId"`
	MotivoId           int64     `json:"motivoId" db:"MotivoId"`
	Fecha              net.Fecha `json:"fecha" db:"Fecha"`
	Estado             string    `json:"estado" db:"Estado"`
	Observacion        *string   `json:"observacion" db:"Observacion"`
	UsuarioId          *int64    `json:"usuarioId" db:"UsuarioId"`
	DocumentoAnuladoId *int64    `json:"documentoAnuladoId" db:"DocumentoAnuladoId"`
	FechaCreacion      net.Fecha `json:"fechaCreacion" db:"FechaCreacion"`
	AlmacenDestinoId   *int64    `json:"almacenDestinoId" db:"AlmacenDestinoId"`
	CompraId           *int64    `json:"compraId" db:"CompraId"`
	NotaVentaId        *int64    `json:"notaVentaId" db:"NotaVentaId"`
	RecojoVentaId      *int64    `json:"recojoVentaId" db:"RecojoVentaId"`
}

func (DocumentoInventario) TableName() string { return "DocumentosInventario" }

// Entidad es el nombre con el que la auditoría registra este modelo (el de la clase en .NET).
func (DocumentoInventario) Entidad() string { return "DocumentoInventario" }

func (m DocumentoInventario) Clave() string { return strconv.FormatInt(m.ID, 10) }
