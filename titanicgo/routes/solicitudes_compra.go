package routes

import (
	"go.laravel.com/routing"

	"app/handlers/solicitudescompra"
	"app/permisos"
)

// rutasSolicitudesCompra registra SolicitudCompraController. publico va sin sesión; conSesion exige token.
func rutasSolicitudesCompra(publico, conSesion *routing.Router) {
	const sub = "compras.solicitudes"
	conSesion.Middleware(permisos.Exige(sub, permisos.Ver)).Get("/solicitudcompra", solicitudescompra.Index)
	conSesion.Middleware(permisos.Exige(sub, permisos.Ver)).Get("/solicitudcompra/{id}", solicitudescompra.Show).Where("id", routing.Number)
	conSesion.Middleware(permisos.Exige(sub, permisos.Crear)).Get("/solicitudcompra/sugerencias", solicitudescompra.Sugerencias)
	conSesion.Middleware(permisos.Exige(sub, permisos.Crear)).Post("/solicitudcompra", solicitudescompra.Store)
	conSesion.Middleware(permisos.Exige(sub, permisos.Editar)).Put("/solicitudcompra/{id}", solicitudescompra.Update).Where("id", routing.Number)
	conSesion.Middleware(permisos.Exige(sub, permisos.Crear)).Post("/solicitudcompra/{id}/enviar", solicitudescompra.Enviar).Where("id", routing.Number)
	conSesion.Middleware(permisos.Exige(sub, permisos.Anular)).Delete("/solicitudcompra/{id}", solicitudescompra.Destroy).Where("id", routing.Number)
	conSesion.Middleware(permisos.Exige(sub, permisos.Confirmar)).Post("/solicitudcompra/{id}/rechazar", solicitudescompra.Rechazar).Where("id", routing.Number)
}
