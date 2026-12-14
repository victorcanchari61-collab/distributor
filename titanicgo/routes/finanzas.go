package routes

import (
	"go.laravel.com/routing"

	"app/handlers/metodospago"
	"app/permisos"
)

// rutasFinanzas registra lo de Finanzas ya migrado. publico va sin sesión; conSesion exige token.
func rutasFinanzas(publico, conSesion *routing.Router) {
	const metodos = "finanzas.metodospago"
	conSesion.Middleware(permisos.Exige(metodos, permisos.Ver)).Get("/metodopago", metodospago.Index)
	conSesion.Middleware(permisos.Alguno("finanzas.metodospago:ver", "fact.pedidos:confirmar", "fact.notaventa:ver", "finanzas.cobrar:cobrar")).
		Get("/metodopago/opciones", metodospago.Opciones)
	conSesion.Middleware(permisos.Exige(metodos, permisos.Ver)).Get("/metodopago/{id}", metodospago.Show).Where("id", routing.Number)
	conSesion.Middleware(permisos.Exige(metodos, permisos.Crear)).Post("/metodopago", metodospago.Store)
	conSesion.Middleware(permisos.Exige(metodos, permisos.Editar)).Put("/metodopago/{id}", metodospago.Update).Where("id", routing.Number)
	conSesion.Middleware(permisos.Exige(metodos, permisos.Eliminar)).Delete("/metodopago/{id}", metodospago.Destroy).Where("id", routing.Number)
}
