package routes

import (
	"go.laravel.com/routing"

	"app/handlers/planillas"
	"app/permisos"
)

// rutasRrhhPlanilla registra la planilla semanal y sus papeles (boletas y la hoja para firmar).
func rutasRrhhPlanilla(publico, conSesion *routing.Router) {
	const planilla = "rrhh.planilla"
	conSesion.Middleware(permisos.Exige(planilla, permisos.Ver)).Get("/planilla/semana", planillas.Semana)
	conSesion.Middleware(permisos.Exige(planilla, permisos.Ver)).Get("/planilla", planillas.Index)
	conSesion.Middleware(permisos.Exige(planilla, permisos.Ver)).Get("/planilla/cuentas", planillas.Cuentas)
	conSesion.Middleware(permisos.Exige(planilla, permisos.Crear)).Post("/planilla/generar", planillas.Generar)
	conSesion.Middleware(permisos.Exige(planilla, permisos.Editar)).
		Put("/planilla/detalle/{detalleId}", planillas.Ajustar).Where("detalleId", routing.Number)
	conSesion.Middleware(permisos.Exige(planilla, permisos.Crear)).
		Post("/planilla/{id}/pagar", planillas.Pagar).Where("id", routing.Number)
	conSesion.Middleware(permisos.Exige(planilla, permisos.Anular)).
		Patch("/planilla/{id}/anular", planillas.Anular).Where("id", routing.Number)
	conSesion.Middleware(permisos.Exige(planilla, permisos.Exportar)).
		Get("/planilla/{id}/pdf", planillas.Boletas).Where("id", routing.Number)
	conSesion.Middleware(permisos.Exige(planilla, permisos.Exportar)).
		Get("/planilla/{id}/pdf/planilla", planillas.Hoja).Where("id", routing.Number)
}
