// Package productos es ProductoController: el catálogo de productos y sus presentaciones.
package productos

import (
	"net/http"
	"strconv"

	"go.laravel.com/web"

	"app/models"
	"app/permisos"
	"app/servicios"
)

// Index es el catálogo entero. Lo usa también quien toma un pedido o arma una venta; a ese no le llega el
// costo, que es dato de quien administra el catálogo.
func Index(r *web.Request) *web.Response {
	conCosto := false
	if u := models.UsuarioActual(r); u != nil {
		puede, err := permisos.Puede(r, u.ID, "maestros.productos", permisos.Ver)
		if err != nil {
			return web.Fail(err)
		}
		conCosto = puede
	}
	lista, err := servicios.Productos(r, conCosto)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(lista)
}

func Listar(r *web.Request) *web.Response {
	c := servicios.NuevaConsultaTabla()
	if err := r.BindInto(&c); err != nil {
		return web.Fail(err)
	}
	pagina, err := servicios.ListarProductos(r, c)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(pagina)
}

func Resumen(r *web.Request) *web.Response {
	resumen, err := servicios.ResumenDeProductos(r)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(resumen)
}

func Show(r *web.Request) *web.Response {
	p, err := servicios.Producto(r, id(r, "id"))
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(p)
}

func Store(r *web.Request) *web.Response {
	var d servicios.ProductoDatos
	if err := r.BindInto(&d); err != nil {
		return web.Fail(err)
	}
	p, err := servicios.CrearProducto(r, d)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(p).WithStatus(http.StatusCreated).WithHeader("Location", "/api/Producto/"+strconv.FormatInt(p.ID, 10))
}

func Update(r *web.Request) *web.Response {
	var d servicios.ProductoDatos
	if err := r.BindInto(&d); err != nil {
		return web.Fail(err)
	}
	p, err := servicios.EditarProducto(r, id(r, "id"), d)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(p)
}

func Destroy(r *web.Request) *web.Response {
	if err := servicios.EliminarProducto(r, id(r, "id")); err != nil {
		return web.Fail(err)
	}
	return web.NoContent()
}

func id(r *web.Request, nombre string) int64 {
	n, _ := strconv.ParseInt(r.PathValue(nombre), 10, 64)
	return n
}
