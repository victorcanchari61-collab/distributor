package routes

import (
	"go.laravel.com/routing"

	"app/handlers/clientes"
	"app/permisos"
)

// rutasClientes registra los endpoints de maestros ya migrados. publico va sin sesión; conSesion exige token.
func rutasClientes(publico, conSesion *routing.Router) {
	exige := func(accion string) *routing.Router {
		return conSesion.Middleware(permisos.Exige("maestros.clientes", accion))
	}
	// Los selectores los usa quien vende aunque no tenga la pantalla de Clientes.
	selector := conSesion.Middleware(permisos.Alguno("maestros.clientes:ver", "fact.pedidos:ver", "fact.notaventa:ver"))

	exige(permisos.Ver).Get("/cliente", clientes.Index)
	selector.Post("/cliente/buscar", clientes.Buscar)
	selector.Get("/cliente/selector", clientes.Selector)
	exige(permisos.Ver).Post("/cliente/listar", clientes.Listar)
	exige(permisos.Ver).Get("/cliente/resumen", clientes.Resumen)
	exige(permisos.Ver).Get("/cliente/{id}", clientes.Show).Where("id", routing.Number)
	exige(permisos.Crear).Post("/cliente", clientes.Store)
	exige(permisos.Editar).Put("/cliente/{id}", clientes.Update).Where("id", routing.Number)
	exige(permisos.Importar).Post("/cliente/importar", clientes.Importar)
	exige(permisos.Editar).Patch("/cliente/{id}/activar", clientes.Activar).Where("id", routing.Number)
	exige(permisos.Editar).Patch("/cliente/{id}/desactivar", clientes.Desactivar).Where("id", routing.Number)
	exige(permisos.Eliminar).Delete("/cliente/{id}", clientes.Destroy).Where("id", routing.Number)

	exige(permisos.Ver).Get("/cliente/{id}/portal", clientes.Portal).Where("id", routing.Number)
	exige(permisos.Editar).Post("/cliente/{id}/portal/invitar", clientes.InvitarPortal).Where("id", routing.Number)
	exige(permisos.Editar).Patch("/cliente/{id}/portal/activo", clientes.PortalActivo).Where("id", routing.Number)
}
