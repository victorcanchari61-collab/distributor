// Package spa sirve el panel React: una sola página que react-router resuelve en el navegador.
package spa

import "go.laravel.com/web"

// Mostrar devuelve el HTML del panel para cualquier ruta del navegador (/inv/almacenes, /fact/notaventa…).
func Mostrar(*web.Request) *web.Response {
	return web.View("app", nil)
}
