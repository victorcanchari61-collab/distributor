package feature_test

import (
	"context"
	"strconv"
	"testing"

	"go.laravel.com/db"

	"app/models"
	"app/support/net"
	"app/support/zona"
	"app/tests"
)

func conClienteDeRuta(t *testing.T, ctx context.Context, nombre string, ruta int64) models.Cliente {
	t.Helper()
	c := models.Cliente{Documento: nombre, TipoDoc: "DNI", Nombre: nombre, Activo: true, RutaId: &ruta, FechaCreacion: net.Ahora()}
	crear(t, ctx, &c)
	return c
}

func diaDePeru(dias int, hora string) string {
	return zona.Hoy().AddDate(0, 0, dias).Format("2006-01-02") + "T" + hora + ":00"
}

func TestSeguimientoRegistraGestionYCumpleLaProgramadaAnterior(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	admin := token(t, conUsuario(t, ctx, "Administrador"))
	ana := conClienteDeRuta(t, ctx, "Ana", conRuta(t, ctx, "Norte").ID)
	gestiones := "/api/crm/seguimiento/" + strconv.FormatInt(ana.ID, 10) + "/gestiones"

	client.WithToken(admin).PostJSON(gestiones, map[string]any{"tipoContacto": "LLAMADA", "resultado": "SEGUIMIENTO",
		"comentario": "  hola  ", "proximaAccion": " Cotizar ", "proximoSeguimiento": diaDePeru(1, "10:00")}).AssertOK().
		AssertJSONPath("comentario", "hola").AssertJSONPath("proximaAccion", "Cotizar").
		AssertJSONPath("seguimientoEstado", "PROGRAMADO").AssertJSONPath("proximoTipoContacto", "LLAMADA")
	uno, err := db.SelectOne[int64](ctx, "select Id from GestionesCliente where ClienteId = ?", ana.ID)
	if err != nil {
		t.Fatal(err)
	}

	// Programar otro contacto da por cumplido el anterior.
	client.WithToken(admin).PostJSON(gestiones, map[string]any{"tipoContacto": "WHATSAPP", "resultado": "OPORTUNIDAD",
		"proximoSeguimiento": diaDePeru(3, "15:30"), "proximoTipoContacto": "VISITA"}).AssertOK()
	client.WithToken(admin).GetJSON(gestiones).AssertOK().AssertJSONCount("items", 2).
		AssertJSONPath("items.1.seguimientoEstado", "CUMPLIDO").AssertJSONPath("proximaGestion.tipoContacto", "WHATSAPP").
		AssertJSONPath("totalAnio", 2)

	client.WithToken(admin).PutJSON("/api/crm/seguimiento/gestiones/"+strconv.FormatInt(uno, 10)+"/reprogramar",
		map[string]any{"proximoSeguimiento": diaDePeru(2, "09:00")}).
		AssertStatus(400).AssertJSONPath("message", "Solo se puede reprogramar un contacto que sigue programado")
	client.WithToken(admin).GetJSON("/api/crm/seguimiento/agenda?todos=true").AssertOK().
		AssertJSONPath("proximos", 1).AssertJSONPath("soloMios", false)

	auditadas, err := db.SelectOne[int](ctx, "select count(*) from Auditoria where Entidad = 'GestionCliente'")
	if err != nil {
		t.Fatal(err)
	}
	if auditadas != 3 {
		t.Fatalf("auditoría: %d registros, se esperaban 3", auditadas)
	}
}

func TestSeguimientoValidaComoDotNet(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	admin := token(t, conUsuario(t, ctx, "Administrador"))
	ana := conClienteDeRuta(t, ctx, "Ana", conRuta(t, ctx, "Norte").ID)
	gestiones := "/api/crm/seguimiento/" + strconv.FormatInt(ana.ID, 10) + "/gestiones"

	client.WithToken(admin).PostJSON(gestiones, map[string]any{}).AssertStatus(400).
		AssertJSONPath("message", "Error de validación")
	client.WithToken(admin).PostJSON(gestiones, map[string]any{"tipoContacto": "LLAMADA", "resultado": "OPORTUNIDAD",
		"proximoSeguimiento": diaDePeru(-1, "10:00")}).
		AssertStatus(400).AssertJSONPath("message", "El día del próximo seguimiento no puede ser anterior a hoy")
	client.WithToken(admin).PostJSON("/api/crm/seguimiento/999999/gestiones", map[string]any{"tipoContacto": "LLAMADA",
		"resultado": "OPORTUNIDAD"}).AssertStatus(404).AssertJSONPath("message", "Cliente no encontrado")
	client.WithToken(admin).GetJSON("/api/crm/seguimiento/agenda?dias=61").AssertStatus(400).
		AssertJSONPath("message", "Elige entre 0 y 60 días.")
	client.WithToken(admin).GetJSON("/api/crm/seguimiento/"+strconv.FormatInt(ana.ID, 10)+"/ficha?desde=2026-12-10&hasta=2026-12-01").
		AssertStatus(400).AssertJSONPath("message", "El \"desde\" no puede ser después del \"hasta\".")
}

func TestSeguimientoRespetaElAlcanceMisClientes(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	vendedor := conUsuario(t, ctx, "Vendedor", [2]string{"crm.seguimiento", "ver"}, [2]string{"crm.seguimiento", "crear"})
	if _, err := db.Exec(ctx, "insert into RolAlcances (RolId, Submodulo, Alcance) values (?, 'crm.seguimiento', 'misclientes')",
		vendedor.RolId); err != nil {
		t.Fatal(err)
	}
	mia, ajena := conRuta(t, ctx, "Mía"), conRuta(t, ctx, "Ajena")
	conRutaACargo(t, ctx, vendedor.ID, mia.ID)
	propio, otro := conClienteDeRuta(t, ctx, "Propio", mia.ID), conClienteDeRuta(t, ctx, "Otro", ajena.ID)
	tk := token(t, vendedor)

	client.WithToken(tk).GetJSON("/api/crm/seguimiento/"+strconv.FormatInt(propio.ID, 10)+"/ficha").AssertOK().
		AssertJSONPath("cliente.nombre", "Propio").AssertJSONPath("cliente.tipo", "Persona").AssertJSONCount("meses", 24)
	client.WithToken(tk).GetJSON("/api/crm/seguimiento/"+strconv.FormatInt(otro.ID, 10)+"/ficha").
		AssertStatus(403).AssertJSONPath("message", "Este cliente no es de tus rutas")
	client.WithToken(tk).PostJSON("/api/crm/seguimiento/"+strconv.FormatInt(otro.ID, 10)+"/gestiones",
		map[string]any{"tipoContacto": "LLAMADA", "resultado": "OPORTUNIDAD"}).AssertStatus(403)
	// Sin permiso de editar no se reprograma.
	client.WithToken(tk).PutJSON("/api/crm/seguimiento/gestiones/1/reprogramar", map[string]any{}).
		AssertStatus(403).AssertJSONPath("submodulo", "crm.seguimiento").AssertJSONPath("accion", "editar")
	client.WithToken(tk).GetJSON("/api/crm/caida").AssertStatus(403)
}
