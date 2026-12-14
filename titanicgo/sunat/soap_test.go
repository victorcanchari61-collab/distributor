package sunat

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/base64"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"
)

func zipCdr(t *testing.T, codigo, descripcion string, notas ...string) string {
	t.Helper()
	var xml strings.Builder
	xml.WriteString(`<?xml version="1.0" encoding="UTF-8"?><ar:ApplicationResponse xmlns:ar="urn:oasis:names:specification:ubl:schema:xsd:ApplicationResponse-2" xmlns:cac="urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" xmlns:cbc="urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2">`)
	for _, n := range notas {
		xml.WriteString("<cbc:Note>" + n + "</cbc:Note>")
	}
	xml.WriteString(`<cac:DocumentResponse><cac:Response><cbc:ReferenceID>F001-1</cbc:ReferenceID><cbc:ResponseCode>` + codigo +
		`</cbc:ResponseCode><cbc:Description>` + descripcion + `</cbc:Description></cac:Response></cac:DocumentResponse></ar:ApplicationResponse>`)
	var b bytes.Buffer
	z := zip.NewWriter(&b)
	z.Create("dummy/")
	w, _ := z.Create("R-20000000001-01-F001-1.xml")
	w.Write([]byte(xml.String()))
	z.Close()
	return base64.StdEncoding.EncodeToString(b.Bytes())
}

func servidorSunat(t *testing.T, responder func(operacion, cuerpo string) (int, string)) Credenciales {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cuerpo, _ := io.ReadAll(r.Body)
		if !strings.Contains(string(cuerpo), "<ns2:Username>20000000001MODDATOS</ns2:Username>") {
			t.Errorf("falta el UsernameToken: %s", cuerpo)
		}
		operacion := strings.Trim(strings.TrimPrefix(r.Header.Get("SOAPAction"), `"urn:`), `"`)
		estado, respuesta := responder(operacion, string(cuerpo))
		w.Header().Set("Content-Type", "text/xml")
		w.WriteHeader(estado)
		fmt.Fprintf(w, `<soap-env:Envelope xmlns:soap-env="http://schemas.xmlsoap.org/soap/envelope/"><soap-env:Body>%s</soap-env:Body></soap-env:Envelope>`, respuesta)
	}))
	t.Cleanup(srv.Close)
	return Credenciales{Entorno: srv.URL, Ruc: "20000000001", Usuario: "MODDATOS", Clave: "moddatos"}
}

func TestEnviarDistingueAceptadoRechazadoYSinRespuesta(t *testing.T) {
	casos := []struct {
		nombre             string
		estado             int
		respuesta          string
		recibida, aceptado bool
		codigo, mensaje    string
	}{
		{"aceptado", 200, `<br:sendBillResponse xmlns:br="http://service.sunat.gob.pe"><applicationResponse>` + zipCdr(t, "0", "La Factura numero F001-1, ha sido aceptada", "4252 - observación") + `</applicationResponse></br:sendBillResponse>`,
			true, true, "0", "La Factura numero F001-1, ha sido aceptada"},
		{"observado", 200, `<br:sendBillResponse xmlns:br="http://service.sunat.gob.pe"><applicationResponse>` + zipCdr(t, "4252", "aceptada con obs") + `</applicationResponse></br:sendBillResponse>`,
			true, true, "4252", "aceptada con obs"},
		{"rechazado", 200, `<br:sendBillResponse xmlns:br="http://service.sunat.gob.pe"><applicationResponse>` + zipCdr(t, "2800", "El dato ingresado no cumple") + `</applicationResponse></br:sendBillResponse>`,
			true, false, "2800", "[2800] El dato ingresado no cumple"},
		{"excepción", 500, `<soap-env:Fault><faultcode>soap-env:Client.0111</faultcode><faultstring>No tiene el perfil para enviar comprobantes electronicos</faultstring></soap-env:Fault>`,
			false, false, "", "0111: No tiene el perfil para enviar comprobantes electronicos"},
		{"caído", 503, `no es xml`, false, false, "", "HTTP: 503 Service Unavailable"},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			cred := servidorSunat(t, func(op, cuerpo string) (int, string) {
				if op != "sendBill" || !strings.Contains(cuerpo, "<fileName>20000000001-01-F001-1.zip</fileName>") {
					t.Errorf("petición inesperada %s: %s", op, cuerpo)
				}
				return c.estado, c.respuesta
			})
			r := Enviar(context.Background(), cred, "20000000001-01-F001-1", "<Invoice/>")
			if r.Recibida != c.recibida || r.Aceptado != c.aceptado || r.Codigo != c.codigo || r.Mensaje != c.mensaje {
				t.Fatalf("%+v", r)
			}
			if r.Recibida == (len(r.CdrZip) == 0) {
				t.Fatal("CdrZip debe venir solo cuando hubo CDR")
			}
		})
	}
}

func TestEnviarBajaYConsultarTicket(t *testing.T) {
	esperasBaja = []time.Duration{time.Millisecond, time.Millisecond}
	consultas := 0
	estados := []string{"98", "0"}
	cred := servidorSunat(t, func(op, cuerpo string) (int, string) {
		switch op {
		case "sendSummary":
			if !strings.Contains(cuerpo, "<fileName>20000000001-RA-20261213-1.zip</fileName>") {
				t.Errorf("nombre del RA: %s", cuerpo)
			}
			return 200, `<br:sendSummaryResponse xmlns:br="http://service.sunat.gob.pe"><ticket>1700000000001</ticket></br:sendSummaryResponse>`
		case "getStatus":
			estado := estados[min(consultas, len(estados)-1)]
			consultas++
			contenido := ""
			if estado == "0" {
				contenido = "<content>" + zipCdr(t, "0", "La Comunicacion de baja RA-20261213-1, ha sido aceptada") + "</content>"
			}
			return 200, `<br:getStatusResponse xmlns:br="http://service.sunat.gob.pe"><status><statusCode>` + estado + `</statusCode>` + contenido + `</status></br:getStatusResponse>`
		}
		return 500, ""
	})
	var b Baja
	leerJSON(t, "baja.json", &b)

	r, err := EnviarBaja(context.Background(), cred, b, certificadoPrueba(t))
	if err != nil {
		t.Fatal(err)
	}
	if !r.Aceptada || r.Ticket != "1700000000001" || r.Codigo != "0" || consultas != 2 || len(r.CdrZip) == 0 {
		t.Fatalf("baja: %+v (consultas %d)", r, consultas)
	}

	estados, consultas = []string{"98"}, 0
	r, _ = EnviarBaja(context.Background(), cred, b, certificadoPrueba(t))
	if r.Aceptada || !r.Pendiente || r.Ticket != "1700000000001" || consultas != 2 {
		t.Fatalf("pendiente: %+v", r)
	}

	estados = []string{"99"}
	cred2 := servidorSunat(t, func(op, _ string) (int, string) {
		return 200, `<br:getStatusResponse xmlns:br="http://service.sunat.gob.pe"><status><statusCode>99</statusCode><content>` +
			zipCdr(t, "2105", "El documento ya fue dado de baja") + `</content></status></br:getStatusResponse>`
	})
	r = ConsultarTicket(context.Background(), cred2, "1700000000001")
	if r.Aceptada || r.Pendiente || r.Codigo != "2105" || r.Mensaje != "[2105] El documento ya fue dado de baja" {
		t.Fatalf("rechazada: %+v", r)
	}
}

func TestEndpointNuncaCaeEnProduccionSinPedirlo(t *testing.T) {
	for _, e := range []string{"", "beta", "BETA", "prod"} {
		if endpoint(e) != EndpointBeta {
			t.Errorf("%q debería ir a beta", e)
		}
	}
	if endpoint("produccion") != EndpointProduccion {
		t.Error("produccion")
	}
}

// pausaBeta separa los envíos: SUNAT BETA responde 401 a pedidos seguidos del mismo usuario.
var pausaBeta = 6 * time.Second

// TestBetaSunat manda de verdad a SUNAT BETA con las credenciales públicas de prueba (20000000001 MODDATOS) y el
// certificado autofirmado de testdata. Solo corre con SUNAT_BETA=1.
func TestBetaSunat(t *testing.T) {
	if os.Getenv("SUNAT_BETA") != "1" {
		t.Skip("define SUNAT_BETA=1 para enviar a SUNAT BETA")
	}
	cred := Credenciales{Entorno: "beta", Ruc: "20000000001", Usuario: "MODDATOS", Clave: "moddatos"}
	if endpoint(cred.Entorno) != EndpointBeta {
		t.Fatal("el entorno de prueba no es beta")
	}
	pem := certificadoPrueba(t)
	hoy := time.Now().In(zonaLima).Format("2006-01-02")
	ctx := context.Background()
	numero := fmt.Sprint(time.Now().Unix() % 100000000)

	enviar := func(nombre string, g XmlGenerado) {
		time.Sleep(pausaBeta)
		r := Enviar(ctx, cred, g.NombreArchivo, g.Xml)
		t.Logf("%-13s %s → recibida=%v aceptado=%v código=%q mensaje=%q notas=%v", nombre, g.NombreArchivo, r.Recibida, r.Aceptado, r.Codigo, r.Mensaje, r.Notas)
		if !r.Recibida || !r.Aceptado {
			t.Errorf("%s no fue aceptado", nombre)
		}
	}
	for _, nombre := range []string{"factura", "boleta"} {
		var c Comprobante
		leerJSON(t, nombre+".json", &c)
		c.FechaEmision, c.Numero = hoy, numero
		for i := range c.CuotasCredito {
			c.CuotasCredito[i].Fecha = time.Now().AddDate(0, 0, 30).Format("2006-01-02")
		}
		g, err := GenerarComprobante(c, pem)
		if err != nil {
			t.Fatal(err)
		}
		enviar(nombre, g)
	}
	for _, nombre := range []string{"nota_credito", "nota_debito"} {
		var n Nota
		leerJSON(t, nombre+".json", &n)
		n.FechaEmision, n.Numero, n.SerieNumeroAfectado = hoy, numero, "F001-"+numero
		g, err := GenerarNota(n, pem)
		if err != nil {
			t.Fatal(err)
		}
		enviar(nombre, g)
	}

	var b Baja
	leerJSON(t, "baja.json", &b)
	b.FechaGeneracion, b.FechaComunicacion, b.Correlativo = hoy, hoy, fmt.Sprint(time.Now().Unix()%1000)
	b.Detalles[0].Correlativo = numero
	time.Sleep(pausaBeta)
	r, err := EnviarBaja(ctx, cred, b, pem)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("baja          %s → ticket=%s aceptada=%v pendiente=%v código=%q mensaje=%q", r.NombreArchivo, r.Ticket, r.Aceptada, r.Pendiente, r.Codigo, r.Mensaje)
	if r.Ticket == "" {
		t.Fatal("la baja no devolvió ticket")
	}
	if r.Pendiente {
		time.Sleep(5 * time.Second)
		c := ConsultarTicket(ctx, cred, r.Ticket)
		t.Logf("consulta      ticket=%s aceptada=%v pendiente=%v código=%q mensaje=%q", c.Ticket, c.Aceptada, c.Pendiente, c.Codigo, c.Mensaje)
	}
}
