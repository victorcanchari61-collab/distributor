package routes

import (
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/catalogopublico"
	"app/handlers/categorias"
	"app/handlers/marcas"
	"app/handlers/unidades"
	"app/permisos"
)

// rutasCatalogos registra categorías, marcas y unidades (las tablas de apoyo del producto, con los permisos de
// maestros.productos) y el catálogo público, que va sin sesión.
func rutasCatalogos(publico, conSesion *routing.Router) {
	publico.Get("/publico/catalogo", catalogopublico.Show)

	recurso := func(ruta string, index, show, store, update, destroy web.Handler) {
		const sub = "maestros.productos"
		conSesion.Middleware(permisos.Exige(sub, permisos.Ver)).Get(ruta, index)
		conSesion.Middleware(permisos.Exige(sub, permisos.Ver)).Get(ruta+"/{id}", show).Where("id", routing.Number)
		conSesion.Middleware(permisos.Exige(sub, permisos.Crear)).Post(ruta, store)
		conSesion.Middleware(permisos.Exige(sub, permisos.Editar)).Put(ruta+"/{id}", update).Where("id", routing.Number)
		conSesion.Middleware(permisos.Exige(sub, permisos.Eliminar)).Delete(ruta+"/{id}", destroy).Where("id", routing.Number)
	}
	recurso("/categoria", categorias.Index, categorias.Show, categorias.Store, categorias.Update, categorias.Destroy)
	recurso("/marca", marcas.Index, marcas.Show, marcas.Store, marcas.Update, marcas.Destroy)
	recurso("/unidad", unidades.Index, unidades.Show, unidades.Store, unidades.Update, unidades.Destroy)
}
