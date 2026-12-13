// Code generated from the distributor schema. Edit freely: it is not regenerated.

package models

import (
	"strconv"
)

type DespachoDetalle struct {
	ID         int64 `json:"id" db:"Id"`
	DespachoId int64 `json:"despachoId" db:"DespachoId"`
	PedidoId   int64 `json:"pedidoId" db:"PedidoId"`
}

func (DespachoDetalle) TableName() string { return "DespachoDetalles" }

// Entidad es el nombre con el que la auditoría registra este modelo (el de la clase en .NET).
func (DespachoDetalle) Entidad() string { return "DespachoDetalle" }

func (m DespachoDetalle) Clave() string { return strconv.FormatInt(m.ID, 10) }
