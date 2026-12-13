// Code generated from the distributor schema. Edit freely: it is not regenerated.

package models

import (
	"strconv"

	"app/support/net"
)

type Vehiculo struct {
	ID                      int64        `json:"id" db:"Id"`
	Placa                   string       `json:"placa" db:"Placa"`
	TipoVehiculoId          int64        `json:"tipoVehiculoId" db:"TipoVehiculoId"`
	Marca                   *string      `json:"marca" db:"Marca"`
	Modelo                  *string      `json:"modelo" db:"Modelo"`
	Anio                    *int64       `json:"anio" db:"Anio"`
	Color                   *string      `json:"color" db:"Color"`
	CapacidadKg             *net.Decimal `json:"capacidadKg" db:"CapacidadKg"`
	SoatNumero              *string      `json:"soatNumero" db:"SoatNumero"`
	SoatVence               *net.Fecha   `json:"soatVence" db:"SoatVence"`
	RevisionTecnicaVence    *net.Fecha   `json:"revisionTecnicaVence" db:"RevisionTecnicaVence"`
	PermisoCirculacionVence *net.Fecha   `json:"permisoCirculacionVence" db:"PermisoCirculacionVence"`
	Foto                    *string      `json:"foto" db:"Foto"`
	ConductorId             *int64       `json:"conductorId" db:"ConductorId"`
	Observacion             *string      `json:"observacion" db:"Observacion"`
	Activo                  bool         `json:"activo" db:"Activo"`
	FechaCreacion           net.Fecha    `json:"fechaCreacion" db:"FechaCreacion"`
}

func (Vehiculo) TableName() string { return "Vehiculos" }

// Entidad es el nombre con el que la auditoría registra este modelo (el de la clase en .NET).
func (Vehiculo) Entidad() string { return "Vehiculo" }

func (m Vehiculo) Clave() string { return strconv.FormatInt(m.ID, 10) }
