package routes

import (
	"go.laravel.com/routing"

	"app/handlers/crm"
	"app/permisos"
)

// rutasCrm registra CrmController: Gestión y seguimiento, Clientes con caída y Vendedores con caída.
func rutasCrm(publico, conSesion *routing.Router) {
	const seguimiento = "crm.seguimiento"
	exige := func(submodulo, accion string) *routing.Router {
		return conSesion.Middleware(permisos.Exige(submodulo, accion))
	}

	exige(seguimiento, permisos.Ver).Get("/crm/seguimiento/catalogo", crm.Catalogo)
	exige(seguimiento, permisos.Ver).Get("/crm/seguimiento/clientes", crm.Buscar)
	exige(seguimiento, permisos.Ver).Get("/crm/seguimiento/agenda", crm.Agenda)
	exige(seguimiento, permisos.Ver).Get("/crm/seguimiento/{id}/ficha", crm.Ficha).Where("id", routing.Number)
	exige(seguimiento, permisos.Ver).Get("/crm/seguimiento/{id}/gestiones", crm.Gestiones).Where("id", routing.Number)
	exige(seguimiento, permisos.Crear).Post("/crm/seguimiento/{id}/gestiones", crm.Registrar).Where("id", routing.Number)
	exige(seguimiento, permisos.Editar).Put("/crm/seguimiento/gestiones/{id}", crm.Actualizar).Where("id", routing.Number)
	exige(seguimiento, permisos.Editar).
		Put("/crm/seguimiento/gestiones/{id}/reprogramar", crm.Reprogramar).Where("id", routing.Number)
	exige(seguimiento, permisos.Ver).Get("/crm/seguimiento/{id}/compras", crm.Compras).Where("id", routing.Number)
	exige(seguimiento, permisos.Ver).Get("/crm/seguimiento/{id}/documentos", crm.Documentos).Where("id", routing.Number)

	exige("crm.caida", permisos.Ver).Get("/crm/caida", crm.ClientesConCaida)
	exige("crm.caida", permisos.Ver).
		Get("/crm/caida/{clienteId}/productos", crm.QueDejoDeComprar).Where("clienteId", routing.Number)
	exige("crm.vendedores", permisos.Ver).Get("/crm/vendedores", crm.VendedoresConCaida)
}
