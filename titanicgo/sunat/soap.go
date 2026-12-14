package sunat

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/base64"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// Servicio SOAP billService de SUNAT (sendBill, sendSummary, getStatus), como Greenter\Ws con las credenciales
// SOL en una cabecera WS-Security UsernameToken.

const (
	EndpointBeta       = "https://e-beta.sunat.gob.pe/ol-ti-itcpfegem-beta/billService"
	EndpointProduccion = "https://e-factura.sunat.gob.pe/ol-ti-itcpfegem/billService"

	nsWSSE       = "http://docs.oasis-open.org/wss/2004/01/oasis-200401-wss-wssecurity-secext-1.0.xsd"
	tipoPassword = "http://docs.oasis-open.org/wss/2004/01/oasis-200401-wss-username-token-profile-1.0#PasswordText"
)

// ClienteHTTP es el cliente con el que se habla con SUNAT. El timeout es el default_socket_timeout de PHP.
var ClienteHTTP = &http.Client{Timeout: 60 * time.Second, Transport: &http.Transport{Proxy: http.ProxyFromEnvironment, DisableKeepAlives: true}}

// esperasBaja son las pausas antes de cada consulta del ticket de una baja. api-factu consultaba al instante y luego
// a los 3 s; aquí se espera también antes de la primera porque SUNAT responde 401 a un getStatus pegado al envío.
var esperasBaja = []time.Duration{3 * time.Second, 5 * time.Second}

// endpoint resuelve el entorno igual que api-factu: "produccion", una URL o, por defecto, beta.
func endpoint(entorno string) string {
	if entorno == "produccion" {
		return EndpointProduccion
	}
	if u, err := url.Parse(entorno); err == nil && (u.Scheme == "http" || u.Scheme == "https") && u.Host != "" {
		return entorno
	}
	return EndpointBeta
}

// errorSunat es un SoapFault o una falla de transporte (Greenter\Model\Response\Error).
type errorSunat struct{ codigo, mensaje string }

var noDigitos = regexp.MustCompile(`[^0-9]+`)

func errorDeFault(codigo, mensaje, detalle string) *errorSunat {
	e := &errorSunat{codigo: codigo, mensaje: mensaje}
	if n := noDigitos.ReplaceAllString(codigo, ""); n != "" {
		e.codigo = n
	} else if n := noDigitos.ReplaceAllString(mensaje, ""); n != "" {
		e.codigo = n
	}
	if detalle = strings.TrimSpace(detalle); detalle != "" {
		e.mensaje += " | " + detalle
	}
	return e
}

type respuestaSoap struct {
	Body struct {
		Fault *struct {
			Code   string `xml:"faultcode"`
			String string `xml:"faultstring"`
			Detail struct {
				Inner string `xml:",innerxml"`
			} `xml:"detail"`
		} `xml:"Fault"`
		SendBill struct {
			ApplicationResponse string `xml:"applicationResponse"`
		} `xml:"sendBillResponse"`
		SendSummary struct {
			Ticket string `xml:"ticket"`
		} `xml:"sendSummaryResponse"`
		GetStatus struct {
			Status *struct {
				StatusCode string `xml:"statusCode"`
				Content    string `xml:"content"`
			} `xml:"status"`
		} `xml:"getStatusResponse"`
	} `xml:"Body"`
}

func llamar(ctx context.Context, cred Credenciales, operacion, cuerpo string) (*respuestaSoap, *errorSunat) {
	var sobre strings.Builder
	sobre.WriteString(`<?xml version="1.0" encoding="UTF-8"?>`)
	sobre.WriteString(`<SOAP-ENV:Envelope xmlns:SOAP-ENV="http://schemas.xmlsoap.org/soap/envelope/" xmlns:ns1="http://service.sunat.gob.pe" xmlns:ns2="` + nsWSSE + `">`)
	sobre.WriteString(`<SOAP-ENV:Header><ns2:Security><ns2:UsernameToken><ns2:Username>`)
	xml.EscapeText(&sobre, []byte(cred.Ruc+cred.Usuario))
	sobre.WriteString(`</ns2:Username><ns2:Password Type="` + tipoPassword + `">`)
	xml.EscapeText(&sobre, []byte(cred.Clave))
	sobre.WriteString(`</ns2:Password></ns2:UsernameToken></ns2:Security></SOAP-ENV:Header>`)
	sobre.WriteString(`<SOAP-ENV:Body><ns1:` + operacion + `>` + cuerpo + `</ns1:` + operacion + `></SOAP-ENV:Body></SOAP-ENV:Envelope>`)

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint(cred.Entorno), strings.NewReader(sobre.String()))
	if err != nil {
		return nil, &errorSunat{codigo: "HTTP", mensaje: err.Error()}
	}
	req.Header.Set("Content-Type", "text/xml; charset=utf-8")
	req.Header.Set("SOAPAction", `"urn:`+operacion+`"`)
	res, err := ClienteHTTP.Do(req)
	if err != nil {
		return nil, &errorSunat{codigo: "HTTP", mensaje: "Could not connect to host: " + err.Error()}
	}
	defer res.Body.Close()
	datos, err := io.ReadAll(io.LimitReader(res.Body, 20<<20))
	if err != nil {
		return nil, &errorSunat{codigo: "HTTP", mensaje: err.Error()}
	}
	var r respuestaSoap
	if err := xml.Unmarshal(datos, &r); err != nil {
		return nil, &errorSunat{codigo: "HTTP", mensaje: fmt.Sprintf("%d %s", res.StatusCode, http.StatusText(res.StatusCode))}
	}
	if f := r.Body.Fault; f != nil {
		return nil, errorDeFault(f.Code, f.String, f.Detail.Inner)
	}
	if res.StatusCode >= 300 {
		return nil, &errorSunat{codigo: "HTTP", mensaje: fmt.Sprintf("%d %s", res.StatusCode, http.StatusText(res.StatusCode))}
	}
	return &r, nil
}

func comprimir(nombre, contenido string) (string, error) {
	var b bytes.Buffer
	z := zip.NewWriter(&b)
	w, err := z.Create(nombre)
	if err != nil {
		return "", err
	}
	if _, err := w.Write([]byte(contenido)); err != nil {
		return "", err
	}
	if err := z.Close(); err != nil {
		return "", err
	}
	return base64.StdEncoding.EncodeToString(b.Bytes()), nil
}

// cdr es la respuesta de SUNAT (ApplicationResponse) que viene dentro del zip.
type cdr struct {
	Codigo      string
	Descripcion string
	Notas       []string
}

func leerCdr(zipCdr []byte) (cdr, error) {
	z, err := zip.NewReader(bytes.NewReader(zipCdr), int64(len(zipCdr)))
	if err != nil {
		return cdr{}, fmt.Errorf("el CDR no es un zip: %w", err)
	}
	for _, f := range z.File {
		if !strings.EqualFold(strings.TrimPrefix(extension(f.Name), "."), "xml") {
			continue
		}
		rc, err := f.Open()
		if err != nil {
			return cdr{}, err
		}
		contenido, err := io.ReadAll(rc)
		rc.Close()
		if err != nil {
			return cdr{}, err
		}
		var ar struct {
			Notas     []string `xml:"urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2 Note"`
			Respuesta struct {
				Codigo      string `xml:"ResponseCode"`
				Descripcion string `xml:"Description"`
			} `xml:"DocumentResponse>Response"`
		}
		if err := xml.Unmarshal(contenido, &ar); err != nil {
			return cdr{}, fmt.Errorf("el CDR no es un XML válido: %w", err)
		}
		return cdr{Codigo: ar.Respuesta.Codigo, Descripcion: ar.Respuesta.Descripcion, Notas: ar.Notas}, nil
	}
	return cdr{}, errors.New("XML del CDR no puede estar vacío.")
}

func extension(nombre string) string {
	if i := strings.LastIndexByte(nombre, '.'); i > 0 {
		return nombre[i:]
	}
	return ""
}

// Enviar manda a SUNAT (sendBill) una factura, boleta o nota ya firmada. nombreArchivo va sin extensión
// (20000000001-01-F001-1). Los errores de SUNAT o de red no son error de Go: van en la respuesta con Recibida=false.
func Enviar(ctx context.Context, cred Credenciales, nombreArchivo, xmlFirmado string) RespuestaSunat {
	contenido, err := comprimir(nombreArchivo+".xml", xmlFirmado)
	if err != nil {
		return RespuestaSunat{Mensaje: "Error de envío: " + err.Error()}
	}
	r, e := llamar(ctx, cred, "sendBill", "<fileName>"+escaparTextoLibxml(nombreArchivo)+".zip</fileName><contentFile>"+contenido+"</contentFile>")
	if e != nil {
		return RespuestaSunat{Mensaje: e.codigo + ": " + e.mensaje}
	}
	zipCdr, err := base64.StdEncoding.DecodeString(strings.TrimSpace(r.Body.SendBill.ApplicationResponse))
	if err != nil || len(zipCdr) == 0 {
		return RespuestaSunat{Mensaje: "CDR: CDR no encontrado. La respuesta del servicio de SUNAT no incluyó el CDR."}
	}
	c, err := leerCdr(zipCdr)
	if err != nil {
		return RespuestaSunat{Mensaje: "Error de envío: " + err.Error()}
	}
	// Con CDR SUNAT ya decidió. Solo 2000-3999 es rechazo; 0 y 4000+ (observaciones) son aceptados.
	n, errNum := strconv.Atoi(c.Codigo)
	rechazado := errNum == nil && n >= 2000 && n <= 3999
	mensaje := c.Descripcion
	if rechazado {
		mensaje = "[" + c.Codigo + "] " + c.Descripcion
	}
	return RespuestaSunat{Recibida: true, Aceptado: !rechazado, Codigo: c.Codigo, Mensaje: mensaje, Notas: c.Notas, CdrZip: zipCdr}
}

// estadoTicket es el resultado de getStatus (Greenter ExtService).
type estadoTicket struct {
	cdr       *cdr
	cdrZip    []byte
	err       *errorSunat
	pendiente bool
}

func consultarEstado(ctx context.Context, cred Credenciales, ticket string) estadoTicket {
	r, e := llamar(ctx, cred, "getStatus", "<ticket>"+escaparTextoLibxml(ticket)+"</ticket>")
	if e != nil {
		// Sin respuesta de SUNAT (red, 401 por pedidos seguidos, 5xx) el ticket sigue vigente: se consulta luego.
		return estadoTicket{err: e, pendiente: e.codigo == "HTTP"}
	}
	st := r.Body.GetStatus.Status
	if st == nil {
		return estadoTicket{err: &errorSunat{codigo: "HTTP", mensaje: "Invalid getStatus service response."}}
	}
	origen := strings.TrimSpace(st.StatusCode)
	codigo, _ := strconv.Atoi(origen)
	switch {
	case codigo == 98:
		return estadoTicket{pendiente: true, err: &errorSunat{codigo: origen, mensaje: "El procesamiento del comprobante aún no ha terminado"}}
	case codigo == 0 || codigo == 99:
		zipCdr, err := base64.StdEncoding.DecodeString(strings.TrimSpace(st.Content))
		if err != nil || len(zipCdr) == 0 {
			return estadoTicket{err: &errorSunat{codigo: "CDR", mensaje: "CDR no encontrado en código estado: 98 (Procesado)."}}
		}
		c, err := leerCdr(zipCdr)
		if err != nil {
			return estadoTicket{err: &errorSunat{codigo: "CDR", mensaje: err.Error()}}
		}
		if n, _ := strconv.Atoi(c.Codigo); n >= 100 && n <= 1999 {
			return estadoTicket{err: &errorSunat{codigo: c.Codigo, mensaje: c.Descripcion}}
		}
		return estadoTicket{cdr: &c, cdrZip: zipCdr}
	}
	return estadoTicket{err: &errorSunat{codigo: origen, mensaje: "SUNAT respondió el estado " + origen}}
}

// EnviarBaja genera, firma y manda (sendSummary) una comunicación de baja y consulta el ticket un par de veces.
// Si SUNAT todavía la procesa devuelve Pendiente con el ticket, para consultarlo después con ConsultarTicket.
// Solo devuelve error si la baja no se pudo generar (datos o certificado).
func EnviarBaja(ctx context.Context, cred Credenciales, b Baja, certificado string) (RespuestaBaja, error) {
	g, err := GenerarBaja(b, certificado)
	if err != nil {
		return RespuestaBaja{}, err
	}
	base := RespuestaBaja{NombreArchivo: g.NombreArchivo, Xml: g.Xml}

	contenido, err := comprimir(g.NombreArchivo+".xml", g.Xml)
	if err != nil {
		return RespuestaBaja{}, err
	}
	r, e := llamar(ctx, cred, "sendSummary", "<fileName>"+escaparTextoLibxml(g.NombreArchivo)+".zip</fileName><contentFile>"+contenido+"</contentFile>")
	if e != nil {
		base.Mensaje = "[" + e.codigo + "] " + e.mensaje
		return base, nil
	}
	base.Ticket = strings.TrimSpace(r.Body.SendSummary.Ticket)

	var estado estadoTicket
	for _, espera := range esperasBaja {
		select {
		case <-time.After(espera):
		case <-ctx.Done():
			return respuestaBaja(base, estadoTicket{pendiente: true, err: &errorSunat{codigo: "0098", mensaje: ctx.Err().Error()}}), nil
		}
		estado = consultarEstado(ctx, cred, base.Ticket)
		if !estado.pendiente {
			break
		}
	}
	return respuestaBaja(base, estado), nil
}

// ConsultarTicket consulta en SUNAT (getStatus) cómo va una comunicación de baja.
func ConsultarTicket(ctx context.Context, cred Credenciales, ticket string) RespuestaBaja {
	return respuestaBaja(RespuestaBaja{Ticket: ticket}, consultarEstado(ctx, cred, ticket))
}

func respuestaBaja(r RespuestaBaja, estado estadoTicket) RespuestaBaja {
	if estado.cdr == nil {
		r.Pendiente = estado.pendiente
		if estado.err != nil {
			r.Mensaje = "[" + estado.err.codigo + "] " + estado.err.mensaje
		}
		return r
	}
	r.Codigo, r.Notas, r.CdrZip = estado.cdr.Codigo, estado.cdr.Notas, estado.cdrZip
	if r.Codigo == "0" || r.Codigo == "" {
		r.Aceptada = true
		r.Mensaje = valor(estado.cdr.Descripcion, "Baja procesada")
		return r
	}
	r.Mensaje = "[" + r.Codigo + "] " + estado.cdr.Descripcion
	return r
}
