// Code generated from the distributor schema. Edit freely: it is not regenerated.

package models

import (
	"strconv"

	"app/support/net"
)

type Cliente struct {
	ID               int64     `json:"id" db:"Id"`
	Nombre           string    `json:"nombre" db:"Nombre"`
	Documento        string    `json:"documento" db:"Documento"`
	Direccion        *string   `json:"direccion" db:"Direccion"`
	Telefono         *string   `json:"telefono" db:"Telefono"`
	Email            *string   `json:"email" db:"Email"`
	Activo           bool      `json:"activo" db:"Activo"`
	FechaCreacion    net.Fecha `json:"fechaCreacion" db:"FechaCreacion"`
	DiaVisita        *string   `json:"diaVisita" db:"DiaVisita"`
	TipoDoc          string    `json:"tipoDoc" db:"TipoDoc"`
	MercadoId        *int64    `json:"mercadoId" db:"MercadoId"`
	RutaId           *int64    `json:"rutaId" db:"RutaId"`
	DistritoId       *int64    `json:"distritoId" db:"DistritoId"`
	VendedorId       *int64    `json:"vendedorId" db:"VendedorId"`
	ListaPrecioId    *int64    `json:"listaPrecioId" db:"ListaPrecioId"`
	DocumentoAlterno *string   `json:"documentoAlterno" db:"DocumentoAlterno"`
	TipoDocAlterno   *string   `json:"tipoDocAlterno" db:"TipoDocAlterno"`
	NombreAlterno    *string   `json:"nombreAlterno" db:"NombreAlterno"`
}

func (Cliente) TableName() string { return "Clientes" }

// Entidad es el nombre con el que la auditoría registra este modelo (el de la clase en .NET).
func (Cliente) Entidad() string { return "Cliente" }

func (m Cliente) Clave() string { return strconv.FormatInt(m.ID, 10) }
