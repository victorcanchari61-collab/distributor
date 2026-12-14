package feature_test

import (
	"context"
	"strconv"
	"testing"

	"go.laravel.com/db"

	"app/models"
	"app/servicios"
	"app/support/net"
	"app/tests"
)

func conCategoriaGasto(t *testing.T, ctx context.Context, nombre, tipo string, delSistema bool) int64 {
	t.Helper()
	m := models.MotivoGasto{Nombre: nombre, Tipo: tipo, Origen: servicios.OrigenOperativo, Activo: true, EsSistema: delSistema,
		FechaCreacion: net.Ahora()}
	crear(t, ctx, &m)
	return m.ID
}

func TestMiCajaSeCierraConFaltanteYAnularLoDevuelve(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	usuario := conUsuario(t, ctx, "Administrador")
	admin := token(t, usuario)
	caja := conCuenta(t, ctx, "Caja ruta", servicios.CuentaNaturalezaCaja, "100", &usuario.ID)
	boveda := conCuenta(t, ctx, servicios.CuentaNombreBoveda, servicios.CuentaNaturalezaCaja, "0", nil)
	pasaje := conCategoriaGasto(t, ctx, "Pasaje prueba", servicios.OperativoEgreso, false)

	// La cuenta y el tipo los pone el servidor: lo que mande el cuerpo no cuenta.
	client.WithToken(admin).PostJSON("/api/micaja/egreso", map[string]any{"motivoGastoId": pasaje, "monto": 10,
		"cuentaFinancieraId": boveda, "tipo": "INGRESO", "descripcion": " combi "}).
		AssertOK().AssertJSONPath("cuentaFinancieraId", caja).AssertJSONPath("tipo", "EGRESO").AssertJSONPath("descripcion", "combi")
	if got := saldoDe(t, ctx, caja); got != "90.00" {
		t.Fatalf("caja tras el egreso = %s, quiere 90.00", got)
	}
	client.WithToken(admin).Get("/api/micaja/destinos").AssertOK().
		AssertJSONPath("0.nombre", servicios.CuentaNombreBoveda).AssertJSONPath("0.esBoveda", true)

	client.WithToken(admin).PostJSON("/api/micaja/cerrar", map[string]any{"denominaciones": []map[string]any{
		{"valor": 3, "cantidad": 1}}}).AssertStatus(400).AssertJSONPath("errors.0", "No hay billete ni moneda de S/ 3.00")
	cierre := client.WithToken(admin).PostJSON("/api/micaja/cerrar", map[string]any{"billetes": 999, "denominaciones": []map[string]any{
		{"valor": 50, "cantidad": 1}, {"valor": 20, "cantidad": 1}, {"valor": 0.5, "cantidad": 1}, {"valor": 0.50, "cantidad": 1}}}).
		AssertOK().AssertJSONPath("saldoSistema", 90).AssertJSONPath("billetes", 70).AssertJSONPath("monedas", 1).
		AssertJSONPath("diferencia", -19).AssertJSONPath("descuento.estado", servicios.DescuentoPendiente).
		AssertJSONPath("sinEmpleado", true).JSON[struct {
		ID int64 `json:"id"`
	}]()
	if got := saldoDe(t, ctx, caja); got != "0.00" {
		t.Fatalf("caja tras cerrar = %s, quiere 0.00", got)
	}
	if got := saldoDe(t, ctx, boveda); got != "71.00" {
		t.Fatalf("bóveda tras cerrar = %s, quiere 71.00", got)
	}

	ruta := "/api/cierrecaja/" + strconv.FormatInt(cierre.ID, 10)
	client.WithToken(admin).Get(ruta+"/detalle").AssertOK().
		AssertJSONPath("saldoAnterior", 100).AssertJSONCount("efectivo", 1).AssertJSONPath("efectivo.0.detalle", "Pasaje prueba · combi").
		AssertJSONCount("denominaciones", 3).AssertJSONPath("denominaciones.2.cantidad", 2)

	client.WithToken(admin).PatchJSON(ruta+"/anular", nil).AssertOK().
		AssertJSONPath("anulado", true).AssertJSONPath("descuento.estado", servicios.DescuentoAnulado)
	client.WithToken(admin).PatchJSON(ruta+"/anular", nil).AssertStatus(400).AssertJSONPath("message", "Ese cierre ya está anulado")
	if got := saldoDe(t, ctx, caja); got != "90.00" {
		t.Fatalf("caja tras anular el cierre = %s, quiere 90.00", got)
	}
	if got := saldoDe(t, ctx, boveda); got != "0.00" {
		t.Fatalf("bóveda tras anular el cierre = %s, quiere 0.00", got)
	}
}

func TestCierresAjenosNoExistenParaQuienSoloVeLosSuyos(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	usuario := conUsuario(t, ctx, "Administrador")
	admin := token(t, usuario)
	conCuenta(t, ctx, "Caja admin", servicios.CuentaNaturalezaCaja, "5", &usuario.ID)
	conCuenta(t, ctx, servicios.CuentaNombreBoveda, servicios.CuentaNaturalezaCaja, "0", nil)
	cierre := client.WithToken(admin).PostJSON("/api/micaja/cerrar", map[string]any{"billetes": 0, "monedas": 5}).AssertOK().JSON[struct {
		ID int64 `json:"id"`
	}]()

	supervisor := conUsuario(t, ctx, "Supervisor", [2]string{"finanzas.cierres", "ver"})
	if _, err := db.Exec(ctx, "insert into RolAlcances (RolId, Submodulo, Alcance) values (?, 'finanzas.cierres', 'propios')",
		supervisor.RolId); err != nil {
		t.Skip("esta base no guarda alcances por rol: ", err)
	}
	client.WithToken(token(t, supervisor)).Get("/api/cierrecaja/"+strconv.FormatInt(cierre.ID, 10)+"/detalle").
		AssertStatus(404).AssertJSONPath("message", "No existe el cierre "+strconv.FormatInt(cierre.ID, 10))
	client.WithToken(token(t, supervisor)).PatchJSON("/api/cierrecaja/1/anular", nil).
		AssertStatus(403).AssertJSONPath("submodulo", "finanzas.cierres").AssertJSONPath("accion", "anular")
}

func TestMovimientoOperativoPideElPermisoDeSuTipo(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	banco := conCuenta(t, ctx, "Banco gastos", servicios.CuentaNaturalezaBanco, "50", nil)
	luz := conCategoriaGasto(t, ctx, "Luz prueba", servicios.OperativoEgreso, false)
	aporte := conCategoriaGasto(t, ctx, "Aporte prueba", servicios.OperativoIngreso, false)
	planilla := conCategoriaGasto(t, ctx, "Planilla prueba", servicios.OperativoEgreso, true)
	cajero := token(t, conUsuario(t, ctx, "Cajero", [2]string{"finanzas.movimientos", "egreso"}, [2]string{"finanzas.movimientos", "anular"}))

	client.WithToken(cajero).PostJSON("/api/gastooperativo", map[string]any{"cuentaFinancieraId": banco, "tipo": "INGRESO",
		"motivoGastoId": aporte, "monto": 5}).
		AssertStatus(403).AssertJSONPath("submodulo", "finanzas.movimientos").AssertJSONPath("accion", "ingreso")
	client.WithToken(cajero).PostJSON("/api/gastooperativo", map[string]any{"cuentaFinancieraId": banco, "tipo": "EGRESO",
		"motivoGastoId": luz, "monto": 80}).
		AssertStatus(400).AssertJSONPath("message", "Banco gastos tiene S/ 50.00: no alcanza para pagar S/ 80.00")
	client.WithToken(cajero).PostJSON("/api/gastooperativo", map[string]any{"cuentaFinancieraId": banco, "tipo": "EGRESO",
		"motivoGastoId": planilla, "monto": 5}).
		AssertStatus(400).AssertJSONPath("message", "Planilla prueba es una categoría del sistema: se registra sola, no a mano")
	gasto := client.WithToken(cajero).PostJSON("/api/gastooperativo", map[string]any{"cuentaFinancieraId": banco, "tipo": "EGRESO",
		"motivoGastoId": luz, "monto": 20}).AssertOK().AssertJSONPath("motivoGasto", "Luz prueba").JSON[struct {
		ID int64 `json:"id"`
	}]()
	if got := saldoDe(t, ctx, banco); got != "30.00" {
		t.Fatalf("banco tras el gasto = %s, quiere 30.00", got)
	}

	client.WithToken(cajero).PatchJSON("/api/gastooperativo/"+strconv.FormatInt(gasto.ID, 10)+"/anular", nil).
		AssertOK().AssertJSONPath("anulado", true)
	if got := saldoDe(t, ctx, banco); got != "50.00" {
		t.Fatalf("banco tras anular = %s, quiere 50.00", got)
	}
	client.WithToken(cajero).Get("/api/gastooperativo/categorias").AssertStatus(403)
	client.WithToken(cajero).Get("/api/gastooperativo/categorias/opciones?tipo=EGRESO").AssertOK().
		AssertJSONCount("", 1).AssertJSONPath("0.nombre", "Luz prueba")
}

func TestCobroDigitalRechazadoReversaElBancoYLeQuedaAlCobrador(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	usuario := conUsuario(t, ctx, "Administrador")
	admin := token(t, usuario)
	almacen, producto, cliente, _, _ := conTiendaParaVender(t, ctx, "CD", usuario.ID)
	banco := conCuenta(t, ctx, "Banco yape", servicios.CuentaNaturalezaBanco, "0", nil)
	yape := conMetodo(t, ctx, "Yape prueba", servicios.MetodoBilletera, &banco)

	nota := client.WithToken(admin).PostJSON("/api/notaventa", map[string]any{"clienteId": cliente, "almacenId": almacen,
		"formaPago": "CREDITO", "detalle": []map[string]any{{"productoId": producto, "cantidad": 2, "precioUnitario": 5}}}).
		AssertStatus(201).JSON[ventaPrueba]()
	cobrada := client.WithToken(admin).PostJSON("/api/notaventa/"+strconv.FormatInt(nota.ID, 10)+"/pagos",
		map[string]any{"metodoPagoId": yape, "monto": 10, "numeroOperacion": "123"}).AssertOK().JSON[ventaPrueba]()
	pago := "/api/cierrecaja/cobrosdigitales/" + strconv.FormatInt(cobrada.Pagos[0].ID, 10)
	if got := saldoDe(t, ctx, banco); got != "10.00" {
		t.Fatalf("banco tras el cobro = %s, quiere 10.00", got)
	}

	client.WithToken(admin).Get("/api/cierrecaja/cobrosdigitales?desde=2000-01-01&hasta=2000-01-01").AssertOK().
		AssertJSONCount("", 1).AssertJSONPath("0.estado", servicios.CobroVerificacionPendiente).AssertJSONPath("0.cuenta", "Banco yape")
	client.WithToken(admin).PatchJSON(pago+"/verificar", nil).AssertOK().AssertJSONPath("estado", servicios.CobroVerificacionVerificado)
	client.WithToken(admin).PatchJSON(pago+"/rechazar", map[string]any{"observacion": "x"}).
		AssertStatus(400).AssertJSONPath("message", "Ese cobro está verificado: quítale la verificación primero")
	client.WithToken(admin).PatchJSON(pago+"/pendiente", nil).AssertOK().AssertJSONPath("verificadoPor", nil)
	client.WithToken(admin).PatchJSON(pago+"/rechazar", map[string]any{"observacion": " "}).
		AssertStatus(400).AssertJSONPath("errors.0", "Di por qué se rechaza: no apareció, llegó otro monto...")
	client.WithToken(admin).PatchJSON(pago+"/rechazar", map[string]any{"observacion": " no llegó "}).AssertOK().
		AssertJSONPath("estado", servicios.CobroVerificacionRechazado).AssertJSONPath("observacion", "no llegó").
		AssertJSONPath("descuento.monto", 10).AssertJSONPath("sinEmpleado", true).AssertJSONPath("cuenta", "Banco yape")
	if got := saldoDe(t, ctx, banco); got != "0.00" {
		t.Fatalf("banco tras rechazar = %s, quiere 0.00", got)
	}
}
