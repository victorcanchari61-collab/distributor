package routes

import (
	"go.laravel.com/routing"

	"app/handlers/whatsapp"
	"app/permisos"
)

// rutasWhatsApp es WhatsAppController. publico va sin sesión; conSesion exige token.
func rutasWhatsApp(publico, conSesion *routing.Router) {
	conSesion.Middleware(permisos.Exige("config.empresa", permisos.Ver)).Get("/whatsapp/estado", whatsapp.Estado)
	conSesion.Middleware(permisos.Exige("config.empresa", permisos.Editar)).Post("/whatsapp/desvincular", whatsapp.Desvincular)
}
