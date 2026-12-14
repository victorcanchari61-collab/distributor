package clientes

import (
	"go.laravel.com/web"

	"app/servicios"
)

func Activar(r *web.Request) *web.Response { return cambiarEstado(r, true) }

// Desactivar deja de usarlo sin borrarlo: conserva su historial.
func Desactivar(r *web.Request) *web.Response { return cambiarEstado(r, false) }

func cambiarEstado(r *web.Request, activo bool) *web.Response {
	c, err := servicios.CambiarEstadoCliente(r, id(r), activo)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(c)
}

// Importar es el alta masiva desde archivo: informa qué pasó con cada fila.
func Importar(r *web.Request) *web.Response {
	var pedido servicios.ClienteImportacion
	if err := r.BindInto(&pedido); err != nil {
		return web.Fail(err)
	}
	resultado, err := servicios.ImportarClientes(r, pedido)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(resultado)
}
