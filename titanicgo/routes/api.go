package routes

import (
	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/puente"
)

// API registra las rutas bajo /api. Cada endpoint migrado a Go se agrega aquí con su ruta exacta y gana
// sobre el comodín del final, que manda a .NET todo lo que aún no existe en Go.
func API(route *routing.Router, cfg *config.Config) {
	route.Get("/version", version)

	route.Handle("/{resto...}", puente.DotNet)
}

func version(*web.Request) *web.Response {
	return web.JSON(map[string]string{"laravel": laravel.Version})
}
