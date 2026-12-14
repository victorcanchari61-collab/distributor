package sunat

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Los archivos de testdata/golden los generó Greenter (api-factu) con los mismos cuerpos JSON y el mismo
// certificado de prueba. La firma RSA-SHA1 es determinista, así que el XML tiene que salir idéntico byte a byte.

func leerJSON(t *testing.T, archivo string, destino any) {
	t.Helper()
	datos, err := os.ReadFile(filepath.Join("testdata", archivo))
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(datos, destino); err != nil {
		t.Fatal(err)
	}
}

func certificadoPrueba(t *testing.T) string {
	t.Helper()
	pem, err := os.ReadFile(filepath.Join("testdata", "certificado_prueba.pem"))
	if err != nil {
		t.Fatal(err)
	}
	return string(pem)
}

type metaGolden struct {
	NombreArchivo string `json:"nombre_archivo"`
	Hash          string `json:"hash"`
	QrInfo        string `json:"qr_info"`
}

func compararGolden(t *testing.T, nombre string, g XmlGenerado) {
	t.Helper()
	esperado, err := os.ReadFile(filepath.Join("testdata", "golden", nombre+".xml"))
	if err != nil {
		t.Fatal(err)
	}
	if g.Xml != string(esperado) {
		t.Errorf("%s: el XML no es igual al de Greenter\n%s", nombre, primeraDiferencia(string(esperado), g.Xml))
	}
	var meta metaGolden
	leerJSON(t, filepath.Join("golden", nombre+".json"), &meta)
	if g.NombreArchivo != meta.NombreArchivo || g.Hash != meta.Hash || g.QrInfo != meta.QrInfo {
		t.Errorf("%s: metadatos distintos\n go: %+v\nphp: %+v", nombre, g, meta)
	}
}

func primeraDiferencia(a, b string) string {
	i := 0
	for i < len(a) && i < len(b) && a[i] == b[i] {
		i++
	}
	desde := max(0, i-150)
	return "greenter: …" + a[desde:min(len(a), i+150)] + "\n      go: …" + b[desde:min(len(b), i+150)]
}

func TestComprobantesIgualesAGreenter(t *testing.T) {
	pem := certificadoPrueba(t)
	for _, nombre := range []string{"factura", "boleta"} {
		var c Comprobante
		leerJSON(t, nombre+".json", &c)
		g, err := GenerarComprobante(c, pem)
		if err != nil {
			t.Fatal(err)
		}
		compararGolden(t, nombre, g)
	}
	for _, nombre := range []string{"nota_credito", "nota_debito"} {
		var n Nota
		leerJSON(t, nombre+".json", &n)
		g, err := GenerarNota(n, pem)
		if err != nil {
			t.Fatal(err)
		}
		compararGolden(t, nombre, g)
	}
	var b Baja
	leerJSON(t, "baja.json", &b)
	g, err := GenerarBaja(b, pem)
	if err != nil {
		t.Fatal(err)
	}
	g.QrInfo = ""
	compararGolden(t, "baja", g)
}

func TestFirmaSeVerifica(t *testing.T) {
	var c Comprobante
	leerJSON(t, "factura.json", &c)
	g, err := GenerarComprobante(c, certificadoPrueba(t))
	if err != nil {
		t.Fatal(err)
	}
	if err := VerificarFirma(g.Xml); err != nil {
		t.Fatalf("la firma propia no se verifica: %v", err)
	}
	alterado := strings.Replace(g.Xml, "ACEITE 1L", "ACEITE 2L", 1)
	if err := VerificarFirma(alterado); err == nil {
		t.Fatal("un XML alterado no debería verificarse")
	}
}

func TestMontoEnLetras(t *testing.T) {
	casos := map[float64]string{
		0:         "CERO  CON 00/100 SOLES",
		1:         "UNO CON 00/100 SOLES",
		21.5:      "VEINTIUNO CON 50/100 SOLES",
		22:        "VEINTIDÓS CON 00/100 SOLES",
		100:       "CIEN CON 00/100 SOLES",
		118:       "CIENTO DIECIOCHO CON 00/100 SOLES",
		1000:      "MIL CON 00/100 SOLES",
		21001.01:  "VEINTIUNO MIL UNO CON 01/100 SOLES",
		1000000:   "UN MILLÓN CON 00/100 SOLES",
		2345678.9: "DOS MILLONES TRESCIENTOS CUARENTA Y CINCO MIL SEISCIENTOS SETENTA Y OCHO CON 90/100 SOLES",
		1.005:     "UNO CON 01/100 SOLES",
	}
	for n, esperado := range casos {
		if got := montoEnLetras(n, "PEN"); got != esperado {
			t.Errorf("%v: %q, se esperaba %q", n, got, esperado)
		}
	}
}

func TestValidarCertificado(t *testing.T) {
	c, err := ValidarCertificado("20000000001", certificadoPrueba(t))
	if err != nil {
		t.Fatal(err)
	}
	if c.Titular != "EMPRESA DE PRUEBA S.A.C." || len(c.Rucs) != 1 || c.Rucs[0] != "20000000001" || c.Vencido || len(c.Advertencias) != 0 {
		t.Fatalf("datos inesperados: %+v", c)
	}
	if len(c.HuellaSHA256) != 64 {
		t.Fatalf("huella: %q", c.HuellaSHA256)
	}
	otro, _ := ValidarCertificado("20999999999", certificadoPrueba(t))
	if len(otro.Advertencias) != 1 || !strings.Contains(otro.Mensaje, "Advertencia: El certificado pertenece al RUC 20000000001") {
		t.Fatalf("falta la advertencia de otro RUC: %+v", otro)
	}
	if _, err := ValidarCertificado("", "no es un pem"); err == nil {
		t.Fatal("se esperaba error con un certificado inválido")
	}
}
