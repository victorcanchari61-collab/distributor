package pdf

import (
	"bytes"
	"strings"
	"testing"
	"time"

	lpdf "github.com/ledongthuc/pdf"

	"app/support/net"
)

func TestMontoEnLetrasComoDotNet(t *testing.T) {
	casos := map[string]string{
		"0":          "CERO CON 00/100 SOLES",
		"47.599":     "CUARENTA Y SIETE CON 60/100 SOLES",
		"21.5":       "VEINTIUNO CON 50/100 SOLES",
		"100":        "CIEN CON 00/100 SOLES",
		"101":        "CIENTO UNO CON 00/100 SOLES",
		"1000":       "MIL CON 00/100 SOLES",
		"16898.325":  "DIECISÉIS MIL OCHOCIENTOS NOVENTA Y OCHO CON 32/100 SOLES",
		"1000000":    "UN MILLÓN CON 00/100 SOLES",
		"2345678.10": "DOS MILLONES TRESCIENTOS CUARENTA Y CINCO MIL SEISCIENTOS SETENTA Y OCHO CON 10/100 SOLES",
	}
	for monto, quiere := range casos {
		if got := MontoEnLetras(net.D(monto)); got != quiere {
			t.Errorf("%s: %q, quiere %q", monto, got, quiere)
		}
	}
}

func TestNumerosComoEsPE(t *testing.T) {
	if got := Numero(net.D("1234567.005")); got != "1,234,567.01" {
		t.Errorf("Numero = %q", got)
	}
	if got := Cantidad(net.D("1800.000")); got != "1,800" {
		t.Errorf("Cantidad entera = %q", got)
	}
	if got := Cantidad(net.D("0.500")); got != "0.5" {
		t.Errorf("Cantidad con decimales = %q", got)
	}
}

// Un documento largo sigue en otra hoja con su cabecera, y el pie dice cuántas son.
func TestDocumentoLargoSigueEnOtraHoja(t *testing.T) {
	d := Documento{Titulo: "COMPRA", Numero: "CP-0001", Fecha: time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC),
		EtiquetaParte: "Proveedor", ParteNombre: "Molino", EtiquetaImporte: "Costo", Total: net.D("80"),
		Empresa: Empresa{RazonSocial: "Titanic", Ruc: "20999888777"}}
	for range 80 {
		d.Lineas = append(d.Lineas, Linea{Codigo: "P1", Producto: "Arroz", Unidad: "KG", Cantidad: net.D("1"),
			PrecioUnitario: net.D("1"), Importe: net.D("1")})
	}
	contenido, err := DocumentoA4(d)
	if err != nil {
		t.Fatal(err)
	}
	r, err := lpdf.NewReader(bytes.NewReader(contenido), int64(len(contenido)))
	if err != nil {
		t.Fatal(err)
	}
	if r.NumPage() < 2 {
		t.Fatalf("hojas = %d, quiere al menos 2", r.NumPage())
	}
	plano, _ := r.GetPlainText()
	var b bytes.Buffer
	b.ReadFrom(plano)
	texto := strings.Join(strings.Fields(b.String()), " ")
	if strings.Count(texto, "#: CP-0001") != r.NumPage() || !strings.Contains(texto, "Página 2 de 2") {
		t.Fatalf("cabecera o numeración mal: %s", texto)
	}
}
