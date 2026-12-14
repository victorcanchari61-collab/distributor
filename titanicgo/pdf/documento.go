package pdf

import (
	"strings"
	"time"
	"unicode"

	"app/support/net"
)

// Empresa es lo que el membrete necesita de la empresa activa.
type Empresa struct {
	RazonSocial  string
	Ruc          string
	Direccion    string
	Departamento string
	Provincia    string
	Distrito     string
	Telefono     string
	Email        string
	SitioWeb     string
}

// Linea es una fila de la tabla, ya resuelta: sin ids ni nada que el papel no muestre.
type Linea struct {
	Codigo         string
	Producto       string
	Presentacion   string
	Cantidad       net.Decimal
	Unidad         string
	PrecioUnitario net.Decimal
	Importe        net.Decimal
}

// Pago es con qué se pagó y cuánto.
type Pago struct {
	Metodo string
	Monto  net.Decimal
}

// Dato es un dato suelto de la cabecera: "Forma de pago" → "Contado".
type Dato struct {
	Etiqueta string
	Valor    string
}

/*
 * Documento es un papel listo para imprimir, sin saber si es una venta o una compra (DocumentoImprimible).
 *
 * Existe para no escribir una maqueta por documento y formato: cada documento se traduce a esto y las plantillas
 * (A4, ticket, dos copias) solo dibujan esto.
 */
type Documento struct {
	// Titulo es lo que va en el recuadro: "NOTA DE VENTA". Un "\n" lo parte en dos renglones.
	Titulo  string
	Numero  string
	Fecha   time.Time
	Anulado bool

	// EtiquetaParte es "Cliente", "Proveedor", "Motivo"…: el papel no habla de "la parte".
	EtiquetaParte  string
	ParteNombre    string
	ParteDocumento string
	ParteDireccion string
	ParteTelefono  string

	// Datos son los propios de cada documento: almacén, forma de pago, orden...
	Datos []Dato

	// EtiquetaImporte es "Precio" en una venta y "Costo" en una compra.
	EtiquetaImporte string
	// OcultarCodigo quita la columna del código: el pedido lo firma el cliente, y el código es nuestro.
	OcultarCodigo bool

	Lineas []Linea
	Total  net.Decimal

	// Desglose del IGV: solo lo trae una nota de venta o un comprobante; en cero no se pinta.
	OpGravada   net.Decimal
	Igv         net.Decimal
	OpExonerada net.Decimal

	Pagos       []Pago
	TotalPagado net.Decimal

	Observacion     string
	Usuario         string
	UsuarioTelefono string
	// EtiquetaUsuario es quien registró: "VENDEDOR" en una venta; vacío, "REGISTRÓ".
	EtiquetaUsuario string

	Empresa Empresa

	// SinHora: la fecha no trae hora real (un comprobante se emite en un día), así que se imprime solo el día.
	SinHora bool
	// Avisos son las franjas que le quitan validez al papel (de prueba, rechazado, sin respuesta de SUNAT).
	Avisos []string

	// Solo en un comprobante electrónico: lo que lleva el QR, el hash de la firma y la leyenda legal.
	QrTexto  string
	Hash     string
	PieLegal string
}

func (d Documento) Saldo() net.Decimal { return d.Total.Menos(d.TotalPagado) }

func (d Documento) FechaTexto() string {
	if d.SinHora {
		return d.Fecha.Format("02/01/2006")
	}
	return d.Fecha.Format("02/01/2006 15:04")
}

func (d Documento) etiquetaUsuario() string {
	if d.EtiquetaUsuario == "" {
		return "REGISTRÓ"
	}
	return d.EtiquetaUsuario
}

// Formato es cómo se imprime: la hoja A4, el rollo de 80 mm o la hoja apaisada con dos copias.
type Formato string

const (
	A4     Formato = "a4"
	Ticket Formato = "ticket"
	Copias Formato = "copias"
)

// FormatoDe lee ?formato=: "ticket" o "copias"; cualquier otra cosa es la hoja completa, que un formato mal
// escrito no deje a nadie sin papel.
func FormatoDe(texto string) Formato {
	switch Formato(strings.ToLower(texto)) {
	case Ticket:
		return Ticket
	case Copias:
		return Copias
	}
	return A4
}

// Generar dibuja el documento en el formato pedido.
func Generar(d Documento, f Formato) ([]byte, error) {
	switch f {
	case Ticket:
		return DocumentoTicket(d)
	case Copias:
		return PedidosLote([]Documento{d})
	}
	return DocumentoA4(d)
}

// Nombre es el nombre del archivo, con el número dentro: "nota-venta-NV-0001.pdf".
func Nombre(tipo, numero string, f Formato) string {
	limpio := []rune(numero)
	for i, c := range limpio {
		if !unicode.IsLetter(c) && !unicode.IsDigit(c) {
			limpio[i] = '-'
		}
	}
	sufijo := ""
	switch f {
	case Ticket:
		sufijo = "-ticket"
	case Copias:
		sufijo = "-copias"
	}
	return tipo + "-" + string(limpio) + sufijo + ".pdf"
}
