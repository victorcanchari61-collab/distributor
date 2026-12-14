// Package categorias es CategoriaController: las categorías de productos.
package categorias

import (
	"net/http"
	"strconv"

	"go.laravel.com/web"

	"app/servicios"
)

func Index(r *web.Request) *web.Response {
	return responder(servicios.Categorias(r))
}

func Show(r *web.Request) *web.Response {
	return responder(servicios.Categoria(r, id(r)))
}

func Store(r *web.Request) *web.Response {
	var d servicios.CategoriaDatos
	if err := r.BindInto(&d); err != nil {
		return web.Fail(err)
	}
	c, err := servicios.CrearCategoria(r, d)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(c).WithStatus(http.StatusCreated).WithHeader("Location", "/api/Categoria/"+strconv.FormatInt(c.ID, 10))
}

func Update(r *web.Request) *web.Response {
	var d servicios.CategoriaDatos
	if err := r.BindInto(&d); err != nil {
		return web.Fail(err)
	}
	return responder(servicios.EditarCategoria(r, id(r), d))
}

func Destroy(r *web.Request) *web.Response {
	if err := servicios.EliminarCategoria(r, id(r)); err != nil {
		return web.Fail(err)
	}
	return web.NoContent()
}

func responder[T any](valor T, err error) *web.Response {
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(valor)
}

func id(r *web.Request) int64 {
	n, _ := strconv.ParseInt(r.PathValue("id"), 10, 64)
	return n
}
