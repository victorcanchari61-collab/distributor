// Code generated from the distributor schema. Edit freely: it is not regenerated.

package models

import (
	"strconv"

	"app/support/net"
)

type RecojoVenta struct {
	ID                    int64       `json:"id" db:"Id"`
	NotaVentaId           int64       `json:"notaVentaId" db:"NotaVentaId"`
	ProductoId            int64       `json:"productoId" db:"ProductoId"`
	PresentacionId        *int64      `json:"presentacionId" db:"PresentacionId"`
	CantidadPresentacion  net.Decimal `json:"cantidadPresentacion" db:"CantidadPresentacion"`
	Cantidad              net.Decimal `json:"cantidad" db:"Cantidad"`
	PrecioUnitario        net.Decimal `json:"precioUnitario" db:"PrecioUnitario"`
	Importe               net.Decimal `json:"importe" db:"Importe"`
	AlmacenId             *int64      `json:"almacenId" db:"AlmacenId"`
	MotivoId              int64       `json:"motivoId" db:"MotivoId"`
	Observacion           *string     `json:"observacion" db:"Observacion"`
	UsuarioId             *int64      `json:"usuarioId" db:"UsuarioId"`
	Fecha                 net.Fecha   `json:"fecha" db:"Fecha"`
	DocumentoInventarioId *int64      `json:"documentoInventarioId" db:"DocumentoInventarioId"`
	Estado                string      `json:"estado" db:"Estado"`
	VerificadoEn          *net.Fecha  `json:"verificadoEn" db:"VerificadoEn"`
	VerificadoPorId       *int64      `json:"verificadoPorId" db:"VerificadoPorId"`
}

func (RecojoVenta) TableName() string { return "RecojosVenta" }

// Entidad es el nombre con el que la auditoría registra este modelo (el de la clase en .NET).
func (RecojoVenta) Entidad() string { return "RecojoVenta" }

func (m RecojoVenta) Clave() string { return strconv.FormatInt(m.ID, 10) }
