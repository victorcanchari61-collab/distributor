package routes

import (
	"go.laravel.com/routing"

	"app/handlers/compras"
	"app/handlers/ordenescompra"
	"app/permisos"
)

// rutasCompras registra OrdenCompraController y CompraController. publico va sin sesión; conSesion exige token.
func rutasCompras(publico, conSesion *routing.Router) {
	const ordenes = "compras.ordenes"
	conSesion.Middleware(permisos.Exige(ordenes, permisos.Ver)).Get("/ordencompra", ordenescompra.Index)
	conSesion.Middleware(permisos.Exige(ordenes, permisos.Ver)).Get("/ordencompra/{id}", ordenescompra.Show).Where("id", routing.Number)
	conSesion.Middleware(permisos.Exige(ordenes, permisos.Ver)).Post("/ordencompra/listar", ordenescompra.Listar)
	conSesion.Middleware(permisos.Exige(ordenes, permisos.Ver)).Get("/ordencompra/resumen", ordenescompra.Resumen)
	conSesion.Middleware(permisos.Exige(ordenes, permisos.Crear)).Post("/ordencompra", ordenescompra.Store)
	conSesion.Middleware(permisos.Exige(ordenes, permisos.Editar)).Put("/ordencompra/{id}", ordenescompra.Update).Where("id", routing.Number)
	conSesion.Middleware(permisos.Exige(ordenes, permisos.Confirmar)).Patch("/ordencompra/{id}/confirmar", ordenescompra.Confirmar).Where("id", routing.Number)
	conSesion.Middleware(permisos.Exige(ordenes, permisos.Confirmar)).Post("/ordencompra/{id}/convertir", ordenescompra.Convertir).Where("id", routing.Number)
	conSesion.Middleware(permisos.Exige(ordenes, permisos.Anular)).Patch("/ordencompra/{id}/anular", ordenescompra.Anular).Where("id", routing.Number)

	const sub, pagar = "compras.compras", "finanzas.pagar"
	// La lista también la pide quien recibe mercadería (el selector de compras del modal de recepción).
	conSesion.Middleware(permisos.Alguno("compras.compras:ver", "compras.recepciones:crear")).Get("/compra", compras.Index)
	conSesion.Middleware(permisos.Exige(sub, permisos.Ver)).Get("/compra/{id}", compras.Show).Where("id", routing.Number)
	conSesion.Middleware(permisos.Exige(sub, permisos.Ver)).Post("/compra/listar", compras.Listar)
	conSesion.Middleware(permisos.Exige(sub, permisos.Ver)).Get("/compra/resumen", compras.Resumen)
	conSesion.Middleware(permisos.Alguno("compras.compras:ver", "compras.recepciones:ver")).Get("/compra/abiertas", compras.Abiertas)
	conSesion.Middleware(permisos.Alguno("compras.recepciones:ver", "compras.compras:ver")).Get("/compra/con-recepcion", compras.ConRecepcion)
	conSesion.Middleware(permisos.Exige(pagar, permisos.Ver)).Post("/compra/cuentasporpagar/listar", compras.ListarCuentasPorPagar)
	conSesion.Middleware(permisos.Exige(pagar, permisos.Ver)).Get("/compra/cuentasporpagar/resumen", compras.ResumenCuentasPorPagar)
	conSesion.Middleware(permisos.Exige(pagar, permisos.Ver)).Get("/compra/cuentasporpagar", compras.CuentasPorPagar)
	conSesion.Middleware(permisos.Exige(sub, permisos.Crear)).Post("/compra", compras.Store)
	conSesion.Middleware(permisos.Exige(sub, permisos.Editar)).Put("/compra/{id}", compras.Update).Where("id", routing.Number)
	conSesion.Middleware(permisos.Exige(sub, permisos.Anular)).Patch("/compra/{id}/anular", compras.Anular).Where("id", routing.Number)
	conSesion.Middleware(permisos.Exige(sub, permisos.Cobrar)).Post("/compra/{id}/pagos", compras.RegistrarPago).Where("id", routing.Number)
	conSesion.Middleware(permisos.Exige(sub, permisos.Cobrar)).Put("/compra/{id}/pagos/{pagoId}", compras.EditarPago).Where("id", routing.Number).Where("pagoId", routing.Number)
	conSesion.Middleware(permisos.Exige(sub, permisos.Cobrar)).Delete("/compra/{id}/pagos/{pagoId}", compras.AnularPago).Where("id", routing.Number).Where("pagoId", routing.Number)
}
