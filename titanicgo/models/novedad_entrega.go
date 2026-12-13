// Code generated from the distributor schema. Edit freely: it is not regenerated.

package models

import (
	"strconv"

	"app/support/net"
)

type NovedadEntrega struct {
	ID                      int64        `json:"id" db:"Id"`
	Tipo                    string       `json:"tipo" db:"Tipo"`
	PedidoId                int64        `json:"pedidoId" db:"PedidoId"`
	PedidoDetalleId         *int64       `json:"pedidoDetalleId" db:"PedidoDetalleId"`
	NotaVentaId             *int64       `json:"notaVentaId" db:"NotaVentaId"`
	DespachoId              *int64       `json:"despachoId" db:"DespachoId"`
	ProductoId              int64        `json:"productoId" db:"ProductoId"`
	PresentacionId          *int64       `json:"presentacionId" db:"PresentacionId"`
	CantidadPedida          net.Decimal  `json:"cantidadPedida" db:"CantidadPedida"`
	CantidadEntregada       net.Decimal  `json:"cantidadEntregada" db:"CantidadEntregada"`
	Importe                 net.Decimal  `json:"importe" db:"Importe"`
	MotivoId                int64        `json:"motivoId" db:"MotivoId"`
	Observacion             *string      `json:"observacion" db:"Observacion"`
	UsuarioId               *int64       `json:"usuarioId" db:"UsuarioId"`
	Fecha                   net.Fecha    `json:"fecha" db:"Fecha"`
	Estado                  string       `json:"estado" db:"Estado"`
	CantidadRegresada       *net.Decimal `json:"cantidadRegresada" db:"CantidadRegresada"`
	VerificadoPorId         *int64       `json:"verificadoPorId" db:"VerificadoPorId"`
	VerificadoEn            *net.Fecha   `json:"verificadoEn" db:"VerificadoEn"`
	ObservacionVerificacion *string      `json:"observacionVerificacion" db:"ObservacionVerificacion"`
	ResultadoRevisionId     *int64       `json:"resultadoRevisionId" db:"ResultadoRevisionId"`
}

func (NovedadEntrega) TableName() string { return "NovedadesEntrega" }

// Entidad es el nombre con el que la auditoría registra este modelo (el de la clase en .NET).
func (NovedadEntrega) Entidad() string { return "NovedadEntrega" }

func (m NovedadEntrega) Clave() string { return strconv.FormatInt(m.ID, 10) }
