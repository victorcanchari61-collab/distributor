package sunat

import (
	"errors"
	"fmt"
	"strings"
	"time"
)

// Construcción de los documentos UBL tal como los arma api-factu (SunatService) con las plantillas Twig de
// Greenter 5.2 (invoice2.1, notacr2.1, notadb2.1, voided). Solo se portan las partes que api-factu llega a usar.

const (
	nsCAC  = "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2"
	nsCBC  = "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2"
	nsDS   = "http://www.w3.org/2000/09/xmldsig#"
	nsEXT  = "urn:oasis:names:specification:ubl:schema:xsd:CommonExtensionComponents-2"
	nsSAC  = "urn:sunat:names:specification:ubl:peru:schema:xsd:SunatAggregateComponents-1"
	nsVoid = "urn:sunat:names:specification:ubl:peru:schema:xsd:VoidedDocuments-1"

	leyendaGratuita = "TRANSFERENCIA GRATUITA DE UN BIEN Y/O SERVICIO PRESTADO GRATUITAMENTE"
)

var afectacionesGratuitas = map[string]bool{"11": true, "12": true, "13": true, "14": true, "15": true, "16": true,
	"21": true, "31": true, "32": true, "33": true, "34": true, "35": true, "36": true, "37": true}

// zonaLima es America/Lima (UTC-5 sin horario de verano): api-factu y Greenter fechan en esa zona.
var zonaLima = time.FixedZone("America/Lima", -5*3600)

func fechaLima(s string) (time.Time, error) {
	s = strings.TrimSpace(s)
	for _, f := range []string{"2006-01-02", "2006-01-02 15:04:05", "2006-01-02T15:04:05"} {
		if t, err := time.ParseInLocation(f, s, zonaLima); err == nil {
			return t, nil
		}
	}
	if t, err := time.Parse(time.RFC3339, s); err == nil {
		return t.In(zonaLima), nil
	}
	return time.Time{}, fmt.Errorf("fecha no válida: %q", s)
}

// ---------------------------------------------------------------- detalles y totales

type lineaVenta struct {
	codProducto       string
	unidad            string
	cantidad          float64
	descripcion       string
	mtoBaseIgv        float64
	porcentajeIgv     float64
	igv               float64
	tipAfeIgv         string
	totalImpuestos    float64
	mtoValorVenta     float64
	mtoValorUnitario  float64
	mtoValorGratuito  float64
	mtoPrecioUnitario float64
}

type sumas struct {
	gravadas, igv, exoneradas, inafectas, gratuitas, igvGratuitas float64
}

func codigoAfectacion(d Detalle) string {
	if d.TipAfeIgv != "" {
		return d.TipAfeIgv
	}
	switch strings.ToLower(d.TipoIgv) {
	case "exonerado":
		return "20"
	case "inafecto":
		return "30"
	default:
		return "10"
	}
}

func construirLineas(detalles []Detalle) ([]lineaVenta, sumas) {
	var lineas []lineaVenta
	var s sumas
	for _, d := range detalles {
		tip := codigoAfectacion(d)
		gravado := strings.HasPrefix(tip, "1")
		l := lineaVenta{
			codProducto: d.CodProducto,
			unidad:      d.Unidad,
			cantidad:    d.Cantidad,
			descripcion: d.Descripcion,
			tipAfeIgv:   tip,
		}
		if l.unidad == "" {
			l.unidad = "NIU"
		}
		if afectacionesGratuitas[tip] {
			base := float64(d.MtoValorGratuito * d.Cantidad)
			if gravado {
				l.igv = float64(base * tasaIGV)
				l.porcentajeIgv = float64(tasaIGV * 100)
			}
			l.mtoBaseIgv, l.mtoValorVenta, l.totalImpuestos = base, base, l.igv
			l.mtoValorGratuito = d.MtoValorGratuito
			s.gratuitas += l.mtoValorVenta
			s.igvGratuitas += l.igv
			lineas = append(lineas, l)
			continue
		}
		l.mtoPrecioUnitario = d.Precio
		if gravado {
			l.mtoValorUnitario = float64(d.Precio / divisorIGV)
			l.mtoBaseIgv = float64(l.mtoValorUnitario * d.Cantidad)
			l.igv = float64(l.mtoBaseIgv * tasaIGV)
			l.porcentajeIgv = float64(tasaIGV * 100)
			l.mtoValorVenta = l.mtoBaseIgv
			s.gravadas += l.mtoValorVenta
		} else {
			l.mtoValorUnitario = d.Precio
			l.mtoValorVenta = float64(d.Precio * d.Cantidad)
			l.mtoBaseIgv = l.mtoValorVenta
			if strings.HasPrefix(tip, "2") {
				s.exoneradas += l.mtoValorVenta
			} else {
				s.inafectas += l.mtoValorVenta
			}
		}
		l.totalImpuestos = l.igv
		s.igv += l.igv
		lineas = append(lineas, l)
	}
	return lineas, s
}

// totalesDoc son los importes que pinta la plantilla; nil es "no se informa".
type totalesDoc struct {
	gravadas, exoneradas, inafectas, gratuitas, igvGratuitas *float64
	igv, totalImpuestos, mtoImpVenta                         float64
	valorVenta, subTotal                                     *float64
}

func ptr(f float64) *float64 { return &f }

func o(v *float64, def float64) float64 {
	if v != nil {
		return *v
	}
	return def
}

func gravadasConGratuitas(s sumas) *float64 {
	if s.gratuitas > 0 && s.gravadas <= 0 {
		return nil
	}
	return ptr(s.gravadas)
}

func leyendas(t totalesDoc, moneda string) []*nodo {
	ls := []*nodo{nota("1000", montoEnLetras(t.mtoImpVenta, moneda))}
	if t.gratuitas != nil {
		ls = append(ls, nota("1002", leyendaGratuita))
	}
	return ls
}

func nota(codigo, valor string) *nodo {
	n := cd("cbc:Note", valor)
	n.attrs = []atributo{{"languageLocaleID", codigo}}
	return n
}

// ---------------------------------------------------------------- partes comunes

func raizUBL(nombre, ns string, extra ...atributo) *nodo {
	r := el(nombre)
	r.ns = append([]atributo{{"", ns}}, extra...)
	return r
}

func extensiones() *nodo {
	return el("ext:UBLExtensions", el("ext:UBLExtension", el("ext:ExtensionContent")))
}

func firmaUBL(e Empresa) *nodo {
	return el("cac:Signature",
		tx("cbc:ID", "SIGN"+e.Ruc),
		el("cac:SignatoryParty",
			el("cac:PartyIdentification", tx("cbc:ID", e.Ruc)),
			el("cac:PartyName", cd("cbc:Name", e.RazonSocial))),
		el("cac:DigitalSignatureAttachment", el("cac:ExternalReference", tx("cbc:URI", "#GREENTER-SIGN"))))
}

func tieneDireccion(e Empresa) bool {
	return e.Direccion != "" || e.Ubigeo != "" || e.Distrito != "" || e.Provincia != "" || e.Departamento != ""
}

func emisor(e Empresa, nombreComercialSiempre bool) *nodo {
	codLocal, pais := "", ""
	if tieneDireccion(e) {
		codLocal, pais = "0000", "PE"
	}
	return el("cac:AccountingSupplierParty", el("cac:Party",
		el("cac:PartyIdentification", tx("cbc:ID", e.Ruc, "schemeID", "6")),
		si(nombreComercialSiempre || e.NombreComercial != "", func() *nodo {
			return el("cac:PartyName", cd("cbc:Name", e.NombreComercial))
		}),
		el("cac:PartyLegalEntity",
			cd("cbc:RegistrationName", e.RazonSocial),
			el("cac:RegistrationAddress",
				tx("cbc:ID", e.Ubigeo),
				tx("cbc:AddressTypeCode", codLocal),
				tx("cbc:CityName", e.Provincia),
				tx("cbc:CountrySubentity", e.Departamento),
				tx("cbc:District", e.Distrito),
				el("cac:AddressLine", cd("cbc:Line", e.Direccion)),
				el("cac:Country", tx("cbc:IdentificationCode", pais))))))
}

func tipoDocCliente(c Cliente) string {
	if c.TipoDoc != "" {
		return c.TipoDoc
	}
	switch len(strings.TrimSpace(c.NumDoc)) {
	case 8:
		return "1"
	case 11:
		return "6"
	}
	return "4"
}

func adquiriente(c Cliente) *nodo {
	return el("cac:AccountingCustomerParty", el("cac:Party",
		el("cac:PartyIdentification", tx("cbc:ID", c.NumDoc, "schemeID", tipoDocCliente(c))),
		el("cac:PartyLegalEntity", cd("cbc:RegistrationName", c.RznSocial))))
}

func subtotalImpuesto(moneda string, base *float64, impuesto string, id, nombre, codigo string) *nodo {
	if base == nil {
		return nil
	}
	return el("cac:TaxSubtotal",
		tx("cbc:TaxableAmount", monto(*base), "currencyID", moneda),
		tx("cbc:TaxAmount", impuesto, "currencyID", moneda),
		el("cac:TaxCategory", el("cac:TaxScheme", tx("cbc:ID", id), tx("cbc:Name", nombre), tx("cbc:TaxTypeCode", codigo))))
}

func impuestos(moneda string, t totalesDoc) *nodo {
	var gratis *nodo
	if t.gratuitas != nil {
		gratis = subtotalImpuesto(moneda, t.gratuitas, monto(o(t.igvGratuitas, 0)), "9996", "GRA", "FRE")
	}
	return el("cac:TaxTotal",
		tx("cbc:TaxAmount", monto(t.totalImpuestos), "currencyID", moneda),
		subtotalImpuesto(moneda, t.gravadas, monto(t.igv), "1000", "IGV", "VAT"),
		subtotalImpuesto(moneda, t.inafectas, "0", "9998", "INA", "FRE"),
		subtotalImpuesto(moneda, t.exoneradas, "0", "9997", "EXO", "VAT"),
		gratis)
}

var tributos = map[string][3]string{
	"1000": {"1000", "IGV", "VAT"}, "1016": {"1016", "IVAP", "VAT"}, "9995": {"9995", "EXP", "FRE"},
	"9996": {"9996", "GRA", "FRE"}, "9997": {"9997", "EXO", "VAT"}, "9998": {"9998", "INA", "FRE"},
}

func tributoAfectacion(tip string) [3]string {
	var n int
	fmt.Sscanf(tip, "%d", &n)
	switch n {
	case 10:
		return tributos["1000"]
	case 17:
		return tributos["1016"]
	case 20:
		return tributos["9997"]
	case 30:
		return tributos["9998"]
	case 40:
		return tributos["9995"]
	}
	return tributos["9996"]
}

func lineaUBL(etiqueta, etiquetaCantidad string, i int, l lineaVenta, moneda string) *nodo {
	precio := el("cac:AlternativeConditionPrice",
		tx("cbc:PriceAmount", formatoLimite(l.mtoPrecioUnitario, 10), "currencyID", moneda),
		tx("cbc:PriceTypeCode", "01"))
	if l.mtoValorGratuito != 0 {
		precio = el("cac:AlternativeConditionPrice",
			tx("cbc:PriceAmount", formatoLimite(l.mtoValorGratuito, 10), "currencyID", moneda),
			tx("cbc:PriceTypeCode", "02"))
	}
	trib := tributoAfectacion(l.tipAfeIgv)
	return el(etiqueta,
		tx("cbc:ID", fmt.Sprint(i+1)),
		tx(etiquetaCantidad, numeroPHP(l.cantidad), "unitCode", l.unidad),
		tx("cbc:LineExtensionAmount", monto(l.mtoValorVenta), "currencyID", moneda),
		el("cac:PricingReference", precio),
		el("cac:TaxTotal",
			tx("cbc:TaxAmount", monto(l.totalImpuestos), "currencyID", moneda),
			el("cac:TaxSubtotal",
				tx("cbc:TaxableAmount", monto(l.mtoBaseIgv), "currencyID", moneda),
				tx("cbc:TaxAmount", monto(l.igv), "currencyID", moneda),
				el("cac:TaxCategory",
					tx("cbc:Percent", numeroPHP(l.porcentajeIgv)),
					tx("cbc:TaxExemptionReasonCode", l.tipAfeIgv),
					el("cac:TaxScheme", tx("cbc:ID", trib[0]), tx("cbc:Name", trib[1]), tx("cbc:TaxTypeCode", trib[2]))))),
		el("cac:Item",
			cd("cbc:Description", l.descripcion),
			si(l.codProducto != "", func() *nodo {
				return el("cac:SellersItemIdentification", tx("cbc:ID", l.codProducto))
			})),
		el("cac:Price", tx("cbc:PriceAmount", formatoLimite(l.mtoValorUnitario, 10), "currencyID", moneda)))
}

func cabecera(serie, numero string, fecha time.Time) []*nodo {
	return []*nodo{
		tx("cbc:UBLVersionID", "2.1"),
		tx("cbc:CustomizationID", "2.0"),
		tx("cbc:ID", serie+"-"+numero),
		tx("cbc:IssueDate", fecha.Format("2006-01-02")),
		tx("cbc:IssueTime", fecha.Format("15:04:05")),
	}
}

func espaciosUBL() []atributo {
	return []atributo{{"cac", nsCAC}, {"cbc", nsCBC}, {"ds", nsDS}, {"ext", nsEXT}}
}

func validarEmisor(e Empresa) error {
	if len(e.Ruc) != 11 {
		return errors.New("el RUC del emisor debe tener 11 dígitos")
	}
	return nil
}

// ---------------------------------------------------------------- factura y boleta

type docVenta struct {
	raiz        *nodo
	tipoDoc     string
	serie       string
	numero      string
	fecha       time.Time
	cliente     Cliente
	ruc         string
	igv         float64
	mtoImpVenta float64
}

func construirComprobante(c Comprobante) (docVenta, error) {
	if err := validarEmisor(c.Empresa); err != nil {
		return docVenta{}, err
	}
	if len(c.Detalles) == 0 {
		return docVenta{}, errors.New("el comprobante no tiene detalles")
	}
	fecha, err := fechaLima(c.FechaEmision)
	if err != nil {
		return docVenta{}, err
	}
	tipoDoc := "01"
	if c.Documento == "boleta" {
		tipoDoc = "03"
	}
	moneda := valor(c.Moneda, "PEN")
	lineas, s := construirLineas(c.Detalles)

	valorVenta := s.gravadas + s.exoneradas + s.inafectas
	mtoImpVenta := valorVenta + s.igv
	t := totalesDoc{
		gravadas:       c.MtoOperGravadas,
		igv:            o(c.MtoIGV, s.igv),
		totalImpuestos: o(c.TotalImpuestos, s.igv),
		valorVenta:     ptr(o(c.ValorVenta, valorVenta)),
		subTotal:       ptr(o(c.SubTotal, mtoImpVenta)),
		mtoImpVenta:    o(c.MtoImpVenta, mtoImpVenta),
		exoneradas:     c.MtoOperExoneradas,
		inafectas:      c.MtoOperInafectas,
	}
	if t.gravadas == nil {
		t.gravadas = gravadasConGratuitas(s)
	}
	if t.exoneradas == nil && s.exoneradas > 0 {
		t.exoneradas = ptr(s.exoneradas)
	}
	if t.inafectas == nil && s.inafectas > 0 {
		t.inafectas = ptr(s.inafectas)
	}
	if s.gratuitas > 0 {
		t.gratuitas, t.igvGratuitas = ptr(s.gratuitas), ptr(s.igvGratuitas)
	}

	var pagos []*nodo
	if strings.ToLower(valor(c.FormaPago, "contado")) == "contado" {
		pagos = append(pagos, el("cac:PaymentTerms", tx("cbc:ID", "FormaPago"), tx("cbc:PaymentMeansID", "Contado")))
	} else {
		montoCredito := o(c.Total, mtoImpVenta)
		pagos = append(pagos, el("cac:PaymentTerms",
			tx("cbc:ID", "FormaPago"),
			tx("cbc:PaymentMeansID", "Credito"),
			si(montoCredito != 0, func() *nodo { return tx("cbc:Amount", monto(montoCredito), "currencyID", moneda) })))
		for i, cuota := range c.CuotasCredito {
			vence, err := fechaLima(cuota.Fecha)
			if err != nil {
				return docVenta{}, err
			}
			pagos = append(pagos, el("cac:PaymentTerms",
				tx("cbc:ID", "FormaPago"),
				tx("cbc:PaymentMeansID", fmt.Sprintf("Cuota%03d", i+1)),
				tx("cbc:Amount", monto(cuota.Monto), "currencyID", moneda),
				tx("cbc:PaymentDueDate", vence.Format("2006-01-02"))))
		}
	}

	raiz := raizUBL("Invoice", "urn:oasis:names:specification:ubl:schema:xsd:Invoice-2", espaciosUBL()...)
	raiz.agregar(extensiones())
	raiz.agregar(cabecera(c.Serie, c.Numero, fecha)...)
	raiz.agregar(tx("cbc:InvoiceTypeCode", tipoDoc, "listID", valor(c.TipoOperacion, "0101")))
	raiz.agregar(leyendas(t, moneda)...)
	raiz.agregar(tx("cbc:DocumentCurrencyCode", moneda), firmaUBL(c.Empresa), emisor(c.Empresa, false), adquiriente(c.Cliente))
	raiz.agregar(pagos...)
	raiz.agregar(impuestos(moneda, t))
	raiz.agregar(el("cac:LegalMonetaryTotal",
		tx("cbc:LineExtensionAmount", monto(*t.valorVenta), "currencyID", moneda),
		tx("cbc:TaxInclusiveAmount", monto(*t.subTotal), "currencyID", moneda),
		tx("cbc:PayableAmount", monto(t.mtoImpVenta), "currencyID", moneda)))
	for i, l := range lineas {
		raiz.agregar(lineaUBL("cac:InvoiceLine", "cbc:InvoicedQuantity", i, l, moneda))
	}
	return docVenta{raiz: raiz, tipoDoc: tipoDoc, serie: c.Serie, numero: c.Numero, fecha: fecha, cliente: c.Cliente,
		ruc: c.Empresa.Ruc, igv: t.igv, mtoImpVenta: t.mtoImpVenta}, nil
}

func valor(s, def string) string {
	if s == "" {
		return def
	}
	return s
}

// ---------------------------------------------------------------- notas

func construirNota(n Nota) (docVenta, error) {
	if err := validarEmisor(n.Empresa); err != nil {
		return docVenta{}, err
	}
	if len(n.Detalles) == 0 {
		return docVenta{}, errors.New("la nota no tiene detalles")
	}
	fecha, err := fechaLima(n.FechaEmision)
	if err != nil {
		return docVenta{}, err
	}
	debito := n.Documento == "debito"
	tipoDoc := "07"
	if debito {
		tipoDoc = "08"
	}
	afectado := n.TipoDocAfectado
	if afectado == "" {
		switch n.DocAfectado {
		case "factura":
			afectado = "01"
		case "credito":
			afectado = "07"
		case "debito":
			afectado = "08"
		default:
			afectado = "03"
		}
	}
	moneda := valor(n.Moneda, "PEN")
	lineas, s := construirLineas(n.Detalles)

	t := totalesDoc{
		gravadas:       n.MtoOperGravadas,
		igv:            o(n.MtoIGV, s.igv),
		totalImpuestos: o(n.TotalImpuestos, s.igv),
		mtoImpVenta:    o(n.MtoImpVenta, s.gravadas+s.exoneradas+s.inafectas+s.igv),
	}
	if t.gravadas == nil {
		t.gravadas = gravadasConGratuitas(s)
	}
	if s.exoneradas > 0 {
		t.exoneradas = ptr(s.exoneradas)
	}
	if s.inafectas > 0 {
		t.inafectas = ptr(s.inafectas)
	}
	if s.gratuitas > 0 {
		t.gratuitas, t.igvGratuitas = ptr(s.gratuitas), ptr(s.igvGratuitas)
	}

	nombre, ns, etiquetaLinea, etiquetaCantidad, total := "CreditNote", "urn:oasis:names:specification:ubl:schema:xsd:CreditNote-2",
		"cac:CreditNoteLine", "cbc:CreditedQuantity", "cac:LegalMonetaryTotal"
	if debito {
		nombre, ns, etiquetaLinea, etiquetaCantidad, total = "DebitNote", "urn:oasis:names:specification:ubl:schema:xsd:DebitNote-2",
			"cac:DebitNoteLine", "cbc:DebitedQuantity", "cac:RequestedMonetaryTotal"
	}
	raiz := raizUBL(nombre, ns, espaciosUBL()...)
	raiz.agregar(extensiones())
	raiz.agregar(cabecera(n.Serie, n.Numero, fecha)...)
	raiz.agregar(leyendas(t, moneda)...)
	raiz.agregar(
		tx("cbc:DocumentCurrencyCode", moneda),
		el("cac:DiscrepancyResponse",
			tx("cbc:ReferenceID", n.SerieNumeroAfectado),
			tx("cbc:ResponseCode", n.CodMotivo),
			tx("cbc:Description", n.DesMotivo)),
		el("cac:BillingReference", el("cac:InvoiceDocumentReference",
			tx("cbc:ID", n.SerieNumeroAfectado),
			tx("cbc:DocumentTypeCode", afectado))),
		firmaUBL(n.Empresa), emisor(n.Empresa, true), adquiriente(n.Cliente),
		impuestos(moneda, t),
		el(total, tx("cbc:PayableAmount", monto(t.mtoImpVenta), "currencyID", moneda)))
	for i, l := range lineas {
		raiz.agregar(lineaUBL(etiquetaLinea, etiquetaCantidad, i, l, moneda))
	}
	return docVenta{raiz: raiz, tipoDoc: tipoDoc, serie: n.Serie, numero: n.Numero, fecha: fecha, cliente: n.Cliente,
		ruc: n.Empresa.Ruc, igv: t.igv, mtoImpVenta: t.mtoImpVenta}, nil
}

// ---------------------------------------------------------------- comunicación de baja

func construirBaja(b Baja) (*nodo, string, error) {
	if err := validarEmisor(b.Empresa); err != nil {
		return nil, "", err
	}
	if len(b.Detalles) == 0 {
		return nil, "", errors.New("la comunicación de baja no tiene documentos")
	}
	generacion, err := fechaLima(b.FechaGeneracion)
	if err != nil {
		return nil, "", err
	}
	comunicacion, err := fechaLima(b.FechaComunicacion)
	if err != nil {
		return nil, "", err
	}
	id := "RA-" + comunicacion.Format("20060102") + "-" + b.Correlativo

	raiz := raizUBL("VoidedDocuments", nsVoid,
		atributo{"cac", nsCAC}, atributo{"cbc", nsCBC}, atributo{"ext", nsEXT}, atributo{"sac", nsSAC}, atributo{"ds", nsDS})
	raiz.agregar(
		extensiones(),
		tx("cbc:UBLVersionID", "2.0"),
		tx("cbc:CustomizationID", "1.0"),
		tx("cbc:ID", id),
		tx("cbc:ReferenceDate", generacion.Format("2006-01-02")),
		tx("cbc:IssueDate", comunicacion.Format("2006-01-02")),
		firmaUBL(b.Empresa),
		el("cac:AccountingSupplierParty",
			tx("cbc:CustomerAssignedAccountID", b.Empresa.Ruc),
			tx("cbc:AdditionalAccountID", "6"),
			el("cac:Party", el("cac:PartyLegalEntity", cd("cbc:RegistrationName", b.Empresa.RazonSocial)))))
	for i, d := range b.Detalles {
		raiz.agregar(el("sac:VoidedDocumentsLine",
			tx("cbc:LineID", fmt.Sprint(i+1)),
			tx("cbc:DocumentTypeCode", d.TipoDoc),
			tx("sac:DocumentSerialID", d.Serie),
			tx("sac:DocumentNumberID", d.Correlativo),
			cd("sac:VoidReasonDescription", d.Motivo)))
	}
	return raiz, b.Empresa.Ruc + "-" + id, nil
}
