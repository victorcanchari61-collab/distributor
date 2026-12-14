package clientes

import (
	"go.laravel.com/web"

	"app/servicios"
)

// Listar es una página del listado. Va por POST porque los filtros son una lista de objetos.
func Listar(r *web.Request) *web.Response {
	c := servicios.NuevaClienteConsulta()
	if err := r.BindInto(&c); err != nil {
		return web.Fail(err)
	}
	pagina, err := servicios.ListarClientes(r, c)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(pagina)
}

// Buscar es el selector de cliente de Pedidos y Notas de venta: una página de coincidencias.
func Buscar(r *web.Request) *web.Response {
	c := servicios.NuevaClienteConsulta()
	if err := r.BindInto(&c); err != nil {
		return web.Fail(err)
	}
	pagina, err := servicios.BuscarClientes(r, c, r.URL.Query().Get("para"))
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(pagina)
}

// Selector es el del APK: todos los que se pueden elegir, con lo justo para mostrarlos.
func Selector(r *web.Request) *web.Response {
	lista, err := servicios.SelectorClientes(r, r.URL.Query().Get("para"))
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(lista)
}

func Resumen(r *web.Request) *web.Response {
	resumen, err := servicios.ResumenClientes(r)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(resumen)
}
