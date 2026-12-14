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

type conID struct {
	ID int64 `json:"id"`
}

func TestProveedorSeCreaEditaDesactivaYElimina(t *testing.T) {
	client := tests.New(t)
	admin := token(t, conUsuario(t, client.Context(), "Administrador"))

	creado := client.WithToken(admin).PostJSON("/api/proveedor", map[string]any{"documento": "20123456789", "nombre": "Distribuidora Sur", "email": "ventas@sur.pe"}).
		AssertStatus(201).AssertJSONPath("tipoDoc", "RUC").AssertJSONPath("email", "ventas@sur.pe").JSON[conID]()
	ruta := "/api/proveedor/" + strconv.FormatInt(creado.ID, 10)
	client.WithToken(admin).GetJSON(ruta).AssertOK().AssertJSONPath("codigo", "PRV"+padID(creado.ID))

	client.WithToken(admin).PostJSON("/api/proveedor", map[string]any{"documento": "20123456789", "nombre": "Otro"}).
		AssertStatus(409).AssertJSONPath("message", "Ya existe un proveedor con ese documento")
	client.WithToken(admin).PostJSON("/api/proveedor", map[string]any{"documento": "123", "tipoDoc": "DNI", "nombre": "x"}).
		AssertStatus(400).AssertJSONPath("errors.0", "El DNI debe tener 8 dígitos")

	client.WithToken(admin).PatchJSON(ruta+"/desactivar", nil).AssertOK().AssertJSONPath("activo", false)
	client.WithToken(admin).PatchJSON(ruta+"/activar", nil).AssertOK().AssertJSONPath("activo", true)
	client.WithToken(admin).DeleteJSON(ruta).AssertStatus(204)
	client.WithToken(admin).GetJSON(ruta).AssertStatus(404).AssertJSONPath("message", "Proveedor no encontrado")
}

func TestProveedorImportarInformaCadaFila(t *testing.T) {
	client := tests.New(t)
	admin := token(t, conUsuario(t, client.Context(), "Administrador"))

	client.WithToken(admin).PostJSON("/api/proveedor/importar", map[string]any{"filas": []map[string]any{
		{"documento": "12345678", "nombre": "Uno", "email": "Bodega"},
		{"documento": "12345678", "nombre": "Repetido"},
		{"documento": "1", "nombre": "Malo"},
	}}).AssertOK().
		AssertJSONPath("creados", 1).AssertJSONPath("omitidos", 2).
		AssertJSONPath("errores.0.motivo", "El documento se repite dentro del archivo").
		AssertJSONPath("errores.1.fila", 3)

	rubro, err := db.SelectOne[string](client.Context(), "select Rubro from Proveedores where Documento = '12345678'")
	if err != nil || rubro != "Bodega" {
		t.Fatalf("lo que no es correo pasa a rubro: %q, %v", rubro, err)
	}
}

func TestCategoriaMarcaYUnidadEnUsoNoSeEliminan(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	admin := token(t, conUsuario(t, ctx, "Administrador"))

	cat := client.WithToken(admin).PostJSON("/api/categoria", map[string]any{"nombre": " Bebidas "}).
		AssertStatus(201).AssertJSONPath("nombre", "Bebidas").JSON[conID]()
	marca := client.WithToken(admin).PostJSON("/api/marca", map[string]any{"nombre": "Sol"}).AssertStatus(201).JSON[conID]()
	unidad := client.WithToken(admin).PostJSON("/api/unidad", map[string]any{"codigo": " lt ", "nombre": "Litro", "tipo": "VOLUMEN"}).
		AssertStatus(201).AssertJSONPath("codigo", "LT").JSON[conID]()
	client.WithToken(admin).PostJSON("/api/unidad", map[string]any{"codigo": "LT", "nombre": "Otro", "tipo": "VOLUMEN"}).AssertStatus(409)
	client.WithToken(admin).PostJSON("/api/unidad", map[string]any{"codigo": "X", "nombre": "X", "tipo": "OTRO"}).
		AssertStatus(400).AssertJSONPath("errors.0", "El tipo debe ser CONTEO, PESO o VOLUMEN")

	crear(t, ctx, &models.Producto{Codigo: "P1", Nombre: "Agua", CategoriaId: &cat.ID, MarcaId: &marca.ID,
		UnidadBaseId: unidad.ID, Activo: true, FechaCreacion: net.Ahora()})

	client.WithToken(admin).DeleteJSON("/api/categoria/"+strconv.FormatInt(cat.ID, 10)).
		AssertStatus(400).AssertJSONPath("message", "La categoría tiene 1 producto(s). Desactívala en vez de eliminarla.")
	client.WithToken(admin).DeleteJSON("/api/marca/" + strconv.FormatInt(marca.ID, 10)).AssertStatus(400)
	client.WithToken(admin).DeleteJSON("/api/unidad/"+strconv.FormatInt(unidad.ID, 10)).
		AssertStatus(400).AssertJSONPath("message", "La unidad se usa en 1 producto(s) o presentación(es). Desactívala en vez de eliminarla.")
	client.WithToken(admin).GetJSON("/api/unidad/"+strconv.FormatInt(unidad.ID, 10)).AssertOK().AssertJSONPath("usos", 1)
	client.WithToken(admin).PutJSON("/api/categoria/"+strconv.FormatInt(cat.ID, 10), map[string]any{"nombre": "Bebidas", "activo": false}).
		AssertOK().AssertJSONPath("activo", false).AssertJSONPath("productos", 1)
}

func TestCatalogoPublicoNoPideSesionYMuestraPreciosDeLaLista(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	telefono := " 999 "
	crear(t, ctx, &models.Empresa{Ruc: "20000000001", RazonSocial: "Razón SAC", NombreComercial: "Titanic",
		Telefono: &telefono, Activa: true, FechaCreacion: net.Ahora()})
	unidad := models.UnidadMedida{Codigo: "UND", Nombre: "Unidad", Tipo: "CONTEO", Activo: true, DelSistema: true, FechaCreacion: net.Ahora()}
	crear(t, ctx, &unidad)
	producto := models.Producto{Codigo: "P1", Nombre: "Arroz", UnidadBaseId: unidad.ID, Activo: true, FechaCreacion: net.Ahora()}
	crear(t, ctx, &producto)
	crear(t, ctx, &models.Producto{Codigo: "P2", Nombre: "Sin precio", UnidadBaseId: unidad.ID, Activo: true, FechaCreacion: net.Ahora()})
	saco := models.ProductoPresentacion{ProductoId: producto.ID, UnidadId: unidad.ID, Nombre: "Saco", Factor: net.D("4"),
		EsCompra: true, EsVenta: true, Activo: true}
	crear(t, ctx, &saco)
	lista := models.ListaPrecio{Nombre: "General", EsPredeterminada: true, Activo: true, FechaCreacion: net.Ahora()}
	crear(t, ctx, &lista)
	crear(t, ctx, &models.PrecioProducto{ListaPrecioId: lista.ID, PresentacionId: saco.ID, Precio: net.D("10.00"),
		CantidadMinima: net.D("1"), Activo: true, FechaActualizacion: net.Ahora()})
	crear(t, ctx, &models.PrecioProducto{ListaPrecioId: lista.ID, PresentacionId: saco.ID, Precio: net.D("9.00"),
		CantidadMinima: net.D("10"), Activo: true, FechaActualizacion: net.Ahora()})

	client.GetJSON("/api/publico/catalogo").AssertOK().
		AssertJSONPath("empresa", "Titanic").AssertJSONPath("telefono", "999").
		AssertJSONCount("productos", 1).
		AssertJSONPath("productos.0.nombre", "Arroz").
		AssertJSONPath("productos.0.precioDesde", 10).
		AssertJSONPath("productos.0.presentaciones.0.precioUnidadBase", 2.5).
		AssertJSONPath("productos.0.presentaciones.0.escalones.0.cantidadMinima", 10).
		AssertJSONMissingPath("productos.0.id")
}

func crear[M any](t *testing.T, ctx context.Context, m *M) {
	t.Helper()
	if err := model.Create(ctx, m); err != nil {
		t.Fatal(err)
	}
}

func padID(id int64) string {
	s := strconv.FormatInt(id, 10)
	for len(s) < 5 {
		s = "0" + s
	}
	return s
}
