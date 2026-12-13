// Code generated from the distributor schema. Edit freely: it is not regenerated.

package models

import (
	"strconv"

	"app/support/net"
)

type MovimientoInventario struct {
	ID                   int64       `json:"id" db:"Id"`
	DocumentoId          int64       `json:"documentoId" db:"DocumentoId"`
	ProductoId           int64       `json:"productoId" db:"ProductoId"`
	AlmacenId            int64       `json:"almacenId" db:"AlmacenId"`
	MotivoId             int64       `json:"motivoId" db:"MotivoId"`
	Tipo                 string      `json:"tipo" db:"Tipo"`
	PresentacionId       *int64      `json:"presentacionId" db:"PresentacionId"`
	CantidadPresentacion net.Decimal `json:"cantidadPresentacion" db:"CantidadPresentacion"`
	Cantidad             net.Decimal `json:"cantidad" db:"Cantidad"`
	CostoUnitario        net.Decimal `json:"costoUnitario" db:"CostoUnitario"`
	CostoTotal           net.Decimal `json:"costoTotal" db:"CostoTotal"`
	Fecha                net.Fecha   `json:"fecha" db:"Fecha"`
	MovimientoOrigenId   *int64      `json:"movimientoOrigenId" db:"MovimientoOrigenId"`
	CompraDetalleId      *int64      `json:"compraDetalleId" db:"CompraDetalleId"`
	NotaVentaDetalleId   *int64      `json:"notaVentaDetalleId" db:"NotaVentaDetalleId"`
	RecojoVentaId        *int64      `json:"recojoVentaId" db:"RecojoVentaId"`
	PrestamoDetalleId    *int64      `json:"prestamoDetalleId" db:"PrestamoDetalleId"`
}

func (MovimientoInventario) TableName() string { return "MovimientosInventario" }

// Entidad es el nombre con el que la auditoría registra este modelo (el de la clase en .NET).
func (MovimientoInventario) Entidad() string { return "MovimientoInventario" }

func (m MovimientoInventario) Clave() string { return strconv.FormatInt(m.ID, 10) }
