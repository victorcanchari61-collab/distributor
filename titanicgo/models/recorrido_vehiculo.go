// Code generated from the distributor schema. Edit freely: it is not regenerated.

package models

import (
	"strconv"
)

type RecorridoVehiculo struct {
	ID         int64  `json:"id" db:"Id"`
	VehiculoId int64  `json:"vehiculoId" db:"VehiculoId"`
	Dia        string `json:"dia" db:"Dia"`
	RutaId     int64  `json:"rutaId" db:"RutaId"`
}

func (RecorridoVehiculo) TableName() string { return "RecorridosVehiculo" }

// Entidad es el nombre con el que la auditoría registra este modelo (el de la clase en .NET).
func (RecorridoVehiculo) Entidad() string { return "RecorridoVehiculo" }

func (m RecorridoVehiculo) Clave() string { return strconv.FormatInt(m.ID, 10) }
