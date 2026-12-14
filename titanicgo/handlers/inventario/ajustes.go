package inventario

import (
	"strconv"

	"go.laravel.com/web"

	"app/models"
	"app/servicios"
)

// Ajustes es GET /inventario/ajustes: los últimos documentos de la familia, sin detalle.
func Ajustes(r *web.Request) *web.Response {
	return responder(servicios.InventarioDocumentosDeTipo(r, servicios.InvAjuste))
}

// Documento es el GET de un documento por id (ajuste o recepción): como en .NET, no revisa el tipo.
func Documento(r *web.Request) *web.Response {
	return responder(servicios.InventarioDocumento(r, idDocumento(r)))
}

func CrearAjuste(r *web.Request) *web.Response {
	var d servicios.AjusteDatos
	if err := r.BindInto(&d); err != nil {
		return web.Fail(err)
	}
	return responder(servicios.CrearAjusteInventario(r, d, usuarioID(r)))
}

// Anular crea el documento espejo que deshace otro. Lo usan ajustes y recepciones.
func Anular(r *web.Request) *web.Response {
	return responder(servicios.InventarioAnularDocumento(r, idDocumento(r), usuarioID(r)))
}

func idDocumento(r *web.Request) int64 {
	id, _ := strconv.ParseInt(r.PathValue("id"), 10, 64)
	return id
}

func usuarioID(r *web.Request) *int64 {
	if u := models.UsuarioActual(r); u != nil {
		return &u.ID
	}
	return nil
}
