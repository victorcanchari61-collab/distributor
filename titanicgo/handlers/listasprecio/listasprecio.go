// Package listasprecio es ListaPrecioController: las listas de precios y sus precios por presentación.
package listasprecio

import (
	"net/http"
	"strconv"

	"go.laravel.com/web"

	"app/handlers/problema"
	"app/servicios"
	"app/support/net"
)

func Index(r *web.Request) *web.Response {
	return responder(servicios.ListasPrecio(r))
}

func Show(r *web.Request) *web.Response {
	return responder(servicios.ListaPrecio(r, id(r, "id")))
}

func Store(r *web.Request) *web.Response {
	var d servicios.ListaPrecioDatos
	if err := r.BindInto(&d); err != nil {
		return web.Fail(err)
	}
	l, err := servicios.CrearListaPrecio(r, d)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(l).WithStatus(http.StatusCreated).WithHeader("Location", "/api/listaprecio/"+strconv.FormatInt(l.ID, 10))
}

func Update(r *web.Request) *web.Response {
	var d servicios.ListaPrecioDatos
	if err := r.BindInto(&d); err != nil {
		return web.Fail(err)
	}
	return responder(servicios.EditarListaPrecio(r, id(r, "id"), d))
}

// Predeterminada es PATCH {id}/predeterminada: la lista del cliente que no tiene una propia.
func Predeterminada(r *web.Request) *web.Response {
	return responder(servicios.MarcarListaPredeterminada(r, id(r, "id")))
}

func Destroy(r *web.Request) *web.Response {
	if err := servicios.EliminarListaPrecio(r, id(r, "id")); err != nil {
		return web.Fail(err)
	}
	return web.NoContent()
}

func Precios(r *web.Request) *web.Response {
	return responder(servicios.PreciosDeLista(r, id(r, "id")))
}

// GuardarPrecios carga o actualiza: repetir presentación y cantidad mínima actualiza el precio existente.
func GuardarPrecios(r *web.Request) *web.Response {
	var d servicios.GuardarPreciosDatos
	if err := r.BindInto(&d); err != nil {
		return web.Fail(err)
	}
	return responder(servicios.GuardarPrecios(r, id(r, "id"), d))
}

func EliminarPrecio(r *web.Request) *web.Response {
	if err := servicios.EliminarPrecio(r, id(r, "precioId")); err != nil {
		return web.Fail(err)
	}
	return web.NoContent()
}

func Resolver(r *web.Request) *web.Response {
	presentacion, cantidad, falla := presentacionYCantidad(r)
	if falla != nil {
		return falla
	}
	p, err := servicios.ResolverPrecio(r, id(r, "id"), presentacion, cantidad)
	if err != nil {
		return web.Fail(err)
	}
	if p == nil {
		return problema.NoEncontrado()
	}
	return web.JSON(p)
}

// PrecioVenta es el precio a cobrar: el de la lista y, si no lo tiene, el de referencia del producto.
func PrecioVenta(r *web.Request) *web.Response {
	presentacion, cantidad, falla := presentacionYCantidad(r)
	if falla != nil {
		return falla
	}
	lista, ok := problema.Entero(r, "listaId")
	if !ok {
		return problema.ValorInvalido("listaId", r.URL.Query().Get("listaId"))
	}
	p, err := servicios.ResolverPrecioVenta(r, lista, presentacion, cantidad)
	if err != nil {
		return web.Fail(err)
	}
	if p == nil {
		return problema.NoEncontrado()
	}
	return web.JSON(p)
}

func presentacionYCantidad(r *web.Request) (int64, net.Decimal, *web.Response) {
	presentacion, ok := problema.Entero(r, "presentacionId")
	if !ok {
		return 0, net.Decimal{}, problema.ValorInvalido("presentacionId", r.URL.Query().Get("presentacionId"))
	}
	cantidad := net.DeEntero(1)
	if texto := r.URL.Query().Get("cantidad"); texto != "" {
		if err := cantidad.UnmarshalJSON([]byte(texto)); err != nil {
			return 0, net.Decimal{}, problema.ValorInvalido("cantidad", texto)
		}
	}
	if presentacion == nil {
		return 0, cantidad, nil
	}
	return *presentacion, cantidad, nil
}

func responder[T any](valor T, err error) *web.Response {
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(valor)
}

func id(r *web.Request, nombre string) int64 {
	n, _ := strconv.ParseInt(r.PathValue(nombre), 10, 64)
	return n
}
