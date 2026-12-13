// Code generated from the distributor schema. Edit freely: it is not regenerated.

package models

import (
	"strconv"

	"app/support/net"
)

type Proveedor struct {
	ID              int64     `json:"id" db:"Id"`
	Nombre          string    `json:"nombre" db:"Nombre"`
	Documento       string    `json:"documento" db:"Documento"`
	Direccion       *string   `json:"direccion" db:"Direccion"`
	Telefono        *string   `json:"telefono" db:"Telefono"`
	Email           *string   `json:"email" db:"Email"`
	Activo          bool      `json:"activo" db:"Activo"`
	FechaCreacion   net.Fecha `json:"fechaCreacion" db:"FechaCreacion"`
	Departamento    *string   `json:"departamento" db:"Departamento"`
	Distrito        *string   `json:"distrito" db:"Distrito"`
	NombreComercial *string   `json:"nombreComercial" db:"NombreComercial"`
	Rubro           *string   `json:"rubro" db:"Rubro"`
	Telefono2       *string   `json:"telefono2" db:"Telefono2"`
	TipoDoc         string    `json:"tipoDoc" db:"TipoDoc"`
	Provincia       *string   `json:"provincia" db:"Provincia"`
}

func (Proveedor) TableName() string { return "Proveedores" }

// Entidad es el nombre con el que la auditoría registra este modelo (el de la clase en .NET).
func (Proveedor) Entidad() string { return "Proveedor" }

func (m Proveedor) Clave() string { return strconv.FormatInt(m.ID, 10) }
