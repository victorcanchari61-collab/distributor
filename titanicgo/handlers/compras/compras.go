// Package compras es CompraController: las compras a proveedor, sus pagos y las cuentas por pagar.
package compras

import (
	"net/http"
	"strconv"

	"go.laravel.com/web"

	"app/servicios"
)

func Index(r *web.Request) *web.Response {
	return responder(servicios.Compras(r, r.URL.Query().Get("estado")))
}

func Show(r *web.Request) *web.Response {
	return responder(servicios.CompraDetallada(r, idDe(r, "id")))
}

func Listar(r *web.Request) *web.Response {
	c := servicios.NuevaConsultaTabla()
	if err := r.BindInto(&c); err != nil {
		return web.Fail(err)
	}
	return responder(servicios.ListarCompras(r, c))
}

func Resumen(r *web.Request) *web.Response {
	return responder(servicios.ResumenDeCompras(r))
}

// Abiertas son las que esperan mercadería: lo que ofrece el modal de recepción.
func Abiertas(r *web.Request) *web.Response {
	return responder(servicios.ComprasAbiertas(r))
}

// ConRecepcion son los números de compra con alguna recepción, para filtrar Recepciones.
func ConRecepcion(r *web.Request) *web.Response {
	return responder(servicios.NumerosConRecepcion(r))
}

func Store(r *web.Request) *web.Response {
	var d servicios.CompraDatos
	if err := r.BindInto(&d); err != nil {
		return web.Fail(err)
	}
	compra, err := servicios.CrearCompra(r, d)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(compra).WithStatus(http.StatusCreated).WithHeader("Location", "/api/Compra/"+strconv.FormatInt(compra.ID, 10))
}

func Update(r *web.Request) *web.Response {
	var d servicios.CompraDatos
	if err := r.BindInto(&d); err != nil {
		return web.Fail(err)
	}
	return responder(servicios.EditarCompra(r, idDe(r, "id"), d))
}

func Anular(r *web.Request) *web.Response {
	if err := servicios.AnularCompra(r, idDe(r, "id")); err != nil {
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

func idDe(r *web.Request, nombre string) int64 {
	n, _ := strconv.ParseInt(r.PathValue(nombre), 10, 64)
	return n
}
