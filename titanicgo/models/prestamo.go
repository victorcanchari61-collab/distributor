// Code generated from the distributor schema. Edit freely: it is not regenerated.

package models

import (
	"strconv"

	"app/support/net"
)

type Prestamo struct {
	ID            int64     `json:"id" db:"Id"`
	Numero        string    `json:"numero" db:"Numero"`
	Tipo          string    `json:"tipo" db:"Tipo"`
	Contraparte   string    `json:"contraparte" db:"Contraparte"`
	AlmacenId     int64     `json:"almacenId" db:"AlmacenId"`
	Fecha         net.Fecha `json:"fecha" db:"Fecha"`
	Estado        string    `json:"estado" db:"Estado"`
	Observacion   *string   `json:"observacion" db:"Observacion"`
	UsuarioId     *int64    `json:"usuarioId" db:"UsuarioId"`
	FechaCreacion net.Fecha `json:"fechaCreacion" db:"FechaCreacion"`
}

func (Prestamo) TableName() string { return "Prestamos" }

// Entidad es el nombre con el que la auditoría registra este modelo (el de la clase en .NET).
func (Prestamo) Entidad() string { return "Prestamo" }

func (m Prestamo) Clave() string { return strconv.FormatInt(m.ID, 10) }
