// Code generated from the distributor schema. Edit freely: it is not regenerated.

package models

import "app/support/net"

type RegistroAuditoria struct {
	ID                int64     `json:"id" db:"Id"`
	Fecha             net.Fecha `json:"fecha" db:"Fecha"`
	UsuarioId         *int64    `json:"usuarioId" db:"UsuarioId"`
	Entidad           string    `json:"entidad" db:"Entidad"`
	EntidadId         string    `json:"entidadId" db:"EntidadId"`
	Accion            string    `json:"accion" db:"Accion"`
	ValoresAnteriores *string   `json:"valoresAnteriores" db:"ValoresAnteriores"`
	ValoresNuevos     *string   `json:"valoresNuevos" db:"ValoresNuevos"`
}

func (RegistroAuditoria) TableName() string { return "Auditoria" }
