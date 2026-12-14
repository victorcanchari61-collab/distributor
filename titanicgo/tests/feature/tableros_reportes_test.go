package feature_test

import (
	"testing"

	"app/support/zona"
	"app/tests"
)

func TestReportesDeTablerosRespondenConSuVistaYSuPdf(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	conEmpresaActiva(t, ctx)
	admin := token(t, conUsuario(t, ctx, "Administrador"))
	conVentaConStock(t, ctx, "R")
	hoy := zona.Hoy().Format("2006-01-02")
	desde := zona.Hoy().AddDate(0, 0, -5).Format("2006-01-02")
	rango := "?desde=" + desde + "&hasta=" + hoy

	client.WithToken(admin).Get("/api/dashboard/ventas/reporte"+rango+"&vista=producto").
		AssertOK().AssertJSONPath("tablero", "ventas").AssertJSONPath("vista", "producto").
		AssertJSONPath("conFechas", true).AssertJSONPath("filas.0.cantidad", float64(10)).
		AssertJSONPath("filas.0.ventas", float64(1))
	client.WithToken(admin).Get("/api/dashboard/ventas/reporte"+rango+"&vista=nota&buscar=nadaquecoincida").
		AssertOK().AssertJSONPath("filtrado", "búsqueda «nadaquecoincida»")
	client.WithToken(admin).Get("/api/dashboard/inventario/reporte?vista=xx").
		AssertOK().AssertJSONPath("vista", "producto").AssertJSONPath("conFechas", false)
	for _, t2 := range []string{"rentabilidad", "cobranza", "compras", "reparto"} {
		client.WithToken(admin).Get("/api/dashboard/"+t2+"/reporte"+rango).AssertOK().AssertJSONPath("tablero", t2)
	}

	client.WithToken(admin).Get("/api/dashboard/ventas/reporte?desde="+hoy+"&hasta="+desde).
		AssertStatus(400).AssertJSONPath("message", "El \"desde\" no puede ser después del \"hasta\".")
	client.WithToken(admin).Get("/api/dashboard/compras/reporte?desde=2020-01-01&hasta="+hoy).
		AssertStatus(400).AssertJSONPath("message", "Elige un rango de hasta 366 días.")

	r := client.WithToken(admin).Get("/api/dashboard/ventas/reporte/pdf" + rango)
	assertPdf(t, r.Status, r.Header, r.Body, "ventas-producto-"+desde+"-al-"+hoy+".pdf",
		"REPORTE", "VENTAS", "PRODUCTO", "SIN FILTROS", "TOTAL", "Página 1 de 1")
	r = client.WithToken(admin).Get("/api/dashboard/inventario/reporte/pdf?vista=lotes")
	assertPdf(t, r.Status, r.Header, r.Body, "inventario-lotes-"+hoy+".pdf", "INVENTARIO", "LOTES Y VENCIMIENTOS")

	// Ver el reporte no alcanza para exportarlo.
	lector := token(t, conUsuario(t, ctx, "Lector", [2]string{"dashboard.ventas", "ver"}))
	client.WithToken(lector).Get("/api/dashboard/ventas/reporte").AssertOK()
	client.WithToken(lector).Get("/api/dashboard/ventas/reporte/pdf").AssertStatus(403).
		AssertJSONPath("submodulo", "dashboard.ventas").AssertJSONPath("accion", "exportar")
	client.WithToken(lector).Get("/api/dashboard/compras/reporte").AssertStatus(403)
}
