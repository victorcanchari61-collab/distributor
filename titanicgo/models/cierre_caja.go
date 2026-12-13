// Code generated from the distributor schema. Edit freely: it is not regenerated.

package models

import (
	"strconv"

	"app/support/net"
)

type CierreCaja struct {
	ID                  int64       `json:"id" db:"Id"`
	CuentaFinancieraId  int64       `json:"cuentaFinancieraId" db:"CuentaFinancieraId"`
	UsuarioId           int64       `json:"usuarioId" db:"UsuarioId"`
	Fecha               net.Fecha   `json:"fecha" db:"Fecha"`
	SaldoSistema        net.Decimal `json:"saldoSistema" db:"SaldoSistema"`
	Billetes            net.Decimal `json:"billetes" db:"Billetes"`
	Monedas             net.Decimal `json:"monedas" db:"Monedas"`
	CuentaDestinoId     int64       `json:"cuentaDestinoId" db:"CuentaDestinoId"`
	MovimientoSalidaId  *int64      `json:"movimientoSalidaId" db:"MovimientoSalidaId"`
	MovimientoEntradaId *int64      `json:"movimientoEntradaId" db:"MovimientoEntradaId"`
	Observacion         *string     `json:"observacion" db:"Observacion"`
	Anulado             bool        `json:"anulado" db:"Anulado"`
	MovimientoAjusteId  *int64      `json:"movimientoAjusteId" db:"MovimientoAjusteId"`
}

func (CierreCaja) TableName() string { return "CierresCaja" }

// Entidad es el nombre con el que la auditoría registra este modelo (el de la clase en .NET).
func (CierreCaja) Entidad() string { return "CierreCaja" }

func (m CierreCaja) Clave() string { return strconv.FormatInt(m.ID, 10) }
