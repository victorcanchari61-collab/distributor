package routes

import (
	"io/fs"
	"net/http"

	"go.laravel.com/config"
	"go.laravel.com/routing"

	"app/tiemporeal"
)

// Archivos son las rutas fuera de /api: el hub de tiempo real y las fotos subidas. Van sin sesión ni CSRF:
// las fotos se piden desde <img>, que no manda el token.
func Archivos(route *routing.Router, cfg *config.Config) {
	route.Handle("POST /hubs/cambios/negotiate", http.HandlerFunc(tiemporeal.Negociar))
	route.Handle("GET /hubs/cambios", http.HandlerFunc(tiemporeal.Conectar))
	route.Handle("GET /uploads/{archivo...}", http.StripPrefix("/uploads/", http.FileServer(soloArchivos{http.Dir("storage/uploads")})))
}

// soloArchivos no lista carpetas: /uploads/productos/ da 404 en vez del índice.
type soloArchivos struct{ http.FileSystem }

func (s soloArchivos) Open(nombre string) (http.File, error) {
	f, err := s.FileSystem.Open(nombre)
	if err != nil {
		return nil, err
	}
	if info, err := f.Stat(); err == nil && info.IsDir() {
		f.Close()
		return nil, fs.ErrNotExist
	}
	return f, nil
}
