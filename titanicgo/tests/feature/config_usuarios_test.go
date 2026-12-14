package feature_test

import (
	"reflect"
	"strconv"
	"testing"

	"go.laravel.com/db"

	"app/models"
	"app/sesion"
	"app/support/net"
	"app/tests"
)

type rolPrueba struct {
	ID       int64 `json:"id"`
	Activo   bool  `json:"activo"`
	Usuarios int64 `json:"usuarios"`
	Permisos []struct {
		Submodulo string `json:"submodulo"`
		Accion    string `json:"accion"`
	} `json:"permisos"`
}

type usuarioPrueba struct {
	ID      int64    `json:"id"`
	RolID   int64    `json:"rolId"`
	Rol     string   `json:"rol"`
	RolIDs  []int64  `json:"rolIds"`
	RutaIDs []int64  `json:"rutaIds"`
	Rutas   []string `json:"rutas"`
	Activo  bool     `json:"activo"`
	Email   string   `json:"email"`
}

func TestConfigRolesCreaEditaGuardaPermisosYElimina(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	admin := token(t, conUsuario(t, ctx, "Administrador"))

	client.WithToken(admin).PostJSON("/api/rol", map[string]any{}).
		AssertStatus(400).AssertJSONPath("errors.0", "'Nombre' no debería estar vacío.")
	client.WithToken(admin).PostJSON("/api/rol", map[string]any{"nombre": "administrador"}).
		AssertStatus(409).AssertJSONPath("message", "Ya existe un rol con ese nombre")

	res := client.WithToken(admin).PostJSON("/api/rol", map[string]any{"nombre": "Cobrador", "descripcion": "calle"}).
		AssertCreated()
	r := res.JSON[rolPrueba]()
	ruta := "/api/rol/" + strconv.FormatInt(r.ID, 10)
	res.AssertHeader("Location", "/api/Rol/"+strconv.FormatInt(r.ID, 10))
	if !r.Activo || r.Usuarios != 0 || len(r.Permisos) != 0 {
		t.Fatalf("rol nuevo: %+v", r)
	}

	client.WithToken(admin).PutJSON(ruta, map[string]any{"nombre": "Cobrador", "activo": false}).
		AssertOK().AssertJSONPath("activo", false).AssertJSONPath("descripcion", nil)

	// Lo que el catálogo no reconoce no entra, y toda acción trae su Ver; la respuesta va en el orden guardado.
	p := client.WithToken(admin).PutJSON(ruta+"/permisos", map[string]any{"permisos": []map[string]string{
		{"submodulo": "fact.pedidos", "accion": "editar"},
		{"submodulo": "nada.nada", "accion": "ver"},
		{"submodulo": "fact.pedidos", "accion": "volar"},
		{"submodulo": "inv.stock", "accion": "ver"},
	}}).AssertOK().JSON[rolPrueba]()
	var claves []string
	for _, x := range p.Permisos {
		claves = append(claves, x.Submodulo+":"+x.Accion)
	}
	configIgual(t, "permisos", claves, []string{"fact.pedidos:editar", "inv.stock:ver", "fact.pedidos:ver"})

	// El horario de lo que se queda marcado pasa a la fila nueva.
	if _, err := db.Exec(ctx, "update RolPermisos set HoraHasta = '18:00:00' where RolId = ? and Accion = 'editar'", r.ID); err != nil {
		t.Fatal(err)
	}
	client.WithToken(admin).PutJSON(ruta+"/permisos", map[string]any{"permisos": []map[string]string{
		{"submodulo": "fact.pedidos", "accion": "editar"},
	}}).AssertOK().AssertJSONPath("permisos.1.accion", "ver")
	horas, err := db.Select[*net.Hora](ctx, "select HoraHasta from RolPermisos where RolId = ? and Accion = 'editar'", r.ID)
	if err != nil || len(horas) != 1 || horas[0] == nil {
		t.Fatalf("horario perdido: %v %v", horas, err)
	}
	client.WithToken(admin).Get(ruta).AssertOK().AssertJSONPath("permisos.0.accion", "editar")

	// El que tiene el rol además de otro también cuenta: no se elimina hasta moverlo.
	vendedor := conUsuario(t, ctx, "Vendedor")
	if _, err := db.Exec(ctx, "insert into UsuarioRoles (UsuarioId, RolId) values (?, ?)", vendedor.ID, r.ID); err != nil {
		t.Fatal(err)
	}
	client.WithToken(admin).Delete(ruta).AssertStatus(409).
		AssertJSONPath("message", "El rol tiene 1 usuario(s) asignado(s). Cámbialos de rol antes de eliminarlo")
	if _, err := db.Exec(ctx, "delete from UsuarioRoles where RolId = ?", r.ID); err != nil {
		t.Fatal(err)
	}
	client.WithToken(admin).Delete(ruta).AssertNoContent()
	client.WithToken(admin).Get(ruta).AssertStatus(404).AssertJSONPath("message", "Rol no encontrado")
	quedan, err := db.SelectOne[int](ctx, "select count(*) from RolPermisos where RolId = ?", r.ID)
	if err != nil || quedan != 0 {
		t.Fatalf("permisos huérfanos: %d %v", quedan, err)
	}

	if _, err := db.Exec(ctx, "update Roles set DelSistema = 1 where Nombre = 'Vendedor'"); err != nil {
		t.Fatal(err)
	}
	client.WithToken(admin).Delete("/api/rol/"+strconv.FormatInt(vendedor.RolId, 10)).AssertStatus(409).
		AssertJSONPath("message", "Los roles del sistema no se pueden eliminar")
}

func TestConfigRolesYUsuariosPidenPermiso(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	soloVer := token(t, conUsuario(t, ctx, "Supervisor", [2]string{"config.roles", "ver"}, [2]string{"config.usuarios", "ver"}))

	client.WithToken(soloVer).Get("/api/rol").AssertOK()
	client.WithToken(soloVer).Get("/api/usuario").AssertOK()
	client.WithToken(soloVer).PostJSON("/api/rol", map[string]any{"nombre": "x"}).AssertStatus(403).
		AssertJSONPath("submodulo", "config.roles").AssertJSONPath("accion", "crear")
	client.WithToken(soloVer).PutJSON("/api/rol/1/permisos", map[string]any{"permisos": []any{}}).AssertStatus(403).
		AssertJSONPath("submodulo", "config.accesos").AssertJSONPath("accion", "editar")
	client.WithToken(soloVer).PostJSON("/api/usuario", map[string]any{}).AssertStatus(403).
		AssertJSONPath("submodulo", "config.usuarios").AssertJSONPath("accion", "crear")
	// El perfil es de cada uno: no pide permiso.
	client.WithToken(soloVer).Get("/api/perfil").AssertOK().AssertJSONPath("nombre", "Supervisor")
}

func TestConfigUsuariosAltaEdicionYClave(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	adminU := conUsuario(t, ctx, "Administrador")
	admin := token(t, adminU)
	vendedor := conUsuario(t, ctx, "Vendedor")
	norte := models.Ruta{Nombre: "Norte", Activo: true, FechaCreacion: net.Ahora()}
	sur := models.Ruta{Nombre: "Sur", Activo: true, FechaCreacion: net.Ahora()}
	crear(t, ctx, &sur)
	crear(t, ctx, &norte)

	client.WithToken(admin).PostJSON("/api/usuario", map[string]any{}).AssertStatus(400).
		AssertJSONPath("errors.0", "'Nombre' no debería estar vacío.").
		AssertJSONPath("errors.1", "Ingresa el usuario, el correo o el DNI: sin uno de los tres no podrá iniciar sesión.").
		AssertJSONPath("errors.2", "'Password' no debería estar vacío.").
		AssertJSONPath("errors.3", "'Password' debe ser mayor o igual que 6 caracteres. Ingresó 0 caracteres.").
		AssertJSONPath("errors.4", "Selecciona al menos un rol")
	client.WithToken(admin).PostJSON("/api/usuario", map[string]any{"nombre": "x", "nombreUsuario": "12", "dni": "123",
		"email": "a@", "password": "secreto", "rolId": vendedor.RolId}).AssertStatus(400).
		AssertJSONPath("errors.0", "'Email' no es una dirección de correo electrónico válida.").
		AssertJSONPath("errors.1", "El usuario debe tener de 3 a 30 caracteres —letras, números, punto, guion— y al menos una letra").
		AssertJSONPath("errors.2", "El DNI debe tener 8 dígitos")
	client.WithToken(admin).PostJSON("/api/usuario", map[string]any{"nombre": "x", "email": "Vendedor@prueba.test",
		"password": "secreto", "rolId": vendedor.RolId}).AssertStatus(409).
		AssertJSONPath("message", "Ya existe un usuario con ese email")

	res := client.WithToken(admin).PostJSON("/api/usuario", map[string]any{"nombre": "Rosa", "email": "",
		"nombreUsuario": "rosa", "password": "secreto", "rolIds": []int64{vendedor.RolId, adminU.RolId, vendedor.RolId},
		"rutaIds": []int64{sur.ID, norte.ID}}).AssertCreated()
	u := res.JSON[usuarioPrueba]()
	res.AssertHeader("Location", "/api/Usuario/"+strconv.FormatInt(u.ID, 10))
	configIgual(t, "rol", u.Rol, "Vendedor, Administrador")
	configIgual(t, "rutas", u.Rutas, []string{"Norte", "Sur"})
	configIgual(t, "email", u.Email, "")
	ruta := "/api/usuario/" + strconv.FormatInt(u.ID, 10)

	// La clave guardada sirve para entrar.
	client.PostJSON("/api/auth/login", map[string]string{"email": "rosa", "password": "secreto"}).AssertOK()

	// Sin rutaIds no se tocan las rutas; sin contraseña se queda la de antes.
	e := client.WithToken(admin).PutJSON(ruta, map[string]any{"nombre": "Rosa", "nombreUsuario": "rosa",
		"rolId": adminU.RolId, "activo": false}).AssertOK().JSON[usuarioPrueba]()
	configIgual(t, "roles", e.RolIDs, []int64{adminU.RolId})
	configIgual(t, "rutas intactas", len(e.RutaIDs), 2)
	if e.Activo {
		t.Fatal("debió quedar desactivado")
	}
	adicionales, _ := db.SelectOne[int](ctx, "select count(*) from UsuarioRoles where UsuarioId = ?", u.ID)
	configIgual(t, "adicionales", adicionales, 0)

	e = client.WithToken(admin).PutJSON(ruta, map[string]any{"nombre": "Rosa", "nombreUsuario": "rosa",
		"rolIds": []int64{adminU.RolId, vendedor.RolId}, "rutaIds": []int64{}, "password": "otra123"}).
		AssertOK().JSON[usuarioPrueba]()
	configIgual(t, "sin rutas", len(e.Rutas), 0)
	configIgual(t, "roles 2", e.RolIDs, []int64{adminU.RolId, vendedor.RolId})
	client.PostJSON("/api/auth/login", map[string]string{"email": "rosa", "password": "otra123"}).AssertOK()

	client.WithToken(admin).PutJSON("/api/usuario/999999", map[string]any{"nombre": "x", "nombreUsuario": "xyz", "rolId": 1}).
		AssertStatus(404).AssertJSONPath("message", "No existe el usuario 999999")

	// Perfil y contraseña propios.
	rosa := models.Usuario{ID: u.ID}
	propio := token(t, rosa)
	client.WithToken(propio).PutJSON("/api/perfil", map[string]any{"nombre": "Rosa M", "email": "", "dni": "",
		"telefono": "  ", "foto": "uploads/rosa.png"}).AssertOK().
		AssertJSONPath("nombre", "Rosa M").AssertJSONPath("telefono", nil).AssertJSONPath("foto", "uploads/rosa.png")
	client.WithToken(propio).PutJSON("/api/perfil/password", map[string]any{"passwordActual": "mala", "passwordNueva": "nueva123"}).
		AssertStatus(400).AssertJSONPath("message", "La contraseña actual no es correcta")
	client.WithToken(propio).PutJSON("/api/perfil/password", map[string]any{"passwordActual": "otra123", "passwordNueva": "otra123"}).
		AssertStatus(400).AssertJSONPath("errors.0", "La nueva contraseña debe ser distinta a la actual")
	client.WithToken(propio).PutJSON("/api/perfil/password", map[string]any{"passwordActual": "otra123", "passwordNueva": "nueva123"}).
		AssertNoContent()
	hash, _ := db.SelectOne[string](ctx, "select PasswordHash from Usuarios where Id = ?", u.ID)
	if !sesion.Coincide(hash, "nueva123") {
		t.Fatal("la clave nueva no quedó guardada")
	}
}

func configIgual[T any](t *testing.T, que string, obtenido, esperado T) {
	t.Helper()
	if !reflect.DeepEqual(obtenido, esperado) {
		t.Fatalf("%s = %v, se esperaba %v", que, obtenido, esperado)
	}
}
