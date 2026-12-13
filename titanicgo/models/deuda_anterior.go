// Code generated from the distributor schema. Edit freely: it is not regenerated.

package models

import (
	"strconv"

	"app/support/net"
)

type DeudaAnterior struct {
	ID               int64       `json:"id" db:"Id"`
	Tipo             string      `json:"tipo" db:"Tipo"`
	OrigenId         int64       `json:"origenId" db:"OrigenId"`
	Documento        string      `json:"documento" db:"Documento"`
	Nombre           string      `json:"nombre" db:"Nombre"`
	Fecha            net.Fecha   `json:"fecha" db:"Fecha"`
	Vencimiento      *net.Fecha  `json:"vencimiento" db:"Vencimiento"`
	Total            net.Decimal `json:"total" db:"Total"`
	Pagado           net.Decimal `json:"pagado" db:"Pagado"`
	FechaImportacion net.Fecha   `json:"fechaImportacion" db:"FechaImportacion"`
	ImportadoPorId   *int64      `json:"importadoPorId" db:"ImportadoPorId"`
	RutaId           *int64      `json:"rutaId" db:"RutaId"`
}

func (DeudaAnterior) TableName() string { return "DeudasAnteriores" }

// Entidad es el nombre con el que la auditoría registra este modelo (el de la clase en .NET).
func (DeudaAnterior) Entidad() string { return "DeudaAnterior" }

func (m DeudaAnterior) Clave() string { return strconv.FormatInt(m.ID, 10) }
