package routes

import "go.laravel.com/routing"

// rutasFinanzasCaja registra endpoints ya migrados. publico va sin sesión; conSesion exige token.
func rutasFinanzasCaja(publico, conSesion *routing.Router) {}
