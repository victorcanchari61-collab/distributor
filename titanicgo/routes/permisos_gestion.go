package routes

import (
	"go.laravel.com/routing"

	"app/handlers/permiso"
	"app/permisos"
)

// rutasPermisosGestion es el resto de PermisoController: lo que configura la pantalla de Accesos y la bandeja
// de solicitudes. Pedir permiso y ver lo que uno pidió solo exige sesión.
func rutasPermisosGestion(publico, conSesion *routing.Router) {
	const sub = "config.accesos"
	ver := conSesion.Middleware(permisos.Exige(sub, permisos.Ver))
	editar := conSesion.Middleware(permisos.Exige(sub, permisos.Editar))

	ver.Get("/permiso/alcances/rol/{rolId}", permiso.AlcancesDeRol).Where("rolId", routing.Number)
	editar.Put("/permiso/alcances/rol/{rolId}", permiso.GuardarAlcancesRol).Where("rolId", routing.Number)
	ver.Get("/permiso/alcances/usuario/{usuarioId}", permiso.AlcancesDeUsuario).Where("usuarioId", routing.Number)
	editar.Put("/permiso/alcances/usuario/{usuarioId}", permiso.GuardarAlcancesUsuario).Where("usuarioId", routing.Number)
	ver.Get("/permiso/horarios/rol/{rolId}", permiso.HorariosDeRol).Where("rolId", routing.Number)
	editar.Put("/permiso/horarios/rol/{rolId}", permiso.GuardarHorariosRol).Where("rolId", routing.Number)

	ver.Get("/permiso/usuario/{usuarioId}", permiso.DeUsuario).Where("usuarioId", routing.Number)
	editar.Post("/permiso/conceder", permiso.Conceder)
	editar.Patch("/permiso/{id}/revocar", permiso.Revocar).Where("id", routing.Number)

	conSesion.Post("/permiso/solicitar", permiso.Solicitar)
	conSesion.Get("/permiso/solicitudes/mias", permiso.MisSolicitudes)
	ver.Get("/permiso/solicitudes", permiso.Solicitudes)
	editar.Post("/permiso/solicitudes/{id}/aprobar", permiso.Aprobar).Where("id", routing.Number)
	editar.Post("/permiso/solicitudes/{id}/rechazar", permiso.Rechazar).Where("id", routing.Number)
}
