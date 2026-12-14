// Package proveedores es ProveedorController: el maestro de proveedores.
package proveedores

import (
	"net/http"
	"strconv"

	"go.laravel.com/web"

	"app/servicios"
)

func Index(r *web.Request) *web.Response {
	return responder(servicios.Proveedores(r))
}

func Show(r *web.Request) *web.Response {
	return responder(servicios.Proveedor(r, id(r)))
}

func Store(r *web.Request) *web.Response {
	var d servicios.ProveedorDatos
	if err := r.BindInto(&d); err != nil {
		return web.Fail(err)
	}
	p, err := servicios.CrearProveedor(r, d)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(p).WithStatus(http.StatusCreated).WithHeader("Location", "/api/Proveedor/"+strconv.FormatInt(p.ID, 10))
}

func Update(r *web.Request) *web.Response {
	var d servicios.ProveedorDatos
	if err := r.BindInto(&d); err != nil {
		return web.Fail(err)
	}
	return responder(servicios.EditarProveedor(r, id(r), d))
}

func Destroy(r *web.Request) *web.Response {
	if err := servicios.EliminarProveedor(r, id(r)); err != nil {
		return web.Fail(err)
	}
	return web.NoContent()
}

// Importar es el alta masiva desde archivo: informa qué pasó con cada fila.
func Importar(r *web.Request) *web.Response {
	var pedido servicios.ImportarProveedores
	if err := r.BindInto(&pedido); err != nil {
		return web.Fail(err)
	}
	return responder(servicios.ImportarProveedoresDeArchivo(r, pedido))
}

func Activar(r *web.Request) *web.Response {
	return responder(servicios.CambiarEstadoProveedor(r, id(r), true))
}

// Desactivar no borra: deja de usarse pero conserva su historial.
func Desactivar(r *web.Request) *web.Response {
	return responder(servicios.CambiarEstadoProveedor(r, id(r), false))
}

func responder[T any](valor T, err error) *web.Response {
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(valor)
}

func id(r *web.Request) int64 {
	n, _ := strconv.ParseInt(r.PathValue("id"), 10, 64)
	return n
}
