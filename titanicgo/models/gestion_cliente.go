// Code generated from the distributor schema. Edit freely: it is not regenerated.

package models

import (
	"strconv"

	"app/support/net"
)

type GestionCliente struct {
	ID                  int64      `json:"id" db:"Id"`
	ClienteId           int64      `json:"clienteId" db:"ClienteId"`
	Fecha               net.Fecha  `json:"fecha" db:"Fecha"`
	TipoContacto        string     `json:"tipoContacto" db:"TipoContacto"`
	Resultado           string     `json:"resultado" db:"Resultado"`
	ProximaAccion       *string    `json:"proximaAccion" db:"ProximaAccion"`
	ProximoSeguimiento  *net.Fecha `json:"proximoSeguimiento" db:"ProximoSeguimiento"`
	UsuarioId           *int64     `json:"usuarioId" db:"UsuarioId"`
	FechaCreacion       net.Fecha  `json:"fechaCreacion" db:"FechaCreacion"`
	Comentario          *string    `json:"comentario" db:"Comentario"`
	ProximoTipoContacto *string    `json:"proximoTipoContacto" db:"ProximoTipoContacto"`
	SeguimientoEstado   *string    `json:"seguimientoEstado" db:"SeguimientoEstado"`
}

func (GestionCliente) TableName() string { return "GestionesCliente" }

// Entidad es el nombre con el que la auditoría registra este modelo (el de la clase en .NET).
func (GestionCliente) Entidad() string { return "GestionCliente" }

func (m GestionCliente) Clave() string { return strconv.FormatInt(m.ID, 10) }
