package feature_test

import (
	"strconv"
	"testing"

	"go.laravel.com/db"

	"app/tests"
)

func TestMetodosDePagoReglas(t *testing.T) {
	client := tests.New(t)
	admin := token(t, conUsuario(t, client.Context(), "Administrador"))
	ctx := client.Context()

	if _, err := db.Exec(ctx, "insert into CuentasFinancieras (Nombre, Naturaleza, SaldoActual, Activo, FechaCreacion) values ('Caja prueba', 'CAJA', 0, 1, utc_timestamp()), ('Banco prueba', 'BANCO', 0, 1, utc_timestamp())"); err != nil {
		t.Fatal(err)
	}
	caja, err := db.SelectOne[int64](ctx, "select Id from CuentasFinancieras where Nombre = 'Caja prueba'")
	if err != nil {
		t.Fatal(err)
	}
	banco, err := db.SelectOne[int64](ctx, "select Id from CuentasFinancieras where Nombre = 'Banco prueba'")
	if err != nil {
		t.Fatal(err)
	}
	efectivos, err := db.SelectOne[int](ctx, "select count(*) from MetodosPago where Tipo = 'EFECTIVO'")
	if err != nil {
		t.Fatal(err)
	}
	if efectivos > 0 {
		t.Skip("otro test ya sembró Efectivo en esta base")
	}

	efectivo := client.WithToken(admin).PostJSON("/api/metodopago", map[string]any{"nombre": "Efectivo", "tipo": "EFECTIVO"}).
		AssertStatus(201).JSON[struct {
		ID int64 `json:"id"`
	}]()
	client.WithToken(admin).PostJSON("/api/metodopago", map[string]any{"nombre": "Otro", "tipo": "EFECTIVO"}).
		AssertStatus(409).AssertJSONPath("message", "Ya existe el método Efectivo: no se puede crear otro")
	client.WithToken(admin).PostJSON("/api/metodopago", map[string]any{"nombre": "Caja", "tipo": "TRANSFERENCIA", "cuentaFinancieraId": caja}).
		AssertStatus(400).AssertJSONPath("message", "Este método no puede apuntar a la Bóveda ni a una caja: elige una cuenta bancaria")
	client.WithToken(admin).PostJSON("/api/metodopago", map[string]any{"nombre": "Yape", "tipo": "BILLETERA_DIGITAL", "cuentaFinancieraId": banco}).
		AssertStatus(400).AssertJSONPath("errors.0", "Indica el número asociado a esta billetera")
	client.WithToken(admin).PostJSON("/api/metodopago", map[string]any{"nombre": "Yape", "tipo": "BILLETERA_DIGITAL", "cuentaFinancieraId": banco, "numero": " 999 "}).
		AssertStatus(201).AssertJSONPath("numero", "999").AssertJSONPath("etiqueta", "Yape · 999")

	client.WithToken(admin).DeleteJSON("/api/metodopago/"+strconv.FormatInt(efectivo.ID, 10)).
		AssertStatus(400).AssertJSONPath("message", "Efectivo es fijo: no se puede eliminar")
}
