package routes

import (
	"go.laravel.com/routing"

	"app/handlers/devolucionesproveedor"
	"app/permisos"
)

// rutasDevolucionesProveedor registra DevolucionProveedorController. publico va sin sesión; conSesion exige token.
func rutasDevolucionesProveedor(publico, conSesion *routing.Router) {
	const sub = "compras.devoluciones"
	conSesion.Middleware(permisos.Exige(sub, permisos.Ver)).Get("/devolucion-proveedor", devolucionesproveedor.Index)
	conSesion.Middleware(permisos.Exige(sub, permisos.Ver)).Get("/devolucion-proveedor/{id}", devolucionesproveedor.Show).Where("id", routing.Number)
	conSesion.Middleware(permisos.Exige(sub, permisos.Crear)).Post("/devolucion-proveedor", devolucionesproveedor.Store)
	conSesion.Middleware(permisos.Exige(sub, permisos.Anular)).Patch("/devolucion-proveedor/{id}/anular", devolucionesproveedor.Anular).Where("id", routing.Number)

	// Saldo a favor
	conSesion.Middleware(permisos.Alguno("compras.devoluciones:ver", "finanzas.pagar:ver")).Get("/devolucion-proveedor/saldos", devolucionesproveedor.Saldos)
	conSesion.Middleware(permisos.Alguno("compras.devoluciones:ver", "compras.compras:cobrar", "finanzas.pagar:ver")).Get("/devolucion-proveedor/saldos/{proveedorId}", devolucionesproveedor.Saldo).Where("proveedorId", routing.Number)
	conSesion.Middleware(permisos.Alguno("compras.devoluciones:ver", "finanzas.pagar:ver")).Get("/devolucion-proveedor/saldos/{proveedorId}/movimientos", devolucionesproveedor.Movimientos).Where("proveedorId", routing.Number)
	conSesion.Middleware(permisos.Exige(sub, permisos.Cobrar)).Post("/devolucion-proveedor/saldos/{proveedorId}/cobrar", devolucionesproveedor.Cobrar).Where("proveedorId", routing.Number)
	conSesion.Middleware(permisos.Exige(sub, permisos.Cobrar)).Delete("/devolucion-proveedor/saldos/movimientos/{movimientoId}", devolucionesproveedor.AnularCobro).Where("movimientoId", routing.Number)
	conSesion.Middleware(permisos.Exige("compras.compras", permisos.Cobrar)).Post("/compra/{compraId}/saldo-favor", devolucionesproveedor.AplicarSaldo).Where("compraId", routing.Number)
}
