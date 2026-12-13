package routes

import (
	"net/http"

	"go.laravel.com/config"
	"go.laravel.com/routing"

	"app/handlers/puente"
	"app/tiemporeal"
)

// Puente son las rutas fuera de /api: el hub de tiempo real (ya en Go) y las fotos subidas, que todavía
// sirve .NET. Van sin sesión ni CSRF, igual que en .NET.
func Puente(route *routing.Router, cfg *config.Config) {
	route.Handle("POST /hubs/cambios/negotiate", http.HandlerFunc(tiemporeal.Negociar))
	route.Handle("GET /hubs/cambios", http.HandlerFunc(tiemporeal.Conectar))
	route.Handle("/uploads/{resto...}", puente.DotNet)
}
