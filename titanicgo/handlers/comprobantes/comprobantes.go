// Package comprobantes es ComprobanteController: factura, boleta y notas de crédito y débito.
//
// Cada tipo tiene su submódulo de permisos (fact.facturas, fact.boletas, fact.notascredito, fact.notasdebito): el
// permiso depende del tipo del comprobante, así que se revisa aquí y no con un middleware fijo.
package comprobantes

import (
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/web"

	"app/handlers/problema"
	"app/models"
	"app/permisos"
	"app/servicios"
	"app/support/errores"
)

// Index son los comprobantes que el usuario puede ver. Con ?tipo se pide ese permiso; sin él, se devuelven los
// tipos que sí puede ver (así una venta muestra su factura a quien no ve notas de crédito).
func Index(r *web.Request) *web.Response {
	q := r.URL.Query()
	var tipos []string
	if tipo := q.Get("tipo"); strings.TrimSpace(tipo) != "" {
		if !esTipo(tipo) {
			return tipoInvalido()
		}
		if res := denegado(r, tipo, permisos.Ver); res != nil {
			return res
		}
		tipos = []string{tipo}
	} else {
		for _, t := range servicios.CpeTipos {
			ok, err := puede(r, t, permisos.Ver)
			if err != nil {
				return web.Fail(err)
			}
			if ok {
				tipos = append(tipos, t)
			}
		}
		if len(tipos) == 0 {
			return prohibido(servicios.CpeFactura, permisos.Ver)
		}
	}

	f := servicios.ComprobanteFiltro{Tipos: tipos, Estado: q.Get("estado")}
	var ok bool
	if f.Desde, ok = fecha(q.Get("desde")); !ok {
		return problema.ValorInvalido("desde", q.Get("desde"))
	}
	if f.Hasta, ok = fecha(q.Get("hasta")); !ok {
		return problema.ValorInvalido("hasta", q.Get("hasta"))
	}
	if f.NotaVentaID, ok = problema.Entero(r, "notaVentaId"); !ok {
		return problema.ValorInvalido("notaVentaId", q.Get("notaVentaId"))
	}
	if f.AfectadoID, ok = problema.Entero(r, "afectadoId"); !ok {
		return problema.ValorInvalido("afectadoId", q.Get("afectadoId"))
	}
	return responder(servicios.Comprobantes(r, f))
}

func Show(r *web.Request) *web.Response {
	if res := denegadoPorID(r, permisos.Ver); res != nil {
		return res
	}
	return responder(servicios.Comprobante(r, id(r)))
}

// Emitir es la factura o boleta de una nota de venta.
func Emitir(r *web.Request) *web.Response {
	var d servicios.EmitirComprobanteDatos
	if err := r.BindInto(&d); err != nil {
		return web.Fail(err)
	}
	if !esTipo(d.Tipo) {
		return tipoInvalido()
	}
	if res := denegado(r, d.Tipo, permisos.Crear); res != nil {
		return res
	}
	return responder(servicios.EmitirComprobante(r, d))
}

// EmitirDirecto registra la venta, descuenta el stock y emite la factura o boleta en un paso.
func EmitirDirecto(r *web.Request) *web.Response {
	var d servicios.EmitirDirectoDatos
	if err := r.BindInto(&d); err != nil {
		return web.Fail(err)
	}
	if d.Tipo != servicios.CpeFactura && d.Tipo != servicios.CpeBoleta {
		return tipoInvalido()
	}
	if res := denegado(r, d.Tipo, permisos.Crear); res != nil {
		return res
	}
	return responder(servicios.EmitirDirecto(r, d))
}

// Nota es una nota de crédito o débito sobre un comprobante aceptado.
func Nota(r *web.Request) *web.Response {
	var d servicios.EmitirNotaDatos
	if err := r.BindInto(&d); err != nil {
		return web.Fail(err)
	}
	if !esTipo(d.Tipo) {
		return tipoInvalido()
	}
	if res := denegado(r, d.Tipo, permisos.Crear); res != nil {
		return res
	}
	return responder(servicios.EmitirNota(r, id(r), d))
}

// Baja es la comunicación de baja de una factura.
func Baja(r *web.Request) *web.Response {
	var d servicios.DarDeBajaDatos
	if err := r.BindInto(&d); err != nil {
		return web.Fail(err)
	}
	if res := denegadoPorID(r, permisos.Anular); res != nil {
		return res
	}
	return responder(servicios.DarDeBajaComprobante(r, id(r), d))
}

// ConsultarBaja pregunta a SUNAT cómo va una baja que quedó pendiente.
func ConsultarBaja(r *web.Request) *web.Response {
	if res := denegadoPorID(r, permisos.Anular); res != nil {
		return res
	}
	return responder(servicios.ConsultarBajaComprobante(r, id(r)))
}

// Reenviar manda otra vez a SUNAT un comprobante que quedó sin respuesta.
func Reenviar(r *web.Request) *web.Response {
	if res := denegadoPorID(r, permisos.Crear); res != nil {
		return res
	}
	return responder(servicios.ReenviarComprobante(r, id(r)))
}

// WhatsApp manda el enlace de descarga: al teléfono del cliente, o al que se indique.
func WhatsApp(r *web.Request) *web.Response {
	var d struct {
		Telefono *string `json:"telefono"`
	}
	if r.ContentLength != 0 {
		if err := r.BindInto(&d); err != nil {
			return web.Fail(err)
		}
	}
	if res := denegadoPorID(r, permisos.Exportar); res != nil {
		return res
	}
	return responder(servicios.EnviarComprobanteWhatsApp(r, id(r), d.Telefono))
}

// Pdf es la representación impresa: A4 por defecto, o ?formato=ticket para el rollo de 80 mm.
func Pdf(r *web.Request) *web.Response {
	if res := denegadoPorID(r, permisos.Exportar); res != nil {
		return res
	}
	formato := "a4"
	if strings.EqualFold(r.URL.Query().Get("formato"), "ticket") {
		formato = "ticket"
	}
	if servicios.PdfComprobante == nil {
		return web.Fail(errores.Invalido("La representación impresa todavía no está disponible"))
	}
	contenido, nombre, err := servicios.PdfComprobante(r, id(r), formato)
	if err != nil {
		return web.Fail(err)
	}
	return Archivo(contenido, "application/pdf", nombre)
}

// Xml es el XML firmado.
func Xml(r *web.Request) *web.Response {
	if res := denegadoPorID(r, permisos.Exportar); res != nil {
		return res
	}
	contenido, nombre, err := servicios.ComprobanteXml(r, id(r))
	if err != nil {
		return web.Fail(err)
	}
	return Archivo(contenido, "application/xml", nombre)
}

// Cdr es la constancia de recepción de SUNAT, en zip.
func Cdr(r *web.Request) *web.Response {
	if res := denegadoPorID(r, permisos.Exportar); res != nil {
		return res
	}
	contenido, nombre, err := servicios.ComprobanteCdr(r, id(r))
	if err != nil {
		return web.Fail(err)
	}
	return Archivo(contenido, "application/zip", nombre)
}

// Archivo es el File(contenido, tipo, nombre) de ASP.NET: una descarga con su nombre.
// Archivo es File(bytes, tipo, nombre) de ASP.NET: descarga con filename y filename* en UTF-8.
func Archivo(contenido []byte, tipo, nombre string) *web.Response {
	h := http.Header{}
	h.Set("Content-Type", tipo)
	h.Set("Content-Disposition", "attachment; filename="+nombre+"; filename*=UTF-8''"+url.PathEscape(nombre))
	h.Set("Content-Length", strconv.Itoa(len(contenido)))
	return &web.Response{Status: http.StatusOK, Header: h, Body: contenido}
}

// ------------------------------------------------------------------ Permisos

func puede(r *web.Request, tipo, accion string) (bool, error) {
	u := models.UsuarioActual(r)
	if u == nil {
		return false, nil
	}
	return permisos.Puede(r, u.ID, servicios.CpeSubmodulo(tipo), accion)
}

// denegado es nil si puede; si no, el 403 con el permiso exacto, para que el panel ofrezca solicitarlo.
func denegado(r *web.Request, tipo, accion string) *web.Response {
	ok, err := puede(r, tipo, accion)
	if err != nil {
		return web.Fail(err)
	}
	if ok {
		return nil
	}
	return prohibido(tipo, accion)
}

func denegadoPorID(r *web.Request, accion string) *web.Response {
	tipo, err := servicios.ComprobanteTipo(r, id(r))
	if err != nil {
		return web.Fail(err)
	}
	return denegado(r, tipo, accion)
}

func prohibido(tipo, accion string) *web.Response {
	return web.JSON(struct {
		StatusCode int    `json:"statusCode"`
		Message    string `json:"message"`
		Submodulo  string `json:"submodulo"`
		Accion     string `json:"accion"`
	}{http.StatusForbidden, "No tienes permiso para esta acción.", servicios.CpeSubmodulo(tipo), accion}).
		WithStatus(http.StatusForbidden)
}

func tipoInvalido() *web.Response {
	return web.JSON(struct {
		StatusCode int    `json:"statusCode"`
		Message    string `json:"message"`
	}{http.StatusBadRequest, "Tipo de comprobante no válido"}).WithStatus(http.StatusBadRequest)
}

func esTipo(tipo string) bool {
	for _, t := range servicios.CpeTipos {
		if t == tipo {
			return true
		}
	}
	return false
}

func fecha(texto string) (*time.Time, bool) {
	if texto == "" {
		return nil, true
	}
	for _, formato := range []string{"2006-01-02", time.RFC3339Nano, "2006-01-02T15:04:05.9999999", "2006-01-02T15:04"} {
		if t, err := time.Parse(formato, texto); err == nil {
			return &t, true
		}
	}
	return nil, false
}

func responder[T any](valor T, err error) *web.Response {
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(valor)
}

func id(r *web.Request) int64 {
	n, _ := strconv.ParseInt(r.PathValue("id"), 10, 64)
	return n
}
