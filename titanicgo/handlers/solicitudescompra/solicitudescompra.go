// Package solicitudescompra es SolicitudCompraController: lo que el almacén pide que se compre. De una solicitud
// sale la orden de compra; esta pantalla no maneja costos ni proveedores.
package solicitudescompra

import (
	"net/http"
	"strconv"

	"go.laravel.com/web"

	"app/handlers/problema"
	"app/servicios"
)

func Index(r *web.Request) *web.Response {
	return responder(servicios.SolicitudesCompra(r, r.URL.Query().Get("estado")))
}

func Show(r *web.Request) *web.Response {
	return responder(servicios.SolicitudCompraPorID(r, id(r)))
}

// Sugerencias son los productos del almacén que están bajo su mínimo, con una cantidad sugerida.
func Sugerencias(r *web.Request) *web.Response {
	almacen, ok := problema.Entero(r, "almacenId")
	if !ok {
		return problema.ValorInvalido("almacenId", r.URL.Query().Get("almacenId"))
	}
	var almacenID int64
	if almacen != nil {
		almacenID = *almacen
	}
	return responder(servicios.SugerenciasSolicitudCompra(r, almacenID))
}

func Store(r *web.Request) *web.Response {
	var d servicios.SolicitudCompraDatos
	if err := r.BindInto(&d); err != nil {
		return web.Fail(err)
	}
	s, err := servicios.CrearSolicitudCompra(r, d)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(s).WithStatus(http.StatusCreated).
		WithHeader("Location", "/api/SolicitudCompra/"+strconv.FormatInt(s.ID, 10))
}

func Update(r *web.Request) *web.Response {
	var d servicios.SolicitudCompraDatos
	if err := r.BindInto(&d); err != nil {
		return web.Fail(err)
	}
	return responder(servicios.EditarSolicitudCompra(r, id(r), d))
}

// Enviar pasa el borrador al administrador: queda Pendiente y Compras la ve.
func Enviar(r *web.Request) *web.Response {
	return responder(servicios.EnviarSolicitudCompra(r, id(r)))
}

// Destroy la retira quien la pidió: solo mientras es borrador o está Pendiente.
func Destroy(r *web.Request) *web.Response {
	if err := servicios.AnularSolicitudCompra(r, id(r)); err != nil {
		return web.Fail(err)
	}
	return web.NoContent()
}

// Rechazar es de quien atiende: Compras no la atiende y dice por qué.
func Rechazar(r *web.Request) *web.Response {
	var d servicios.RechazoSolicitudCompra
	if err := r.BindInto(&d); err != nil {
		return web.Fail(err)
	}
	return responder(servicios.RechazarSolicitudCompra(r, id(r), d))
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
