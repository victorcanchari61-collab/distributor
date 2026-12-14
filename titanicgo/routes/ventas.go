package routes

import (
	"go.laravel.com/routing"

	"app/handlers/notasventa"
	"app/handlers/pedidos"
	"app/permisos"
)

// rutasVentas registra PedidoController y NotaVentaController. publico va sin sesión; conSesion exige token.
func rutasVentas(publico, conSesion *routing.Router) {
	const ped = "fact.pedidos"
	conSesion.Middleware(permisos.Exige(ped, permisos.Ver)).Get("/pedido", pedidos.Index)
	conSesion.Middleware(permisos.Exige(ped, permisos.Ver)).Get("/pedido/{id}", pedidos.Show).Where("id", routing.Number)
	conSesion.Middleware(permisos.Exige(ped, permisos.Ver)).Post("/pedido/listar", pedidos.Listar)
	conSesion.Middleware(permisos.Exige(ped, permisos.Ver)).Get("/pedido/resumen", pedidos.Resumen)
	conSesion.Middleware(permisos.Exige(ped, permisos.Ver)).Get("/pedido/opciones", pedidos.Opciones)
	conSesion.Middleware(permisos.Exige(ped, permisos.Ver)).Get("/pedido/{id}/historial", pedidos.Historial).Where("id", routing.Number)
	conSesion.Middleware(permisos.Exige(ped, permisos.Crear)).Post("/pedido", pedidos.Store)
	conSesion.Middleware(permisos.Exige(ped, permisos.Editar)).Put("/pedido/{id}", pedidos.Update).Where("id", routing.Number)
	conSesion.Middleware(permisos.Exige(ped, permisos.Confirmar)).Patch("/pedido/{id}/confirmar", pedidos.Confirmar).Where("id", routing.Number)
	conSesion.Middleware(permisos.Exige(ped, permisos.Confirmar)).Post("/pedido/{id}/noentregado", pedidos.NoEntregado).Where("id", routing.Number)
	conSesion.Middleware(permisos.Exige(ped, permisos.Confirmar)).Delete("/pedido/{id}/noentregado", pedidos.QuitarNoEntregado).Where("id", routing.Number)
	conSesion.Middleware(permisos.Exige(ped, permisos.Anular)).Patch("/pedido/{id}/anular", pedidos.Anular).Where("id", routing.Number)

	const nv, cobrar, novedades = "fact.notaventa", "finanzas.cobrar", "tms.novedades"
	conSesion.Middleware(permisos.Exige(nv, permisos.Ver)).Get("/notaventa", notasventa.Index)
	conSesion.Middleware(permisos.Exige(nv, permisos.Ver)).Get("/notaventa/{id}", notasventa.Show).Where("id", routing.Number)
	conSesion.Middleware(permisos.Exige(nv, permisos.Ver)).Post("/notaventa/listar", notasventa.Listar)
	conSesion.Middleware(permisos.Exige(nv, permisos.Ver)).Get("/notaventa/resumen", notasventa.Resumen)
	conSesion.Middleware(permisos.Exige(nv, permisos.Ver)).Get("/notaventa/opciones", notasventa.Opciones)
	conSesion.Middleware(permisos.Exige(nv, permisos.Ver)).Get("/notaventa/{id}/historial", notasventa.Historial).Where("id", routing.Number)
	conSesion.Middleware(permisos.Exige(cobrar, permisos.Ver)).Post("/notaventa/cuentasporcobrar/listar", notasventa.ListarCuentasPorCobrar)
	conSesion.Middleware(permisos.Exige(cobrar, permisos.Ver)).Get("/notaventa/cuentasporcobrar/resumen", notasventa.ResumenCuentasPorCobrar)
	conSesion.Middleware(permisos.Exige(cobrar, permisos.Ver)).Get("/notaventa/cuentasporcobrar/opciones", notasventa.OpcionesCuentasPorCobrar)
	conSesion.Middleware(permisos.Exige(cobrar, permisos.Ver)).Get("/notaventa/cuentasporcobrar", notasventa.CuentasPorCobrar)
	conSesion.Middleware(permisos.Exige(nv, permisos.Crear)).Post("/notaventa", notasventa.Store)
	conSesion.Middleware(permisos.Exige(nv, permisos.Editar)).Put("/notaventa/{id}", notasventa.Update).Where("id", routing.Number)
	conSesion.Middleware(permisos.Exige(nv, permisos.Anular)).Patch("/notaventa/{id}/anular", notasventa.Anular).Where("id", routing.Number)
	conSesion.Middleware(permisos.Exige(novedades, permisos.Ver)).Get("/notaventa/recojo/pendientes", notasventa.RecojosPendientes)
	conSesion.Middleware(permisos.Exige(novedades, permisos.Confirmar)).Patch("/notaventa/recojo/{id}/verificar", notasventa.VerificarRecojo).Where("id", routing.Number)
	conSesion.Middleware(permisos.Exige(nv, permisos.Cobrar)).Post("/notaventa/{id}/pagos", notasventa.RegistrarPago).Where("id", routing.Number)
	conSesion.Middleware(permisos.Exige(nv, permisos.Cobrar)).Put("/notaventa/{id}/pagos/{pagoId}", notasventa.EditarPago).Where("id", routing.Number).Where("pagoId", routing.Number)
	conSesion.Middleware(permisos.Exige(nv, permisos.Cobrar)).Delete("/notaventa/{id}/pagos/{pagoId}", notasventa.AnularPago).Where("id", routing.Number).Where("pagoId", routing.Number)
}
