package routes

import (
	"time"

	"go.laravel.com/routing"

	"app/handlers/comprobantepublico"
	"app/handlers/comprobantes"
	"app/handlers/empresas"
	"app/permisos"
)

// conSunat es el margen de las rutas que hablan con SUNAT: enviar puede tardar y una baja espera su ticket.
const conSunat = 3 * time.Minute

// rutasComprobantes registra ComprobanteController, ComprobantePublicoController y EmpresaController. publico va
// sin sesión; conSesion exige token. Los permisos de comprobantes dependen del tipo y se revisan en el handler.
func rutasComprobantes(publico, conSesion *routing.Router) {
	publico.Get("/publico/comprobante/{token}", comprobantepublico.Show)

	conSesion.Get("/comprobante", comprobantes.Index)
	conSesion.Get("/comprobante/{id}", comprobantes.Show).Where("id", routing.Number)
	conSesion.Post("/comprobante/emitir", comprobantes.Emitir).Timeout(conSunat)
	conSesion.Post("/comprobante/emitir-directo", comprobantes.EmitirDirecto).Timeout(conSunat)
	conSesion.Post("/comprobante/{id}/nota", comprobantes.Nota).Where("id", routing.Number).Timeout(conSunat)
	conSesion.Post("/comprobante/{id}/baja", comprobantes.Baja).Where("id", routing.Number).Timeout(conSunat)
	conSesion.Post("/comprobante/{id}/baja/consultar", comprobantes.ConsultarBaja).Where("id", routing.Number).Timeout(conSunat)
	conSesion.Post("/comprobante/{id}/reenviar", comprobantes.Reenviar).Where("id", routing.Number).Timeout(conSunat)
	conSesion.Post("/comprobante/{id}/whatsapp", comprobantes.WhatsApp).Where("id", routing.Number)
	conSesion.Get("/comprobante/{id}/pdf", comprobantes.Pdf).Where("id", routing.Number)
	conSesion.Get("/comprobante/{id}/xml", comprobantes.Xml).Where("id", routing.Number)
	conSesion.Get("/comprobante/{id}/cdr", comprobantes.Cdr).Where("id", routing.Number)

	const empresa = "config.empresa"
	ver := conSesion.Middleware(permisos.Exige(empresa, permisos.Ver))
	editar := conSesion.Middleware(permisos.Exige(empresa, permisos.Editar))
	ver.Get("/empresa", empresas.Index)
	ver.Get("/empresa/activa", empresas.Activa)
	ver.Get("/empresa/{id}", empresas.Show).Where("id", routing.Number)
	conSesion.Middleware(permisos.Exige(empresa, permisos.Crear)).Post("/empresa", empresas.Store)
	editar.Put("/empresa/{id}", empresas.Update).Where("id", routing.Number)
	editar.Patch("/empresa/{id}/activar", empresas.Activar).Where("id", routing.Number)
	editar.Post("/empresa/{id}/certificado", empresas.Certificado).Where("id", routing.Number)
	ver.Get("/empresa/{id}/series", empresas.Series).Where("id", routing.Number)
	editar.Post("/empresa/{id}/series", empresas.CrearSerie).Where("id", routing.Number)
	editar.Put("/empresa/{id}/series/{serieId}", empresas.EditarSerie).Where("id", routing.Number).Where("serieId", routing.Number)
	editar.Delete("/empresa/{id}/series/{serieId}", empresas.EliminarSerie).Where("id", routing.Number).Where("serieId", routing.Number)
	editar.Post("/empresa/{id}/series/estandar", empresas.SeriesEstandar).Where("id", routing.Number)
	editar.Patch("/empresa/{id}/deshabilitar", empresas.Deshabilitar).Where("id", routing.Number)
	editar.Patch("/empresa/{id}/habilitar", empresas.Habilitar).Where("id", routing.Number)
	conSesion.Middleware(permisos.Exige(empresa, permisos.Eliminar)).Delete("/empresa/{id}", empresas.Destroy).Where("id", routing.Number)
}
