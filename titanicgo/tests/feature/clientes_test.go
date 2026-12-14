package feature_test

import (
	"context"
	"strconv"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/support/net"
	"app/tests"
)

func conRuta(t *testing.T, ctx context.Context, nombre string) models.Ruta {
	t.Helper()
	r := models.Ruta{Nombre: nombre, Activo: true, FechaCreacion: net.Ahora()}
	if err := model.Create(ctx, &r); err != nil {
		t.Fatal(err)
	}
	return r
}

func TestClientesSeCreanListanEditanYEliminan(t *testing.T) {
	client := tests.New(t)
	admin := token(t, conUsuario(t, client.Context(), "Administrador"))
	ruta := conRuta(t, client.Context(), "Ruta Norte")

	creado := client.WithToken(admin).PostJSON("/api/cliente", map[string]any{
		"documento": "12345678", "nombre": "Bodega Rosa", "diaVisita": "miércoles", "rutaId": ruta.ID,
		"documentoAlterno": "20123456789", "nombreAlterno": "Rosa SAC",
	}).AssertStatus(201).
		AssertJSONPath("tipoDoc", "DNI").
		AssertJSONPath("tipoDocAlterno", "RUC").
		AssertJSONPath("diaVisita", "MIERCOLES").
		AssertJSONPath("ruta", "Ruta Norte").
		JSON[struct {
		ID     int64  `json:"id"`
		Codigo string `json:"codigo"`
	}]()
	if creado.Codigo != "CLI"+leftPad(creado.ID) {
		t.Fatalf("código = %s", creado.Codigo)
	}
	url := "/api/cliente/" + strconv.FormatInt(creado.ID, 10)

	client.WithToken(admin).PostJSON("/api/cliente", map[string]any{"documento": "12345678", "nombre": "Otra"}).
		AssertStatus(409).AssertJSONPath("message", "Ya existe un cliente con ese documento")
	client.WithToken(admin).PostJSON("/api/cliente", map[string]any{"documento": "12a", "tipoDoc": "XX", "nombre": "", "email": "malo"}).
		AssertStatus(400).
		AssertJSONPath("errors", []string{"El documento debe tener entre 3 y 15 dígitos", "Tipo de documento no válido",
			"Falta el nombre", "'Email' no es una dirección de correo electrónico válida."})

	client.WithToken(admin).PostJSON("/api/cliente/listar", map[string]any{"buscar": "rosa"}).
		AssertOK().AssertJSONPath("total", 1).AssertJSONPath("items.0.nombre", "Bodega Rosa")
	client.WithToken(admin).PostJSON("/api/cliente/listar", map[string]any{"filtros": []map[string]string{{"columna": "activo", "valor": "Inactivo"}}}).
		AssertOK().AssertJSONPath("total", 0)

	client.WithToken(admin).PutJSON(url, map[string]any{"documento": "12345678", "nombre": "Bodega Rosa 2", "activo": true}).
		AssertOK().AssertJSONPath("nombre", "Bodega Rosa 2").AssertJSONPath("rutaId", nil)
	client.WithToken(admin).PatchJSON(url+"/desactivar", nil).AssertOK().AssertJSONPath("activo", false)
	client.WithToken(admin).GetJSON("/api/cliente/resumen").AssertOK().AssertJSONPath("desactivados", 1)

	client.WithToken(admin).DeleteJSON(url).AssertNoContent()
	client.WithToken(admin).GetJSON(url).AssertStatus(404).AssertJSONPath("message", "Cliente no encontrado")

	acciones, err := db.Select[string](client.Context(), "select Accion from Auditoria where Entidad = 'Cliente' order by Id")
	if err != nil {
		t.Fatal(err)
	}
	if len(acciones) != 4 || acciones[0] != "CREADO" || acciones[3] != "ELIMINADO" {
		t.Fatalf("auditoría = %v", acciones)
	}
}

func TestClienteDeOtraRutaNoSeTocaConAlcanceMisClientes(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	vendedor := conUsuario(t, ctx, "Vendedor", [2]string{"maestros.clientes", "ver"}, [2]string{"maestros.clientes", "editar"})
	if _, err := db.Exec(ctx, "insert into RolAlcances (RolId, Submodulo, Alcance) values (?, 'maestros.clientes', 'misclientes')", vendedor.RolId); err != nil {
		t.Fatal(err)
	}
	mia, ajena := conRuta(t, ctx, "Mía"), conRuta(t, ctx, "Ajena")
	if _, err := db.Exec(ctx, "insert into UsuarioRutas (UsuarioId, RutaId) values (?, ?)", vendedor.ID, mia.ID); err != nil {
		t.Fatal(err)
	}
	propio := models.Cliente{Documento: "11111111", TipoDoc: "DNI", Nombre: "Propio", RutaId: &mia.ID, FechaCreacion: net.Ahora()}
	otro := models.Cliente{Documento: "22222222", TipoDoc: "DNI", Nombre: "Otro", RutaId: &ajena.ID, FechaCreacion: net.Ahora()}
	for _, c := range []*models.Cliente{&propio, &otro} {
		if err := model.Create(ctx, c); err != nil {
			t.Fatal(err)
		}
	}

	tk := token(t, vendedor)
	client.WithToken(tk).PatchJSON("/api/cliente/"+strconv.FormatInt(propio.ID, 10)+"/activar", nil).AssertOK()
	client.WithToken(tk).PatchJSON("/api/cliente/"+strconv.FormatInt(otro.ID, 10)+"/activar", nil).
		AssertStatus(403).AssertJSONPath("message", "Solo puedes modificar los clientes de tus rutas")
	// Ver, sí: el padrón completo evita dar de alta dos veces a alguien que ya existe.
	client.WithToken(tk).GetJSON("/api/cliente").AssertOK().AssertJSONCount("", 2)
}

func leftPad(id int64) string {
	s := strconv.FormatInt(id, 10)
	for len(s) < 5 {
		s = "0" + s
	}
	return s
}
