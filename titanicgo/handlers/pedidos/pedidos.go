// Package pedidos es PedidoController: lo que pide un cliente, su confirmación como venta y el "no entregado".
package pedidos

import (
	"net/http"
	"strconv"

	"go.laravel.com/web"

	"app/servicios"
)

func Index(r *web.Request) *web.Response {
	return responder(servicios.Pedidos(r, r.URL.Query().Get("estado")))
}

func Show(r *web.Request) *web.Response {
	return responder(servicios.Pedido(r, idDe(r)))
}

func Listar(r *web.Request) *web.Response {
	c := servicios.NuevaConsultaTabla()
	if err := r.BindInto(&c); err != nil {
		return web.Fail(err)
	}
	return responder(servicios.ListarPedidos(r, c))
}

func Resumen(r *web.Request) *web.Response {
	return responder(servicios.ResumenDePedidos(r))
}

func Opciones(r *web.Request) *web.Response {
	return responder(servicios.OpcionesPedidos(r))
}

func Historial(r *web.Request) *web.Response {
	return responder(servicios.HistorialPedido(r, idDe(r)))
}

func Store(r *web.Request) *web.Response {
	var d servicios.PedidoDatos
	if err := r.BindInto(&d); err != nil {
		return web.Fail(err)
	}
	pedido, err := servicios.CrearPedido(r, d)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(pedido).WithStatus(http.StatusCreated).WithHeader("Location", "/api/Pedido/"+strconv.FormatInt(pedido.ID, 10))
}

func Update(r *web.Request) *web.Response {
	var d servicios.PedidoDatos
	if err := r.BindInto(&d); err != nil {
		return web.Fail(err)
	}
	return responder(servicios.EditarPedido(r, idDe(r), d))
}

// Confirmar despacha el pedido: nace la nota de venta y sale el stock.
func Confirmar(r *web.Request) *web.Response {
	var d servicios.ConfirmarPedidoDatos
	if err := r.BindInto(&d); err != nil {
		return web.Fail(err)
	}
	return responder(servicios.ConfirmarPedido(r, idDe(r), d))
}

func NoEntregado(r *web.Request) *web.Response {
	var d servicios.NoEntregadoDatos
	if err := r.BindInto(&d); err != nil {
		return web.Fail(err)
	}
	return responder(servicios.MarcarNoEntregado(r, idDe(r), d))
}

func QuitarNoEntregado(r *web.Request) *web.Response {
	return responder(servicios.DeshacerNoEntregado(r, idDe(r)))
}

func Anular(r *web.Request) *web.Response {
	if err := servicios.AnularPedido(r, idDe(r)); err != nil {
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

func idDe(r *web.Request) int64 {
	n, _ := strconv.ParseInt(r.PathValue("id"), 10, 64)
	return n
}
