package routes

import (
	"go.laravel.com/routing"

	"app/handlers/despachos"
	"app/permisos"
)

// rutasTmsDespachos registra DespachoController y los PDFs del despacho (los papeles del repartidor, el detalle por
// cliente y el reporte de carga), que en .NET estaban en PdfController.
func rutasTmsDespachos(publico, conSesion *routing.Router) {
	const sub = "tms.despachos"
	ver := conSesion.Middleware(permisos.Exige(sub, permisos.Ver))
	ver.Get("/despacho", despachos.Index)
	ver.Get("/despacho/lista", despachos.Lista)
	ver.Get("/despacho/resumen", despachos.Resumen)
	ver.Get("/despacho/disponibles", despachos.Disponibles)
	conSesion.Middleware(permisos.Exige(sub, permisos.Ver)).Get("/despacho/{id}", despachos.Show).Where("id", routing.Number)
	conSesion.Middleware(permisos.Exige(sub, permisos.Ver)).
		Get("/despacho/{id}/carga/opciones", despachos.OpcionesCarga).Where("id", routing.Number)
	conSesion.Middleware(permisos.Exige(sub, permisos.Crear)).Post("/despacho", despachos.Store)
	conSesion.Middleware(permisos.Exige(sub, permisos.Editar)).Put("/despacho/{id}", despachos.Update).Where("id", routing.Number)
	conSesion.Middleware(permisos.Exige(sub, permisos.Anular)).
		Patch("/despacho/{id}/anular", despachos.Anular).Where("id", routing.Number)

	exportar := func() *routing.Router { return conSesion.Middleware(permisos.Exige(sub, permisos.Exportar)) }
	exportar().Get("/despacho/{id}/pdf", despachos.Pdf).Where("id", routing.Number)
	exportar().Get("/despacho/{id}/pdf/clientes", despachos.PdfClientes).Where("id", routing.Number)
	exportar().Get("/despacho/{id}/pdf/carga", despachos.PdfCarga).Where("id", routing.Number)
}
