package feature_test

import (
	"slices"
	"strconv"
	"testing"
	"time"

	"go.laravel.com/db"

	"app/tests"
)

func TestPermisoHorariosSoloParaLoQueElRolPuede(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	admin := token(t, conUsuario(t, ctx, "Administrador"))
	vendedor := conUsuario(t, ctx, "Vendedor", [2]string{"fact.notaventa", "ver"})
	ruta := "/api/permiso/horarios/rol/" + strconv.FormatInt(vendedor.RolId, 10)

	client.WithToken(admin).PutJSON(ruta, []map[string]string{{"submodulo": "fact.notaventa", "accion": "anular", "desde": "08:00"}}).
		AssertStatus(400).AssertJSONPath("message", "Solo se le pone horario a lo que el rol ya puede hacer: márcalo primero.")
	client.WithToken(admin).PutJSON(ruta, []map[string]string{{"submodulo": "fact.notaventa", "accion": "ver", "desde": "25:00"}}).
		AssertStatus(400).AssertJSONPath("message", `La hora "25:00" de inicio no es válida: usa HH:mm (por ejemplo 20:00).`)
	client.WithToken(admin).PutJSON(ruta, []map[string]string{{"submodulo": "fact.notaventa", "accion": "ver", "desde": " 8:5 ", "hasta": "20:00:59"}}).
		AssertStatus(204)
	client.WithToken(admin).GetJSON(ruta).AssertOK().
		AssertJSONPath("0.desde", "08:05").AssertJSONPath("0.hasta", "20:00")

	// Volver a guardar lo mismo no deja rastro en la auditoría.
	client.WithToken(admin).PutJSON(ruta, []map[string]string{{"submodulo": "fact.notaventa", "accion": "ver", "desde": "08:05", "hasta": "20:00"}}).
		AssertStatus(204)
	cambios, err := db.SelectOne[int](ctx, "select count(*) from Auditoria where Entidad = 'RolPermiso'")
	if err != nil || cambios != 1 {
		t.Fatalf("cambios auditados = %d, %v", cambios, err)
	}
}

func TestPermisoAlcancesDelRolNoGuardanTodos(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	admin := token(t, conUsuario(t, ctx, "Administrador"))
	vendedor := conUsuario(t, ctx, "Vendedor")
	ruta := "/api/permiso/alcances/rol/" + strconv.FormatInt(vendedor.RolId, 10)

	client.WithToken(admin).PutJSON(ruta, map[string]string{"fact.notaventa": "nada"}).
		AssertStatus(400).AssertJSONPath("message", "El alcance nada no existe")
	client.WithToken(admin).PutJSON(ruta, map[string]string{"fact.notaventa": "todos", "fact.pedidos": "propios"}).
		AssertStatus(204)
	client.WithToken(admin).GetJSON(ruta).AssertOK().
		AssertJSONCount("", 1).AssertJSON(map[string]string{"fact.pedidos": "propios"})
	mios := client.WithToken(token(t, vendedor)).GetJSON("/api/permiso/alcances/mios").AssertOK().JSON[map[string]string]()
	if mios["fact.pedidos"] != "propios" || mios["fact.notaventa"] != "todos" {
		t.Fatalf("alcances del vendedor = %v", mios)
	}
}

func TestPermisoConcedidoSeRevocaYSeVeComoNoVigente(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	admin := token(t, conUsuario(t, ctx, "Administrador"))
	vendedor := conUsuario(t, ctx, "Vendedor", [2]string{"fact.notaventa", "ver"})
	expira := time.Now().Add(time.Hour).UTC().Format(time.RFC3339)

	client.WithToken(admin).PostJSON("/api/permiso/conceder", map[string]any{"usuarioId": vendedor.ID, "submodulo": "fact.notaventa", "accion": "anular", "alcance": 1}).
		AssertStatus(400).AssertJSONPath("message", "Un permiso temporal necesita fecha de vencimiento")
	concedido := client.WithToken(admin).PostJSON("/api/permiso/conceder", map[string]any{"usuarioId": vendedor.ID, "submodulo": "fact.notaventa", "accion": "anular", "alcance": 1, "expiraEn": expira}).
		AssertOK().AssertJSONPath("vigente", true).
		JSON[struct {
		ID int64 `json:"id"`
	}]()

	tienePermiso(t, client.WithToken(token(t, vendedor)).GetJSON("/api/permiso/mios").AssertOK().JSON[[]string](), "fact.notaventa:anular")
	client.WithToken(admin).PatchJSON("/api/permiso/"+strconv.FormatInt(concedido.ID, 10)+"/revocar", nil).AssertStatus(204)
	client.WithToken(admin).PatchJSON("/api/permiso/999999/revocar", nil).AssertStatus(404)
	client.WithToken(admin).GetJSON("/api/permiso/usuario/"+strconv.FormatInt(vendedor.ID, 10)).AssertOK().
		AssertJSONPath("0.revocado", true).AssertJSONPath("0.vigente", false)
}

func TestPermisoSolicitadoSeApruebaUnaSolaVez(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	admin := token(t, conUsuario(t, ctx, "Administrador"))
	vendedor := token(t, conUsuario(t, ctx, "Vendedor", [2]string{"fact.notaventa", "ver"}))

	client.WithToken(vendedor).GetJSON("/api/permiso/solicitudes").AssertStatus(403)
	pedida := client.WithToken(vendedor).PostJSON("/api/permiso/solicitar", map[string]any{"submodulo": "fact.notaventa", "accion": "anular", "referencia": "NV-1"}).
		AssertOK().AssertJSONPath("estado", 0).
		JSON[struct {
		ID int64 `json:"id"`
	}]()
	client.WithToken(vendedor).PostJSON("/api/permiso/solicitar", map[string]any{"submodulo": "fact.notaventa", "accion": "anular"}).
		AssertOK().AssertJSONPath("id", pedida.ID)

	client.WithToken(admin).GetJSON("/api/permiso/solicitudes?soloPendientes=true").AssertOK().
		AssertJSONCount("", 1).AssertJSONPath("0.usuario", "Vendedor")
	aprobar := "/api/permiso/solicitudes/" + strconv.FormatInt(pedida.ID, 10) + "/aprobar"
	client.WithToken(admin).PostJSON(aprobar, map[string]any{"alcance": 2, "respuesta": "ok"}).
		AssertOK().AssertJSONPath("estado", 1)
	client.WithToken(admin).PostJSON(aprobar, map[string]any{"alcance": 2}).
		AssertStatus(409).AssertJSONPath("message", "Esa solicitud ya fue resuelta")

	tienePermiso(t, client.WithToken(vendedor).GetJSON("/api/permiso/mios").AssertOK().JSON[[]string](), "fact.notaventa:anular")
	client.WithToken(vendedor).GetJSON("/api/permiso/solicitudes/mias").AssertOK().AssertJSONPath("0.estado", 1)
}

func tienePermiso(t *testing.T, claves []string, clave string) {
	t.Helper()
	if !slices.Contains(claves, clave) {
		t.Fatalf("%s no está en %v", clave, claves)
	}
}
