package routes

import (
	"go.laravel.com/routing"

	"app/handlers/inventario"
	"app/permisos"
)

// rutasInventarioTraslados registra transferencias entre almacenes y préstamos con terceros.
func rutasInventarioTraslados(publico, conSesion *routing.Router) {
	exige := func(submodulo, accion string) *routing.Router {
		return conSesion.Middleware(permisos.Exige(submodulo, accion))
	}

	exige("inv.transferencias", permisos.Ver).Get("/inventario/transferencias", inventario.Transferencias)
	exige("inv.transferencias", permisos.Ver).Get("/inventario/transferencias/{id}", inventario.Transferencia).Where("id", routing.Number)
	exige("inv.transferencias", permisos.Crear).Post("/inventario/transferencias", inventario.CrearTransferencia)

	exige("inv.prestamos", permisos.Ver).Get("/inventario/prestamos/resumen", inventario.ResumenPrestamos)
	exige("inv.prestamos", permisos.Ver).Post("/inventario/prestamos/listar", inventario.ListarPrestamos)
	exige("inv.prestamos", permisos.Ver).Get("/inventario/prestamos", inventario.Prestamos)
	exige("inv.prestamos", permisos.Ver).Get("/inventario/prestamos/{id}", inventario.Prestamo).Where("id", routing.Number)
	exige("inv.prestamos", permisos.Crear).Post("/inventario/prestamos", inventario.CrearPrestamo)
	exige("inv.prestamos", permisos.Confirmar).Post("/inventario/prestamos/{id}/devolucion", inventario.DevolverPrestamo).Where("id", routing.Number)
	exige("inv.prestamos", permisos.Anular).Patch("/inventario/prestamos/devoluciones/{id}/anular", inventario.AnularDevolucionPrestamo).Where("id", routing.Number)
	exige("inv.prestamos", permisos.Anular).Patch("/inventario/prestamos/{id}/anular", inventario.AnularPrestamo).Where("id", routing.Number)
}
