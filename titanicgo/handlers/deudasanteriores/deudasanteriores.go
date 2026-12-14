// Package deudasanteriores es DeudaAnteriorController: las deudas que quedaron vivas en el sistema anterior.
package deudasanteriores

import (
	"crypto/rand"
	"encoding/hex"
	"net/http"
	"strconv"
	"strings"

	"go.laravel.com/web"

	"app/handlers/problema"
	"app/servicios"
)

func Index(r *web.Request) *web.Response {
	saldadas := false
	if texto := r.URL.Query().Get("saldadas"); texto != "" {
		v, err := strconv.ParseBool(strings.ToLower(texto))
		if err != nil || (strings.ToLower(texto) != "true" && strings.ToLower(texto) != "false") {
			return problema.ValorInvalido("saldadas", texto)
		}
		saldadas = v
	}
	tipo := r.URL.Query().Get("tipo")
	if tipo == "" {
		return tipoRequerido()
	}
	lista, err := servicios.DeudasAnteriores(r, strings.ToUpper(tipo), saldadas)
	return responder(lista, err)
}

func Resumen(r *web.Request) *web.Response {
	resumen, err := servicios.ResumenDeudaAnterior(r)
	return responder(resumen, err)
}

func Show(r *web.Request) *web.Response {
	ficha, err := servicios.FichaDeudaAnterior(r, entero(r, "id"))
	return responder(ficha, err)
}

func Importar(r *web.Request) *web.Response {
	var d servicios.ImportarDeudasDatos
	if err := r.BindInto(&d); err != nil {
		return web.Fail(err)
	}
	resultado, err := servicios.ImportarDeudasAnteriores(r, d)
	return responder(resultado, err)
}

// Pagar registra un cobro (deuda de cliente) o un pago (deuda con proveedor).
func Pagar(r *web.Request) *web.Response {
	var d servicios.PagoDeudaAnteriorDatos
	if err := r.BindInto(&d); err != nil {
		return web.Fail(err)
	}
	ficha, err := servicios.RegistrarPagoDeudaAnterior(r, entero(r, "id"), d)
	return responder(ficha, err)
}

func AnularPago(r *web.Request) *web.Response {
	ficha, err := servicios.AnularPagoDeudaAnterior(r, entero(r, "pagoId"))
	return responder(ficha, err)
}

// tipoRequerido es el 400 del model binding de .NET: ?tipo es obligatorio.
func tipoRequerido() *web.Response {
	b := make([]byte, 24)
	_, _ = rand.Read(b)
	h := hex.EncodeToString(b)
	cuerpo := struct {
		Type    string              `json:"type"`
		Title   string              `json:"title"`
		Status  int                 `json:"status"`
		Errors  map[string][]string `json:"errors"`
		TraceID string              `json:"traceId"`
	}{"https://tools.ietf.org/html/rfc9110#section-15.5.1", "One or more validation errors occurred.",
		http.StatusBadRequest, map[string][]string{"tipo": {"The tipo field is required."}},
		"00-" + h[:32] + "-" + h[32:48] + "-00"}
	return web.JSON(cuerpo).WithStatus(http.StatusBadRequest).
		WithHeader("Content-Type", "application/problem+json; charset=utf-8")
}

func responder(valor any, err error) *web.Response {
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(valor)
}

func entero(r *web.Request, campo string) int64 {
	n, _ := strconv.ParseInt(r.PathValue(campo), 10, 64)
	return n
}
