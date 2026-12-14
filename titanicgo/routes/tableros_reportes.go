package routes

import (
	"go.laravel.com/routing"

	"app/handlers/tablerosreportes"
	"app/permisos"
)

// rutasTablerosReportes registra el reporte de cada dashboard (DashboardController) y su PDF (PdfController).
func rutasTablerosReportes(publico, conSesion *routing.Router) {
	for _, t := range []struct{ tablero, submodulo string }{
		{"ventas", "dashboard.ventas"}, {"rentabilidad", "dashboard.rentabilidad"}, {"cobranza", "dashboard.cobranza"},
		{"compras", "dashboard.compras"}, {"inventario", "dashboard.inventario"}, {"reparto", "dashboard.reparto"},
	} {
		conSesion.Middleware(permisos.Exige(t.submodulo, permisos.Ver)).
			Get("/dashboard/"+t.tablero+"/reporte", tablerosreportes.Show(t.tablero))
		conSesion.Middleware(permisos.Exige(t.submodulo, permisos.Exportar)).
			Get("/dashboard/"+t.tablero+"/reporte/pdf", tablerosreportes.Pdf(t.tablero))
	}
}
