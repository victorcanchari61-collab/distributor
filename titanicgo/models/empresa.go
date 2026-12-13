// Code generated from the distributor schema. Edit freely: it is not regenerated.

package models

import (
	"strconv"

	"app/support/net"
)

type Empresa struct {
	ID                 int64      `json:"id" db:"Id"`
	RazonSocial        string     `json:"razonSocial" db:"RazonSocial"`
	NombreComercial    string     `json:"nombreComercial" db:"NombreComercial"`
	Ruc                string     `json:"ruc" db:"Ruc"`
	Direccion          *string    `json:"direccion" db:"Direccion"`
	Telefono           *string    `json:"telefono" db:"Telefono"`
	Email              *string    `json:"email" db:"Email"`
	Activa             bool       `json:"activa" db:"Activa"`
	FechaCreacion      net.Fecha  `json:"fechaCreacion" db:"FechaCreacion"`
	Departamento       *string    `json:"departamento" db:"Departamento"`
	Distrito           *string    `json:"distrito" db:"Distrito"`
	Provincia          *string    `json:"provincia" db:"Provincia"`
	RepresentanteLegal *string    `json:"representanteLegal" db:"RepresentanteLegal"`
	SitioWeb           *string    `json:"sitioWeb" db:"SitioWeb"`
	Habilitada         bool       `json:"habilitada" db:"Habilitada"`
	CertificadoTitular *string    `json:"certificadoTitular" db:"CertificadoTitular"`
	CertificadoVenceEl *net.Fecha `json:"certificadoVenceEl" db:"CertificadoVenceEl"`
	ClaveSol           *string    `json:"-" db:"ClaveSol"`
	ModoPrueba         bool       `json:"modoPrueba" db:"ModoPrueba"`
	Ubigeo             *string    `json:"ubigeo" db:"Ubigeo"`
	UsuarioSol         *string    `json:"usuarioSol" db:"UsuarioSol"`
	CertificadoPem     *string    `json:"-" db:"CertificadoPem"`
	WhatsAppAutomatico bool       `json:"whatsAppAutomatico" db:"WhatsAppAutomatico"`
	WhatsAppPlantilla  *string    `json:"whatsAppPlantilla" db:"WhatsAppPlantilla"`
}

func (Empresa) TableName() string { return "Empresas" }

// Entidad es el nombre con el que la auditoría registra este modelo (el de la clase en .NET).
func (Empresa) Entidad() string { return "Empresa" }

func (m Empresa) Clave() string { return strconv.FormatInt(m.ID, 10) }
