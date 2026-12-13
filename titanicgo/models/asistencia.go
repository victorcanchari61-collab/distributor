// Code generated from the distributor schema. Edit freely: it is not regenerated.

package models

import (
	"strconv"

	"app/support/net"
)

type Asistencia struct {
	ID            int64     `json:"id" db:"Id"`
	EmpleadoId    int64     `json:"empleadoId" db:"EmpleadoId"`
	Fecha         net.Fecha `json:"fecha" db:"Fecha"`
	Estado        string    `json:"estado" db:"Estado"`
	Observacion   *string   `json:"observacion" db:"Observacion"`
	UsuarioId     *int64    `json:"usuarioId" db:"UsuarioId"`
	FechaRegistro net.Fecha `json:"fechaRegistro" db:"FechaRegistro"`
	Anulado       bool      `json:"anulado" db:"Anulado"`
}

func (Asistencia) TableName() string { return "Asistencias" }

// Entidad es el nombre con el que la auditoría registra este modelo (el de la clase en .NET).
func (Asistencia) Entidad() string { return "Asistencia" }

func (m Asistencia) Clave() string { return strconv.FormatInt(m.ID, 10) }
