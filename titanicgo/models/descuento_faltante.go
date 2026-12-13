// Code generated from the distributor schema. Edit freely: it is not regenerated.

package models

import (
	"strconv"

	"app/support/net"
)

type DescuentoFaltante struct {
	ID            int64       `json:"id" db:"Id"`
	CierreCajaId  *int64      `json:"cierreCajaId" db:"CierreCajaId"`
	UsuarioId     int64       `json:"usuarioId" db:"UsuarioId"`
	Monto         net.Decimal `json:"monto" db:"Monto"`
	MontoAplicado net.Decimal `json:"montoAplicado" db:"MontoAplicado"`
	Estado        string      `json:"estado" db:"Estado"`
	PagoVentaId   *int64      `json:"pagoVentaId" db:"PagoVentaId"`
}

func (DescuentoFaltante) TableName() string { return "DescuentosFaltante" }

// Entidad es el nombre con el que la auditoría registra este modelo (el de la clase en .NET).
func (DescuentoFaltante) Entidad() string { return "DescuentoFaltante" }

func (m DescuentoFaltante) Clave() string { return strconv.FormatInt(m.ID, 10) }
