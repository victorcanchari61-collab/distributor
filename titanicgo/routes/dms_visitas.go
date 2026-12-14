package routes

import (
	"go.laravel.com/routing"

	"app/handlers/visitas"
	"app/permisos"
)

// rutasDmsVisitas registra las rutas del módulo. publico va sin sesión; conSesion exige token.
func rutasDmsVisitas(publico, conSesion *routing.Router) {
	const sub = "dms.visitas"
	conSesion.Middleware(permisos.Exige(sub, permisos.Ver)).Get("/visita", visitas.Index)
	conSesion.Middleware(permisos.Exige(sub, permisos.Ver)).Get("/visita/resumen", visitas.Resumen)
	conSesion.Middleware(permisos.Exige(sub, permisos.Ver)).Get("/visita/rutas", visitas.Rutas)
	conSesion.Get("/visita/dias", visitas.Dias)
}
