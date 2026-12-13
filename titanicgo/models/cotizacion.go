// Code generated from the distributor schema. Edit freely: it is not regenerated.

package models

import (
	"strconv"

	"app/support/net"
)

type Cotizacion struct {
	ID             int64       `json:"id" db:"Id"`
	Numero         string      `json:"numero" db:"Numero"`
	ClienteId      int64       `json:"clienteId" db:"ClienteId"`
	VendedorId     *int64      `json:"vendedorId" db:"VendedorId"`
	ListaPrecioId  *int64      `json:"listaPrecioId" db:"ListaPrecioId"`
	Fecha          net.Fecha   `json:"fecha" db:"Fecha"`
	Estado         string      `json:"estado" db:"Estado"`
	Nota           *string     `json:"nota" db:"Nota"`
	Total          net.Decimal `json:"total" db:"Total"`
	FechaCierre    *net.Fecha  `json:"fechaCierre" db:"FechaCierre"`
	CerradaPorId   *int64      `json:"cerradaPorId" db:"CerradaPorId"`
	MotivoDescarte *string     `json:"motivoDescarte" db:"MotivoDescarte"`
}

func (Cotizacion) TableName() string { return "Cotizaciones" }

// Entidad es el nombre con el que la auditoría registra este modelo (el de la clase en .NET).
func (Cotizacion) Entidad() string { return "Cotizacion" }

func (m Cotizacion) Clave() string { return strconv.FormatInt(m.ID, 10) }
