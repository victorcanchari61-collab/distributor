// Code generated from the distributor schema. Edit freely: it is not regenerated.

package models

import (
	"strconv"

	"app/support/net"
)

type Conductor struct {
	ID                int64      `json:"id" db:"Id"`
	Nombre            string     `json:"nombre" db:"Nombre"`
	Documento         string     `json:"documento" db:"Documento"`
	Telefono          *string    `json:"telefono" db:"Telefono"`
	Direccion         *string    `json:"direccion" db:"Direccion"`
	LicenciaNumero    *string    `json:"licenciaNumero" db:"LicenciaNumero"`
	LicenciaCategoria *string    `json:"licenciaCategoria" db:"LicenciaCategoria"`
	LicenciaVence     *net.Fecha `json:"licenciaVence" db:"LicenciaVence"`
	Foto              *string    `json:"foto" db:"Foto"`
	FechaIngreso      *net.Fecha `json:"fechaIngreso" db:"FechaIngreso"`
	Observacion       *string    `json:"observacion" db:"Observacion"`
	Activo            bool       `json:"activo" db:"Activo"`
	FechaCreacion     net.Fecha  `json:"fechaCreacion" db:"FechaCreacion"`
}

func (Conductor) TableName() string { return "Conductores" }

// Entidad es el nombre con el que la auditoría registra este modelo (el de la clase en .NET).
func (Conductor) Entidad() string { return "Conductor" }

func (m Conductor) Clave() string { return strconv.FormatInt(m.ID, 10) }
