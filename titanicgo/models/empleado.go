// Code generated from the distributor schema. Edit freely: it is not regenerated.

package models

import (
	"strconv"

	"app/support/net"
)

type Empleado struct {
	ID            int64        `json:"id" db:"Id"`
	Documento     string       `json:"documento" db:"Documento"`
	TipoDoc       string       `json:"tipoDoc" db:"TipoDoc"`
	Nombres       string       `json:"nombres" db:"Nombres"`
	Apellidos     string       `json:"apellidos" db:"Apellidos"`
	Telefono      *string      `json:"telefono" db:"Telefono"`
	Email         *string      `json:"email" db:"Email"`
	Direccion     *string      `json:"direccion" db:"Direccion"`
	Cargo         *string      `json:"cargo" db:"Cargo"`
	Area          *string      `json:"area" db:"Area"`
	FechaIngreso  *net.Fecha   `json:"fechaIngreso" db:"FechaIngreso"`
	FechaCese     *net.Fecha   `json:"fechaCese" db:"FechaCese"`
	Observacion   *string      `json:"observacion" db:"Observacion"`
	Activo        bool         `json:"activo" db:"Activo"`
	FechaCreacion net.Fecha    `json:"fechaCreacion" db:"FechaCreacion"`
	SueldoSemanal *net.Decimal `json:"sueldoSemanal" db:"SueldoSemanal"`
}

func (Empleado) TableName() string { return "Empleados" }

// Entidad es el nombre con el que la auditoría registra este modelo (el de la clase en .NET).
func (Empleado) Entidad() string { return "Empleado" }

func (m Empleado) Clave() string { return strconv.FormatInt(m.ID, 10) }
