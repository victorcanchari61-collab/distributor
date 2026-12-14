package feature_test

import (
	"context"
	"strconv"
	"testing"
	"time"

	"go.laravel.com/db"

	"app/models"
	"app/servicios"
	"app/support/net"
	"app/support/zona"
	"app/tests"
)

type planillaPrueba struct {
	ID              int64    `json:"id"`
	Estado          string   `json:"estado"`
	FechasSinMarcar []string `json:"fechasSinMarcar"`
	Detalle         []struct {
		ID                     int64       `json:"id"`
		Empleado               string      `json:"empleado"`
		DiasNoPagados          int64       `json:"diasNoPagados"`
		DiasSinMarcar          int64       `json:"diasSinMarcar"`
		DescuentoInasistencias net.Decimal `json:"descuentoInasistencias"`
		ExtraFeriados          net.Decimal `json:"extraFeriados"`
		DescuentoFaltantes     net.Decimal `json:"descuentoFaltantes"`
		CostoLaboral           net.Decimal `json:"costoLaboral"`
		Neto                   net.Decimal `json:"neto"`
	} `json:"detalle"`
}

func conMotivoPlanilla(t *testing.T, ctx context.Context) {
	t.Helper()
	if _, err := db.Exec(ctx, `insert ignore into MotivosGasto (Id, Nombre, Tipo, Origen, Activo, EsSistema, FechaCreacion)
		values (6, 'Planilla', ?, ?, 1, 1, utc_timestamp())`, servicios.OperativoEgreso, servicios.OrigenOperativo); err != nil {
		t.Fatal(err)
	}
}

func conMarca(t *testing.T, ctx context.Context, empleado int64, dia time.Time, estado string) {
	t.Helper()
	crear(t, ctx, &models.Asistencia{EmpleadoId: empleado, Fecha: net.Fecha{Time: dia}, Estado: estado,
		FechaRegistro: net.Ahora()})
}

func TestPlanillaSeArmaSeAjustaSePagaYSeAnula(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	conMotivoPlanilla(t, ctx)
	conEmpresaActiva(t, ctx)
	usuario := conUsuario(t, ctx, "Administrador")
	admin := token(t, usuario)
	caja := conCuenta(t, ctx, "Caja planilla", servicios.CuentaNaturalezaCaja, "1000", nil)
	empleado := conEmpleado(t, ctx, "Luis", "Quispe", true)
	if _, err := db.Exec(ctx, "update Empleados set SueldoSemanal = 300, FechaIngreso = '2020-01-01' where Id = ?",
		empleado); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(ctx, "update Usuarios set EmpleadoId = ? where Id = ?", empleado, usuario.ID); err != nil {
		t.Fatal(err)
	}
	faltante := models.DescuentoFaltante{UsuarioId: usuario.ID, Monto: net.D("30"), MontoAplicado: net.D("0"),
		Estado: servicios.DescuentoPendiente}
	crear(t, ctx, &faltante)

	lunes := lunesDe(zona.Hoy()).AddDate(0, 0, -7)
	conMarca(t, ctx, empleado, lunes, "FALTA")
	conMarca(t, ctx, empleado, lunes.AddDate(0, 0, 1), "PRESENTE")
	crear(t, ctx, &models.Feriado{Fecha: net.Fecha{Time: lunes.AddDate(0, 0, 1)}, Nombre: "Feriado prueba",
		FechaCreacion: net.Ahora()})

	client.WithToken(admin).PostJSON("/api/planilla/generar", map[string]any{}).
		AssertStatus(400).AssertJSONPath("message", "Indica la semana")
	proxima := lunesDe(zona.Hoy()).AddDate(0, 0, 7)
	client.WithToken(admin).PostJSON("/api/planilla/generar", map[string]any{"semana": proxima.Format("2006-01-02")}).
		AssertStatus(400).AssertJSONPath("message", "Esa semana todavía no empieza: su planilla se arma desde el lunes "+
		proxima.Format("02/01"))

	p := client.WithToken(admin).PostJSON("/api/planilla/generar",
		map[string]any{"semana": lunes.AddDate(0, 0, 3).Format("2006-01-02")}).
		AssertOK().AssertJSONPath("estado", "BORRADOR").JSON[planillaPrueba]()
	if len(p.Detalle) != 1 || len(p.FechasSinMarcar) != 4 {
		t.Fatalf("detalle %d, días sin marcar %v", len(p.Detalle), p.FechasSinMarcar)
	}
	d := p.Detalle[0]
	finanzasIgual(t, "empleado", d.Empleado, "Luis Quispe")
	finanzasIgual(t, "inasistencias", d.DescuentoInasistencias.String(), "50.00")
	finanzasIgual(t, "feriado trabajado", d.ExtraFeriados.String(), "50.00")
	finanzasIgual(t, "faltantes", d.DescuentoFaltantes.String(), "30.00")
	finanzasIgual(t, "costo", d.CostoLaboral.String(), "300.00")
	finanzasIgual(t, "neto", d.Neto.String(), "270.00")
	if d.DiasNoPagados != 1 || d.DiasSinMarcar != 4 {
		t.Fatalf("no pagados %d, sin marcar %d", d.DiasNoPagados, d.DiasSinMarcar)
	}
	ruta := "/api/planilla/" + strconv.FormatInt(p.ID, 10)
	client.WithToken(admin).Get("/api/planilla/semana?fecha="+lunes.Format("2006-01-02")).
		AssertOK().AssertJSONPath("id", float64(p.ID))
	client.WithToken(admin).Get("/api/planilla/semana?fecha=" + proxima.Format("2006-01-02")).AssertStatus(204)
	client.WithToken(admin).Get("/api/planilla/semana?fecha=nada").AssertStatus(400)

	detalle := "/api/planilla/detalle/" + strconv.FormatInt(d.ID, 10)
	client.WithToken(admin).PutJSON(detalle, map[string]any{"bonos": -1, "otrosDescuentos": -1}).
		AssertStatus(400).AssertJSONPath("errors.0", "El bono no puede ser negativo").
		AssertJSONPath("errors.1", "El descuento no puede ser negativo")
	client.WithToken(admin).PutJSON("/api/planilla/detalle/999999", map[string]any{}).
		AssertStatus(404).AssertJSONPath("message", "No existe la línea de planilla 999999")
	client.WithToken(admin).PutJSON(detalle, map[string]any{"bonos": 20, "otrosDescuentos": 0, "nota": "  meta  "}).
		AssertOK().AssertJSONPath("detalle.0.notaAjuste", "meta").AssertJSONPath("detalle.0.neto", 290.0)

	client.WithToken(admin).PostJSON(ruta+"/pagar", map[string]any{}).
		AssertStatus(400).AssertJSONPath("errors.0", "Elige de qué cuenta sale el pago")
	client.WithToken(admin).PostJSON(ruta+"/pagar", map[string]any{"cuentaFinancieraId": caja}).
		AssertStatus(400).AssertJSONPath("message", "Falta marcar 4 día(s) de asistencia en esta semana y se pagarían "+
		"como trabajados. Pasa lista primero, o confirma que quieres pagar igual.")

	// Si la asistencia cambió desde que se armó, se recalcula y no se paga.
	conMarca(t, ctx, empleado, lunes.AddDate(0, 0, 2), "PRESENTE")
	client.WithToken(admin).PostJSON(ruta+"/pagar", map[string]any{"cuentaFinancieraId": caja, "conDiasSinMarcar": true}).
		AssertStatus(400).AssertJSONPath("message", "La planilla cambió desde que la armaste (asistencia, feriados, "+
		"sueldos, faltantes o adelantos). Ya está recalculada: revisa los montos y vuelve a pagar.")

	client.WithToken(admin).PostJSON(ruta+"/pagar", map[string]any{"cuentaFinancieraId": caja, "conDiasSinMarcar": true}).
		AssertOK().AssertJSONPath("estado", "PAGADA").AssertJSONPath("cuentaFinanciera", "Caja planilla").
		AssertJSONPath("totalNeto", 290.0)
	finanzasIgual(t, "la caja paga el neto", saldoDe(t, ctx, caja), "710.00")
	estado, _ := db.SelectOne[string](ctx, "select Estado from DescuentosFaltante where Id = ?", faltante.ID)
	finanzasIgual(t, "faltante", estado, servicios.DescuentoDescontado)

	client.WithToken(admin).PostJSON(ruta+"/pagar", map[string]any{"cuentaFinancieraId": caja}).
		AssertStatus(400).AssertJSONPath("message", "Esta planilla ya está pagada")
	client.WithToken(admin).PostJSON("/api/planilla/generar", map[string]any{"semana": lunes.Format("2006-01-02")}).
		AssertStatus(400).AssertJSONPath("message", "Esa semana ya está pagada: anúlala si hay que volver a calcularla")
	err := servicios.PlanillaCambiarDias(ctx, []time.Time{lunes.AddDate(0, 0, 4)},
		func(context.Context) error { return nil })
	if err == nil || err.Error() != "La semana del "+lunes.Format("02/01")+" al "+lunes.AddDate(0, 0, 6).Format("02/01")+
		" ya está pagada: anula su planilla si hay que corregir la asistencia o los feriados de esos días" {
		t.Fatalf("cambio en semana pagada: %v", err)
	}

	client.WithToken(admin).Get(ruta+"/pdf").AssertOK().AssertHeader("Content-Type", "application/pdf")
	client.WithToken(admin).Get(ruta+"/pdf/planilla").AssertOK().AssertHeader("Content-Type", "application/pdf")
	client.WithToken(admin).Get(ruta+"/pdf?empleadoId=999999").
		AssertStatus(400).AssertJSONPath("message", "Ese empleado no está en esta planilla")
	client.WithToken(admin).Get("/api/planilla").AssertOK().AssertJSONPath("0.empleados", float64(1))

	client.WithToken(admin).PatchJSON(ruta+"/anular", nil).AssertOK().AssertJSONPath("estado", "ANULADA")
	finanzasIgual(t, "la plata vuelve", saldoDe(t, ctx, caja), "1000.00")
	estado, _ = db.SelectOne[string](ctx, "select Estado from DescuentosFaltante where Id = ?", faltante.ID)
	finanzasIgual(t, "faltante revertido", estado, servicios.DescuentoPendiente)
	client.WithToken(admin).PatchJSON(ruta+"/anular", nil).
		AssertStatus(400).AssertJSONPath("message", "Esta planilla ya está anulada")
	client.WithToken(admin).PatchJSON("/api/planilla/999999/anular", nil).
		AssertStatus(404).AssertJSONPath("message", "No existe la planilla 999999")
}

func TestPlanillaPidePermisos(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	solo := token(t, conUsuario(t, ctx, "Supervisor", [2]string{"rrhh.planilla", "ver"}))

	client.WithToken(solo).Get("/api/planilla").AssertOK()
	client.WithToken(solo).Get("/api/planilla/cuentas").AssertOK()
	client.WithToken(solo).PostJSON("/api/planilla/generar", map[string]any{}).
		AssertStatus(403).AssertJSONPath("submodulo", "rrhh.planilla").AssertJSONPath("accion", "crear")
	client.WithToken(solo).Get("/api/planilla/1/pdf").AssertStatus(403).AssertJSONPath("accion", "exportar")
}
