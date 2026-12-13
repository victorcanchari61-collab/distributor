// Code generated from the distributor schema. Edit freely: it is not regenerated.

package models

import (
	"strconv"

	"app/support/net"
)

type Financiamiento struct {
	ID                 int64       `json:"id" db:"Id"`
	Acreedor           string      `json:"acreedor" db:"Acreedor"`
	Descripcion        *string     `json:"descripcion" db:"Descripcion"`
	Fecha              net.Fecha   `json:"fecha" db:"Fecha"`
	MontoRecibido      net.Decimal `json:"montoRecibido" db:"MontoRecibido"`
	TotalADevolver     net.Decimal `json:"totalADevolver" db:"TotalADevolver"`
	CuentaFinancieraId int64       `json:"cuentaFinancieraId" db:"CuentaFinancieraId"`
	MovimientoCuentaId *int64      `json:"movimientoCuentaId" db:"MovimientoCuentaId"`
	Estado             string      `json:"estado" db:"Estado"`
	UsuarioId          *int64      `json:"usuarioId" db:"UsuarioId"`
	FechaCreacion      net.Fecha   `json:"fechaCreacion" db:"FechaCreacion"`
}

func (Financiamiento) TableName() string { return "Financiamientos" }

// Entidad es el nombre con el que la auditoría registra este modelo (el de la clase en .NET).
func (Financiamiento) Entidad() string { return "Financiamiento" }

func (m Financiamiento) Clave() string { return strconv.FormatInt(m.ID, 10) }
