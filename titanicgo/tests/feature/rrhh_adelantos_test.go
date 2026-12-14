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

type adelantoPrueba struct {
	ID             int64        `json:"id"`
	Monto          net.Decimal  `json:"monto"`
	Saldo          net.Decimal  `json:"saldo"`
	DescontarDesde string       `json:"descontarDesde"`
	CuotaSemanal   *net.Decimal `json:"cuotaSemanal"`
	Estado         string       `json:"estado"`
	Observacion    *string      `json:"observacion"`
}

// conPlanillaDeAdelantos asegura el enlace con la planilla aunque el paquete de planillas no lo haya llenado.
func conPlanillaDeAdelantos(t *testing.T) {
	t.Helper()
	if servicios.PlanillaCambiarAdelantos != nil {
		return
	}
	servicios.PlanillaCambiarAdelantos = func(ctx context.Context, cambio func(ctx context.Context) error) error {
		return db.Transaction(ctx, cambio)
	}
	t.Cleanup(func() { servicios.PlanillaCambiarAdelantos = nil })
}

func conEmpleado(t *testing.T, ctx context.Context, nombres, apellidos string, activo bool) int64 {
	t.Helper()
	cargo := "REPARTO"
	e := models.Empleado{Documento: nombres, TipoDoc: "DNI", Nombres: nombres, Apellidos: apellidos, Cargo: &cargo,
		Activo: activo, FechaCreacion: net.Ahora()}
	crear(t, ctx, &e)
	return e.ID
}

func lunesDe(t time.Time) time.Time {
	return t.AddDate(0, 0, -((int(t.Weekday()) + 6) % 7))
}

func TestAdelantoSaleDeLaCuentaCambiaDePlanYSeAnula(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	conPlanillaDeAdelantos(t)
	admin := token(t, conUsuario(t, ctx, "Administrador"))
	empleado := conEmpleado(t, ctx, "Juan", "Pérez", true)
	inactivo := conEmpleado(t, ctx, "Ana", "Ríos", false)
	caja := conCuenta(t, ctx, "Caja adelantos", "CAJA", "500", nil)

	client.WithToken(admin).PostJSON("/api/adelanto", map[string]any{"cuotaSemanal": 0}).
		AssertStatus(400).AssertJSONPath("message", "Error de validación").
		AssertJSONPath("errors.0", "Elige a quién se le da el adelanto").
		AssertJSONPath("errors.1", "El monto tiene que ser mayor a cero").
		AssertJSONPath("errors.2", "Elige de qué cuenta sale la plata").
		AssertJSONPath("errors.3", "La cuota semanal tiene que ser mayor a cero")
	client.WithToken(admin).PostJSON("/api/adelanto", map[string]any{"empleadoId": inactivo, "monto": 10,
		"cuentaFinancieraId": caja}).
		AssertStatus(400).AssertJSONPath("message", "'Ana Ríos' está desactivado: no se le da un adelanto")
	client.WithToken(admin).PostJSON("/api/adelanto", map[string]any{"empleadoId": empleado, "monto": 600,
		"cuentaFinancieraId": caja}).
		AssertStatus(400).AssertJSONPath("message", "Caja adelantos tiene S/ 500.00: no alcanza para pagar S/ 600.00")
	futuro := zona.Hoy().AddDate(0, 0, 1).Format("2006-01-02")
	client.WithToken(admin).PostJSON("/api/adelanto", map[string]any{"empleadoId": empleado, "monto": 10,
		"cuentaFinancieraId": caja, "fecha": futuro}).
		AssertStatus(400).AssertJSONPath("message", "La fecha no puede ser futura: es el día en que se le dio la plata")

	// Una cuota que cubre todo es "todo de una vez"; la semana se lleva a su lunes.
	a := client.WithToken(admin).PostJSON("/api/adelanto", map[string]any{"empleadoId": empleado, "monto": 300,
		"cuentaFinancieraId": caja, "cuotaSemanal": 300, "observacion": "  vale  "}).
		AssertOK().AssertJSONPath("empleado", "Juan Pérez").AssertJSONPath("estado", "PENDIENTE").
		JSON[adelantoPrueba]()
	finanzasIgual(t, "saldo de la caja", saldoDe(t, ctx, caja), "200.00")
	if a.CuotaSemanal != nil || *a.Observacion != "vale" {
		t.Fatalf("cuota %v, observación %q", a.CuotaSemanal, *a.Observacion)
	}
	lunes := lunesDe(zona.Hoy())
	finanzasIgual(t, "descontar desde", a.DescontarDesde, lunes.Format("2006-01-02")+"T00:00:00")
	ruta := "/api/adelanto/" + strconv.FormatInt(a.ID, 10)

	client.WithToken(admin).PutJSON(ruta+"/plan", map[string]any{"descontarDesde": lunes.AddDate(0, 0, -7).Format("2006-01-02")}).
		AssertStatus(400).AssertJSONPath("message", "No se puede descontar antes de la semana en que se le dio la plata")
	siguiente := lunes.AddDate(0, 0, 7)
	pagada := models.PlanillaSemanal{Desde: net.Fecha{Time: siguiente}, Hasta: net.Fecha{Time: siguiente.AddDate(0, 0, 6)},
		Estado: "PAGADA", FechaCreacion: net.Ahora()}
	crear(t, ctx, &pagada)
	client.WithToken(admin).PutJSON(ruta+"/plan", map[string]any{"descontarDesde": siguiente.AddDate(0, 0, 2).Format("2006-01-02")}).
		AssertStatus(400).AssertJSONPath("message", "La planilla de la semana del "+siguiente.Format("02/01")+
		" ya está pagada: descuéntalo desde la semana siguiente")
	plan := client.WithToken(admin).PutJSON(ruta+"/plan", map[string]any{"descontarDesde": lunes.AddDate(0, 0, 16).Format("2006-01-02"),
		"cuotaSemanal": 75.555}).AssertOK().JSON[adelantoPrueba]()
	finanzasIgual(t, "cuota", plan.CuotaSemanal.String(), "75.56")
	finanzasIgual(t, "desde", plan.DescontarDesde, lunes.AddDate(0, 0, 14).Format("2006-01-02")+"T00:00:00")

	client.WithToken(admin).Get("/api/adelanto/resumen").AssertOK().
		AssertJSONPath("vigentes", float64(1)).AssertJSONPath("empleados", float64(1))
	conEmpresaActiva(t, ctx)
	client.WithToken(admin).Get("/api/adelanto/pdf").AssertOK().AssertHeader("Content-Type", "application/pdf")

	anulado := client.WithToken(admin).PatchJSON(ruta+"/anular", nil).AssertOK().JSON[adelantoPrueba]()
	finanzasIgual(t, "estado", anulado.Estado, "ANULADO")
	finanzasIgual(t, "saldo anulado", anulado.Saldo.String(), "0")
	finanzasIgual(t, "la plata vuelve", saldoDe(t, ctx, caja), "500.00")
	client.WithToken(admin).PatchJSON(ruta+"/anular", nil).
		AssertStatus(400).AssertJSONPath("message", "Este adelanto ya está anulado")
	client.WithToken(admin).PutJSON(ruta+"/plan", map[string]any{"descontarDesde": lunes.Format("2006-01-02")}).
		AssertStatus(400).AssertJSONPath("message", "Este adelanto está anulado")
	client.WithToken(admin).Get("/api/adelanto/999999").
		AssertStatus(404).AssertJSONPath("message", "No existe el adelanto 999999")
}

func TestAdelantoPidePermisos(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	conPlanillaDeAdelantos(t)
	solo := token(t, conUsuario(t, ctx, "Supervisor", [2]string{"rrhh.adelantos", "ver"}))
	nadie := token(t, conUsuario(t, ctx, "Vendedor"))

	client.WithToken(solo).Get("/api/adelanto").AssertOK()
	client.WithToken(solo).Get("/api/adelanto/cuentas").AssertOK()
	client.WithToken(solo).PostJSON("/api/adelanto", map[string]any{}).
		AssertStatus(403).AssertJSONPath("submodulo", "rrhh.adelantos").AssertJSONPath("accion", "crear")
	client.WithToken(solo).Get("/api/adelanto/pdf").AssertStatus(403).AssertJSONPath("accion", "exportar")
	client.WithToken(nadie).Get("/api/adelanto/empleados").AssertStatus(403)
}
