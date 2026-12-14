// Package ordenescompra es OrdenCompraController: lo que se le pide a un proveedor.
package ordenescompra

import (
	"net/http"
	"strconv"

	"go.laravel.com/web"

	"app/servicios"
)

func Index(r *web.Request) *web.Response {
	return responder(servicios.OrdenesCompra(r, r.URL.Query().Get("estado")))
}

func Show(r *web.Request) *web.Response {
	return responder(servicios.OrdenCompra(r, id(r)))
}

func Listar(r *web.Request) *web.Response {
	c := servicios.NuevaConsultaTabla()
	if err := r.BindInto(&c); err != nil {
		return web.Fail(err)
	}
	return responder(servicios.ListarOrdenesCompra(r, c))
}

func Resumen(r *web.Request) *web.Response {
	return responder(servicios.ResumenOrdenesDeCompra(r))
}

func Store(r *web.Request) *web.Response {
	var d servicios.OrdenCompraDatos
	if err := r.BindInto(&d); err != nil {
		return web.Fail(err)
	}
	orden, err := servicios.CrearOrdenCompra(r, d)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(orden).WithStatus(http.StatusCreated).WithHeader("Location", "/api/OrdenCompra/"+strconv.FormatInt(orden.ID, 10))
}

func Update(r *web.Request) *web.Response {
	var d servicios.OrdenCompraDatos
	if err := r.BindInto(&d); err != nil {
		return web.Fail(err)
	}
	return responder(servicios.EditarOrdenCompra(r, id(r), d))
}

// Confirmar: el proveedor aceptó despachar; nace la compra.
func Confirmar(r *web.Request) *web.Response {
	return responder(servicios.ConfirmarOrdenCompra(r, id(r)))
}

// Convertir es confirmar con el comprobante, las cantidades y los pagos revisados: devuelve la compra.
func Convertir(r *web.Request) *web.Response {
	var d servicios.CompraDatos
	if err := r.BindInto(&d); err != nil {
		return web.Fail(err)
	}
	return responder(servicios.ConvertirOrdenCompra(r, id(r), d))
}

func Anular(r *web.Request) *web.Response {
	if err := servicios.AnularOrdenCompra(r, id(r)); err != nil {
		return web.Fail(err)
	}
	return web.NoContent()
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
