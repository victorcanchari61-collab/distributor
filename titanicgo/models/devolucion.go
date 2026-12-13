// Code generated from the distributor schema. Edit freely: it is not regenerated.

package models

import (
	"strconv"

	"app/support/net"
)

type Devolucion struct {
	ID                    int64      `json:"id" db:"Id"`
	Numero                string     `json:"numero" db:"Numero"`
	NotaVentaId           int64      `json:"notaVentaId" db:"NotaVentaId"`
	Fecha                 net.Fecha  `json:"fecha" db:"Fecha"`
	Estado                string     `json:"estado" db:"Estado"`
	Motivo                *string    `json:"motivo" db:"Motivo"`
	Observacion           *string    `json:"observacion" db:"Observacion"`
	AlmacenId             int64      `json:"almacenId" db:"AlmacenId"`
	UsuarioId             *int64     `json:"usuarioId" db:"UsuarioId"`
	AprobadoPorId         *int64     `json:"aprobadoPorId" db:"AprobadoPorId"`
	ResueltaEn            *net.Fecha `json:"resueltaEn" db:"ResueltaEn"`
	MotivoRechazo         *string    `json:"motivoRechazo" db:"MotivoRechazo"`
	DocumentoInventarioId *int64     `json:"documentoInventarioId" db:"DocumentoInventarioId"`
}

func (Devolucion) TableName() string { return "Devoluciones" }

// Entidad es el nombre con el que la auditoría registra este modelo (el de la clase en .NET).
func (Devolucion) Entidad() string { return "Devolucion" }

func (m Devolucion) Clave() string { return strconv.FormatInt(m.ID, 10) }
