// Code generated from the distributor schema. Edit freely: it is not regenerated.

package models

import (
	"strconv"

	"app/support/net"
)

type MovimientoOperativo struct {
	ID                 int64       `json:"id" db:"Id"`
	CuentaFinancieraId int64       `json:"cuentaFinancieraId" db:"CuentaFinancieraId"`
	Tipo               string      `json:"tipo" db:"Tipo"`
	MotivoGastoId      int64       `json:"motivoGastoId" db:"MotivoGastoId"`
	Monto              net.Decimal `json:"monto" db:"Monto"`
	Fecha              net.Fecha   `json:"fecha" db:"Fecha"`
	Descripcion        *string     `json:"descripcion" db:"Descripcion"`
	GastoRecurrenteId  *int64      `json:"gastoRecurrenteId" db:"GastoRecurrenteId"`
	UsuarioId          *int64      `json:"usuarioId" db:"UsuarioId"`
	Anulado            bool        `json:"anulado" db:"Anulado"`
	MovimientoCuentaId *int64      `json:"movimientoCuentaId" db:"MovimientoCuentaId"`
}

func (MovimientoOperativo) TableName() string { return "MovimientosOperativos" }

// Entidad es el nombre con el que la auditoría registra este modelo (el de la clase en .NET).
func (MovimientoOperativo) Entidad() string { return "MovimientoOperativo" }

func (m MovimientoOperativo) Clave() string { return strconv.FormatInt(m.ID, 10) }
