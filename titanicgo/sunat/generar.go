package sunat

import "fmt"

// GenerarComprobante arma y firma una factura o boleta. No la envía: eso es Enviar.
func GenerarComprobante(c Comprobante, certificado string) (XmlGenerado, error) {
	doc, err := construirComprobante(c)
	if err != nil {
		return XmlGenerado{}, fmt.Errorf("Error al generar comprobante: %w", err)
	}
	return firmarVenta(doc, certificado, "Error al generar comprobante")
}

// GenerarNota arma y firma una nota de crédito o débito.
func GenerarNota(n Nota, certificado string) (XmlGenerado, error) {
	doc, err := construirNota(n)
	if err != nil {
		return XmlGenerado{}, fmt.Errorf("Error en Nota: %w", err)
	}
	return firmarVenta(doc, certificado, "Error en Nota")
}

func firmarVenta(doc docVenta, certificado, prefijo string) (XmlGenerado, error) {
	f, err := leerFirmante(certificado)
	if err != nil {
		return XmlGenerado{}, fmt.Errorf("%s: %w", prefijo, err)
	}
	xml, hash, err := firmar(doc.raiz, f)
	if err != nil {
		return XmlGenerado{}, fmt.Errorf("%s: %w", prefijo, err)
	}
	return XmlGenerado{
		NombreArchivo: fmt.Sprintf("%s-%s-%s-%s", doc.ruc, doc.tipoDoc, doc.serie, doc.numero),
		Hash:          hash,
		QrInfo: fmt.Sprintf("%s|%s|%s-%s|%s|%s|%s|%s|%s", doc.ruc, doc.tipoDoc, doc.serie, doc.numero,
			monto(doc.igv), monto(doc.mtoImpVenta), doc.fecha.Format("2006-01-02"), tipoDocCliente(doc.cliente), doc.cliente.NumDoc),
		Xml: xml,
	}, nil
}

// GenerarBaja arma y firma una comunicación de baja sin enviarla (EnviarBaja la genera y la envía).
func GenerarBaja(b Baja, certificado string) (XmlGenerado, error) {
	raiz, nombre, err := construirBaja(b)
	if err != nil {
		return XmlGenerado{}, fmt.Errorf("Error al generar comunicación de baja: %w", err)
	}
	f, err := leerFirmante(certificado)
	if err != nil {
		return XmlGenerado{}, fmt.Errorf("Error al generar comunicación de baja: %w", err)
	}
	xml, hash, err := firmar(raiz, f)
	if err != nil {
		return XmlGenerado{}, fmt.Errorf("Error al generar comunicación de baja: %w", err)
	}
	return XmlGenerado{NombreArchivo: nombre, Hash: hash, Xml: xml}, nil
}
