// Package sunat genera, firma y envía a SUNAT los comprobantes electrónicos (factura, boleta, notas de crédito y
// débito, comunicación de baja). Reemplaza a la API externa api-factu (Laravel + Greenter) y produce el mismo XML
// que ella, byte a byte: los campos de entrada llevan los nombres del JSON que esa API recibía.
package sunat

// Empresa es el emisor. Las credenciales SOL no van aquí: se pasan en Credenciales al enviar.
type Empresa struct {
	Ruc             string `json:"ruc"`
	RazonSocial     string `json:"razon_social"`
	NombreComercial string `json:"nombreComercial"`
	Direccion       string `json:"direccion"`
	Ubigeo          string `json:"ubigeo"`
	Distrito        string `json:"distrito"`
	Provincia       string `json:"provincia"`
	Departamento    string `json:"departamento"`
}

// Cliente es el adquiriente. Sin TipoDoc se deduce del largo del número: 8 → DNI (1), 11 → RUC (6), otro → CE (4).
type Cliente struct {
	NumDoc    string `json:"num_doc"`
	RznSocial string `json:"rzn_social"`
	TipoDoc   string `json:"tipo_doc"`
}

// Detalle es una línea. Precio es el precio unitario CON IGV si la línea es gravada.
// TipoIgv: "gravado" | "exonerado" | "inafecto"; TipAfeIgv (catálogo 07) tiene prioridad si viene.
// MtoValorGratuito es el valor referencial unitario sin IGV de una línea gratuita (TipAfeIgv 11-16, 21, 31-37).
type Detalle struct {
	CodProducto      string  `json:"cod_producto"`
	Unidad           string  `json:"unidad"`
	Descripcion      string  `json:"descripcion"`
	Cantidad         float64 `json:"cantidad"`
	Precio           float64 `json:"precio"`
	TipoIgv          string  `json:"tipo_igv"`
	TipAfeIgv        string  `json:"tipAfeIgv"`
	MtoValorGratuito float64 `json:"mtoValorGratuito"`
}

// Cuota de una venta al crédito. Fecha en formato 2006-01-02.
type Cuota struct {
	Fecha string  `json:"fecha"`
	Monto float64 `json:"monto"`
}

// Totales ya redondeados que manda quien emite. Los que lleguen en nil se calculan a partir de los detalles.
type Totales struct {
	Total             *float64 `json:"total"`
	MtoOperGravadas   *float64 `json:"mtoOperGravadas"`
	MtoIGV            *float64 `json:"mtoIGV"`
	TotalImpuestos    *float64 `json:"totalImpuestos"`
	ValorVenta        *float64 `json:"valorVenta"`
	SubTotal          *float64 `json:"subTotal"`
	MtoImpVenta       *float64 `json:"mtoImpVenta"`
	MtoOperExoneradas *float64 `json:"mtoOperExoneradas"`
	MtoOperInafectas  *float64 `json:"mtoOperInafectas"`
}

// Comprobante es una factura o boleta (cuerpo de generar/comprobante).
type Comprobante struct {
	Documento     string    `json:"documento"` // "factura" | "boleta"
	Empresa       Empresa   `json:"empresa"`
	Cliente       Cliente   `json:"cliente"`
	Serie         string    `json:"serie"`
	Numero        string    `json:"numero"`
	FechaEmision  string    `json:"fecha_emision"`
	Moneda        string    `json:"moneda"`
	TipoOperacion string    `json:"tipoOperacion"`
	FormaPago     string    `json:"forma_pago"` // "contado" | "credito"
	CuotasCredito []Cuota   `json:"cuotas_credito"`
	Detalles      []Detalle `json:"detalles"`
	Totales
}

// Nota es una nota de crédito o débito (cuerpo de generar/nota). En las notas solo se usan de Totales
// MtoOperGravadas, MtoIGV, TotalImpuestos y MtoImpVenta, igual que en api-factu.
type Nota struct {
	Documento           string    `json:"documento"`    // "credito" | "debito"
	DocAfectado         string    `json:"doc_afectado"` // "factura" | "boleta" | "credito" | "debito"
	TipoDocAfectado     string    `json:"tipo_doc_afectado"`
	SerieNumeroAfectado string    `json:"serie_numero_afectado"`
	CodMotivo           string    `json:"cod_motivo"`
	DesMotivo           string    `json:"des_motivo"`
	Empresa             Empresa   `json:"empresa"`
	Cliente             Cliente   `json:"cliente"`
	Serie               string    `json:"serie"`
	Numero              string    `json:"numero"`
	FechaEmision        string    `json:"fecha_emision"`
	Moneda              string    `json:"moneda"`
	Detalles            []Detalle `json:"detalles"`
	Totales
}

// Baja es una comunicación de baja (RA). FechaGeneracion va a ReferenceDate (fecha de emisión de los documentos que
// se anulan) y FechaComunicacion a IssueDate y al nombre del archivo (el día en que se comunica).
type Baja struct {
	Empresa           Empresa       `json:"empresa"`
	Correlativo       string        `json:"correlativo"`
	FechaGeneracion   string        `json:"fecha_generacion"`
	FechaComunicacion string        `json:"fecha_comunicacion"`
	Detalles          []DetalleBaja `json:"detalles"`
}

type DetalleBaja struct {
	TipoDoc     string `json:"tipo_doc"`
	Serie       string `json:"serie"`
	Correlativo string `json:"correlativo"`
	Motivo      string `json:"motivo"`
}

// XmlGenerado es el XML firmado. Hash es el DigestValue de la firma y QrInfo el texto del QR de la representación
// impresa.
type XmlGenerado struct {
	NombreArchivo string
	Hash          string
	QrInfo        string
	Xml           string
}

// Credenciales para hablar con SUNAT. Entorno: "beta", "produccion" o la URL de un billService.
type Credenciales struct {
	Entorno string
	Ruc     string
	Usuario string
	Clave   string
}

// RespuestaSunat es lo que contestó SUNAT a un sendBill. Recibida dice si hubo CDR (SUNAT decidió: aceptó o
// rechazó); sin CDR el envío no llegó a una decisión (red, SUNAT caído, error 0100-1999) y se puede reintentar.
type RespuestaSunat struct {
	Recibida bool
	Aceptado bool
	Codigo   string
	Mensaje  string
	Notas    []string
	CdrZip   []byte
}

// RespuestaBaja es el resultado de una comunicación de baja o de consultar su ticket.
type RespuestaBaja struct {
	Aceptada      bool
	Pendiente     bool
	Ticket        string
	Codigo        string
	Mensaje       string
	Notas         []string
	CdrZip        []byte
	NombreArchivo string
	Xml           string
}
