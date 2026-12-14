package routes

import (
	"time"

	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/cotizaciones"
	"app/handlers/deudasanteriores"
	"app/handlers/devoluciones"
	"app/permisos"
)

// rutasVentasExtras registra CotizacionController, DevolucionController (devoluciones de clientes) y
// DeudaAnteriorController. publico va sin sesión; conSesion exige token.
func rutasVentasExtras(publico, conSesion *routing.Router) {
	verCotizaciones := permisos.Alguno("fact.cotizaciones:ver", "fact.pedidos:crear")
	conSesion.Middleware(verCotizaciones).Get("/cotizacion", cotizaciones.Index)
	conSesion.Middleware(verCotizaciones).Get("/cotizacion/{id}", cotizaciones.Show).Where("id", routing.Number)
	conSesion.Middleware(permisos.Exige("fact.cotizaciones", permisos.Anular)).
		Patch("/cotizacion/{id}/descartar", cotizaciones.Descartar).Where("id", routing.Number)

	const dev = "dms.devoluciones"
	conSesion.Middleware(permisos.Exige(dev, permisos.Ver)).Get("/devolucion", devoluciones.Index)
	conSesion.Middleware(permisos.Exige(dev, permisos.Ver)).Get("/devolucion/resumen", devoluciones.Resumen)
	conSesion.Middleware(permisos.Exige(dev, permisos.Ver)).Get("/devolucion/{id}", devoluciones.Show).Where("id", routing.Number)
	conSesion.Middleware(permisos.Exige(dev, permisos.Ver)).
		Get("/devolucion/devolvible/{notaVentaId}", devoluciones.Devolvible).Where("notaVentaId", routing.Number)
	conSesion.Middleware(permisos.Exige(dev, permisos.Confirmar)).
		Patch("/devolucion/{id}/aprobar", devoluciones.Aprobar).Where("id", routing.Number)
	conSesion.Middleware(permisos.Exige(dev, permisos.Confirmar)).
		Patch("/devolucion/{id}/rechazar", devoluciones.Rechazar).Where("id", routing.Number)

	const deudas = "finanzas.deudasanteriores"
	conSesion.Middleware(permisos.Exige(deudas, permisos.Ver)).Get("/deuda-anterior", deudasanteriores.Index)
	conSesion.Middleware(permisos.Exige(deudas, permisos.Ver)).Get("/deuda-anterior/resumen", deudasanteriores.Resumen)
	conSesion.Middleware(permisos.Exige(deudas, permisos.Ver)).
		Get("/deuda-anterior/{id}", deudasanteriores.Show).Where("id", routing.Number)
	conSesion.Middleware(permisos.Exige(deudas, permisos.Importar)).
		Post("/deuda-anterior/importar", deudasanteriores.Importar).
		// [RequestSizeLimit(20_000_000)] en .NET: un lote de 300 deudas con su detalle pasa de los 2 MB y de los
		// campos que se aceptan por defecto, y guardarlo puede tardar más que el tope normal (con un techo, para que
		// una petición no quede abierta para siempre).
		Limits(web.Limits{Body: 20_000_000, Fields: web.NoLimit}).Timeout(5 * time.Minute)
	conSesion.Middleware(permisos.Exige(deudas, permisos.Cobrar)).
		Post("/deuda-anterior/{id}/pagos", deudasanteriores.Pagar).Where("id", routing.Number)
	conSesion.Middleware(permisos.Exige(deudas, permisos.Anular)).
		Post("/deuda-anterior/pagos/{pagoId}/anular", deudasanteriores.AnularPago).Where("pagoId", routing.Number)
}
