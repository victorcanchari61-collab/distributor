package routes

import (
	"go.laravel.com/routing"

	"app/handlers/auditoria"
	"app/permisos"
)

// rutasConfigAuditoria registra AuditoriaController. publico va sin sesión; conSesion exige token.
func rutasConfigAuditoria(publico, conSesion *routing.Router) {
	const sub = "config.auditoria"
	ver := conSesion.Middleware(permisos.Exige(sub, permisos.Ver))
	ver.Get("/auditoria", auditoria.Index)
	ver.Get("/auditoria/resumen", auditoria.Resumen)
	ver.Get("/auditoria/entidades", auditoria.Entidades)
	ver.Get("/auditoria/{id}", auditoria.Show).Where("id", routing.Number)
	ver.Post("/auditoria/listar", auditoria.Listar)
	conSesion.Middleware(permisos.Exige(sub, permisos.Eliminar)).Post("/auditoria/eliminar", auditoria.Eliminar)
}
