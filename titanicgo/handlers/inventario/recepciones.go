package inventario

import (
	"go.laravel.com/web"

	"app/servicios"
)

func Recepciones(r *web.Request) *web.Response {
	return responder(servicios.InventarioDocumentosDeTipo(r, servicios.InvRecepcion))
}

func CrearRecepcion(r *web.Request) *web.Response {
	var d servicios.RecepcionDatos
	if err := r.BindInto(&d); err != nil {
		return web.Fail(err)
	}
	return responder(servicios.CrearRecepcion(r, d, usuarioID(r)))
}
