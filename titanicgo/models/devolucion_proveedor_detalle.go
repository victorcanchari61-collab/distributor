// Code generated from the distributor schema. Edit freely: it is not regenerated.

package models

import (
	"strconv"

	"app/support/net"
)

type DevolucionProveedorDetalle struct {
	ID                             int64       `json:"id" db:"Id"`
	DevolucionProveedorId          int64       `json:"devolucionProveedorId" db:"DevolucionProveedorId"`
	CompraDetalleId                int64       `json:"compraDetalleId" db:"CompraDetalleId"`
	ProductoId                     int64       `json:"productoId" db:"ProductoId"`
	Cantidad                       net.Decimal `json:"cantidad" db:"Cantidad"`
	CostoUnitario                  net.Decimal `json:"costoUnitario" db:"CostoUnitario"`
	Origen                         string      `json:"origen" db:"Origen"`
	Resolucion                     string      `json:"resolucion" db:"Resolucion"`
	CantidadPresentacionDescontada net.Decimal `json:"cantidadPresentacionDescontada" db:"CantidadPresentacionDescontada"`
}

func (DevolucionProveedorDetalle) TableName() string { return "DevolucionProveedorDetalles" }

// Entidad es el nombre con el que la auditoría registra este modelo (el de la clase en .NET).
func (DevolucionProveedorDetalle) Entidad() string { return "DevolucionProveedorDetalle" }

func (m DevolucionProveedorDetalle) Clave() string { return strconv.FormatInt(m.ID, 10) }
