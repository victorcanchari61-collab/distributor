package routes

import (
	"go.laravel.com/routing"

	"app/handlers/asistencia"
	"app/handlers/empleados"
	"app/handlers/feriados"
	"app/permisos"
)

// rutasRrhhPersonal registra los empleados, la asistencia, los feriados y sus PDF. publico va sin sesión;
// conSesion exige token.
func rutasRrhhPersonal(publico, conSesion *routing.Router) {
	const emp, asis = "rrhh.empleados", "rrhh.asistencia"

	conSesion.Middleware(permisos.Exige(emp, permisos.Ver)).Get("/empleado", empleados.Index)
	// La pantalla de usuarios elige aquí la ficha de la cuenta sin necesitar el módulo de empleados.
	conSesion.Middleware(permisos.Alguno("rrhh.empleados:ver", "config.usuarios:ver")).
		Get("/empleado/opciones", empleados.Opciones)
	conSesion.Middleware(permisos.Exige(emp, permisos.Exportar)).Get("/empleado/pdf", empleados.Pdf)
	conSesion.Middleware(permisos.Exige(emp, permisos.Ver)).
		Get("/empleado/{id}", empleados.Show).Where("id", routing.Number)
	conSesion.Middleware(permisos.Exige(emp, permisos.Crear)).Post("/empleado", empleados.Store)
	conSesion.Middleware(permisos.Exige(emp, permisos.Editar)).
		Put("/empleado/{id}", empleados.Update).Where("id", routing.Number)
	conSesion.Middleware(permisos.Exige(emp, permisos.Editar)).
		Patch("/empleado/{id}/activar", empleados.Activar).Where("id", routing.Number)
	conSesion.Middleware(permisos.Exige(emp, permisos.Editar)).
		Patch("/empleado/{id}/desactivar", empleados.Desactivar).Where("id", routing.Number)
	conSesion.Middleware(permisos.Exige(emp, permisos.Eliminar)).
		Delete("/empleado/{id}", empleados.Destroy).Where("id", routing.Number)

	conSesion.Middleware(permisos.Exige(asis, permisos.Ver)).Get("/asistencia", asistencia.Index)
	conSesion.Middleware(permisos.Exige(asis, permisos.Ver)).Get("/asistencia/empleados", asistencia.Empleados)
	conSesion.Middleware(permisos.Exige(asis, permisos.Ver)).Get("/asistencia/resumen", asistencia.Resumen)
	conSesion.Middleware(permisos.Exige(asis, permisos.Exportar)).Get("/asistencia/pdf", asistencia.Pdf)
	conSesion.Middleware(permisos.Exige(asis, permisos.Crear)).Post("/asistencia", asistencia.Store)
	conSesion.Middleware(permisos.Exige(asis, permisos.Crear)).Post("/asistencia/dia", asistencia.Dia)
	conSesion.Middleware(permisos.Exige(asis, permisos.Editar)).
		Put("/asistencia/{id}", asistencia.Update).Where("id", routing.Number)
	conSesion.Middleware(permisos.Exige(asis, permisos.Anular)).
		Patch("/asistencia/{id}/anular", asistencia.Anular).Where("id", routing.Number)

	// Los feriados se administran desde la pantalla de asistencia y con sus mismos permisos.
	conSesion.Middleware(permisos.Exige(asis, permisos.Ver)).Get("/feriado", feriados.Index)
	conSesion.Middleware(permisos.Exige(asis, permisos.Crear)).Post("/feriado", feriados.Store)
	conSesion.Middleware(permisos.Exige(asis, permisos.Editar)).
		Put("/feriado/{id}", feriados.Update).Where("id", routing.Number)
	conSesion.Middleware(permisos.Exige(asis, permisos.Eliminar)).
		Delete("/feriado/{id}", feriados.Destroy).Where("id", routing.Number)
}
