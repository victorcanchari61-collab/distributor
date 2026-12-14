package routes

import (
	"go.laravel.com/routing"

	"app/handlers/bancos"
	"app/handlers/conciliacion"
	"app/handlers/cuentasfinancieras"
	"app/handlers/movimientosdinero"
	"app/permisos"
)

// rutasFinanzasCuentas registra CuentaFinancieraController, BancoController, MovimientoDineroController y
// ConciliacionBancariaController. publico va sin sesión; conSesion exige token.
func rutasFinanzasCuentas(publico, conSesion *routing.Router) {
	// Ver una cuenta vale desde Mi Caja/Caja General, desde Cajas o desde Bancos, según quién pregunte.
	ver := permisos.Alguno("finanzas.caja:ver", "finanzas.cajas:ver", "finanzas.bancos:ver")
	conSesion.Middleware(ver).Get("/cuentafinanciera", cuentasfinancieras.Index)
	conSesion.Middleware(ver).Get("/cuentafinanciera/{id}", cuentasfinancieras.Show).Where("id", routing.Number)
	conSesion.Middleware(ver).Get("/cuentafinanciera/{id}/movimientos", cuentasfinancieras.Movimientos).Where("id", routing.Number)
	conSesion.Middleware(permisos.Alguno("finanzas.cajas:crear", "finanzas.bancos:crear")).
		Post("/cuentafinanciera", cuentasfinancieras.Store)
	conSesion.Middleware(permisos.Alguno("finanzas.cajas:editar", "finanzas.bancos:editar")).
		Put("/cuentafinanciera/{id}", cuentasfinancieras.Update).Where("id", routing.Number)
	conSesion.Middleware(permisos.Exige("finanzas.cajas", permisos.Crear)).
		Post("/cuentafinanciera/boveda", cuentasfinancieras.Boveda)
	conSesion.Middleware(permisos.Exige("finanzas.movimientos", permisos.Transferir)).
		Post("/cuentafinanciera/transferir", cuentasfinancieras.Transferir)
	conSesion.Middleware(permisos.Alguno("finanzas.movimientos:anular", "finanzas.cajas:editar")).
		Patch("/cuentafinanciera/transferencias/{movimientoId}/anular", cuentasfinancieras.AnularTransferencia).
		Where("movimientoId", routing.Number)

	const bancosSub = "finanzas.bancos"
	conSesion.Middleware(permisos.Exige(bancosSub, permisos.Ver)).Get("/banco", bancos.Index)
	conSesion.Middleware(permisos.Exige(bancosSub, permisos.Crear)).Post("/banco", bancos.Store)
	conSesion.Middleware(permisos.Exige(bancosSub, permisos.Editar)).Put("/banco/{id}", bancos.Update).Where("id", routing.Number)

	const movimientos = "finanzas.movimientos"
	conSesion.Middleware(permisos.Exige(movimientos, permisos.Ver)).Get("/movimientodinero", movimientosdinero.Index)
	conSesion.Middleware(permisos.Exige(movimientos, permisos.Ver)).Get("/movimientodinero/cuentas", movimientosdinero.Cuentas)

	conSesion.Middleware(permisos.Exige(bancosSub, permisos.Ver)).
		Get("/conciliacionbancaria/cuenta/{cuentaFinancieraId}", conciliacion.Index).Where("cuentaFinancieraId", routing.Number)
	conSesion.Middleware(permisos.Exige(bancosSub, permisos.Crear)).Post("/conciliacionbancaria", conciliacion.Store)
	conSesion.Middleware(permisos.Exige(bancosSub, permisos.Editar)).
		Patch("/conciliacionbancaria/{id}/conciliar", conciliacion.Conciliar).Where("id", routing.Number)
}
