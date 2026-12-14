package inventario

import (
	"net/http"

	"go.laravel.com/web"

	"app/models"
	"app/permisos"
	"app/servicios"
)

// ListarDocumentos es una página de una familia (ajustes, transferencias, recepciones). El permiso depende de
// la familia: Recepciones no es Ajustes.
func ListarDocumentos(r *web.Request) *web.Response {
	familia := familiaDe(r)
	if resp := exigirFamilia(r, familia); resp != nil {
		return resp
	}
	c := servicios.NuevaConsultaTabla()
	if err := r.BindInto(&c); err != nil {
		return web.Fail(err)
	}
	pagina, err := servicios.ListarDocumentosInventario(r, c, familia)
	return responder(pagina, err)
}

func ResumenDocumentos(r *web.Request) *web.Response {
	familia := familiaDe(r)
	if resp := exigirFamilia(r, familia); resp != nil {
		return resp
	}
	resumen, err := servicios.ResumenDocumentosInventario(r, familia)
	return responder(resumen, err)
}

func familiaDe(r *web.Request) *string {
	if !r.URL.Query().Has("familia") {
		return nil
	}
	f := r.URL.Query().Get("familia")
	return &f
}

// exigirFamilia es el Forbid() de .NET: un 403 sin cuerpo, no el del filtro de permisos.
func exigirFamilia(r *web.Request, familia *string) *web.Response {
	submodulo := "inv.ajustes"
	if familia != nil {
		switch *familia {
		case servicios.InvRecepcion:
			submodulo = "compras.recepciones"
		case servicios.InvTransferencia:
			submodulo = "inv.transferencias"
		}
	}
	u := models.UsuarioActual(r)
	if u == nil {
		return web.NoContent().WithStatus(http.StatusForbidden)
	}
	puede, err := permisos.Puede(r, u.ID, submodulo, permisos.Ver)
	if err != nil {
		return web.Fail(err)
	}
	if !puede {
		return web.NoContent().WithStatus(http.StatusForbidden)
	}
	return nil
}
