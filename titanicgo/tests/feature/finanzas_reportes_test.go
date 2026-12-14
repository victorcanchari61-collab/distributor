package feature_test

import (
	"strconv"
	"testing"
	"time"

	"go.laravel.com/db"

	"app/support/net"
	"app/tests"
)

type financiamientoPrueba struct {
	ID     int64       `json:"id"`
	Pagado net.Decimal `json:"pagado"`
	Saldo  net.Decimal `json:"saldo"`
	Estado string      `json:"estado"`
	Pagos  []struct {
		ID      int64 `json:"id"`
		Anulado bool  `json:"anulado"`
	} `json:"pagos"`
}

func TestFinanciamientoSePagaSeCancelaYSeAnula(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	admin := token(t, conUsuario(t, ctx, "Administrador"))
	banco := conCuenta(t, ctx, "Banco préstamo", "BANCO", "0", nil)
	caja := conCuenta(t, ctx, "Caja préstamo", "CAJA", "500", nil)

	client.WithToken(admin).PostJSON("/api/financiamiento", map[string]any{"acreedor": " ", "montoRecibido": 100,
		"totalADevolver": 50, "cuentaFinancieraId": 0}).
		AssertStatus(400).AssertJSONPath("message", "Error de validación").
		AssertJSONPath("errors.0", "Indica quién te prestó").
		AssertJSONPath("errors.1", "Lo que se devuelve no puede ser menos de lo que se recibió").
		AssertJSONPath("errors.2", "Elige a qué cuenta entró la plata")

	f := client.WithToken(admin).PostJSON("/api/financiamiento", map[string]any{"acreedor": "  Banco X ", "fecha": "2026-12-01",
		"montoRecibido": 1000, "totalADevolver": 1100, "cuentaFinancieraId": banco}).
		AssertOK().AssertJSONPath("acreedor", "Banco X").AssertJSONPath("fecha", "2026-12-01T00:00:00").
		JSON[financiamientoPrueba]()
	finanzasIgual(t, "saldo del préstamo", f.Saldo.String(), "1100.00")
	finanzasIgual(t, "saldo del banco", saldoDe(t, ctx, banco), "1000.00")
	ruta := "/api/financiamiento/" + strconv.FormatInt(f.ID, 10)

	client.WithToken(admin).PostJSON(ruta+"/pagos", map[string]any{"monto": 1200, "cuentaFinancieraId": banco}).
		AssertStatus(400).AssertJSONPath("message", "El pago (S/ 1,200.00) es más de lo que falta pagar (S/ 1,100.00)")
	client.WithToken(admin).PostJSON(ruta+"/pagos", map[string]any{"monto": 700, "cuentaFinancieraId": caja}).
		AssertStatus(400).AssertJSONPath("message", "Caja préstamo tiene S/ 500.00: no alcanza para pagar S/ 700.00")
	client.WithToken(admin).PostJSON(ruta+"/pagos", map[string]any{"monto": 600, "cuentaFinancieraId": banco}).
		AssertOK().AssertJSONPath("estado", "VIGENTE")
	pagado := client.WithToken(admin).PostJSON(ruta+"/pagos", map[string]any{"monto": 500, "cuentaFinancieraId": caja}).
		AssertOK().JSON[financiamientoPrueba]()
	finanzasIgual(t, "estado al terminar de pagar", pagado.Estado, "CANCELADO")
	finanzasIgual(t, "saldo del banco tras pagar", saldoDe(t, ctx, banco), "400.00")
	client.WithToken(admin).PostJSON(ruta+"/pagos", map[string]any{"monto": 1, "cuentaFinancieraId": banco}).
		AssertStatus(400).AssertJSONPath("message", "Este préstamo ya está pagado")
	client.WithToken(admin).PatchJSON(ruta+"/anular", nil).
		AssertStatus(400).AssertJSONPath("message", "Tiene pagos registrados: anúlalos primero")

	// Anular un pago devuelve la plata a su cuenta y el préstamo vuelve a deberse.
	for _, p := range pagado.Pagos {
		client.WithToken(admin).PatchJSON(ruta+"/pagos/"+strconv.FormatInt(p.ID, 10)+"/anular", nil).
			AssertOK().AssertJSONPath("estado", "VIGENTE")
	}
	client.WithToken(admin).PatchJSON(ruta+"/pagos/"+strconv.FormatInt(pagado.Pagos[0].ID, 10)+"/anular", nil).
		AssertStatus(400).AssertJSONPath("message", "Ese pago ya está anulado")
	finanzasIgual(t, "saldo de la caja", saldoDe(t, ctx, caja), "500.00")

	anulado := client.WithToken(admin).PatchJSON(ruta+"/anular", nil).AssertOK().JSON[financiamientoPrueba]()
	finanzasIgual(t, "estado anulado", anulado.Estado, "ANULADO")
	finanzasIgual(t, "saldo anulado", anulado.Saldo.String(), "0")
	finanzasIgual(t, "saldo del banco al anular", saldoDe(t, ctx, banco), "0.00")
	client.WithToken(admin).PatchJSON(ruta+"/anular", nil).
		AssertStatus(400).AssertJSONPath("message", "Este préstamo ya está anulado")

	reversas, err := db.SelectOne[int](ctx, "select count(*) from MovimientosCuenta where DocumentoOrigen = 'REVERSION'")
	if err != nil || reversas != 3 {
		t.Fatalf("reversas = %d, %v", reversas, err)
	}
}

type gananciaPrueba struct {
	Resumen struct {
		SoloPropio bool         `json:"soloPropio"`
		Ventas     int          `json:"ventas"`
		Importe    net.Decimal  `json:"importe"`
		Costo      net.Decimal  `json:"costo"`
		Ganancia   net.Decimal  `json:"ganancia"`
		Margen     *net.Decimal `json:"margen"`
	} `json:"resumen"`
	Items []struct {
		Notas []string `json:"notas"`
	} `json:"items"`
}

func TestGananciaYEstadoDeResultadosCuentanLoVendidoConSuCosto(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	admin := token(t, conUsuario(t, ctx, "Administrador"))
	nota, _, _, _ := conVentaConStock(t, ctx, "G")

	hoy := time.Now().UTC().Add(-5 * time.Hour)
	desde, hasta := hoy.AddDate(0, 0, -5).Format("2006-01-02"), hoy.Format("2006-01-02")
	rango := map[string]any{"filtros": []map[string]any{{"columna": "fecha", "valor": desde, "valorHasta": hasta}}}

	// 2 sacos a 15 (sin IGV) que costaron 10 kilos a 2.
	g := client.WithToken(admin).PostJSON("/api/ganancia/listar", rango).AssertOK().JSON[gananciaPrueba]()
	finanzasIgual(t, "importe", g.Resumen.Importe.String(), "30.00")
	finanzasIgual(t, "costo", g.Resumen.Costo.String(), "20.00")
	finanzasIgual(t, "ganancia", g.Resumen.Ganancia.String(), "10.00")
	finanzasIgual(t, "margen", g.Resumen.Margen.String(), "33.3")
	if len(g.Items) != 1 || len(g.Items[0].Notas) != 1 || g.Items[0].Notas[0] != nota.Numero {
		t.Fatalf("items = %+v", g.Items)
	}

	// Quien solo ve lo suyo no ve ventas ajenas.
	vendedor := conUsuario(t, ctx, "Vendedor", [2]string{"finanzas.ganancias", "ver"})
	if _, err := db.Exec(ctx, "insert into RolAlcances (RolId, Submodulo, Alcance) values (?, 'finanzas.ganancias', 'propios')",
		vendedor.RolId); err != nil {
		t.Fatal(err)
	}
	propio := client.WithToken(token(t, vendedor)).PostJSON("/api/ganancia/listar", rango).AssertOK().JSON[gananciaPrueba]()
	if !propio.Resumen.SoloPropio || propio.Resumen.Ventas != 0 {
		t.Fatalf("resumen propio = %+v", propio.Resumen)
	}

	client.WithToken(admin).GetJSON("/api/estadoresultados?desde="+desde+"&hasta="+hasta).AssertOK().
		AssertJSONPath("ventas", 1).AssertJSONPath("igv", 0)
	estado := client.WithToken(admin).GetJSON("/api/estadoresultados?desde=" + desde + "&hasta=" + hasta).JSON[struct {
		VentasBrutas  net.Decimal `json:"ventasBrutas"`
		CostoVentas   net.Decimal `json:"costoVentas"`
		UtilidadBruta net.Decimal `json:"utilidadBruta"`
	}]()
	finanzasIgual(t, "ventas brutas", estado.VentasBrutas.String(), "30.00")
	finanzasIgual(t, "costo de ventas", estado.CostoVentas.String(), "20.00")
	finanzasIgual(t, "utilidad bruta", estado.UtilidadBruta.String(), "10.00")

	client.WithToken(admin).GetJSON("/api/estadoresultados?desde="+hasta+"&hasta="+desde).
		AssertStatus(400).AssertJSONPath("message", `El "desde" no puede ser después del "hasta".`)
	client.WithToken(admin).GetJSON("/api/estadoresultados?desde=2024-01-01&hasta="+hasta).
		AssertStatus(400).AssertJSONPath("message", "Elige un rango de hasta 366 días.")
}

func finanzasIgual(t *testing.T, que, obtenido, esperado string) {
	t.Helper()
	if obtenido != esperado {
		t.Fatalf("%s = %s, se esperaba %s", que, obtenido, esperado)
	}
}
