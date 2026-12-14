// Package ubicaciones es UbicacionController: los pisos y cuartos de un almacén y qué producto está en cada uno.
package ubicaciones

import (
	"strconv"

	"go.laravel.com/web"

	"app/handlers/problema"
	"app/servicios"
)

func Index(r *web.Request) *web.Response {
	return responder(servicios.Ubicaciones(r, entero(r, "almacenId")))
}

func Store(r *web.Request) *web.Response {
	var d servicios.UbicacionNueva
	if err := r.BindInto(&d); err != nil {
		return web.Fail(err)
	}
	return responder(servicios.CrearUbicacion(r, entero(r, "almacenId"), d))
}

func Update(r *web.Request) *web.Response {
	var d servicios.UbicacionCambio
	if err := r.BindInto(&d); err != nil {
		return web.Fail(err)
	}
	return responder(servicios.EditarUbicacion(r, entero(r, "id"), d))
}

func Destroy(r *web.Request) *web.Response {
	if err := servicios.EliminarUbicacion(r, entero(r, "id")); err != nil {
		return web.Fail(err)
	}
	return web.NoContent()
}

// Productos es GET /ubicacion/{id}/productos: lo que está puesto en un lugar.
func Productos(r *web.Request) *web.Response {
	return responder(servicios.ProductosDeUbicacion(r, entero(r, "id")))
}

func AsignarProducto(r *web.Request) *web.Response {
	var d servicios.UbicacionAsignar
	if err := r.BindInto(&d); err != nil {
		return web.Fail(err)
	}
	return responder(servicios.AsignarProductoAUbicacion(r, entero(r, "id"), d))
}

func QuitarProducto(r *web.Request) *web.Response {
	return responder(servicios.QuitarProductoDeUbicacion(r, entero(r, "id"), entero(r, "productoId")))
}

// DelAlmacen es GET /ubicacion-producto?almacenId=: los productos del almacén con su lugar.
func DelAlmacen(r *web.Request) *web.Response {
	almacenID, ok := problema.Entero(r, "almacenId")
	if !ok {
		return problema.ValorInvalido("almacenId", r.URL.Query().Get("almacenId"))
	}
	var id int64
	if almacenID != nil {
		id = *almacenID
	}
	return responder(servicios.ProductosUbicadosDelAlmacen(r, id))
}

func AsignarVarios(r *web.Request) *web.Response {
	var d servicios.UbicacionTanda
	if err := r.BindInto(&d); err != nil {
		return web.Fail(err)
	}
	return responder(servicios.AsignarProductosAUbicacion(r, d))
}

func QuitarVarios(r *web.Request) *web.Response {
	var d servicios.UbicacionTanda
	if err := r.BindInto(&d); err != nil {
		return web.Fail(err)
	}
	return responder(servicios.QuitarProductosDeUbicacion(r, d))
}

func responder[T any](v T, err error) *web.Response {
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(v)
}

func entero(r *web.Request, nombre string) int64 {
	n, _ := strconv.ParseInt(r.PathValue(nombre), 10, 64)
	return n
}
