// Package novedades es NovedadController: lo que no se entregó completo y la revisión de lo que vuelve en el
// camión (las novedades de entrega y los recojos, en un mismo listado).
package novedades

import (
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http"
	"strconv"
	"strings"

	"go.laravel.com/web"

	"app/models"
	"app/servicios"
)

// Index es una página del listado, ya buscada, filtrada y ordenada en el servidor.
func Index(r *web.Request) *web.Response {
	c := servicios.NuevaConsultaTabla()
	if err := r.BindInto(&c); err != nil {
		return web.Fail(err)
	}
	pagina, err := servicios.ListarNovedades(r, c)
	return responder(pagina, err)
}

// Resumen son los contadores del listado completo.
func Resumen(r *web.Request) *web.Response {
	resumen, err := servicios.ResumenNovedades(r)
	return responder(resumen, err)
}

// Opciones es lo que hay para elegir en los filtros del listado.
func Opciones(r *web.Request) *web.Response {
	opciones, err := servicios.OpcionesNovedades(r)
	return responder(opciones, err)
}

// Verificar: el encargado cuenta lo que volvió en el camión, llegó completo o faltó.
func Verificar(r *web.Request) *web.Response {
	if NuloEn(r, "estado") {
		return Requerido("Estado")
	}
	var d servicios.VerificarNovedadDatos
	if err := r.BindInto(&d); err != nil {
		return web.Fail(err)
	}
	var usuarioID *int64
	if u := models.UsuarioActual(r); u != nil {
		id := u.ID
		usuarioID = &id
	}
	n, err := servicios.VerificarNovedad(r, id(r), d, usuarioID)
	return responder(n, err)
}

// Reabrir deshace una revisión: se contó mal y vuelve a quedar pendiente.
func Reabrir(r *web.Request) *web.Response {
	n, err := servicios.ReabrirNovedad(r, id(r))
	return responder(n, err)
}

// Pdf son las novedades con los mismos filtros de la pantalla, en papel.
func Pdf(r *web.Request) *web.Response {
	a, err := servicios.PdfNovedades(r, r.URL.Query().Get("consulta"))
	if err != nil {
		return web.Fail(err)
	}
	h := http.Header{}
	h.Set("Content-Type", "application/pdf")
	h.Set("Content-Disposition", "attachment; filename="+a.Nombre+"; filename*=UTF-8''"+a.Nombre)
	h.Set("Content-Length", strconv.Itoa(len(a.Contenido)))
	return &web.Response{Status: http.StatusOK, Header: h, Body: a.Contenido}
}

// NuloEn dice si el cuerpo trae el campo en null explícito: .NET distingue eso (400 del model binding) de que
// no venga (texto vacío). El cuerpo queda como estaba para BindInto.
func NuloEn(r *web.Request, campo string) bool {
	if r.Body == nil {
		return false
	}
	crudo, err := io.ReadAll(r.Body)
	r.Body = io.NopCloser(bytes.NewReader(crudo))
	var campos map[string]json.RawMessage
	if err != nil || json.Unmarshal(crudo, &campos) != nil {
		return false
	}
	for k, v := range campos {
		if strings.EqualFold(k, campo) && string(v) == "null" {
			return true
		}
	}
	return false
}

// Requerido es el 400 del model binding de .NET cuando un texto no anulable llega en null.
func Requerido(campo string) *web.Response {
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
		http.StatusBadRequest, map[string][]string{campo: {"The " + campo + " field is required."}},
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

func id(r *web.Request) int64 {
	n, _ := strconv.ParseInt(r.PathValue("id"), 10, 64)
	return n
}
