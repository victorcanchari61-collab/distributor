package feature_test

import (
	"context"
	"testing"

	"go.laravel.com/db"

	"app/tests"
)

func conRegistroAuditoria(t *testing.T, ctx context.Context, fecha string, usuarioID *int64, entidad, entidadID, accion string,
	anteriores, nuevos *string) {
	t.Helper()
	if _, err := db.Exec(ctx, `insert into Auditoria (Fecha, UsuarioId, Entidad, EntidadId, Accion, ValoresAnteriores, ValoresNuevos)
		values (?, ?, ?, ?, ?, ?, ?)`, fecha, usuarioID, entidad, entidadID, accion, anteriores, nuevos); err != nil {
		t.Fatal(err)
	}
}

func auditoriaTexto(s string) *string { return &s }

func TestAuditoriaListaResumeYMuestraLosValoresEnSuOrden(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	admin := conUsuario(t, ctx, "Administrador")
	sinPermiso := token(t, conUsuario(t, ctx, "Vendedor"))
	tk := token(t, admin)

	// Hora de calle 2030-01-15 23:30 (UTC del 16) y 2030-01-16 08:00.
	conRegistroAuditoria(t, ctx, "2030-01-16 04:30:00", &admin.ID, "Zeta", "7", "ACTUALIZADO",
		auditoriaTexto(`{"Precio":10,"Nombre":"Viejo"}`), auditoriaTexto(`{"Precio":12.5,"Nombre":"Nuevo"}`))
	conRegistroAuditoria(t, ctx, "2030-01-16 13:00:00", nil, "Zeta", "70", "CREADO", nil, auditoriaTexto(`{"b":1,"a":2,"c":3}`))

	filtroZeta := map[string]any{"filtros": []map[string]any{{"columna": "entidad", "valor": "Zeta"}}}
	client.WithToken(tk).PostJSON("/api/auditoria/listar", filtroZeta).AssertOK().
		AssertJSONPath("total", 2).AssertJSONPath("pagina", 1).AssertJSONPath("porPagina", 30).
		AssertJSONPath("items.0.entidadId", "70").AssertJSONPath("items.0.usuario", "Sistema").
		AssertJSONPath("items.0.campos", 3).AssertJSONPath("items.1.campos", 2).
		AssertJSONPath("items.1.usuario", admin.Nombre)

	// El día 15 en Perú incluye lo de las 04:30 UTC del 16.
	client.WithToken(tk).PostJSON("/api/auditoria/listar", map[string]any{"filtros": []map[string]any{
		{"columna": "entidad", "valor": "Zeta"}, {"columna": "fecha", "valor": "2030-01-15", "valorHasta": "2030-01-15"}}}).
		AssertOK().AssertJSONPath("total", 1).AssertJSONPath("items.0.entidadId", "7")

	client.WithToken(tk).PostJSON("/api/auditoria/listar", map[string]any{"buscar": " zet ", "orden": "entidadId",
		"sentido": "asc"}).AssertOK().AssertJSONPath("total", 2).AssertJSONPath("items.0.entidadId", "7")

	client.WithToken(tk).Get("/api/auditoria?entidad=Zeta&accion=CREADO").AssertOK().
		AssertJSONCount("", 1).AssertSee(`"valoresNuevos":{"b":1,"a":2,"c":3}`).AssertJSONPath("0.valoresAnteriores", nil)
	client.WithToken(tk).Get("/api/auditoria?usuarioId=x").AssertStatus(400).
		AssertJSONPath("errors.usuarioId.0", "The value 'x' is not valid.")
	client.WithToken(tk).Get("/api/auditoria/999999").AssertNotFound().
		AssertJSONPath("message", "No existe el registro de auditoría 999999")

	client.WithToken(tk).Get("/api/auditoria/resumen").AssertOK().
		AssertJSONPathWhere("entidades", func(e []any) bool {
			for _, x := range e {
				if x == "Zeta" {
					return true
				}
			}
			return false
		}).
		AssertJSONPathWhere("creados", func(n float64) bool { return n >= 1 }).
		AssertJSONPathWhere("actualizados", func(n float64) bool { return n >= 1 })
	client.WithToken(tk).Get("/api/auditoria/entidades").AssertOK()

	client.WithToken(sinPermiso).PostJSON("/api/auditoria/listar", map[string]any{}).AssertForbidden().
		AssertJSONPath("submodulo", "config.auditoria").AssertJSONPath("accion", "ver")
	client.WithToken(sinPermiso).PostJSON("/api/auditoria/eliminar", map[string]any{}).AssertForbidden().
		AssertJSONPath("accion", "eliminar")
}

func TestAuditoriaDepuraLoFiltradoYDejaConstancia(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	admin := conUsuario(t, ctx, "Administrador")
	tk := token(t, admin)
	conRegistroAuditoria(t, ctx, "2030-02-01 15:00:00", nil, "Borrable", "1", "CREADO", nil, auditoriaTexto(`{"a":1}`))
	conRegistroAuditoria(t, ctx, "2030-02-01 15:00:00", nil, "Borrable", "2", "ELIMINADO", auditoriaTexto(`{"a":1}`), nil)
	conRegistroAuditoria(t, ctx, "2030-02-01 15:00:00", nil, "Queda", "1", "CREADO", nil, auditoriaTexto(`{"a":1}`))

	sinNada := map[string]any{"filtros": []map[string]any{{"columna": "entidad", "valor": "NoExiste"}}}
	client.WithToken(tk).PostJSON("/api/auditoria/eliminar", sinNada).AssertOK().AssertExactJSON(map[string]any{"eliminados": 0})

	borrar := map[string]any{"buscar": "borr", "filtros": []map[string]any{
		{"columna": "entidad", "valor": "Borrable"}, {"columna": "fecha", "valor": "2030-02-01", "valorHasta": "2030-02-02"},
		{"columna": "accion", "valor": " "}}}
	client.WithToken(tk).PostJSON("/api/auditoria/eliminar", borrar).AssertOK().AssertExactJSON(map[string]any{"eliminados": 2})

	quedan, err := db.SelectOne[int](ctx, "select count(*) from Auditoria where Entidad in ('Borrable', 'Queda')")
	if err != nil || quedan != 1 {
		t.Fatalf("quedan %d registros (%v), se esperaba 1", quedan, err)
	}
	constancia, err := db.Select[struct {
		UsuarioID  *int64  `db:"UsuarioId"`
		Accion     string  `db:"Accion"`
		Anteriores *string `db:"ValoresAnteriores"`
		Nuevos     *string `db:"ValoresNuevos"`
	}](ctx, "select UsuarioId, Accion, ValoresAnteriores, ValoresNuevos from Auditoria where Entidad = 'Auditoria' and EntidadId = 'depuración'")
	if err != nil || len(constancia) != 1 {
		t.Fatalf("constancia: %v %v", constancia, err)
	}
	c := constancia[0]
	if c.UsuarioID == nil || *c.UsuarioID != admin.ID || c.Accion != "ELIMINADO" || c.Nuevos != nil ||
		*c.Anteriores != `{"Registros eliminados":2,"Búsqueda":"borr","Filtros":"Entidad: Borrable · Fecha: 2030-02-01 → 2030-02-02"}` {
		t.Fatalf("constancia inesperada: %+v %s", c, *c.Anteriores)
	}
}
