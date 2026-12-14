package routes

import (
	"go.laravel.com/routing"

	"app/handlers/motivosnovedad"
	"app/handlers/novedades"
	"app/handlers/resultadosrevision"
	"app/permisos"
)

// rutasTmsNovedades registra MotivoNovedadController, ResultadoRevisionController, NovedadController y el PDF de
// las novedades. publico va sin sesión; conSesion exige token.
func rutasTmsNovedades(publico, conSesion *routing.Router) {
	const motivos, nov = "tms.motivos", "tms.novedades"

	conSesion.Middleware(permisos.Exige(motivos, permisos.Ver)).Get("/motivonovedad", motivosnovedad.Index)
	// También quien ve Notas de venta: la pantalla los carga al abrirse, para los recojos.
	conSesion.Middleware(permisos.Alguno("fact.pedidos:confirmar", "fact.notaventa:ver", "tms.motivos:ver", "tms.novedades:ver")).
		Get("/motivonovedad/opciones", motivosnovedad.Opciones)
	conSesion.Middleware(permisos.Exige(motivos, permisos.Crear)).Post("/motivonovedad", motivosnovedad.Store)
	conSesion.Middleware(permisos.Exige(motivos, permisos.Editar)).
		Put("/motivonovedad/{id}", motivosnovedad.Update).Where("id", routing.Number)

	conSesion.Middleware(permisos.Exige(motivos, permisos.Ver)).Get("/resultadorevision", resultadosrevision.Index)
	conSesion.Middleware(permisos.Alguno("tms.novedades:confirmar", "tms.motivos:ver")).
		Get("/resultadorevision/opciones", resultadosrevision.Opciones)
	conSesion.Middleware(permisos.Exige(motivos, permisos.Crear)).Post("/resultadorevision", resultadosrevision.Store)
	conSesion.Middleware(permisos.Exige(motivos, permisos.Editar)).
		Put("/resultadorevision/{id}", resultadosrevision.Update).Where("id", routing.Number)

	conSesion.Middleware(permisos.Exige(nov, permisos.Ver)).Post("/novedad/listar", novedades.Index)
	conSesion.Middleware(permisos.Exige(nov, permisos.Ver)).Get("/novedad/resumen", novedades.Resumen)
	conSesion.Middleware(permisos.Exige(nov, permisos.Ver)).Get("/novedad/opciones", novedades.Opciones)
	conSesion.Middleware(permisos.Exige(nov, permisos.Exportar)).Get("/novedad/pdf", novedades.Pdf)
	conSesion.Middleware(permisos.Exige(nov, permisos.Confirmar)).
		Patch("/novedad/{id}/verificar", novedades.Verificar).Where("id", routing.Number)
	conSesion.Middleware(permisos.Exige(nov, permisos.Confirmar)).
		Patch("/novedad/{id}/reabrir", novedades.Reabrir).Where("id", routing.Number)
}
