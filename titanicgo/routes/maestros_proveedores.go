package routes

import (
	"go.laravel.com/routing"

	"app/handlers/proveedores"
	"app/permisos"
)

// rutasProveedores registra ProveedorController. publico va sin sesión; conSesion exige token.
func rutasProveedores(publico, conSesion *routing.Router) {
	const sub = "maestros.proveedores"
	conSesion.Middleware(permisos.Exige(sub, permisos.Ver)).Get("/proveedor", proveedores.Index)
	conSesion.Middleware(permisos.Exige(sub, permisos.Ver)).Get("/proveedor/{id}", proveedores.Show).Where("id", routing.Number)
	conSesion.Middleware(permisos.Exige(sub, permisos.Crear)).Post("/proveedor", proveedores.Store)
	conSesion.Middleware(permisos.Exige(sub, permisos.Editar)).Put("/proveedor/{id}", proveedores.Update).Where("id", routing.Number)
	conSesion.Middleware(permisos.Exige(sub, permisos.Importar)).Post("/proveedor/importar", proveedores.Importar)
	conSesion.Middleware(permisos.Exige(sub, permisos.Editar)).Patch("/proveedor/{id}/activar", proveedores.Activar).Where("id", routing.Number)
	conSesion.Middleware(permisos.Exige(sub, permisos.Editar)).Patch("/proveedor/{id}/desactivar", proveedores.Desactivar).Where("id", routing.Number)
	conSesion.Middleware(permisos.Exige(sub, permisos.Eliminar)).Delete("/proveedor/{id}", proveedores.Destroy).Where("id", routing.Number)
}
