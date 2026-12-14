package feature_test

import (
	"testing"
	"time"

	"go.laravel.com/db"

	"app/support/net"
	"app/support/zona"
	"app/tests"
)

type zonasCaidaPrueba struct {
	Agrupar string `json:"agrupar"`
	Items   []struct {
		ZonaID       *int64      `json:"zonaId"`
		Nombre       string      `json:"nombre"`
		Clientes     int         `json:"clientes"`
		ConVentas    int         `json:"conVentas"`
		Criticos     int         `json:"criticos"`
		VentaPerdida net.Decimal `json:"ventaPerdida"`
		CaidaPct     net.Decimal `json:"caidaPct"`
	} `json:"items"`
}

type sinVentasPrueba struct {
	Resumen struct {
		ProductosActivos int `json:"productosActivos"`
		SinVentas        int `json:"sinVentas"`
		NuncaVendidos    int `json:"nuncaVendidos"`
	} `json:"resumen"`
	Items []struct {
		Codigo        string `json:"codigo"`
		DiasSinVender *int   `json:"diasSinVender"`
	} `json:"items"`
}

func TestTablerosDeModulosValidanElRangoYLosFiltros(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	admin := token(t, conUsuario(t, ctx, "Administrador"))
	conCategorizacion(t, ctx, "MENSUAL")

	for _, tablero := range []string{"maestros", "visitas", "crm", "rrhh", "config"} {
		ruta := "/api/dashboard/" + tablero
		client.WithToken(admin).GetJSON(ruta).AssertOK()
		client.WithToken(admin).GetJSON(ruta+"?desde=2026-12-10&hasta=2026-12-01").
			AssertStatus(400).AssertJSONPath("message", "El \"desde\" no puede ser después del \"hasta\".")
		client.WithToken(admin).GetJSON(ruta+"?desde=2025-01-01&hasta=2026-12-13").
			AssertStatus(400).AssertJSONPath("message", "Elige un rango de hasta 366 días.")
		client.WithToken(admin).GetJSON(ruta+"?desde=abc").
			AssertStatus(400).AssertJSONPath("errors.desde.0", "The value 'abc' is not valid.")
	}
	// Con zona, la fecha queda en UTC como la dejaba ASP.NET (y sale con "Z").
	client.WithToken(admin).GetJSON("/api/dashboard/config?desde=2026-12-01T03:00:00Z&hasta=2026-12-03").
		AssertOK().AssertJSONPath("desde", "2026-12-01T00:00:00Z").AssertJSONPath("hasta", "2026-12-03T00:00:00").
		AssertJSONPath("cambiosPorDia.2.fecha", "2026-12-03T00:00:00Z")

	client.WithToken(admin).GetJSON("/api/dashboard/zonas?agrupar=zona").
		AssertStatus(400).AssertJSONPath("message", "Agrupa por mercado o por ruta.")
	client.WithToken(admin).GetJSON("/api/dashboard/zonas?comparar=semana").
		AssertStatus(400).AssertJSONPath("message", "Compara contra el mes anterior (mes) o el año anterior (anio).")
	client.WithToken(admin).GetJSON("/api/dashboard/sin-ventas?dias=0").
		AssertStatus(400).AssertJSONPath("message", "Elige entre 1 y 365 días.")
	client.WithToken(admin).GetJSON("/api/dashboard/sin-ventas?dias=").
		AssertStatus(400).AssertJSONPath("errors.dias.0", "The value '' is invalid.")
	client.WithToken(admin).GetJSON("/api/dashboard/sin-ventas?stock=otro").
		AssertStatus(400).AssertJSONPath("message", "El filtro de stock es con o sin.")
	client.WithToken(admin).GetJSON("/api/dashboard/sin-ventas/analisis?medida=kg").
		AssertStatus(400).AssertJSONPath("message", "Mide en soles o en unidades.")
	client.WithToken(admin).GetJSON("/api/dashboard/sin-ventas/analisis?criterio=x").
		AssertStatus(400).AssertJSONPath("message", "El criterio es la variación de ventas o los días sin vender.")
	client.WithToken(admin).GetJSON("/api/dashboard/sin-ventas/analisis?incluirSinStock=si").
		AssertStatus(400).AssertJSONPath("errors.incluirSinStock.0", "The value 'si' is not valid.")
}

func TestTablerosDeModulosExigenSuPermisoYOcultanLoQueNoSeVe(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	vendedor := token(t, conUsuario(t, ctx, "Vendedor", [2]string{"dashboard.maestros", "ver"}))

	client.WithToken(vendedor).GetJSON("/api/dashboard/config").
		AssertStatus(403).AssertJSONPath("submodulo", "dashboard.config").AssertJSONPath("accion", "ver")
	client.WithToken(vendedor).GetJSON("/api/dashboard/sin-ventas").
		AssertStatus(403).AssertJSONPath("submodulo", "dashboard.sinventas")
	// Sin ver productos ni proveedores, esas partes del tablero van nulas.
	client.WithToken(vendedor).GetJSON("/api/dashboard/maestros").AssertOK().
		AssertJSONPath("productosActivos", nil).AssertJSONPath("productosPorCategoria", nil).
		AssertJSONPath("proveedoresActivos", nil)
	client.GetJSON("/api/dashboard/maestros").AssertStatus(401)
}

func TestZonasYSinVentasMidenLaCaidaDeCadaCliente(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	admin := token(t, conUsuario(t, ctx, "Administrador"))
	ruta := conRuta(t, ctx, "Ruta Norte")
	cliente := conCliente(t, ctx, "22222222", "Bodega Sol", true)
	conCliente(t, ctx, "33333333", "Bodega Luna", true)
	if _, err := db.Exec(ctx, "update Clientes set RutaId = ? where Id = ?", ruta.ID, cliente.ID); err != nil {
		t.Fatal(err)
	}
	// Una venta de 80 a mitad del mes pasado y nada en este: cayó todo.
	conVenta(t, ctx, cliente.ID, 80)

	hoy := zona.Hoy()
	inicio := time.Date(hoy.Year(), hoy.Month(), 1, 0, 0, 0, 0, time.UTC)
	rango := "?desde=" + inicio.Format("2006-01-02") + "&hasta=" + inicio.AddDate(0, 1, -1).Format("2006-01-02")

	z := client.WithToken(admin).GetJSON("/api/dashboard/zonas" + rango + "&agrupar=ruta").AssertOK().JSON[zonasCaidaPrueba]()
	if z.Agrupar != "ruta" || len(z.Items) != 2 {
		t.Fatalf("zonas: %+v", z)
	}
	norte := z.Items[0]
	if norte.Nombre != "Ruta Norte" || norte.Clientes != 1 || norte.ConVentas != 1 || norte.Criticos != 1 ||
		norte.VentaPerdida.String() != "80.00" || norte.CaidaPct.String() != "100" {
		t.Fatalf("la ruta que cayó va primero con su pérdida: %+v", norte)
	}
	if z.Items[1].Nombre != "Sin ruta" || z.Items[1].ZonaID != nil || z.Items[1].Clientes != 1 || z.Items[1].ConVentas != 0 {
		t.Fatalf("los clientes sin ruta van juntos: %+v", z.Items[1])
	}

	// Lo vendió hace más de una semana: en 7 días no se vendió; en 90, sí.
	semana := client.WithToken(admin).GetJSON("/api/dashboard/sin-ventas?dias=7").AssertOK().JSON[sinVentasPrueba]()
	if semana.Resumen.ProductosActivos != 1 || semana.Resumen.SinVentas != 1 || semana.Resumen.NuncaVendidos != 0 ||
		len(semana.Items) != 1 || semana.Items[0].Codigo != "P1" || semana.Items[0].DiasSinVender == nil {
		t.Fatalf("sin ventas en 7 días: %+v", semana)
	}
	trimestre := client.WithToken(admin).GetJSON("/api/dashboard/sin-ventas?dias=90").AssertOK().JSON[sinVentasPrueba]()
	if trimestre.Resumen.SinVentas != 0 || len(trimestre.Items) != 0 {
		t.Fatalf("en 90 días sí se vendió: %+v", trimestre)
	}

	client.WithToken(admin).GetJSON("/api/dashboard/maestros").AssertOK().
		AssertJSONPath("clientesActivos", float64(2)).AssertJSONPath("clientesSinRuta", float64(1)).
		AssertJSONPath("productosActivos", float64(1))
}
