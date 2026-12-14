package routes

import (
	"go.laravel.com/routing"

	"app/handlers/almacenes"
	"app/handlers/inventario"
	"app/handlers/motivos"
	"app/permisos"
)

// rutasInventarioMotor registra almacenes, motivos, stock, documentos y kardex.
func rutasInventarioMotor(publico, conSesion *routing.Router) {
	exige := func(submodulo, accion string) *routing.Router {
		return conSesion.Middleware(permisos.Exige(submodulo, accion))
	}

	conSesion.Middleware(permisos.Alguno("inv.almacenes:ver", "inv.stock:ver", "inv.kardex:ver", "fact.pedidos:ver",
		"fact.notaventa:ver", "compras.compras:ver", "compras.ordenes:ver", "compras.recepciones:ver")).
		Get("/almacen/opciones", almacenes.Opciones)
	exige("inv.almacenes", permisos.Ver).Get("/almacen", almacenes.Index)
	exige("inv.almacenes", permisos.Ver).Get("/almacen/{id}", almacenes.Show).Where("id", routing.Number)
	exige("inv.almacenes", permisos.Crear).Post("/almacen", almacenes.Store)
	exige("inv.almacenes", permisos.Editar).Put("/almacen/{id}", almacenes.Update).Where("id", routing.Number)
	exige("inv.almacenes", permisos.Eliminar).Delete("/almacen/{id}", almacenes.Destroy).Where("id", routing.Number)

	exige("inv.ajustes", permisos.Ver).Get("/motivo", motivos.Index)
	exige("inv.ajustes", permisos.Crear).Post("/motivo", motivos.Store)
	exige("inv.ajustes", permisos.Editar).Put("/motivo/{id}", motivos.Update).Where("id", routing.Number)
	exige("inv.ajustes", permisos.Editar).Delete("/motivo/{id}", motivos.Destroy).Where("id", routing.Number)

	stock := exige("inv.stock", permisos.Ver)
	stock.Get("/inventario/stock", inventario.Stock)
	stock.Get("/inventario/stock/{productoId}", inventario.StockProducto).Where("productoId", routing.Number)
	stock.Post("/inventario/stock/listar", inventario.ListarStock)
	stock.Get("/inventario/stock/resumen", inventario.ResumenStock)
	// Lo que se puede prometer lo lee cualquiera que venda o compre, sin ver costos.
	conSesion.Middleware(permisos.Alguno("inv.stock:ver", "fact.pedidos:ver", "fact.notaventa:ver", "compras.compras:ver",
		"compras.ordenes:ver", "inv.ajustes:ver", "inv.transferencias:ver", "inv.prestamos:ver")).
		Get("/inventario/disponible", inventario.Disponible)
	exige("inv.lotes", permisos.Ver).Get("/inventario/lotes", inventario.Lotes)

	documentos := conSesion.Middleware(permisos.Alguno("inv.ajustes:ver", "inv.transferencias:ver", "compras.recepciones:ver"))
	documentos.Post("/inventario/documentos/listar", inventario.ListarDocumentos)
	documentos.Get("/inventario/documentos/resumen", inventario.ResumenDocumentos)

	kardex := exige("inv.kardex", permisos.Ver)
	kardex.Post("/inventario/kardex/listar", inventario.ListarKardex)
	kardex.Get("/inventario/kardex/resumen", inventario.ResumenKardex)
	kardex.Get("/inventario/kardex", inventario.Kardex)
}
