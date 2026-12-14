// Package problema arma las respuestas "application/problem+json" que ASP.NET daba solo, sin pasar por el
// manejador de errores: un NotFound() sin cuerpo propio y un query string con un valor que no es del tipo.
package problema

import (
	"crypto/rand"
	"encoding/hex"
	"net/http"
	"strconv"

	"go.laravel.com/web"
)

// detalle es el ProblemDetails de ASP.NET, con sus claves en el mismo orden.
type detalle struct {
	Type    string              `json:"type"`
	Title   string              `json:"title"`
	Status  int                 `json:"status"`
	Errors  map[string][]string `json:"errors,omitempty"`
	TraceID string              `json:"traceId"`
}

// NoEncontrado es el 404 de return NotFound() en un controlador.
func NoEncontrado() *web.Response {
	return responder(detalle{Type: "https://tools.ietf.org/html/rfc9110#section-15.5.5", Title: "Not Found",
		Status: http.StatusNotFound})
}

// ValorInvalido es el 400 del model binding cuando ?campo=valor no se puede leer como número.
func ValorInvalido(campo, valor string) *web.Response {
	return responder(detalle{Type: "https://tools.ietf.org/html/rfc9110#section-15.5.1",
		Title: "One or more validation errors occurred.", Status: http.StatusBadRequest,
		Errors: map[string][]string{campo: {"The value '" + valor + "' is not valid."}}})
}

// ValorVacio es el 400 del model binding cuando un parámetro que no admite nulo (un int) viene vacío.
func ValorVacio(campo string) *web.Response {
	return responder(detalle{Type: "https://tools.ietf.org/html/rfc9110#section-15.5.1",
		Title: "One or more validation errors occurred.", Status: http.StatusBadRequest,
		Errors: map[string][]string{campo: {"The value '' is invalid."}}})
}

// Entero lee ?campo como entero opcional; ok=false si vino pero no es un número.
func Entero(r *web.Request, campo string) (valor *int64, ok bool) {
	texto := r.URL.Query().Get(campo)
	if texto == "" {
		return nil, true
	}
	n, err := strconv.ParseInt(texto, 10, 32)
	if err != nil {
		return nil, false
	}
	return &n, true
}

func responder(d detalle) *web.Response {
	d.TraceID = traza()
	return web.JSON(d).WithStatus(d.Status).WithHeader("Content-Type", "application/problem+json; charset=utf-8")
}

func traza() string {
	b := make([]byte, 24)
	_, _ = rand.Read(b)
	h := hex.EncodeToString(b)
	return "00-" + h[:32] + "-" + h[32:48] + "-00"
}
