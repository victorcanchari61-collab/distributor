package routes

import (
	"go.laravel.com/routing"

	"app/handlers/alertas"
	"app/handlers/categorizacion"
	"app/permisos"
)

// rutasCategorizacionAlertas registra la categorización de clientes (CRM) y las alertas del panel.
func rutasCategorizacionAlertas(publico, conSesion *routing.Router) {
	// Las categorías las ve también quien ve los clientes: la columna "Categoría" del padrón no sirve si nadie
	// sabe qué significa cada letra. Ajustarlas o calcular es solo de quien tiene Editar.
	conSesion.Middleware(permisos.Alguno("crm.categorizacion:ver", "maestros.clientes:ver")).Get("/crm/categorizacion", categorizacion.Show)
	conSesion.Middleware(permisos.Exige("crm.categorizacion", permisos.Editar)).Put("/crm/categorizacion", categorizacion.Update)
	conSesion.Middleware(permisos.Exige("crm.categorizacion", permisos.Editar)).Post("/crm/categorizacion/calcular", categorizacion.Calcular)
	conSesion.Middleware(permisos.Exige("crm.categorizacion", permisos.Ver)).Get("/crm/categorizacion/clientes", categorizacion.Clientes)

	conSesion.Get("/alertas", alertas.Index)
}
