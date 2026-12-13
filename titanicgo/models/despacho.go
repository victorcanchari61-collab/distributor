// Code generated from the distributor schema. Edit freely: it is not regenerated.

package models

import (
	"strconv"

	"app/support/net"
)

type Despacho struct {
	ID            int64      `json:"id" db:"Id"`
	Numero        string     `json:"numero" db:"Numero"`
	Fecha         net.Fecha  `json:"fecha" db:"Fecha"`
	RutaId        int64      `json:"rutaId" db:"RutaId"`
	VehiculoId    int64      `json:"vehiculoId" db:"VehiculoId"`
	ConductorId   int64      `json:"conductorId" db:"ConductorId"`
	Estado        string     `json:"estado" db:"Estado"`
	Observacion   *string    `json:"observacion" db:"Observacion"`
	UsuarioId     *int64     `json:"usuarioId" db:"UsuarioId"`
	FechaCreacion net.Fecha  `json:"fechaCreacion" db:"FechaCreacion"`
	PedidosDesde  *net.Fecha `json:"pedidosDesde" db:"PedidosDesde"`
	PedidosHasta  *net.Fecha `json:"pedidosHasta" db:"PedidosHasta"`
	DiaVisita     *string    `json:"diaVisita" db:"DiaVisita"`
}

func (Despacho) TableName() string { return "Despachos" }

// Entidad es el nombre con el que la auditoría registra este modelo (el de la clase en .NET).
func (Despacho) Entidad() string { return "Despacho" }

func (m Despacho) Clave() string { return strconv.FormatInt(m.ID, 10) }
