// Code generated from the distributor schema. Edit freely: it is not regenerated.

package models

import (
	"strconv"

	"app/support/net"
)

type Almacen struct {
	ID            int64     `json:"id" db:"Id"`
	Codigo        string    `json:"codigo" db:"Codigo"`
	Nombre        string    `json:"nombre" db:"Nombre"`
	Direccion     *string   `json:"direccion" db:"Direccion"`
	EsPrincipal   bool      `json:"esPrincipal" db:"EsPrincipal"`
	Activo        bool      `json:"activo" db:"Activo"`
	FechaCreacion net.Fecha `json:"fechaCreacion" db:"FechaCreacion"`
	DistritoId    *int64    `json:"distritoId" db:"DistritoId"`
	Referencia    *string   `json:"referencia" db:"Referencia"`
	Responsable   *string   `json:"responsable" db:"Responsable"`
	Telefono      *string   `json:"telefono" db:"Telefono"`
	Tipo          string    `json:"tipo" db:"Tipo"`
}

func (Almacen) TableName() string { return "Almacenes" }

// Entidad es el nombre con el que la auditoría registra este modelo (el de la clase en .NET).
func (Almacen) Entidad() string { return "Almacen" }

func (m Almacen) Clave() string { return strconv.FormatInt(m.ID, 10) }
