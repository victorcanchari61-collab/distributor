package routes

import (
	"go.laravel.com/routing"

	"app/handlers/tablerosmodulos"
	"app/permisos"
)

// rutasTablerosModulos registra los tableros de Maestros, DMS, CRM, RR. HH. y Configuración, y los análisis de
// productos sin ventas, productos con caída y zonas.
func rutasTablerosModulos(publico, conSesion *routing.Router) {
	ver := func(submodulo string) *routing.Router {
		return conSesion.Middleware(permisos.Exige(submodulo, permisos.Ver))
	}
	ver("dashboard.sinventas").Get("/dashboard/sin-ventas/analisis", tablerosmodulos.Analisis)
	ver("dashboard.sinventas").Get("/dashboard/sin-ventas", tablerosmodulos.SinVentas)
	ver("dashboard.zonas").Get("/dashboard/zonas", tablerosmodulos.Zonas)
	ver("dashboard.maestros").Get("/dashboard/maestros", tablerosmodulos.Maestros)
	ver("dashboard.visitas").Get("/dashboard/visitas", tablerosmodulos.Visitas)
	ver("dashboard.crm").Get("/dashboard/crm", tablerosmodulos.Crm)
	ver("dashboard.rrhh").Get("/dashboard/rrhh", tablerosmodulos.Rrhh)
	ver("dashboard.config").Get("/dashboard/config", tablerosmodulos.Config)
}
