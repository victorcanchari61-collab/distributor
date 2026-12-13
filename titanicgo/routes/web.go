package routes

import (
	"go.laravel.com/config"
	"go.laravel.com/routing"

	"app/handlers/spa"
)

func Web(route *routing.Router, cfg *config.Config) {
	// El panel es una SPA: toda ruta del navegador devuelve el mismo HTML y react-router hace el resto.
	// Los archivos de public/ (favicon, worker de pdf.js, build) se sirven antes que este fallback.
	route.Get("/", spa.Mostrar)
	route.Fallback(spa.Mostrar)
}
