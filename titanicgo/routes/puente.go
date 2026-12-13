package routes

import (
	"go.laravel.com/config"
	"go.laravel.com/routing"

	"app/handlers/puente"
)

// Puente son las rutas del backend .NET que viven fuera de /api: el hub de SignalR (WebSocket) y las
// fotos subidas. Van sin sesión ni CSRF, igual que en .NET.
func Puente(route *routing.Router, cfg *config.Config) {
	route.Handle("/hubs/{resto...}", puente.DotNet)
	route.Handle("/uploads/{resto...}", puente.DotNet)
}
