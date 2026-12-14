package routes

import "go.laravel.com/routing"

// rutasPdf registra endpoints ya migrados. publico va sin sesión; conSesion exige token.
func rutasPdf(publico, conSesion *routing.Router) {}
