package routes

import (
	"go.laravel.com/routing"

	"app/handlers/estadoresultados"
	"app/handlers/financiamientos"
	"app/handlers/ganancias"
	"app/permisos"
)

// rutasFinanzasReportes registra préstamos recibidos, Mis ganancias y el estado de resultados.
func rutasFinanzasReportes(publico, conSesion *routing.Router) {
	const prestamos = "finanzas.financiamiento"
	conSesion.Middleware(permisos.Exige(prestamos, permisos.Ver)).Get("/financiamiento", financiamientos.Index)
	conSesion.Middleware(permisos.Exige(prestamos, permisos.Ver)).
		Get("/financiamiento/{id}", financiamientos.Show).Where("id", routing.Number)
	conSesion.Middleware(permisos.Exige(prestamos, permisos.Ver)).Get("/financiamiento/cuentas", financiamientos.Cuentas)
	conSesion.Middleware(permisos.Exige(prestamos, permisos.Crear)).Post("/financiamiento", financiamientos.Store)
	conSesion.Middleware(permisos.Exige(prestamos, permisos.Crear)).
		Post("/financiamiento/{id}/pagos", financiamientos.Pagar).Where("id", routing.Number)
	conSesion.Middleware(permisos.Exige(prestamos, permisos.Anular)).
		Patch("/financiamiento/{id}/pagos/{pagoId}/anular", financiamientos.AnularPago).
		Where("id", routing.Number).Where("pagoId", routing.Number)
	conSesion.Middleware(permisos.Exige(prestamos, permisos.Anular)).
		Patch("/financiamiento/{id}/anular", financiamientos.Anular).Where("id", routing.Number)

	conSesion.Middleware(permisos.Exige("finanzas.ganancias", permisos.Ver)).Post("/ganancia/listar", ganancias.Listar)
	conSesion.Middleware(permisos.Exige("finanzas.resultados", permisos.Ver)).Get("/estadoresultados", estadoresultados.Show)
}
