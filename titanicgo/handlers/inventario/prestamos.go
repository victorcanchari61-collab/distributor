package inventario

import (
	"go.laravel.com/web"

	"app/servicios"
)

func Prestamos(r *web.Request) *web.Response {
	lista, err := servicios.Prestamos(r)
	return responder(lista, err)
}

func Prestamo(r *web.Request) *web.Response {
	prestamo, err := servicios.Prestamo(r, idDe(r, "id"))
	return responder(prestamo, err)
}

func ResumenPrestamos(r *web.Request) *web.Response {
	resumen, err := servicios.ResumenDePrestamos(r)
	return responder(resumen, err)
}

func ListarPrestamos(r *web.Request) *web.Response {
	c := servicios.NuevaConsultaTabla()
	if err := r.BindInto(&c); err != nil {
		return web.Fail(err)
	}
	pagina, err := servicios.ListarPrestamos(r, c)
	return responder(pagina, err)
}

func CrearPrestamo(r *web.Request) *web.Response {
	var d servicios.PrestamoDatos
	if err := r.BindInto(&d); err != nil {
		return web.Fail(err)
	}
	creado, err := servicios.CrearPrestamo(r, d)
	return responder(creado, err)
}

func DevolverPrestamo(r *web.Request) *web.Response {
	var d servicios.DevolucionPrestamoDatos
	if err := r.BindInto(&d); err != nil {
		return web.Fail(err)
	}
	prestamo, err := servicios.DevolverPrestamo(r, idDe(r, "id"), d)
	return responder(prestamo, err)
}

func AnularDevolucionPrestamo(r *web.Request) *web.Response {
	documento, err := servicios.AnularDevolucionPrestamo(r, idDe(r, "id"))
	return responder(documento, err)
}

func AnularPrestamo(r *web.Request) *web.Response {
	prestamo, err := servicios.AnularPrestamo(r, idDe(r, "id"))
	return responder(prestamo, err)
}
