package pdf

import qrcode "github.com/skip2/go-qrcode"

// CodigoQr es el QR de la representación impresa de un comprobante, en PNG. Corrección Q (High en esta
// librería), la que pide SUNAT para estos comprobantes.
func CodigoQr(texto string) ([]byte, error) {
	q, err := qrcode.New(texto, qrcode.High)
	if err != nil {
		return nil, err
	}
	return q.PNG(-10)
}
