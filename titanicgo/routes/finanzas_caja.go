package routes

import (
	"go.laravel.com/routing"

	"app/handlers/cierrescaja"
	"app/handlers/gastosoperativos"
	"app/handlers/micaja"
	"app/permisos"
)

// rutasFinanzasCaja registra Mi Caja, los cierres de caja con sus cobros digitales y los ingresos y egresos
// operativos. publico va sin sesión; conSesion exige token.
func rutasFinanzasCaja(publico, conSesion *routing.Router) {
	// Mi Caja es "lo mío": verla y cerrarla no pide permiso de Finanzas; registrar ingreso o egreso sí.
	conSesion.Get("/micaja", micaja.Show)
	conSesion.Get("/micaja/movimientos", micaja.Movimientos)
	conSesion.Get("/micaja/digitales", micaja.Digitales)
	conSesion.Middleware(permisos.Exige("finanzas.caja", permisos.Ingreso)).Post("/micaja/ingreso", micaja.Ingreso)
	conSesion.Middleware(permisos.Exige("finanzas.caja", permisos.Egreso)).Post("/micaja/egreso", micaja.Egreso)
	conSesion.Post("/micaja/movimiento", micaja.Movimiento)
	conSesion.Get("/micaja/destinos", micaja.Destinos)
	conSesion.Post("/micaja/cerrar", micaja.Cerrar)

	const cierres = "finanzas.cierres"
	conSesion.Middleware(permisos.Exige(cierres, permisos.Ver)).Get("/cierrecaja", cierrescaja.Index)
	conSesion.Middleware(permisos.Exige(cierres, permisos.Ver)).
		Get("/cierrecaja/{id}/detalle", cierrescaja.Detalle).Where("id", routing.Number)
	conSesion.Middleware(permisos.Exige(cierres, permisos.Anular)).
		Patch("/cierrecaja/{id}/anular", cierrescaja.Anular).Where("id", routing.Number)
	conSesion.Middleware(permisos.Exige(cierres, permisos.Ver)).Get("/cierrecaja/cobrosdigitales", cierrescaja.CobrosDigitales)
	conSesion.Middleware(permisos.Exige(cierres, permisos.Confirmar)).
		Patch("/cierrecaja/cobrosdigitales/{pagoId}/verificar", cierrescaja.Verificar).Where("pagoId", routing.Number)
	conSesion.Middleware(permisos.Exige(cierres, permisos.Confirmar)).
		Patch("/cierrecaja/cobrosdigitales/{pagoId}/pendiente", cierrescaja.QuitarVerificacion).Where("pagoId", routing.Number)
	conSesion.Middleware(permisos.Exige(cierres, permisos.Confirmar)).
		Patch("/cierrecaja/cobrosdigitales/{pagoId}/rechazar", cierrescaja.Rechazar).Where("pagoId", routing.Number)

	const operativos = "finanzas.operativos"
	conSesion.Middleware(permisos.Exige(operativos, permisos.Ver)).Get("/gastooperativo/categorias", gastosoperativos.Categorias)
	conSesion.Get("/gastooperativo/categorias/opciones", gastosoperativos.CategoriasOpciones)
	conSesion.Middleware(permisos.Exige(operativos, permisos.Crear)).Post("/gastooperativo/categorias", gastosoperativos.CrearCategoria)
	conSesion.Middleware(permisos.Exige(operativos, permisos.Editar)).
		Put("/gastooperativo/categorias/{id}", gastosoperativos.EditarCategoria).Where("id", routing.Number)
	conSesion.Middleware(permisos.Exige(operativos, permisos.Eliminar)).
		Delete("/gastooperativo/categorias/{id}", gastosoperativos.EliminarCategoria).Where("id", routing.Number)
	conSesion.Middleware(permisos.Exige(operativos, permisos.Ver)).Get("/gastooperativo/recurrentes", gastosoperativos.Recurrentes)
	conSesion.Middleware(permisos.Exige(operativos, permisos.Crear)).Post("/gastooperativo/recurrentes", gastosoperativos.CrearRecurrente)
	conSesion.Middleware(permisos.Exige(operativos, permisos.Editar)).
		Put("/gastooperativo/recurrentes/{id}", gastosoperativos.EditarRecurrente).Where("id", routing.Number)
	conSesion.Middleware(permisos.Exige(operativos, permisos.Eliminar)).
		Delete("/gastooperativo/recurrentes/{id}", gastosoperativos.EliminarRecurrente).Where("id", routing.Number)
	conSesion.Middleware(permisos.Exige(operativos, permisos.Ver)).Get("/gastooperativo/pendientes", gastosoperativos.Pendientes)
	conSesion.Middleware(permisos.Exige(operativos, permisos.Ver)).Get("/gastooperativo", gastosoperativos.Index)
	// Pide Crear de Ingresos y egresos o, si no, Ingreso/Egreso de Movimientos según el tipo: lo decide el handler.
	conSesion.Post("/gastooperativo", gastosoperativos.Store)
	conSesion.Middleware(permisos.Alguno("finanzas.movimientos:anular", "finanzas.operativos:anular")).
		Patch("/gastooperativo/{id}/anular", gastosoperativos.Anular).Where("id", routing.Number)
}
