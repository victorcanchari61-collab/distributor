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

// conUnidad da de alta una unidad de medida para los productos de prueba.
func conUnidad(t *testing.T, ctx context.Context, codigo, nombre string, activa bool) int64 {
	t.Helper()
	u := models.UnidadMedida{Codigo: codigo, Nombre: nombre, Tipo: "CANTIDAD", Activo: activa, FechaCreacion: net.Ahora()}
	if err := model.Create(ctx, &u); err != nil {
		t.Fatal(err)
	}
	return u.ID
}

type productoCreado struct {
	ID             int64 `json:"id"`
	Presentaciones []struct {
		ID                  int64 `json:"id"`
		EsBase              bool  `json:"esBase"`
		PredeterminadaVenta bool  `json:"predeterminadaVenta"`
	} `json:"presentaciones"`
}

func TestProductoNaceConSuPresentacionBaseYRespetaLasReglas(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	admin := token(t, conUsuario(t, ctx, "Administrador"))
	kg := conUnidad(t, ctx, "KG", "Kilogramo", true)
	sac := conUnidad(t, ctx, "SAC", "Saco", true)
	conUnidad(t, ctx, "OFF", "Apagada", false)

	creado := client.WithToken(admin).PostJSON("/api/producto", map[string]any{
		"codigo": " arr-1 ", "nombre": " Arroz ", "unidadBaseId": kg, "stockMinimo": 5,
		"presentaciones": []map[string]any{{"nombre": "Saco 50", "unidadId": sac, "factor": 50, "predeterminadaVenta": true}},
	}).AssertStatus(201).
		AssertJSONPath("codigo", "ARR-1").AssertJSONPath("nombre", "Arroz").AssertJSONPath("unidadBase", "KG").
		AssertJSONPath("presentaciones.0.nombre", "Kilogramo").AssertJSONPath("presentaciones.0.esBase", true).
		AssertJSONPath("presentaciones.0.predeterminadaVenta", false).AssertJSONPath("presentaciones.0.predeterminadaCompra", true).
		AssertJSONPath("presentaciones.1.predeterminadaVenta", true).
		JSON[productoCreado]()
	id := strconv.FormatInt(creado.ID, 10)
	saco := strconv.FormatInt(creado.Presentaciones[1].ID, 10)
	base := strconv.FormatInt(creado.Presentaciones[0].ID, 10)

	client.WithToken(admin).PostJSON("/api/producto", map[string]any{"codigo": "ARR-1", "nombre": "Otro", "unidadBaseId": kg}).
		AssertStatus(409).AssertJSONPath("message", "Ya existe un producto con ese código")
	client.WithToken(admin).PostJSON("/api/producto", map[string]any{}).
		AssertStatus(400).AssertJSONPath("errors.0", "'Codigo' no debería estar vacío.").
		AssertJSONPath("errors.2", "Elige la unidad base del producto")
	client.WithToken(admin).PostJSON("/api/producto", map[string]any{"codigo": "X", "nombre": "X", "unidadBaseId": 999}).
		AssertStatus(400).AssertJSONPath("message", "La unidad indicada no existe")
	client.WithToken(admin).PostJSON("/api/producto", map[string]any{"codigo": "X", "nombre": "X", "unidadBaseId": kg,
		"presentaciones": []map[string]any{{"nombre": "Uno", "unidadId": kg, "factor": 1}}}).
		AssertStatus(400).AssertJSONPath("message", "La presentación 'Uno' tiene factor 1: esa ya es la presentación base (Kilogramo).")

	// Presentaciones: no repiten factor, la base no cambia de factor ni se borra.
	client.WithToken(admin).PostJSON("/api/producto/"+id+"/presentaciones", map[string]any{"nombre": "Otro saco", "unidadId": sac, "factor": 50}).
		AssertStatus(409).AssertJSONPath("message", "El producto ya tiene una presentación de factor 50.")
	client.WithToken(admin).PostJSON("/api/producto/"+id+"/presentaciones", map[string]any{"nombre": "Bolsa", "unidadId": sac, "factor": 5, "predeterminadaVenta": true}).
		AssertOK().AssertJSONPath("unidad", "SAC").AssertJSONPath("esBase", false)
	client.WithToken(admin).GetJSON("/api/producto/"+id).
		AssertJSONPath("presentaciones.1.factor", 5).AssertJSONPath("presentaciones.1.predeterminadaVenta", true).
		AssertJSONPath("presentaciones.2.predeterminadaVenta", false).AssertJSONPath("tieneMovimientos", false)
	client.WithToken(admin).PutJSON("/api/producto/presentaciones/"+saco, map[string]any{"nombre": "Saco", "unidadId": sac, "factor": 5}).
		AssertStatus(409).AssertJSONPath("message", "«Bolsa» ya tiene factor 5: dos presentaciones del mismo producto no pueden equivaler a lo mismo.")
	client.WithToken(admin).PutJSON("/api/producto/presentaciones/"+base, map[string]any{"nombre": "Kilo", "unidadId": kg, "factor": 2}).
		AssertStatus(400).AssertJSONPath("message", "La presentación base es la referencia del producto: su factor siempre es 1.")
	client.WithToken(admin).PutJSON("/api/producto/presentaciones/"+base, map[string]any{"nombre": "Kilo", "unidadId": kg, "factor": 1, "activo": false}).
		AssertOK().AssertJSONPath("nombre", "Kilo").AssertJSONPath("activo", true)
	client.WithToken(admin).DeleteJSON("/api/producto/presentaciones/" + base).AssertStatus(400)
	client.WithToken(admin).GetJSON("/api/producto/presentaciones/"+saco+"/convertir?cantidad=2").
		AssertOK().AssertJSONPath("unidadBase", 100)

	// Cambiar la unidad base arrastra la presentación base.
	client.WithToken(admin).PutJSON("/api/producto/"+id, map[string]any{"codigo": "arr-1", "nombre": "Arroz", "unidadBaseId": sac, "activo": false}).
		AssertOK().AssertJSONPath("unidadBase", "SAC").AssertJSONPath("presentaciones.0.nombre", "Saco").AssertJSONPath("activo", false)
	client.WithToken(admin).PatchJSON("/api/producto/"+id+"/activar", nil).AssertOK().AssertJSONPath("activo", true)

	client.WithToken(admin).PostJSON("/api/producto/listar", map[string]any{"buscar": "arroz"}).
		AssertOK().AssertJSONPath("total", 1).AssertJSONPath("items.0.presentaciones.2.factor", 50)
	client.WithToken(admin).GetJSON("/api/producto/resumen").AssertOK().AssertJSONPath("activos", 1).AssertJSONPath("presentaciones", 3)

	client.WithToken(admin).DeleteJSON("/api/producto/presentaciones/" + saco).AssertNoContent()
	client.WithToken(admin).DeleteJSON("/api/producto/" + id).AssertNoContent()
	client.WithToken(admin).GetJSON("/api/producto/"+id).AssertStatus(404).AssertJSONPath("message", "No existe el producto "+id)

	acciones, err := db.Select[string](ctx, "select Accion from Auditoria where Entidad = 'Producto' order by Id")
	if err != nil {
		t.Fatal(err)
	}
	if len(acciones) < 3 || acciones[0] != "CREADO" || acciones[len(acciones)-1] != "ELIMINADO" {
		t.Fatalf("auditoría de Producto = %v", acciones)
	}
}

func TestProductoSinPermisoDeMaestrosNoVeElCosto(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	kg := conUnidad(t, ctx, "KG", "Kilogramo", true)
	admin := token(t, conUsuario(t, ctx, "Administrador"))
	vendedor := token(t, conUsuario(t, ctx, "Vendedor", [2]string{"fact.pedidos", "ver"}))

	client.WithToken(admin).PostJSON("/api/producto", map[string]any{"codigo": "A", "nombre": "A", "unidadBaseId": kg, "costoReferencia": 3.5}).
		AssertStatus(201)
	client.WithToken(admin).GetJSON("/api/producto").AssertOK().AssertJSONPath("0.costoReferencia", 3.5)
	client.WithToken(vendedor).GetJSON("/api/producto").AssertOK().AssertJSONPath("0.costoReferencia", nil)
	client.WithToken(vendedor).PostJSON("/api/producto/listar", map[string]any{}).
		AssertStatus(403).AssertJSONPath("submodulo", "maestros.productos")
}

func TestProductoImportarSaltaLasFilasMalasYCreaLasListasQueHacenFalta(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	conUnidad(t, ctx, "KG", "Kilogramo", true)
	admin := token(t, conUsuario(t, ctx, "Administrador"))

	filas := []map[string]any{
		{"codigo": "p1", "nombre": "Uno", "unidadBaseCodigo": "kg", "presentaciones": []float64{50, 1, 50, 2.5}, "precioContado": 10},
		{"codigo": "P1", "nombre": "Repetido", "unidadBaseCodigo": "KG"},
		{"codigo": "", "nombre": "Sin código"},
		{"codigo": "p2", "nombre": "x", "unidadBaseCodigo": "NOPE"},
		{"codigo": "p3", "nombre": "Sin precios", "unidadBaseCodigo": "KG"},
	}
	client.WithToken(admin).PostJSON("/api/producto/importar", map[string]any{"filas": filas}).
		AssertOK().AssertJSONPath("creados", 2).AssertJSONPath("omitidos", 3).
		AssertJSONPath("errores.0.motivo", "El código se repite dentro del archivo").
		AssertJSONPath("errores.1.motivo", "Falta el código").
		AssertJSONPath("errores.2.motivo", "No existe la unidad 'NOPE'")

	nombres, err := db.Select[string](ctx, `select pr.Nombre from ProductoPresentaciones pr
		join Productos p on p.Id = pr.ProductoId where p.Codigo = 'P1' order by pr.Factor`)
	if err != nil {
		t.Fatal(err)
	}
	if len(nombres) != 3 || nombres[1] != "2.5 KG" || nombres[2] != "50 KG" {
		t.Fatalf("presentaciones importadas = %v", nombres)
	}
	listas, err := db.Select[string](ctx, "select Nombre from ListasPrecio order by Id")
	if err != nil {
		t.Fatal(err)
	}
	if len(listas) != 1 || listas[0] != "Contado" {
		t.Fatalf("listas = %v", listas)
	}

	client.WithToken(admin).PostJSON("/api/producto/importar", map[string]any{"actualizarExistentes": true,
		"filas": []map[string]any{{"codigo": "p1", "nombre": "Uno nuevo", "unidadBaseCodigo": "KG", "precioContado": 12, "precioMayorista": 9}}}).
		AssertOK().AssertJSONPath("actualizados", 1)
	precios, err := db.Select[string](ctx, `select concat(l.Nombre, '=', round(x.Precio, 2)) from Precios x
		join ListasPrecio l on l.Id = x.ListaPrecioId order by l.Id`)
	if err != nil {
		t.Fatal(err)
	}
	if len(precios) != 2 || precios[0] != "Contado=12.00" || precios[1] != "Mayorista=9.00" {
		t.Fatalf("precios = %v", precios)
	}
}
