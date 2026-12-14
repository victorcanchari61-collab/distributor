// Package catalogopublico es CatalogoPublicoController: el catálogo que los clientes abren con un enlace, sin
// cuenta ni sesión.
package catalogopublico

import (
	"go.laravel.com/web"

	"app/servicios"
)

func Show(r *web.Request) *web.Response {
	c, err := servicios.CatalogoDelPublico(r)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(c)
}
