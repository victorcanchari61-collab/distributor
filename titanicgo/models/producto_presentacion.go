// Code generated from the distributor schema. Edit freely: it is not regenerated.

package models

import (
	"strconv"

	"app/support/net"
)

type ProductoPresentacion struct {
	ID                    int64       `json:"id" db:"Id"`
	ProductoId            int64       `json:"productoId" db:"ProductoId"`
	UnidadId              int64       `json:"unidadId" db:"UnidadId"`
	Nombre                string      `json:"nombre" db:"Nombre"`
	Factor                net.Decimal `json:"factor" db:"Factor"`
	EsCompra              bool        `json:"esCompra" db:"EsCompra"`
	EsVenta               bool        `json:"esVenta" db:"EsVenta"`
	PredeterminadaVenta   bool        `json:"predeterminadaVenta" db:"PredeterminadaVenta"`
	PredeterminadaCompra  bool        `json:"predeterminadaCompra" db:"PredeterminadaCompra"`
	CodigoBarras          *string     `json:"codigoBarras" db:"CodigoBarras"`
	Activo                bool        `json:"activo" db:"Activo"`
	PrecioPorPresentacion bool        `json:"precioPorPresentacion" db:"PrecioPorPresentacion"`
}

func (ProductoPresentacion) TableName() string { return "ProductoPresentaciones" }

// Entidad es el nombre con el que la auditoría registra este modelo (el de la clase en .NET).
func (ProductoPresentacion) Entidad() string { return "ProductoPresentacion" }

func (m ProductoPresentacion) Clave() string { return strconv.FormatInt(m.ID, 10) }
