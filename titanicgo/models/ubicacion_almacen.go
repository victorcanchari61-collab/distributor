// Code generated from the distributor schema. Edit freely: it is not regenerated.

package models

import (
	"strconv"

	"app/support/net"
)

type UbicacionAlmacen struct {
	ID               int64     `json:"id" db:"Id"`
	AlmacenId        int64     `json:"almacenId" db:"AlmacenId"`
	PadreId          *int64    `json:"padreId" db:"PadreId"`
	Tipo             string    `json:"tipo" db:"Tipo"`
	Codigo           string    `json:"codigo" db:"Codigo"`
	Nombre           *string   `json:"nombre" db:"Nombre"`
	Activo           bool      `json:"activo" db:"Activo"`
	FechaCreacion    net.Fecha `json:"fechaCreacion" db:"FechaCreacion"`
	PlanoAlto        *int64    `json:"planoAlto" db:"PlanoAlto"`
	PlanoAncho       *int64    `json:"planoAncho" db:"PlanoAncho"`
	PlanoX           *int64    `json:"planoX" db:"PlanoX"`
	PlanoY           *int64    `json:"planoY" db:"PlanoY"`
	PlanoPartes      *string   `json:"planoPartes" db:"PlanoPartes"`
	PlanoHastaPisoId *int64    `json:"planoHastaPisoId" db:"PlanoHastaPisoId"`
}

func (UbicacionAlmacen) TableName() string { return "UbicacionesAlmacen" }

// Entidad es el nombre con el que la auditoría registra este modelo (el de la clase en .NET).
func (UbicacionAlmacen) Entidad() string { return "UbicacionAlmacen" }

func (m UbicacionAlmacen) Clave() string { return strconv.FormatInt(m.ID, 10) }
