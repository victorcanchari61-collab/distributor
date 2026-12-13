// Code generated from the distributor schema. Edit freely: it is not regenerated.

package models

import (
	"strconv"
)

type MetodoPago struct {
	ID                 int64   `json:"id" db:"Id"`
	Nombre             string  `json:"nombre" db:"Nombre"`
	Activo             bool    `json:"activo" db:"Activo"`
	Tipo               string  `json:"tipo" db:"Tipo"`
	CuentaFinancieraId *int64  `json:"cuentaFinancieraId" db:"CuentaFinancieraId"`
	Numero             *string `json:"numero" db:"Numero"`
}

func (MetodoPago) TableName() string { return "MetodosPago" }

// Entidad es el nombre con el que la auditoría registra este modelo (el de la clase en .NET).
func (MetodoPago) Entidad() string { return "MetodoPago" }

func (m MetodoPago) Clave() string { return strconv.FormatInt(m.ID, 10) }
