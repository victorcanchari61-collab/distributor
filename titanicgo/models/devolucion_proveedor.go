// Code generated from the distributor schema. Edit freely: it is not regenerated.

package models

import (
	"strconv"

	"app/support/net"
)

type DevolucionProveedor struct {
	ID                    int64       `json:"id" db:"Id"`
	Numero                string      `json:"numero" db:"Numero"`
	CompraId              int64       `json:"compraId" db:"CompraId"`
	ProveedorId           int64       `json:"proveedorId" db:"ProveedorId"`
	Fecha                 net.Fecha   `json:"fecha" db:"Fecha"`
	Estado                string      `json:"estado" db:"Estado"`
	Motivo                string      `json:"motivo" db:"Motivo"`
	Observacion           *string     `json:"observacion" db:"Observacion"`
	AlmacenId             *int64      `json:"almacenId" db:"AlmacenId"`
	DocumentoInventarioId *int64      `json:"documentoInventarioId" db:"DocumentoInventarioId"`
	FechaReposicion       *net.Fecha  `json:"fechaReposicion" db:"FechaReposicion"`
	SerieNotaCredito      *string     `json:"serieNotaCredito" db:"SerieNotaCredito"`
	NumeroNotaCredito     *string     `json:"numeroNotaCredito" db:"NumeroNotaCredito"`
	MontoDescuento        net.Decimal `json:"montoDescuento" db:"MontoDescuento"`
	SaldoFavorGenerado    net.Decimal `json:"saldoFavorGenerado" db:"SaldoFavorGenerado"`
	UsuarioId             *int64      `json:"usuarioId" db:"UsuarioId"`
	FechaCreacion         net.Fecha   `json:"fechaCreacion" db:"FechaCreacion"`
}

func (DevolucionProveedor) TableName() string { return "DevolucionesProveedor" }

// Entidad es el nombre con el que la auditoría registra este modelo (el de la clase en .NET).
func (DevolucionProveedor) Entidad() string { return "DevolucionProveedor" }

func (m DevolucionProveedor) Clave() string { return strconv.FormatInt(m.ID, 10) }
