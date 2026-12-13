// Code generated from the distributor schema. Edit freely: it is not regenerated.

package models

import (
	"strconv"
)

type SerieCpe struct {
	ID           int64   `json:"id" db:"Id"`
	Tipo         string  `json:"tipo" db:"Tipo"`
	Serie        string  `json:"serie" db:"Serie"`
	AplicaA      *string `json:"aplicaA" db:"AplicaA"`
	UltimoNumero int64   `json:"ultimoNumero" db:"UltimoNumero"`
	Activa       bool    `json:"activa" db:"Activa"`
	EmpresaId    int64   `json:"empresaId" db:"EmpresaId"`
}

func (SerieCpe) TableName() string { return "SeriesCpe" }

// Entidad es el nombre con el que la auditoría registra este modelo (el de la clase en .NET).
func (SerieCpe) Entidad() string { return "SerieCpe" }

func (m SerieCpe) Clave() string { return strconv.FormatInt(m.ID, 10) }
