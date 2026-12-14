package routes

import (
	"go.laravel.com/routing"

	"app/handlers/plano"
	"app/handlers/ubicaciones"
	"app/permisos"
)

// rutasInventarioPlano registra los lugares de cada almacén (UbicacionController) y su plano (PlanoController).
// publico va sin sesión; conSesion exige token.
func rutasInventarioPlano(publico, conSesion *routing.Router) {
	exige := func(submodulo, accion string) *routing.Router {
		return conSesion.Middleware(permisos.Exige(submodulo, accion))
	}
	alguno := func(claves ...string) *routing.Router {
		return conSesion.Middleware(permisos.Alguno(claves...))
	}

	// Los lugares los lee también quien recibe mercadería o transfiere y tiene que elegir dónde guardarla.
	alguno("inv.almacenes:ver", "inv.ubicaciones:ver", "inv.plano:ver", "inv.stock:ver",
		"compras.recepciones:crear", "inv.transferencias:crear").
		Get("/almacen/{almacenId}/ubicaciones", ubicaciones.Index).Where("almacenId", routing.Number)
	alguno("inv.almacenes:crear", "inv.plano:editar").
		Post("/almacen/{almacenId}/ubicaciones", ubicaciones.Store).Where("almacenId", routing.Number)
	alguno("inv.almacenes:editar", "inv.plano:editar").
		Put("/ubicacion/{id}", ubicaciones.Update).Where("id", routing.Number)
	exige("inv.almacenes", permisos.Eliminar).Delete("/ubicacion/{id}", ubicaciones.Destroy).Where("id", routing.Number)
	exige("inv.almacenes", permisos.Ver).Get("/ubicacion/{id}/productos", ubicaciones.Productos).Where("id", routing.Number)
	exige("inv.almacenes", permisos.Editar).Post("/ubicacion/{id}/productos", ubicaciones.AsignarProducto).Where("id", routing.Number)
	exige("inv.almacenes", permisos.Editar).Delete("/ubicacion/{id}/productos/{productoId}", ubicaciones.QuitarProducto).
		Where("id", routing.Number).Where("productoId", routing.Number)

	alguno("inv.ubicaciones:ver", "inv.plano:ver", "compras.recepciones:crear", "inv.transferencias:crear").
		Get("/ubicacion-producto", ubicaciones.DelAlmacen)
	alguno("inv.ubicaciones:editar", "inv.plano:editar").Post("/ubicacion-producto/asignar", ubicaciones.AsignarVarios)
	alguno("inv.ubicaciones:editar", "inv.plano:editar").Post("/ubicacion-producto/quitar", ubicaciones.QuitarVarios)

	// El plano lo lee también quien recibe mercadería: elige en el plano dónde guardarla.
	alguno("inv.plano:ver", "inv.almacenes:ver", "inv.ubicaciones:ver", "compras.recepciones:crear").
		Get("/almacen/{almacenId}/plano", plano.Show).Where("almacenId", routing.Number)
	exige("inv.plano", permisos.Editar).Put("/ubicacion/{id}/plano", plano.Posicionar).Where("id", routing.Number)
	exige("inv.plano", permisos.Editar).Post("/almacen/{almacenId}/plano/elementos", plano.StoreElemento).Where("almacenId", routing.Number)
	exige("inv.plano", permisos.Editar).Put("/plano/elementos/{id}", plano.UpdateElemento).Where("id", routing.Number)
	exige("inv.plano", permisos.Editar).Delete("/plano/elementos/{id}", plano.DestroyElemento).Where("id", routing.Number)
}
