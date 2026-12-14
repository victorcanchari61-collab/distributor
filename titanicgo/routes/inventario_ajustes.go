package routes

import (
	"go.laravel.com/routing"

	"app/handlers/inventario"
	"app/permisos"
)

// rutasInventarioAjustes registra ajustes y recepciones, y la anulación de documentos de inventario.
func rutasInventarioAjustes(publico, conSesion *routing.Router) {
	exige := func(submodulo, accion string) *routing.Router {
		return conSesion.Middleware(permisos.Exige(submodulo, accion))
	}

	exige("inv.ajustes", permisos.Ver).Get("/inventario/ajustes", inventario.Ajustes)
	exige("inv.ajustes", permisos.Ver).Get("/inventario/ajustes/{id}", inventario.Documento).Where("id", routing.Number)
	exige("inv.ajustes", permisos.Crear).Post("/inventario/ajustes", inventario.CrearAjuste)
	exige("inv.ajustes", permisos.Anular).Patch("/inventario/ajustes/{id}/anular", inventario.Anular).Where("id", routing.Number)

	exige("compras.recepciones", permisos.Ver).Get("/inventario/recepciones", inventario.Recepciones)
	exige("compras.recepciones", permisos.Ver).Get("/inventario/recepciones/{id}", inventario.Documento).Where("id", routing.Number)
	exige("compras.recepciones", permisos.Crear).Post("/inventario/recepciones", inventario.CrearRecepcion)
	exige("compras.recepciones", permisos.Anular).Patch("/inventario/recepciones/{id}/anular", inventario.Anular).Where("id", routing.Number)
}
