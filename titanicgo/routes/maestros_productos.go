package routes

import (
	"go.laravel.com/routing"

	"app/handlers/productos"
	"app/permisos"
)

// rutasProductos registra los endpoints de maestros ya migrados. publico va sin sesión; conSesion exige token.
func rutasProductos(publico, conSesion *routing.Router) {
	ver := conSesion.Middleware(permisos.Exige("maestros.productos", permisos.Ver))
	crear := conSesion.Middleware(permisos.Exige("maestros.productos", permisos.Crear))
	editar := conSesion.Middleware(permisos.Exige("maestros.productos", permisos.Editar))
	eliminar := conSesion.Middleware(permisos.Exige("maestros.productos", permisos.Eliminar))
	importar := conSesion.Middleware(permisos.Exige("maestros.productos", permisos.Importar))

	// El catálogo lo necesita también quien toma pedidos o vende, sin entrar a Maestros.
	conSesion.Middleware(permisos.Alguno("maestros.productos:ver", "fact.pedidos:ver", "fact.notaventa:ver")).
		Get("/producto", productos.Index)
	ver.Post("/producto/listar", productos.Listar)
	ver.Get("/producto/resumen", productos.Resumen)
	ver.Get("/producto/{id}", productos.Show).Where("id", routing.Number)
	crear.Post("/producto", productos.Store)
	editar.Put("/producto/{id}", productos.Update).Where("id", routing.Number)
	importar.Post("/producto/importar", productos.Importar)
	editar.Patch("/producto/{id}/activar", productos.Activar).Where("id", routing.Number)
	editar.Patch("/producto/{id}/desactivar", productos.Desactivar).Where("id", routing.Number)
	eliminar.Delete("/producto/{id}", productos.Destroy).Where("id", routing.Number)

	crear.Post("/producto/{id}/presentaciones", productos.StorePresentacion).Where("id", routing.Number)
	editar.Put("/producto/presentaciones/{presentacionId}", productos.UpdatePresentacion).Where("presentacionId", routing.Number)
	eliminar.Delete("/producto/presentaciones/{presentacionId}", productos.DestroyPresentacion).Where("presentacionId", routing.Number)
	ver.Get("/producto/presentaciones/{presentacionId}/convertir", productos.Convertir).Where("presentacionId", routing.Number)
}
