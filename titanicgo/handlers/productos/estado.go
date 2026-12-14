package productos

import (
	"go.laravel.com/web"

	"app/servicios"
)

// Activar y Desactivar son PATCH /producto/{id}/activar|desactivar.
func Activar(r *web.Request) *web.Response    { return cambiarEstado(r, true) }
func Desactivar(r *web.Request) *web.Response { return cambiarEstado(r, false) }

func cambiarEstado(r *web.Request, activo bool) *web.Response {
	p, err := servicios.CambiarEstadoProducto(r, id(r, "id"), activo)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(p)
}

// Importar es el alta masiva desde un catálogo de un sistema externo.
func Importar(r *web.Request) *web.Response {
	var d servicios.ImportarProductosDatos
	if err := r.BindInto(&d); err != nil {
		return web.Fail(err)
	}
	resultado, err := servicios.ImportarProductos(r, d)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(resultado)
}
