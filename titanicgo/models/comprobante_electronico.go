// Code generated from the distributor schema. Edit freely: it is not regenerated.

package models

import (
	"strconv"

	"app/support/net"
)

type ComprobanteElectronico struct {
	ID                int64       `json:"id" db:"Id"`
	Tipo              string      `json:"tipo" db:"Tipo"`
	Serie             string      `json:"serie" db:"Serie"`
	Numero            int64       `json:"numero" db:"Numero"`
	NotaVentaId       *int64      `json:"notaVentaId" db:"NotaVentaId"`
	AfectadoId        *int64      `json:"afectadoId" db:"AfectadoId"`
	FechaEmision      net.Fecha   `json:"fechaEmision" db:"FechaEmision"`
	ClienteId         *int64      `json:"clienteId" db:"ClienteId"`
	ClienteTipoDoc    string      `json:"clienteTipoDoc" db:"ClienteTipoDoc"`
	ClienteDocumento  string      `json:"clienteDocumento" db:"ClienteDocumento"`
	ClienteNombre     string      `json:"clienteNombre" db:"ClienteNombre"`
	ClienteDireccion  *string     `json:"clienteDireccion" db:"ClienteDireccion"`
	Moneda            string      `json:"moneda" db:"Moneda"`
	OpGravada         net.Decimal `json:"opGravada" db:"OpGravada"`
	OpExonerada       net.Decimal `json:"opExonerada" db:"OpExonerada"`
	Igv               net.Decimal `json:"igv" db:"Igv"`
	Total             net.Decimal `json:"total" db:"Total"`
	CodMotivo         *string     `json:"codMotivo" db:"CodMotivo"`
	DesMotivo         *string     `json:"desMotivo" db:"DesMotivo"`
	DetalleJson       string      `json:"-" db:"DetalleJson"`
	Estado            string      `json:"estado" db:"Estado"`
	CodigoSunat       *string     `json:"codigoSunat" db:"CodigoSunat"`
	MensajeSunat      *string     `json:"mensajeSunat" db:"MensajeSunat"`
	NotasSunat        *string     `json:"notasSunat" db:"NotasSunat"`
	NombreArchivo     string      `json:"nombreArchivo" db:"NombreArchivo"`
	Hash              string      `json:"-" db:"Hash"`
	QrInfo            string      `json:"qrInfo" db:"QrInfo"`
	XmlFirmado        string      `json:"-" db:"XmlFirmado"`
	CdrZip            []byte      `json:"-" db:"CdrZip"`
	Entorno           string      `json:"entorno" db:"Entorno"`
	UsuarioId         *int64      `json:"usuarioId" db:"UsuarioId"`
	FechaCreacion     net.Fecha   `json:"fechaCreacion" db:"FechaCreacion"`
	EnviadoEn         *net.Fecha  `json:"enviadoEn" db:"EnviadoEn"`
	TokenPublico      string      `json:"-" db:"TokenPublico"`
	WhatsAppEnviadoEn *net.Fecha  `json:"whatsAppEnviadoEn" db:"WhatsAppEnviadoEn"`
	WhatsAppError     *string     `json:"whatsAppError" db:"WhatsAppError"`
	WhatsAppEstado    *string     `json:"whatsAppEstado" db:"WhatsAppEstado"`
	WhatsAppTelefono  *string     `json:"whatsAppTelefono" db:"WhatsAppTelefono"`
	BajaCorrelativo   *int64      `json:"bajaCorrelativo" db:"BajaCorrelativo"`
	BajaEstado        *string     `json:"bajaEstado" db:"BajaEstado"`
	BajaFecha         *net.Fecha  `json:"bajaFecha" db:"BajaFecha"`
	BajaMensaje       *string     `json:"bajaMensaje" db:"BajaMensaje"`
	BajaMotivo        *string     `json:"bajaMotivo" db:"BajaMotivo"`
	BajaTicket        *string     `json:"bajaTicket" db:"BajaTicket"`
}

func (ComprobanteElectronico) TableName() string { return "ComprobantesElectronicos" }

// Entidad es el nombre con el que la auditoría registra este modelo (el de la clase en .NET).
func (ComprobanteElectronico) Entidad() string { return "ComprobanteElectronico" }

func (m ComprobanteElectronico) Clave() string { return strconv.FormatInt(m.ID, 10) }
