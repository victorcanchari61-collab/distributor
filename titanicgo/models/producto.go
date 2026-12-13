// Code generated from the distributor schema. Edit freely: it is not regenerated.

package models

import (
	"strconv"

	"app/support/net"
)

type Producto struct {
	ID                int64        `json:"id" db:"Id"`
	Codigo            string       `json:"codigo" db:"Codigo"`
	Nombre            string       `json:"nombre" db:"Nombre"`
	Descripcion       *string      `json:"descripcion" db:"Descripcion"`
	CategoriaId       *int64       `json:"categoriaId" db:"CategoriaId"`
	MarcaId           *int64       `json:"marcaId" db:"MarcaId"`
	UnidadBaseId      int64        `json:"unidadBaseId" db:"UnidadBaseId"`
	Contenido         *net.Decimal `json:"contenido" db:"Contenido"`
	ContenidoUnidadId *int64       `json:"contenidoUnidadId" db:"ContenidoUnidadId"`
	ControlaStock     bool         `json:"controlaStock" db:"ControlaStock"`
	StockMinimo       net.Decimal  `json:"stockMinimo" db:"StockMinimo"`
	Activo            bool         `json:"activo" db:"Activo"`
	FechaCreacion     net.Fecha    `json:"fechaCreacion" db:"FechaCreacion"`
	CostoReferencia   *net.Decimal `json:"costoReferencia" db:"CostoReferencia"`
	PesoUnidadBase    *net.Decimal `json:"pesoUnidadBase" db:"PesoUnidadBase"`
	PrecioReferencia  *net.Decimal `json:"precioReferencia" db:"PrecioReferencia"`
	AfectoIgv         bool         `json:"afectoIgv" db:"AfectoIgv"`
	Foto              *string      `json:"foto" db:"Foto"`
}

func (Producto) TableName() string { return "Productos" }

// Entidad es el nombre con el que la auditoría registra este modelo (el de la clase en .NET).
func (Producto) Entidad() string { return "Producto" }

func (m Producto) Clave() string { return strconv.FormatInt(m.ID, 10) }
