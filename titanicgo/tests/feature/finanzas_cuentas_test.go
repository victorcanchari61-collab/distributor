package feature_test

import (
	"strconv"
	"testing"
	"time"

	"app/tests"
)

type cuentaCreada struct {
	ID          int64   `json:"id"`
	SaldoActual float64 `json:"saldoActual"`
}

func TestCuentasFinancierasYTransferencias(t *testing.T) {
	client := tests.New(t)
	admin := token(t, conUsuario(t, client.Context(), "Administrador"))
	api := client.WithToken(admin)
	hoy, manana := time.Now().AddDate(0, 0, -1).Format("2006-01-02"), time.Now().AddDate(0, 0, 1).Format("2006-01-02")

	api.PostJSON("/api/cuentafinanciera", map[string]any{"nombre": " ", "naturaleza": "OTRA"}).
		AssertStatus(400).AssertJSONPath("message", "Error de validación").
		AssertJSONPath("errors.0", "Ponle un nombre a la cuenta").
		AssertJSONPath("errors.1", "La naturaleza debe ser CAJA, BANCO o PASARELA")
	api.PostJSON("/api/cuentafinanciera", map[string]any{"nombre": "BCP", "naturaleza": "BANCO", "bancoId": 999, "numeroCuenta": "1"}).
		AssertStatus(404).AssertJSONPath("message", "No existe el banco 999")

	banco := api.PostJSON("/api/banco", map[string]any{"nombre": " BCP "}).AssertOK().
		AssertJSONPath("nombre", "BCP").AssertJSONPath("cantidadCuentas", 0).JSON[struct {
		ID int64 `json:"id"`
	}]()
	api.PostJSON("/api/banco", map[string]any{"nombre": "BCP"}).AssertStatus(409)

	boveda := api.PostJSON("/api/cuentafinanciera/boveda", map[string]any{"montoInicial": 100}).AssertOK().
		AssertJSONPath("esBoveda", true).AssertJSONPath("saldoActual", 100).JSON[cuentaCreada]()
	api.PostJSON("/api/cuentafinanciera/boveda", map[string]any{}).AssertStatus(409).AssertJSONPath("message", "La Bóveda ya existe")

	cuenta := api.PostJSON("/api/cuentafinanciera", map[string]any{"nombre": "BCP corriente", "naturaleza": "BANCO",
		"bancoId": banco.ID, "numeroCuenta": " 123 ", "montoInicial": 50.5}).AssertOK().
		AssertJSONPath("banco", "BCP").AssertJSONPath("numeroCuenta", "123").JSON[cuentaCreada]()
	api.GetJSON("/api/banco").AssertOK().AssertJSONPath("0.cantidadCuentas", 1)

	api.PostJSON("/api/cuentafinanciera/transferir", map[string]any{"cuentaOrigenId": boveda.ID, "cuentaDestinoId": boveda.ID, "monto": 1.234}).
		AssertStatus(400).AssertJSONPath("errors.0", "El origen y el destino no pueden ser la misma cuenta").
		AssertJSONPath("errors.1", "El monto va con dos decimales como mucho")
	api.PostJSON("/api/cuentafinanciera/transferir", map[string]any{"cuentaOrigenId": boveda.ID, "cuentaDestinoId": cuenta.ID, "monto": 500}).
		AssertStatus(400).AssertJSONPath("message", "Bóveda tiene S/ 100.00: no alcanza para mover S/ 500.00")

	salida := api.PostJSON("/api/cuentafinanciera/transferir", map[string]any{"cuentaOrigenId": boveda.ID,
		"cuentaDestinoId": cuenta.ID, "monto": 40, "observacion": " depósito "}).AssertOK().JSON[struct {
		SalidaID int64 `json:"salidaId"`
	}]()
	api.GetJSON("/api/cuentafinanciera/"+strconv.FormatInt(cuenta.ID, 10)).AssertOK().AssertJSONPath("saldoActual", 90.5)
	movimientos := api.GetJSON("/api/cuentafinanciera/"+strconv.FormatInt(boveda.ID, 10)+"/movimientos").AssertOK().
		AssertJSONCount("", 2).AssertJSONPath("0.observacion", "De Bóveda a BCP corriente — depósito")
	_ = movimientos

	api.GetJSON("/api/movimientodinero?desde="+hoy+"&hasta="+manana).AssertOK().
		AssertJSONPath("0.concepto", "Transferencia entre cuentas").AssertJSONPath("0.anulable", true)

	anular := "/api/cuentafinanciera/transferencias/" + strconv.FormatInt(salida.SalidaID, 10) + "/anular"
	api.PatchJSON(anular, nil).AssertStatus(204)
	api.PatchJSON(anular, nil).AssertStatus(400).AssertJSONPath("message", "Esta transferencia ya está anulada")
	api.GetJSON("/api/cuentafinanciera/"+strconv.FormatInt(boveda.ID, 10)).AssertOK().AssertJSONPath("saldoActual", 100)
	api.GetJSON("/api/movimientodinero?desde="+hoy+"&hasta="+manana).AssertOK().
		AssertJSONPath("0.concepto", "Anulación: Transferencia entre cuentas").AssertJSONPath("0.esReversa", true)
}

func TestConciliacionBancaria(t *testing.T) {
	client := tests.New(t)
	admin := token(t, conUsuario(t, client.Context(), "Administrador"))
	api := client.WithToken(admin)

	boveda := api.PostJSON("/api/cuentafinanciera/boveda", map[string]any{"montoInicial": 10}).AssertOK().JSON[cuentaCreada]()
	api.PostJSON("/api/conciliacionbancaria", map[string]any{"cuentaFinancieraId": boveda.ID, "fecha": "2026-01-01", "saldoExtracto": 1}).
		AssertStatus(400).AssertJSONPath("message", "La Bóveda y las cajas no se concilian contra un extracto bancario")

	cuenta := api.PostJSON("/api/cuentafinanciera", map[string]any{"nombre": "Pasarela", "naturaleza": "PASARELA",
		"numeroCuenta": "X1", "montoInicial": 20}).AssertOK().JSON[cuentaCreada]()
	c := api.PostJSON("/api/conciliacionbancaria", map[string]any{"cuentaFinancieraId": cuenta.ID, "fecha": "2100-01-01T15:00:00",
		"saldoExtracto": 25}).AssertOK().AssertJSONPath("saldoContable", 20).AssertJSONPath("diferencia", 5).
		AssertJSONPath("fecha", "2100-01-01T00:00:00").AssertJSONPath("estado", "PENDIENTE").JSON[struct {
		ID int64 `json:"id"`
	}]()
	conciliar := "/api/conciliacionbancaria/" + strconv.FormatInt(c.ID, 10) + "/conciliar"
	api.PatchJSON(conciliar, nil).AssertOK().AssertJSONPath("estado", "CONCILIADO")
	api.PatchJSON(conciliar, nil).AssertStatus(400)
	api.GetJSON("/api/conciliacionbancaria/cuenta/"+strconv.FormatInt(cuenta.ID, 10)).AssertOK().AssertJSONCount("", 1)
}
