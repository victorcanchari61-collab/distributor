package routes

import "go.laravel.com/routing"

// rutasWhatsApp registra endpoints ya migrados. publico va sin sesión; conSesion exige token.
func rutasWhatsApp(publico, conSesion *routing.Router) {}
