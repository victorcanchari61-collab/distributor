package routes

import (
	"go.laravel.com/routing"

	"app/handlers/adelantos"
	"app/permisos"
)

// rutasRrhhAdelantos registra AdelantoController y el PDF de los adelantos. publico va sin sesión; conSesion
// exige token.
func rutasRrhhAdelantos(publico, conSesion *routing.Router) {
	const sub = "rrhh.adelantos"
	conSesion.Middleware(permisos.Exige(sub, permisos.Ver)).Get("/adelanto", adelantos.Index)
	conSesion.Middleware(permisos.Exige(sub, permisos.Ver)).Get("/adelanto/resumen", adelantos.Resumen)
	conSesion.Middleware(permisos.Exige(sub, permisos.Ver)).Get("/adelanto/empleados", adelantos.Empleados)
	conSesion.Middleware(permisos.Exige(sub, permisos.Ver)).Get("/adelanto/cuentas", adelantos.Cuentas)
	conSesion.Middleware(permisos.Exige(sub, permisos.Exportar)).Get("/adelanto/pdf", adelantos.Pdf)
	conSesion.Middleware(permisos.Exige(sub, permisos.Ver)).
		Get("/adelanto/{id}", adelantos.Show).Where("id", routing.Number)
	conSesion.Middleware(permisos.Exige(sub, permisos.Crear)).Post("/adelanto", adelantos.Store)
	conSesion.Middleware(permisos.Exige(sub, permisos.Editar)).
		Put("/adelanto/{id}/plan", adelantos.Plan).Where("id", routing.Number)
	conSesion.Middleware(permisos.Exige(sub, permisos.Anular)).
		Patch("/adelanto/{id}/anular", adelantos.Anular).Where("id", routing.Number)
}
