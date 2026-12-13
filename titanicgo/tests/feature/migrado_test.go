package feature_test

import (
	"context"
	"strconv"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/sesion"
	"app/support/net"
	"app/tests"
)

// conUsuario crea un rol con los permisos dados (o Administrador) y un usuario activo con esa clave.
func conUsuario(t *testing.T, ctx context.Context, rol string, permisos ...[2]string) models.Usuario {
	t.Helper()
	r := models.Rol{Nombre: rol, Activo: true, FechaCreacion: net.Ahora()}
	if err := model.Create(ctx, &r); err != nil {
		t.Fatal(err)
	}
	for _, p := range permisos {
		if _, err := db.Exec(ctx, "insert into RolPermisos (RolId, Submodulo, Accion) values (?, ?, ?)", r.ID, p[0], p[1]); err != nil {
			t.Fatal(err)
		}
	}
	hash, err := sesion.Cifrar("clave-de-prueba")
	if err != nil {
		t.Fatal(err)
	}
	email := rol + "@prueba.test"
	u := models.Usuario{Nombre: rol, Email: &email, PasswordHash: hash, RolId: r.ID, Activo: true, FechaCreacion: net.Ahora()}
	if err := model.Create(ctx, &u); err != nil {
		t.Fatal(err)
	}
	return u
}

func token(t *testing.T, u models.Usuario) string {
	t.Helper()
	tk, err := sesion.Emitir(u, nil)
	if err != nil {
		t.Fatal(err)
	}
	return tk
}

func TestElLoginAceptaLaClaveYRechazaOtra(t *testing.T) {
	client := tests.New(t)
	conUsuario(t, client.Context(), "Administrador")

	client.PostJSON("/api/auth/login", map[string]string{"email": "Administrador@prueba.test", "password": "clave-de-prueba"}).
		AssertOK().AssertJSONPath("usuario.roles.0", "Administrador")
	client.PostJSON("/api/auth/login", map[string]string{"email": "Administrador@prueba.test", "password": "otra"}).
		AssertStatus(401).AssertJSONPath("message", "Credenciales inválidas")
	client.PostJSON("/api/auth/login", map[string]string{}).
		AssertStatus(400).AssertJSONPath("errors.0", "'Email' no debería estar vacío.")
}

func TestSinPermisoResponde403ConLoQueFalta(t *testing.T) {
	client := tests.New(t)
	u := conUsuario(t, client.Context(), "Vendedor", [2]string{"tms.mercados", "ver"})

	client.WithToken(token(t, u)).GetJSON("/api/mercado").AssertOK()
	client.WithToken(token(t, u)).PostJSON("/api/mercado", map[string]string{"nombre": "Central"}).
		AssertStatus(403).AssertJSONPath("submodulo", "tms.mercados").AssertJSONPath("accion", "crear")
	client.GetJSON("/api/permiso/mios").AssertStatus(401)
}

func TestMercadosSeCreanEditanYAuditan(t *testing.T) {
	client := tests.New(t)
	admin := token(t, conUsuario(t, client.Context(), "Administrador"))

	creado := client.WithToken(admin).PostJSON("/api/mercado", map[string]any{"nombre": " Central ", "direccion": "  "}).
		AssertStatus(201).AssertJSONPath("nombre", "Central").AssertJSONPath("direccion", nil).
		JSON[struct {
		ID int64 `json:"id"`
	}]()

	client.WithToken(admin).PostJSON("/api/mercado", map[string]string{"nombre": "Central"}).
		AssertStatus(409).AssertJSONPath("message", "Ya existe un mercado con ese nombre")
	client.WithToken(admin).PutJSON("/api/mercado/"+strconv.FormatInt(creado.ID, 10), map[string]any{"nombre": "Central 2", "activo": false}).
		AssertOK().AssertJSONPath("activo", false)

	acciones, err := db.Select[string](client.Context(), "select Accion from Auditoria where Entidad = 'Mercado' order by Id")
	if err != nil {
		t.Fatal(err)
	}
	if len(acciones) != 2 || acciones[0] != "CREADO" || acciones[1] != "ACTUALIZADO" {
		t.Fatalf("auditoría = %v", acciones)
	}
}
