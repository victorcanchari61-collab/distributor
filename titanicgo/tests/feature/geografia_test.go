package feature_test

import (
	"strconv"
	"testing"

	"go.laravel.com/db"

	"app/models"
	"app/support/net"
	"app/tests"
)

func TestUbigeoListaDistritosConSuDepartamento(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	admin := token(t, conUsuario(t, ctx, "Administrador"))

	dep := models.Departamento{Codigo: "15", Nombre: "LIMA"}
	crear(t, ctx, &dep)
	prov := models.Provincia{Codigo: "1501", Nombre: "LIMA", DepartamentoId: dep.ID}
	crear(t, ctx, &prov)
	crear(t, ctx, &models.Distrito{Codigo: "150101", Nombre: "LIMA", ProvinciaId: prov.ID})

	client.WithToken(admin).GetJSON("/api/ubigeo/distritos?provinciaId="+strconv.FormatInt(prov.ID, 10)).
		AssertOK().AssertJSONCount("", 1).AssertJSONPath("0.departamentoId", float64(dep.ID))
	client.WithToken(admin).GetJSON("/api/ubigeo/provincias?departamentoId=x").
		AssertStatus(400).AssertJSONPath("errors.departamentoId.0", "The value 'x' is not valid.")
	client.GetJSON("/api/ubigeo/departamentos").AssertStatus(401)
}

func TestRutaNoRepiteNombreYSeDesactiva(t *testing.T) {
	client := tests.New(t)
	admin := token(t, conUsuario(t, client.Context(), "Administrador"))

	creada := client.WithToken(admin).PostJSON("/api/ruta", map[string]any{"nombre": " Norte "}).
		AssertStatus(201).AssertJSONPath("nombre", "Norte").AssertJSONPath("vendedores", []any{}).JSON[conID]()
	client.WithToken(admin).PostJSON("/api/ruta", map[string]any{"nombre": "Norte"}).
		AssertStatus(409).AssertJSONPath("message", "Ya existe una ruta con ese nombre")
	client.WithToken(admin).PostJSON("/api/ruta", map[string]any{"nombre": ""}).
		AssertStatus(400).AssertJSONPath("errors.0", "Falta el nombre")
	client.WithToken(admin).PutJSON("/api/ruta/"+strconv.FormatInt(creada.ID, 10), map[string]any{"nombre": "Norte", "activo": false}).
		AssertOK().AssertJSONPath("activo", false)
}

func TestRutaLaVeQuienVeDespachos(t *testing.T) {
	client := tests.New(t)
	despachador := token(t, conUsuario(t, client.Context(), "Despachador", [2]string{"tms.despachos", "ver"}))

	client.WithToken(despachador).GetJSON("/api/ruta").AssertOK()
	client.WithToken(despachador).GetJSON("/api/ruta/1").AssertStatus(403).AssertJSONPath("submodulo", "tms.rutas")
}

func TestListaPrecioEscalonesYPredeterminada(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	admin := token(t, conUsuario(t, ctx, "Administrador"))

	unidad := conUnidad(t, ctx, "KG", "Kilo", true)
	referencia := net.D("2.5")
	producto := models.Producto{Codigo: "P1", Nombre: "Arroz", UnidadBaseId: unidad, Activo: true,
		StockMinimo: net.DeEntero(0), FechaCreacion: net.Ahora(), PrecioReferencia: &referencia}
	crear(t, ctx, &producto)
	saco := models.ProductoPresentacion{ProductoId: producto.ID, UnidadId: unidad, Nombre: "Saco", Factor: net.D("50"),
		EsVenta: true, Activo: true}
	crear(t, ctx, &saco)

	// La primera lista es la predeterminada aunque no lo pidan.
	primera := client.WithToken(admin).PostJSON("/api/listaprecio", map[string]any{"nombre": "Minorista"}).
		AssertStatus(201).AssertJSONPath("esPredeterminada", true).JSON[conID]()
	segunda := client.WithToken(admin).PostJSON("/api/listaprecio", map[string]any{"nombre": "Mayorista"}).
		AssertStatus(201).AssertJSONPath("esPredeterminada", false).JSON[conID]()
	lista := "/api/listaprecio/" + strconv.FormatInt(primera.ID, 10)

	presentacion := saco.ID
	client.WithToken(admin).PutJSON(lista+"/precios", map[string]any{"precios": []map[string]any{
		{"presentacionId": presentacion, "precio": 100},
		{"presentacionId": presentacion, "precio": 90, "cantidadMinima": 10},
	}}).AssertOK().AssertJSONCount("", 2).AssertJSONPath("0.precioUnidadBase", 2)
	// Repetir presentación y cantidad mínima actualiza, no duplica.
	client.WithToken(admin).PutJSON(lista+"/precios", map[string]any{"precios": []map[string]any{
		{"presentacionId": presentacion, "precio": 95, "cantidadMinima": 10},
	}}).AssertOK().AssertJSONCount("", 2)

	conPresentacion := "?presentacionId=" + strconv.FormatInt(presentacion, 10)
	client.WithToken(admin).GetJSON(lista+"/resolver"+conPresentacion+"&cantidad=12").AssertOK().AssertJSONPath("precio", 95)
	client.WithToken(admin).GetJSON(lista+"/resolver"+conPresentacion+"&cantidad=3").AssertOK().AssertJSONPath("precio", 100)
	client.WithToken(admin).GetJSON("/api/listaprecio/precio-venta"+conPresentacion).
		AssertOK().AssertJSONPath("origen", "REFERENCIA").AssertJSONPath("precio", 125)

	client.WithToken(admin).DeleteJSON(lista).AssertStatus(400)
	client.WithToken(admin).PatchJSON("/api/listaprecio/"+strconv.FormatInt(segunda.ID, 10)+"/predeterminada", nil).
		AssertOK().AssertJSONPath("esPredeterminada", true)

	predeterminadas, err := db.Select[int64](ctx, "select Id from ListasPrecio where EsPredeterminada = 1")
	if err != nil {
		t.Fatal(err)
	}
	if len(predeterminadas) != 1 || predeterminadas[0] != segunda.ID {
		t.Fatalf("predeterminadas = %v", predeterminadas)
	}
}
