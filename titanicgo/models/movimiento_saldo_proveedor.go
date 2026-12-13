// Code generated from the distributor schema. Edit freely: it is not regenerated.

package models

import (
	"strconv"

	"app/support/net"
)

type MovimientoSaldoProveedor struct {
	ID                    int64       `json:"id" db:"Id"`
	ProveedorId           int64       `json:"proveedorId" db:"ProveedorId"`
	Tipo                  string      `json:"tipo" db:"Tipo"`
	Monto                 net.Decimal `json:"monto" db:"Monto"`
	Fecha                 net.Fecha   `json:"fecha" db:"Fecha"`
	DevolucionProveedorId *int64      `json:"devolucionProveedorId" db:"DevolucionProveedorId"`
	CompraPagoId          *int64      `json:"compraPagoId" db:"CompraPagoId"`
	MetodoPagoId          *int64      `json:"metodoPagoId" db:"MetodoPagoId"`
	MovimientoCuentaId    *int64      `json:"movimientoCuentaId" db:"MovimientoCuentaId"`
	Anulado               bool        `json:"anulado" db:"Anulado"`
	Observacion           *string     `json:"observacion" db:"Observacion"`
	UsuarioId             *int64      `json:"usuarioId" db:"UsuarioId"`
}

func (MovimientoSaldoProveedor) TableName() string { return "MovimientosSaldoProveedor" }

// Entidad es el nombre con el que la auditoría registra este modelo (el de la clase en .NET).
func (MovimientoSaldoProveedor) Entidad() string { return "MovimientoSaldoProveedor" }

func (m MovimientoSaldoProveedor) Clave() string { return strconv.FormatInt(m.ID, 10) }
