package routes

import (
	"go.laravel.com/routing"

	"app/handlers/tableros"
	"app/permisos"
)

// rutasTableros registra los tableros de Ventas, Rentabilidad, Cobranza, Compras, Inventario y Reparto.
func rutasTableros(publico, conSesion *routing.Router) {
	conSesion.Middleware(permisos.Exige("dashboard.ventas", permisos.Ver)).Get("/dashboard/ventas", tableros.Ventas)
	conSesion.Middleware(permisos.Exige("dashboard.rentabilidad", permisos.Ver)).Get("/dashboard/ganancias", tableros.Ganancias)
	conSesion.Middleware(permisos.Exige("dashboard.cobranza", permisos.Ver)).Get("/dashboard/cobranza", tableros.Cobranza)
	conSesion.Middleware(permisos.Exige("dashboard.compras", permisos.Ver)).Get("/dashboard/compras", tableros.Compras)
	conSesion.Middleware(permisos.Exige("dashboard.inventario", permisos.Ver)).Get("/dashboard/inventario", tableros.Inventario)
	conSesion.Middleware(permisos.Exige("dashboard.reparto", permisos.Ver)).Get("/dashboard/reparto", tableros.Reparto)
}
