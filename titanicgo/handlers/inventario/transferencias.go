package inventario

import (
	"strconv"

	"go.laravel.com/web"

	"app/servicios"
)

func Transferencias(r *web.Request) *web.Response {
	lista, err := servicios.Transferencias(r)
	return responder(lista, err)
}

// Transferencia devuelve cualquier documento por su id, como GetDocumentoAsync en .NET.
func Transferencia(r *web.Request) *web.Response {
	documento, err := servicios.InventarioDocumento(r, idDe(r, "id"))
	return responder(documento, err)
}

func CrearTransferencia(r *web.Request) *web.Response {
	var d servicios.TransferenciaDatos
	if err := r.BindInto(&d); err != nil {
		return web.Fail(err)
	}
	creada, err := servicios.CrearTransferencia(r, d)
	return responder(creada, err)
}

func idDe(r *web.Request, campo string) int64 {
	n, _ := strconv.ParseInt(r.PathValue(campo), 10, 64)
	return n
}
