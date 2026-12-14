package feature_test

import (
	"testing"

	"go.laravel.com/db"

	"app/support/net"
	"app/tests"
)

type tableroVentasPrueba struct {
	SoloPropio bool `json:"soloPropio"`
	Actual     struct {
		Importe  net.Decimal `json:"importe"`
		Notas    int         `json:"notas"`
		Clientes int         `json:"clientes"`
		Ticket   net.Decimal `json:"ticket"`
	} `json:"actual"`
	Serie []struct {
		Fecha string `json:"fecha"`
	} `json:"serie"`
	PorFormaPago []struct {
		Nombre string      `json:"nombre"`
		Valor  net.Decimal `json:"valor"`
	} `json:"porFormaPago"`
	ClientesAl80 int `json:"clientesAl80"`
	Mes          struct {
		SerieProyeccion []*net.Decimal `json:"serieProyeccion"`
	} `json:"mes"`
}

func TestTableroDeVentasCuentaLoVendidoYRespetaElAlcance(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	admin := token(t, conUsuario(t, ctx, "Administrador"))
	nota, _, _, _ := conVentaConStock(t, ctx, "T")

	// 2 sacos a 15: la nota vale 30, de un cliente, al contado.
	v := client.WithToken(admin).GetJSON("/api/dashboard/ventas").AssertOK().JSON[tableroVentasPrueba]()
	finanzasIgual(t, "importe", v.Actual.Importe.String(), "30.00")
	finanzasIgual(t, "ticket", v.Actual.Ticket.String(), "30.00")
	if v.SoloPropio || v.Actual.Notas != 1 || v.Actual.Clientes != 1 || v.ClientesAl80 != 1 || len(v.Serie) != 30 {
		t.Fatalf("tablero = %+v", v)
	}
	if len(v.PorFormaPago) != 1 || v.PorFormaPago[0].Nombre != "Contado" {
		t.Fatalf("por forma de pago = %+v", v.PorFormaPago)
	}

	// Con zona, la fecha se lee en UTC y vuelve con "Z", como en .NET.
	z := client.WithToken(admin).GetJSON("/api/dashboard/ventas?desde=2026-12-01T05:00:00Z&hasta=2026-12-03").
		AssertOK().AssertJSONPath("desde", "2026-12-01T00:00:00Z").AssertJSONPath("hasta", "2026-12-03T00:00:00").
		JSON[tableroVentasPrueba]()
	if len(z.Serie) != 3 || z.Serie[2].Fecha != "2026-12-03T00:00:00Z" {
		t.Fatalf("serie con zona = %+v", z.Serie)
	}

	client.WithToken(admin).GetJSON("/api/dashboard/ventas?desde=2026-12-10&hasta=2026-12-01").
		AssertStatus(400).AssertJSONPath("message", "El \"desde\" no puede ser después del \"hasta\".")
	// De 366 días de diferencia en adelante ya es mucho (de un 12 al 13 del año siguiente son 366).
	client.WithToken(admin).GetJSON("/api/dashboard/ventas?desde=2025-12-12&hasta=2026-12-13").
		AssertStatus(400).AssertJSONPath("message", "Elige un rango de hasta 366 días.")
	client.WithToken(admin).GetJSON("/api/dashboard/ventas?desde=2025-12-13&hasta=2026-12-13").AssertOK()
	client.WithToken(admin).GetJSON("/api/dashboard/ventas?desde=abc").AssertStatus(400)

	// Quien solo ve lo suyo no ve la venta de otro.
	vendedor := conUsuario(t, ctx, "Vendedor", [2]string{"dashboard.ventas", "ver"})
	if _, err := db.Exec(ctx, "insert into RolAlcances (RolId, Submodulo, Alcance) values (?, 'fact.notaventa', 'propios')",
		vendedor.RolId); err != nil {
		t.Fatal(err)
	}
	propio := client.WithToken(token(t, vendedor)).GetJSON("/api/dashboard/ventas").AssertOK().JSON[tableroVentasPrueba]()
	if !propio.SoloPropio || propio.Actual.Notas != 0 || propio.Actual.Importe.String() != "0" {
		t.Fatalf("tablero propio = %+v", propio.Actual)
	}
	client.WithToken(token(t, vendedor)).GetJSON("/api/dashboard/cobranza").
		AssertStatus(403).AssertJSONPath("submodulo", "dashboard.cobranza").AssertJSONPath("accion", "ver")

	// Con "mis clientes" sí ve la venta del cliente de su ruta, aunque la haya hecho otro.
	deRuta := conUsuario(t, ctx, "Preventa", [2]string{"dashboard.ventas", "ver"})
	pasos := []struct {
		sql  string
		args []any
	}{
		{"insert into RolAlcances (RolId, Submodulo, Alcance) values (?, 'fact.notaventa', 'misclientes')", []any{deRuta.RolId}},
		{"insert into Rutas (Nombre, Activo, FechaCreacion) values ('Ruta T', 1, utc_timestamp(6))", nil},
		{"update Clientes set RutaId = last_insert_id() where Id = ?", []any{nota.ClienteId}},
		{"insert into UsuarioRutas (UsuarioId, RutaId) values (?, (select RutaId from Clientes where Id = ?))", []any{deRuta.ID, nota.ClienteId}},
	}
	for _, p := range pasos {
		if _, err := db.Exec(ctx, p.sql, p.args...); err != nil {
			t.Fatal(err)
		}
	}
	suyos := client.WithToken(token(t, deRuta)).GetJSON("/api/dashboard/ventas").AssertOK().JSON[tableroVentasPrueba]()
	if !suyos.SoloPropio || suyos.Actual.Notas != 1 {
		t.Fatalf("tablero de sus clientes = %+v", suyos.Actual)
	}
}

func TestTablerosDeGananciasCobranzaEInventario(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	admin := token(t, conUsuario(t, ctx, "Administrador"))
	nota, _, _, _ := conVentaConStock(t, ctx, "U")

	// Los 2 sacos (10 kilos) costaron 20: ganan 10 sobre 30.
	g := client.WithToken(admin).GetJSON("/api/dashboard/ganancias").AssertOK().JSON[struct {
		Importe        net.Decimal  `json:"importe"`
		Costo          net.Decimal  `json:"costo"`
		Ganancia       net.Decimal  `json:"ganancia"`
		Margen         *net.Decimal `json:"margen"`
		LineasSinCosto int          `json:"lineasSinCosto"`
		Productos      []struct {
			Importe net.Decimal `json:"importe"`
		} `json:"productos"`
	}]()
	finanzasIgual(t, "importe", g.Importe.String(), "30.00")
	finanzasIgual(t, "costo", g.Costo.String(), "20.00")
	finanzasIgual(t, "ganancia", g.Ganancia.String(), "10.00")
	finanzasIgual(t, "margen", g.Margen.String(), "33.3")
	if g.LineasSinCosto != 0 || len(g.Productos) != 1 {
		t.Fatalf("ganancias = %+v", g)
	}

	// Al crédito y sin pagos, los 30 se deben desde ayer.
	if _, err := db.Exec(ctx, "update NotasVenta set FormaPago = 'CREDITO' where Id = ?", nota.ID); err != nil {
		t.Fatal(err)
	}
	c := client.WithToken(admin).GetJSON("/api/dashboard/cobranza").AssertOK().JSON[struct {
		TotalPorCobrar  net.Decimal `json:"totalPorCobrar"`
		Cuentas         int         `json:"cuentas"`
		CreditoOtorgado net.Decimal `json:"creditoOtorgado"`
		Antiguedad      []struct {
			Valor    net.Decimal `json:"valor"`
			Cantidad int         `json:"cantidad"`
		} `json:"antiguedad"`
		Deudores []struct {
			Saldo net.Decimal `json:"saldo"`
			Dias  int         `json:"dias"`
		} `json:"deudores"`
		Evolucion []struct {
			Saldo net.Decimal `json:"saldo"`
		} `json:"evolucion"`
	}]()
	finanzasIgual(t, "por cobrar", c.TotalPorCobrar.String(), "30.00")
	finanzasIgual(t, "crédito otorgado", c.CreditoOtorgado.String(), "30.00")
	finanzasIgual(t, "primer tramo", c.Antiguedad[0].Valor.String(), "30.00")
	finanzasIgual(t, "saldo al cierre", c.Evolucion[len(c.Evolucion)-1].Saldo.String(), "30.00")
	if c.Cuentas != 1 || len(c.Antiguedad) != 5 || len(c.Deudores) != 1 || c.Deudores[0].Dias > 1 {
		t.Fatalf("cobranza = %+v", c)
	}

	// Quedan 10 kilos a 2 y se venden 10 kilos en 30 días: alcanzan 30 días.
	i := client.WithToken(admin).GetJSON("/api/dashboard/inventario").AssertOK().JSON[struct {
		ValorTotal net.Decimal `json:"valorTotal"`
		Productos  int         `json:"productos"`
		Cobertura  []struct {
			Stock net.Decimal `json:"stock"`
			Dias  net.Decimal `json:"dias"`
		} `json:"cobertura"`
		Salud []struct {
			Nombre string `json:"nombre"`
		} `json:"salud"`
	}]()
	finanzasIgual(t, "valor del stock", i.ValorTotal.String(), "20.00")
	if i.Productos != 1 || len(i.Cobertura) != 1 || i.Cobertura[0].Dias.String() != "30.0" || i.Salud[0].Nombre != "Sano" {
		t.Fatalf("inventario = %+v", i)
	}
}

func TestTableroDeRepartoMuestraNovedadesSoloAQuienPuedeVerlas(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	admin := token(t, conUsuario(t, ctx, "Administrador"))
	repartidor := token(t, conUsuario(t, ctx, "Repartidor", [2]string{"dashboard.reparto", "ver"}))

	client.WithToken(admin).GetJSON("/api/dashboard/reparto").AssertOK().
		AssertJSONCount("novedadesPorMotivo", 0).AssertJSONCount("embudo", 4).AssertJSONPath("entregaCompleta", nil)
	client.WithToken(repartidor).GetJSON("/api/dashboard/reparto").AssertOK().
		AssertJSONPath("novedadesPorMotivo", nil).AssertJSONCount("serie", 30)
	client.WithToken(repartidor).GetJSON("/api/dashboard/ventas").AssertStatus(403)
}
