// Package empresas es EmpresaController: la empresa emisora, su certificado digital y sus series de comprobantes.
package empresas

import (
	"net/http"
	"strconv"

	"go.laravel.com/web"

	"app/servicios"
)

func Index(r *web.Request) *web.Response { return responder(servicios.Empresas(r)) }

// Activa es la empresa con la que opera el sistema.
func Activa(r *web.Request) *web.Response { return responder(servicios.EmpresaActiva(r)) }

func Show(r *web.Request) *web.Response { return responder(servicios.Empresa(r, id(r, "id"))) }

func Store(r *web.Request) *web.Response {
	var d servicios.EmpresaDatos
	if err := r.BindInto(&d); err != nil {
		return web.Fail(err)
	}
	e, err := servicios.CrearEmpresa(r, d)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(e).WithStatus(http.StatusCreated).WithHeader("Location", "/api/Empresa/"+strconv.FormatInt(e.ID, 10))
}

func Update(r *web.Request) *web.Response {
	var d servicios.EmpresaDatos
	if err := r.BindInto(&d); err != nil {
		return web.Fail(err)
	}
	return responder(servicios.EditarEmpresa(r, id(r, "id"), d))
}

// Activar enciende una empresa y apaga la que lo estuviera.
func Activar(r *web.Request) *web.Response {
	return responder(servicios.ActivarEmpresa(r, id(r, "id")))
}

// Deshabilitar retira una empresa sin eliminarla.
func Deshabilitar(r *web.Request) *web.Response {
	return responder(servicios.CambiarHabilitacionEmpresa(r, id(r, "id"), false))
}

// Habilitar vuelve a poner disponible una empresa retirada.
func Habilitar(r *web.Request) *web.Response {
	return responder(servicios.CambiarHabilitacionEmpresa(r, id(r, "id"), true))
}

func Destroy(r *web.Request) *web.Response {
	if err := servicios.EliminarEmpresa(r, id(r, "id")); err != nil {
		return web.Fail(err)
	}
	return web.NoContent()
}

// Certificado revisa y guarda (cifrado) el certificado digital .pem con el que se firman los comprobantes.
func Certificado(r *web.Request) *web.Response {
	var d struct {
		Certificado string `json:"certificado"`
	}
	if err := r.BindInto(&d); err != nil {
		return web.Fail(err)
	}
	return responder(servicios.SubirCertificado(r, id(r, "id"), d.Certificado))
}

// ------------------------------------------------------------------ Series

func Series(r *web.Request) *web.Response {
	return responder(servicios.SeriesDeEmpresa(r, id(r, "id")))
}

func CrearSerie(r *web.Request) *web.Response {
	var d servicios.SerieDatos
	if err := r.BindInto(&d); err != nil {
		return web.Fail(err)
	}
	return responder(servicios.CrearSerie(r, id(r, "id"), d))
}

func EditarSerie(r *web.Request) *web.Response {
	var d servicios.SerieDatos
	if err := r.BindInto(&d); err != nil {
		return web.Fail(err)
	}
	return responder(servicios.EditarSerie(r, id(r, "id"), id(r, "serieId"), d))
}

func EliminarSerie(r *web.Request) *web.Response {
	if err := servicios.EliminarSerie(r, id(r, "id"), id(r, "serieId")); err != nil {
		return web.Fail(err)
	}
	return web.NoContent()
}

// SeriesEstandar crea F001, B001 y las series de notas que le falten a la empresa.
func SeriesEstandar(r *web.Request) *web.Response {
	return responder(servicios.CrearSeriesEstandar(r, id(r, "id")))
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
