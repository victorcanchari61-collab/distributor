// Code generated from the distributor schema. Edit freely: it is not regenerated.

package models

import (
	"strconv"

	"app/support/net"
)

type CapaCosto struct {
	ID                 int64       `json:"id" db:"Id"`
	ProductoId         int64       `json:"productoId" db:"ProductoId"`
	AlmacenId          int64       `json:"almacenId" db:"AlmacenId"`
	MovimientoId       int64       `json:"movimientoId" db:"MovimientoId"`
	CantidadInicial    net.Decimal `json:"cantidadInicial" db:"CantidadInicial"`
	CantidadDisponible net.Decimal `json:"cantidadDisponible" db:"CantidadDisponible"`
	CostoUnitario      net.Decimal `json:"costoUnitario" db:"CostoUnitario"`
	Origen             string      `json:"origen" db:"Origen"`
	Fecha              net.Fecha   `json:"fecha" db:"Fecha"`
	FechaVencimiento   *net.Fecha  `json:"fechaVencimiento" db:"FechaVencimiento"`
	Lote               *string     `json:"lote" db:"Lote"`
}

func (CapaCosto) TableName() string { return "CapasCosto" }

// Entidad es el nombre con el que la auditoría registra este modelo (el de la clase en .NET).
func (CapaCosto) Entidad() string { return "CapaCosto" }

func (m CapaCosto) Clave() string { return strconv.FormatInt(m.ID, 10) }
