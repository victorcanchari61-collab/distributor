// Package devoluciones es DevolucionController: lo que los clientes devuelven de una venta.
package devoluciones

import (
	"strconv"
	"time"

	"go.laravel.com/web"

	"app/handlers/problema"
	"app/servicios"
)

func Index(r *web.Request) *web.Response {
	var estado *string
	if e := r.URL.Query().Get("estado"); e != "" {
		estado = &e
	}
	desde, ok := fecha(r, "desde")
	if !ok {
		return problema.ValorInvalido("desde", r.URL.Query().Get("desde"))
	}
	hasta, ok := fecha(r, "hasta")
	if !ok {
		return problema.ValorInvalido("hasta", r.URL.Query().Get("hasta"))
	}
	lista, err := servicios.DevolucionesCliente(r, estado, desde, hasta)
	return responder(lista, err)
}

func Resumen(r *web.Request) *web.Response {
	resumen, err := servicios.ResumenDevolucionesCliente(r)
	return responder(resumen, err)
}

func Show(r *web.Request) *web.Response {
	d, err := servicios.DevolucionCliente(r, entero(r, "id"))
	return responder(d, err)
}

// Devolvible es lo que aún se puede devolver de una venta.
func Devolvible(r *web.Request) *web.Response {
	lista, err := servicios.DevolvibleDeVenta(r, entero(r, "notaVentaId"))
	return responder(lista, err)
}

func Aprobar(r *web.Request) *web.Response {
	d, err := servicios.AprobarDevolucionCliente(r, entero(r, "id"))
	return responder(d, err)
}

func Rechazar(r *web.Request) *web.Response {
	var datos servicios.DevolucionRechazo
	if err := r.BindInto(&datos); err != nil {
		return web.Fail(err)
	}
	d, err := servicios.RechazarDevolucionCliente(r, entero(r, "id"), datos)
	return responder(d, err)
}

func fecha(r *web.Request, campo string) (*time.Time, bool) {
	texto := r.URL.Query().Get(campo)
	if texto == "" {
		return nil, true
	}
	t, ok := servicios.InventarioFecha(texto)
	return &t, ok
}

func responder(valor any, err error) *web.Response {
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(valor)
}

func entero(r *web.Request, campo string) int64 {
	n, _ := strconv.ParseInt(r.PathValue(campo), 10, 64)
	return n
}
