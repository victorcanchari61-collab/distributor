package routes

import (
	"go.laravel.com/routing"

	"app/handlers/portal"
	"app/sesion"
)

// rutasPortal registra PortalController: el portal de clientes. Va con su propia sesión (sesion.Portal): el token
// del panel no sirve aquí y el del portal no sirve en el resto del API.
func rutasPortal(publico, _ *routing.Router) {
	publico.Get("/portal/enlace/{token}", portal.Enlace)
	publico.Post("/portal/activar", portal.Activar)
	publico.Post("/portal/restablecer", portal.Restablecer)
	publico.Post("/portal/login", portal.Login)
	publico.Post("/portal/olvide", portal.Olvide)

	cliente := publico.Middleware(sesion.Portal)
	cliente.Get("/portal/yo", portal.Yo)
	cliente.Put("/portal/perfil/usuario", portal.CambiarUsuario)
	cliente.Put("/portal/perfil/password", portal.CambiarPassword)
	cliente.Get("/portal/catalogo", portal.Catalogo)
	cliente.Get("/portal/cotizaciones", portal.Cotizaciones)
	cliente.Post("/portal/cotizaciones", portal.CrearCotizacion)
	cliente.Patch("/portal/cotizaciones/{id}/cancelar", portal.CancelarCotizacion).Where("id", routing.Number)
	cliente.Get("/portal/favoritos", portal.Favoritos)
	cliente.Put("/portal/favoritos/{presentacionId}", portal.MarcarFavorito).Where("presentacionId", routing.Number)
	cliente.Delete("/portal/favoritos/{presentacionId}", portal.QuitarFavorito).Where("presentacionId", routing.Number)
}
