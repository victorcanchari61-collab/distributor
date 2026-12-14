// Package errores son los errores de negocio con el mismo contrato que el ExceptionMiddleware de .NET:
// toda respuesta de error es { statusCode, message, errors }.
package errores

import (
	"errors"
	"fmt"
	"log/slog"
	"net/http"

	"go.laravel.com/web"
)

// App es un error con su código HTTP y un mensaje para la persona (NotFoundException, BadRequestException…).
type App struct {
	Status  int
	Mensaje string
}

func (e *App) Error() string   { return e.Mensaje }
func (e *App) StatusCode() int { return e.Status }

func NoEncontrado(formato string, args ...any) error {
	return nuevo(http.StatusNotFound, formato, args)
}
func Invalido(formato string, args ...any) error  { return nuevo(http.StatusBadRequest, formato, args) }
func Conflicto(formato string, args ...any) error { return nuevo(http.StatusConflict, formato, args) }
func Prohibido(formato string, args ...any) error { return nuevo(http.StatusForbidden, formato, args) }
func NoAutorizado(formato string, args ...any) error {
	return nuevo(http.StatusUnauthorized, formato, args)
}

func nuevo(status int, formato string, args []any) error {
	return &App{Status: status, Mensaje: fmt.Sprintf(formato, args...)}
}

// Validacion es el error de FluentValidation: un 400 "Error de validación" con cada problema en errors.
type Validacion struct{ Errores []string }

func (e *Validacion) Error() string { return "Error de validación" }

// Validar junta los problemas que encuentren las reglas y, si hay alguno, devuelve el error de validación.
func Validar(problemas ...string) error {
	var lista []string
	for _, p := range problemas {
		if p != "" {
			lista = append(lista, p)
		}
	}
	if len(lista) == 0 {
		return nil
	}
	return &Validacion{Errores: lista}
}

// Si devuelve el mensaje cuando la condición se cumple; sirve para escribir reglas en una línea.
func Si(condicion bool, mensaje string) string {
	if condicion {
		return mensaje
	}
	return ""
}

// Responder es el Render de bootstrap: arma la respuesta de error como la armaba .NET bajo /api.
func Responder(r *web.Request, err error) *web.Response {
	if !r.ExpectsJSON() && !esAPI(r) {
		return nil
	}

	var app *App
	var validacion *Validacion
	switch {
	case errors.As(err, &validacion):
		return cuerpo(http.StatusBadRequest, validacion.Error(), validacion.Errores)
	case errors.As(err, &app):
		return cuerpo(app.Status, app.Mensaje, nil)
	}

	status := web.StatusOf(err)
	if status >= http.StatusInternalServerError {
		slog.ErrorContext(r.Context(), "Error no controlado", "error", err)
		return cuerpo(http.StatusInternalServerError, "Ocurrió un error interno en el servidor", nil)
	}
	return cuerpo(status, web.PublicMessage(r, err), nil)
}

func esAPI(r *web.Request) bool {
	return len(r.URL.Path) >= 5 && r.URL.Path[:5] == "/api/"
}

// Cuerpo es el error como lo escribía ExceptionMiddleware de .NET, con las claves en ese orden.
type Cuerpo struct {
	StatusCode int    `json:"statusCode"`
	Message    string `json:"message"`
	Errors     any    `json:"errors"`
}

func cuerpo(status int, mensaje string, lista []string) *web.Response {
	var errs any
	if len(lista) > 0 {
		errs = lista
	}
	return web.JSON(Cuerpo{StatusCode: status, Message: mensaje, Errors: errs}).WithStatus(status)
}
