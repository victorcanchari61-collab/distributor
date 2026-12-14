// Package almacenes es AlmacenController: los almacenes, tiendas y depósitos donde vive el stock.
package almacenes

import (
	"net/http"
	"strconv"

	"go.laravel.com/web"

	"app/servicios"
)

func Index(r *web.Request) *web.Response {
	lista, err := servicios.Almacenes(r)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(lista)
}

// Opciones son los almacenes activos para un selector: los pide quien vende, compra o mueve stock.
func Opciones(r *web.Request) *web.Response {
	lista, err := servicios.AlmacenesOpciones(r)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(lista)
}

func Show(r *web.Request) *web.Response {
	a, err := servicios.Almacen(r, id(r))
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(a)
}

func Store(r *web.Request) *web.Response {
	var d servicios.AlmacenDatos
	if err := r.BindInto(&d); err != nil {
		return web.Fail(err)
	}
	a, err := servicios.CrearAlmacen(r, d)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(a).WithStatus(http.StatusCreated).WithHeader("Location", "/api/Almacen/"+strconv.FormatInt(a.ID, 10))
}

func Update(r *web.Request) *web.Response {
	var d servicios.AlmacenDatos
	if err := r.BindInto(&d); err != nil {
		return web.Fail(err)
	}
	a, err := servicios.EditarAlmacen(r, id(r), d)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(a)
}

func Destroy(r *web.Request) *web.Response {
	if err := servicios.EliminarAlmacen(r, id(r)); err != nil {
		return web.Fail(err)
	}
	return web.NoContent()
}

func id(r *web.Request) int64 {
	n, _ := strconv.ParseInt(r.PathValue("id"), 10, 64)
	return n
}
