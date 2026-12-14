// Package pdf dibuja los documentos en papel (Service/Pdf de .NET): la hoja A4, el ticket de 80 mm y la hoja
// apaisada de dos copias, todos a partir de un Documento que no sabe si es una venta, una compra o un ajuste.
package pdf

import (
	"bytes"
	_ "embed"
	"image"
	_ "image/png"
)

/*
 * Las letras y el logo van dentro del binario, como los EmbeddedResource del .csproj: el PDF sale igual en la PC
 * y en el VPS, tenga o no el servidor esas fuentes instaladas.
 *
 * DejaVu Serif negrita es la letra de los A4 (todo su texto va en negrita). Lato es la que QuestPDF usa por
 * defecto y con la que salía el ticket; se incrustan solo los dos pesos que el ticket usa.
 */

//go:embed recursos/DejaVuSerif-Bold.ttf
var serifNegrita []byte

//go:embed recursos/Lato-SemiBold.ttf
var latoSemi []byte

//go:embed recursos/Lato-Bold.ttf
var latoNegritaTTF []byte

//go:embed recursos/logo-titanic.png
var logo []byte

// proporcionLogo es ancho / alto del logo, para encajarlo por la altura.
var proporcionLogo = func() float64 {
	c, _, err := image.DecodeConfig(bytes.NewReader(logo))
	if err != nil || c.Height == 0 {
		return 1
	}
	return float64(c.Width) / float64(c.Height)
}()
