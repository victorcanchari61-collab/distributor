package feature_test

import (
	"context"
	"strconv"
	"testing"

	"go.laravel.com/db"

	"app/models"
	"app/support/net"
	"app/tests"
)

func conAlmacen(t *testing.T, ctx context.Context, codigo string) int64 {
	t.Helper()
	a := models.Almacen{Codigo: codigo, Nombre: "Almacén " + codigo, Activo: true, Tipo: "ALMACEN", FechaCreacion: net.Ahora()}
	crear(t, ctx, &a)
	return a.ID
}

type lugarCreado struct {
	ID     int64  `json:"id"`
	Codigo string `json:"codigo"`
	Ruta   string `json:"ruta"`
}

func TestUbicacionesArmanPisosYCuartosConCodigoSolo(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	admin := token(t, conUsuario(t, ctx, "Administrador"))
	almacen := strconv.FormatInt(conAlmacen(t, ctx, "A1"), 10)
	ruta := "/api/almacen/" + almacen + "/ubicaciones"

	p1 := client.WithToken(admin).PostJSON(ruta, map[string]any{"tipo": "PISO", "nombre": "Primer piso"}).
		AssertOK().AssertJSONPath("codigo", "P1").JSON[lugarCreado]()
	client.WithToken(admin).PostJSON(ruta, map[string]any{"tipo": "CUARTO", "padreId": p1.ID, "codigo": "az", "nombre": "Raro"}).
		AssertOK().AssertJSONPath("codigo", "AZ").AssertJSONPath("ruta", "P1-AZ")
	cuarto := client.WithToken(admin).PostJSON(ruta, map[string]any{"tipo": "CUARTO", "padreId": p1.ID, "nombre": "Cocina"}).
		AssertOK().AssertJSONPath("codigo", "01").AssertJSONPath("ruta", "P1-01").JSON[lugarCreado]()

	client.WithToken(admin).PostJSON(ruta, map[string]any{"tipo": "CUARTO", "nombre": "Suelto"}).
		AssertStatus(400).AssertJSONPath("message", "Este almacén usa pisos: el cuarto va adentro de un piso.")
	client.WithToken(admin).PostJSON(ruta, map[string]any{"tipo": "CUARTO", "padreId": p1.ID, "codigo": "01", "nombre": "Otra"}).
		AssertStatus(409).AssertJSONPath("message", "Ya hay un lugar con el código 01 en ese mismo nivel")
	client.WithToken(admin).PostJSON(ruta, map[string]any{"tipo": "X", "codigo": "a-b", "nombre": ""}).
		AssertStatus(400).AssertJSONPath("errors", []string{
		"Elige qué es: piso o cuarto", "El código lleva solo letras, números, punto o guion bajo", "Ponle un nombre"})

	// El listado sale en orden de árbol: el piso y luego lo de adentro, por código.
	client.WithToken(admin).GetJSON(ruta).AssertOK().
		AssertJSONPath("0.ruta", "P1").AssertJSONPath("0.hijos", 2).
		AssertJSONPath("1.ruta", "P1-01").AssertJSONPath("2.ruta", "P1-AZ")

	client.WithToken(admin).DeleteJSON("/api/ubicacion/"+strconv.FormatInt(p1.ID, 10)).
		AssertStatus(400).AssertJSONPath("message", "Tiene lugares adentro: bórralos primero, o desactívalo.")
	client.WithToken(admin).PutJSON("/api/ubicacion/"+strconv.FormatInt(p1.ID, 10), map[string]any{"codigo": "P1", "activo": false}).
		AssertStatus(400).AssertJSONPath("message", "Desactiva primero los lugares que tiene adentro")
	client.WithToken(admin).DeleteJSON("/api/ubicacion/" + strconv.FormatInt(cuarto.ID, 10)).AssertStatus(204)

	acciones, err := db.Select[string](ctx, "select Accion from Auditoria where Entidad = 'UbicacionAlmacen' order by Id")
	if err != nil {
		t.Fatal(err)
	}
	if len(acciones) != 4 || acciones[3] != "ELIMINADO" {
		t.Fatalf("auditoría = %v", acciones)
	}
}

func TestElPlanoNoDejaEncimarYLaEscaleraCruzaPisos(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	admin := token(t, conUsuario(t, ctx, "Administrador"))
	almacen := strconv.FormatInt(conAlmacen(t, ctx, "A2"), 10)
	ruta := "/api/almacen/" + almacen + "/ubicaciones"

	p1 := client.WithToken(admin).PostJSON(ruta, map[string]any{"tipo": "PISO", "nombre": "Uno"}).AssertOK().JSON[lugarCreado]()
	p2 := client.WithToken(admin).PostJSON(ruta, map[string]any{"tipo": "PISO", "nombre": "Dos"}).AssertOK().JSON[lugarCreado]()
	arriba := client.WithToken(admin).PostJSON(ruta, map[string]any{"tipo": "CUARTO", "padreId": p2.ID, "nombre": "Oficina"}).
		AssertOK().JSON[lugarCreado]()
	abajo := client.WithToken(admin).PostJSON(ruta, map[string]any{"tipo": "CUARTO", "padreId": p1.ID, "nombre": "Bodega"}).
		AssertOK().JSON[lugarCreado]()

	plano := func(id int64) string { return "/api/ubicacion/" + strconv.FormatInt(id, 10) + "/plano" }
	client.WithToken(admin).PutJSON(plano(arriba.ID), map[string]any{"x": 0, "y": 0, "ancho": 4, "alto": 4}).AssertOK()
	client.WithToken(admin).PutJSON(plano(abajo.ID), map[string]any{"x": 0, "y": 0, "ancho": 2, "alto": 2,
		"partes": []map[string]int{{"x": 2, "y": 0, "ancho": 1, "alto": 1}}}).
		AssertOK().AssertJSONPath("planoPartes.0.x", 2).AssertJSONPath("planoPisos", []int64{p1.ID})

	// Doble altura hasta el piso 2: ahí ya está la oficina, y se dice en qué piso choca.
	client.WithToken(admin).PutJSON(plano(abajo.ID), map[string]any{"x": 0, "y": 0, "ancho": 2, "alto": 2, "hastaPisoId": p2.ID}).
		AssertStatus(409).AssertJSONPath("message", "Se encima con 01 · Oficina en P2.")
	client.WithToken(admin).PutJSON(plano(abajo.ID), map[string]any{"x": 20, "y": 0, "ancho": 10, "alto": 1}).
		AssertStatus(400).AssertJSONPath("message", "No cabe en el plano: queda fuera de la cuadrícula.")
	client.WithToken(admin).PutJSON(plano(abajo.ID), map[string]any{"x": 1}).
		AssertStatus(400).AssertJSONPath("errors.0", "Falta la posición o el tamaño en el plano")

	elementos := "/api/almacen/" + almacen + "/plano/elementos"
	client.WithToken(admin).PostJSON(elementos, map[string]any{"tipo": "ESCALERA", "pisoId": p1.ID, "nombre": "Escalera", "x": 10, "y": 0, "ancho": 1, "alto": 1}).
		AssertStatus(400).AssertJSONPath("message", "Elige a qué piso llega la escalera.")
	client.WithToken(admin).PostJSON(elementos, map[string]any{"tipo": "ESCALERA", "pisoId": p1.ID, "hastaPisoId": p2.ID, "nombre": " Escalera ", "x": 10, "y": 0, "ancho": 1, "alto": 1}).
		AssertOK().AssertJSONPath("nombre", "Escalera").AssertJSONPath("pisos", []int64{p1.ID, p2.ID})
	// La escalera también ocupa su lugar en el piso 2.
	client.WithToken(admin).PostJSON(elementos, map[string]any{"tipo": "PASILLO", "pisoId": p2.ID, "nombre": "Pasillo", "x": 10, "y": 0, "ancho": 2, "alto": 1}).
		AssertStatus(409).AssertJSONPath("message", "Se encima con Escalera.")

	client.WithToken(admin).GetJSON("/api/almacen/"+almacen+"/plano").AssertOK().
		AssertJSONPath("columnas", 24).AssertJSONPath("filas", 14).AssertJSONCount("elementos", 1)
}

func TestUbicacionDeProductosEnLote(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	admin := token(t, conUsuario(t, ctx, "Administrador"))
	almacenID := conAlmacen(t, ctx, "A3")
	almacen := strconv.FormatInt(almacenID, 10)
	unidad := conUnidad(t, ctx, "UND", "Unidad", true)
	var productos []int64
	for _, nombre := range []string{"Arroz", "Azúcar"} {
		p := models.Producto{Codigo: nombre, Nombre: nombre, UnidadBaseId: unidad, Activo: true, FechaCreacion: net.Ahora()}
		crear(t, ctx, &p)
		productos = append(productos, p.ID)
	}

	ruta := "/api/almacen/" + almacen + "/ubicaciones"
	a := client.WithToken(admin).PostJSON(ruta, map[string]any{"tipo": "CUARTO", "nombre": "A"}).AssertOK().JSON[lugarCreado]()
	b := client.WithToken(admin).PostJSON(ruta, map[string]any{"tipo": "CUARTO", "nombre": "B"}).AssertOK().JSON[lugarCreado]()

	client.WithToken(admin).PostJSON("/api/ubicacion-producto/asignar", map[string]any{"ubicacionId": a.ID, "productoIds": productos}).
		AssertOK().AssertJSONPath("sinLugar", 0).AssertJSONCount("items", 2).AssertJSONPath("items.0.lugares.0.ruta", "01")
	// Mover: se les quita el lugar que tenían en este almacén.
	client.WithToken(admin).PostJSON("/api/ubicacion-producto/asignar", map[string]any{"ubicacionId": b.ID, "productoIds": productos[:1], "reemplazar": true}).
		AssertOK().AssertJSONPath("items.0.lugares.0.ruta", "02").AssertJSONCount("items.0.lugares", 1)
	client.WithToken(admin).PostJSON("/api/ubicacion-producto/quitar", map[string]any{"ubicacionId": b.ID, "productoIds": productos[:1]}).
		AssertOK().AssertJSONPath("sinLugar", 0).AssertJSONCount("items", 1)
	client.WithToken(admin).GetJSON("/api/ubicacion/"+strconv.FormatInt(a.ID, 10)+"/productos").AssertOK().
		AssertJSONCount("", 1).AssertJSONPath("0.producto", "Azúcar")
	client.WithToken(admin).GetJSON("/api/ubicacion-producto?almacenId=999999").AssertStatus(404)
}

func TestUbicacionSinPermisoDeAlmacenes(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	u := token(t, conUsuario(t, ctx, "Vendedor", [2]string{"inv.stock", "ver"}))
	almacen := strconv.FormatInt(conAlmacen(t, ctx, "A4"), 10)

	client.WithToken(u).GetJSON("/api/almacen/" + almacen + "/ubicaciones").AssertOK()
	client.WithToken(u).GetJSON("/api/almacen/"+almacen+"/plano").AssertStatus(403).AssertJSONPath("submodulo", "inv.plano")
	client.WithToken(u).PostJSON("/api/almacen/"+almacen+"/ubicaciones", map[string]any{"tipo": "PISO", "nombre": "x"}).
		AssertStatus(403)
}
