// Package tablerosreportes son los reportes de los dashboards: GET /dashboard/{tablero}/reporte en JSON y su
// PDF, con las fechas, la vista, la búsqueda y los filtros "f.clave" de la pantalla.
package tablerosreportes

import (
	"go.laravel.com/web"

	"app/handlers/pdf"
	"app/servicios"
)

// Show es el reporte del tablero.
func Show(tablero string) web.Handler {
	return func(r *web.Request) *web.Response {
		reporte, err := servicios.GenerarReporte(r, tablero, servicios.ReporteDatosDe(r.URL.Query()))
		if err != nil {
			return web.Fail(err)
		}
		return web.JSON(reporte)
	}
}

// Pdf es el mismo reporte en papel.
func Pdf(tablero string) web.Handler {
	return func(r *web.Request) *web.Response {
		archivo, err := servicios.PdfReporteTablero(r, tablero, servicios.ReporteDatosDe(r.URL.Query()))
		if err != nil {
			return web.Fail(err)
		}
		return pdf.Archivo(archivo)
	}
}
