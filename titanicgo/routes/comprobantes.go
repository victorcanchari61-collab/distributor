package routes

import "go.laravel.com/routing"

// rutasComprobantes registra endpoints ya migrados. publico va sin sesión; conSesion exige token.
func rutasComprobantes(publico, conSesion *routing.Router) {}
