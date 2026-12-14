// Package auditoria es AuditoriaController: la bitácora que se escribe sola al guardar, para consultarla y
// depurarla.
package auditoria

import (
	"strconv"
	"time"

	"go.laravel.com/web"

	"app/handlers/problema"
	"app/models"
	"app/servicios"
)

// Index son los últimos cambios con los filtros del query string.
func Index(r *web.Request) *web.Response {
	q := r.URL.Query()
	var f servicios.AuditoriaFiltros
	if v := q.Get("entidad"); v != "" {
		f.Entidad = &v
	}
	if v := q.Get("accion"); v != "" {
		f.Accion = &v
	}
	usuarioID, ok := problema.Entero(r, "usuarioId")
	if !ok {
		return problema.ValorInvalido("usuarioId", q.Get("usuarioId"))
	}
	f.UsuarioID = usuarioID
	for campo, destino := range map[string]**time.Time{"desde": &f.Desde, "hasta": &f.Hasta} {
		texto := q.Get(campo)
		if texto == "" {
			continue
		}
		t, ok := servicios.InventarioFecha(texto)
		if !ok {
			return problema.ValorInvalido(campo, texto)
		}
		*destino = &t
	}
	registros, err := servicios.Auditoria(r, f)
	return responder(registros, err)
}

// Show es un registro con sus valores: lo que muestra "Ver cambios".
func Show(r *web.Request) *web.Response {
	id, _ := strconv.ParseInt(r.PathValue("id"), 10, 64)
	registro, err := servicios.AuditoriaPorID(r, id)
	return responder(registro, err)
}

// Listar es una página del listado. Va por POST porque los filtros son una lista de objetos.
func Listar(r *web.Request) *web.Response {
	c := servicios.NuevaConsultaTabla()
	if err := r.BindInto(&c); err != nil {
		return web.Fail(err)
	}
	pagina, err := servicios.ListarAuditoria(r, c)
	return responder(pagina, err)
}

// Eliminar borra todo lo que el buscador y los filtros dejan a la vista; recibe la misma consulta que Listar.
func Eliminar(r *web.Request) *web.Response {
	c := servicios.NuevaConsultaTabla()
	if err := r.BindInto(&c); err != nil {
		return web.Fail(err)
	}
	var usuarioID *int64
	if u := models.UsuarioActual(r); u != nil {
		id := u.ID
		usuarioID = &id
	}
	eliminados, err := servicios.EliminarAuditoria(r, c, usuarioID)
	return responder(struct {
		Eliminados int `json:"eliminados"`
	}{eliminados}, err)
}

// Resumen son los contadores y los valores de filtro de toda la bitácora.
func Resumen(r *web.Request) *web.Response {
	resumen, err := servicios.ResumenDeAuditoria(r)
	return responder(resumen, err)
}

// Entidades son las que ya tienen algún cambio registrado.
func Entidades(r *web.Request) *web.Response {
	entidades, err := servicios.EntidadesAuditadas(r)
	return responder(entidades, err)
}

func responder(valor any, err error) *web.Response {
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(valor)
}
