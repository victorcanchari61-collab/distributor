package feature_test

import (
	"strconv"
	"strings"
	"testing"

	"go.laravel.com/db"

	"app/tests"
)

type empleadoPrueba struct {
	ID             int64   `json:"id"`
	TipoDoc        string  `json:"tipoDoc"`
	NombreCompleto string  `json:"nombreCompleto"`
	Telefono       *string `json:"telefono"`
	Activo         bool    `json:"activo"`
	FechaCreacion  string  `json:"fechaCreacion"`
	UsuarioID      *int64  `json:"usuarioId"`
	Usuario        *string `json:"usuario"`
}

func TestEmpleadoSeCreaEditaDesactivaYSeBorraComoDotNet(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	admin := token(t, conUsuario(t, ctx, "Administrador"))

	client.WithToken(admin).PostJSON("/api/empleado", map[string]any{"documento": "", "tipoDoc": "DNI", "nombres": "",
		"apellidos": "x", "email": "a@", "sueldoSemanal": -1, "fechaIngreso": "2026-09-10", "fechaCese": "2026-09-01"}).
		AssertStatus(400).AssertJSONPath("errors", []any{"Falta el documento", "El documento tiene entre 3 y 15 caracteres",
		"El DNI debe tener 8 dígitos", "Faltan los nombres", "'Email' no es una dirección de correo electrónico válida.",
		"El sueldo semanal no puede ser negativo", "La fecha de cese no puede ser anterior a la de ingreso"})

	r := client.WithToken(admin).PostJSON("/api/empleado", map[string]any{"documento": "12345678", "nombres": " Ana ",
		"apellidos": "Ríos", "telefono": "  ", "sueldoSemanal": 350.456, "fechaIngreso": "2026-09-01"})
	r.AssertStatus(201).AssertJSONPath("tipoDoc", "DNI").AssertJSONPath("nombreCompleto", "Ana Ríos").
		AssertJSONPath("telefono", nil).AssertJSONPath("sueldoSemanal", 350.46).AssertJSONPath("usuarioId", nil)
	e := r.JSON[empleadoPrueba]()
	ruta := "/api/empleado/" + strconv.FormatInt(e.ID, 10)
	if !strings.HasSuffix(strings.Join(r.Header["Location"], ""), ruta) || !strings.HasSuffix(e.FechaCreacion, "Z") {
		t.Fatalf("Location %v, fechaCreacion %q", r.Header["Location"], e.FechaCreacion)
	}
	client.WithToken(admin).PostJSON("/api/empleado", map[string]any{"documento": "12345678", "nombres": "B", "apellidos": "C"}).
		AssertStatus(409).AssertJSONPath("message", "Ya existe un empleado con ese documento")

	client.WithToken(admin).PutJSON(ruta, map[string]any{"documento": "AB-1", "nombres": "Ana", "apellidos": "Ríos",
		"activo": true}).AssertOK().AssertJSONPath("tipoDoc", "CODIGO").AssertJSONPath("sueldoSemanal", nil)
	client.WithToken(admin).PatchJSON(ruta+"/desactivar", nil).AssertOK().AssertJSONPath("activo", false)
	client.WithToken(admin).PatchJSON(ruta+"/activar", nil).AssertOK().AssertJSONPath("activo", true)
	client.WithToken(admin).Get("/api/empleado/999999").AssertStatus(404).
		AssertJSONPath("message", "No existe el empleado 999999")

	// Quien administra usuarios elige la ficha sin entrar al módulo de empleados.
	usuarios := conUsuario(t, ctx, "Usuarios", [2]string{"config.usuarios", "ver"})
	if _, err := db.Exec(ctx, "update Usuarios set EmpleadoId = ? where Id = ?", e.ID, usuarios.ID); err != nil {
		t.Fatal(err)
	}
	client.WithToken(token(t, usuarios)).Get("/api/empleado/opciones").AssertOK().AssertJSONCount("", 1).
		AssertJSONPath("0.usuarioId", usuarios.ID)
	client.WithToken(token(t, usuarios)).Get("/api/empleado").AssertStatus(403)

	client.WithToken(admin).DeleteJSON(ruta, nil).AssertStatus(409).AssertJSONPath("message",
		"La cuenta de Usuarios usa esta ficha. Quítale el empleado a ese usuario, o desactiva la ficha en vez de eliminarla.")

	conEmpresaActiva(t, ctx)
	p := client.WithToken(admin).Get("/api/empleado/pdf")
	if !strings.HasPrefix(strings.Join(p.Header["Content-Disposition"], ""), "attachment; filename=empleados-") ||
		!strings.Contains(textoPdf(t, p.Body), "Ríos, Ana") {
		t.Fatalf("pdf de empleados: %d %v", p.Status, p.Header)
	}

	if _, err := db.Exec(ctx, "update Usuarios set EmpleadoId = null where Id = ?", usuarios.ID); err != nil {
		t.Fatal(err)
	}
	client.WithToken(admin).DeleteJSON(ruta, nil).AssertStatus(204)
	client.WithToken(admin).Get(ruta).AssertStatus(404)
}

func TestAsistenciaSeMarcaSeCorrigeConPermisoYSeAnula(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	admin := token(t, conUsuario(t, ctx, "Administrador"))
	soloMarca := token(t, conUsuario(t, ctx, "Marcador", [2]string{"rrhh.asistencia", "crear"}))
	juan := conEmpleado(t, ctx, "Juan", "Pérez", true)
	if _, err := db.Exec(ctx, "update Empleados set FechaIngreso = '2026-09-01', FechaCese = '2026-09-25' where Id = ?", juan); err != nil {
		t.Fatal(err)
	}

	client.WithToken(admin).PostJSON("/api/asistencia", map[string]any{"empleadoId": 0, "fecha": "2999-01-01", "estado": "X"}).
		AssertStatus(400).AssertJSONPath("errors", []any{"Elige el empleado",
		"No se puede marcar asistencia de un día que no ha llegado", "Estado no válido"})
	client.WithToken(admin).PostJSON("/api/asistencia", map[string]any{"empleadoId": juan, "fecha": "2026-09-26", "estado": "FALTA"}).
		AssertStatus(400).AssertJSONPath("message", "Juan Pérez cesó el 25/09/2026: el 26/09/2026 ya no trabajaba")

	marca := client.WithToken(admin).PostJSON("/api/asistencia", map[string]any{"empleadoId": juan,
		"fecha": "2026-09-08T15:30:00", "estado": "PRESENTE", "observacion": " temprano "}).AssertOK().
		AssertJSONPath("fecha", "2026-09-08T00:00:00").AssertJSONPath("observacion", "temprano").
		AssertJSONPath("usuario", "Administrador").JSON[struct {
		ID int64 `json:"id"`
	}]()
	client.WithToken(admin).PostJSON("/api/asistencia", map[string]any{"empleadoId": juan, "fecha": "2026-09-08", "estado": "FALTA"}).
		AssertStatus(409).AssertJSONPath("message", "Ya hay una marca de Juan Pérez para el 08/09/2026. Anúlala primero si está mal.")

	// El pase de lista que solo agrega no pide editar; el que corrige, sí.
	dia := map[string]any{"fecha": "2026-09-08", "marcas": []map[string]any{{"empleadoId": juan, "estado": "TARDANZA"}}}
	client.WithToken(soloMarca).PostJSON("/api/asistencia/dia", dia).AssertStatus(403).
		AssertJSONPath("message", "No tienes permiso para corregir la marca de Juan Pérez")
	client.WithToken(soloMarca).PostJSON("/api/asistencia/dia", map[string]any{"fecha": "2026-09-09",
		"marcas": []map[string]any{{"empleadoId": juan, "estado": "FALTA"}}}).AssertOK().
		AssertJSONPath("creadas", float64(1)).AssertJSONPath("corregidas", float64(0))
	client.WithToken(admin).PostJSON("/api/asistencia/dia", dia).AssertOK().AssertJSONPath("corregidas", float64(1))
	client.WithToken(admin).PostJSON("/api/asistencia/dia", dia).AssertOK().AssertJSONPath("corregidas", float64(0))

	client.WithToken(admin).Get("/api/asistencia/resumen?desde=2026-09-01&hasta=2026-09-30").AssertOK().
		AssertJSONPath("tardanzas", float64(1)).AssertJSONPath("faltas", float64(1))

	ruta := "/api/asistencia/" + strconv.FormatInt(marca.ID, 10)
	client.WithToken(admin).PatchJSON(ruta+"/anular", nil).AssertOK().AssertJSONPath("anulado", true)
	client.WithToken(admin).PatchJSON(ruta+"/anular", nil).AssertStatus(400).AssertJSONPath("message", "Esta marca ya está anulada")
	client.WithToken(admin).PutJSON(ruta, map[string]any{"estado": "FALTA"}).AssertStatus(400).
		AssertJSONPath("message", "Esta marca está anulada: no se puede editar")

	conEmpresaActiva(t, ctx)
	client.WithToken(admin).Get("/api/asistencia/pdf?desde=2026-09-30&hasta=2026-09-01").AssertStatus(400).
		AssertJSONPath("message", "La fecha final es anterior a la inicial")
	p := client.WithToken(admin).Get("/api/asistencia/pdf?desde=2026-09-01&hasta=2026-09-30&empleadoId=" + strconv.FormatInt(juan, 10))
	nombre := "asistencia-2026-09-juan-perez.pdf"
	assertPdf(t, p.Status, p.Header, p.Body, nombre, "ASISTENCIA DEL MES", "SEPTIEMBRE 2026", "SOLO: Juan Pérez")
}

func TestFeriadoSeCreaMueveYBorra(t *testing.T) {
	client := tests.New(t)
	admin := token(t, conUsuario(t, client.Context(), "Administrador"))

	client.WithToken(admin).PostJSON("/api/feriado", map[string]any{"fecha": "2026-09-10", "nombre": " "}).
		AssertStatus(400).AssertJSONPath("errors", []any{"Falta el nombre"})
	f := client.WithToken(admin).PostJSON("/api/feriado", map[string]any{"fecha": "2026-09-10T08:00:00", "nombre": " Patrono "}).
		AssertOK().AssertJSONPath("fecha", "2026-09-10T00:00:00").AssertJSONPath("nombre", "Patrono").JSON[struct {
		ID int64 `json:"id"`
	}]()
	client.WithToken(admin).PostJSON("/api/feriado", map[string]any{"fecha": "2026-09-10", "nombre": "Otro"}).
		AssertStatus(409).AssertJSONPath("message", "Ya hay un feriado registrado ese día")

	ruta := "/api/feriado/" + strconv.FormatInt(f.ID, 10)
	client.WithToken(admin).PutJSON(ruta, map[string]any{"fecha": "2026-09-11", "nombre": "Movido"}).AssertOK().
		AssertJSONPath("fecha", "2026-09-11T00:00:00")
	client.WithToken(admin).Get("/api/feriado").AssertOK().AssertJSONCount("", 1).AssertJSONPath("0.nombre", "Movido")
	client.WithToken(admin).DeleteJSON(ruta, nil).AssertStatus(204)
	client.WithToken(admin).DeleteJSON(ruta, nil).AssertStatus(404).AssertJSONPath("message", "No existe el feriado "+strconv.FormatInt(f.ID, 10))
}
