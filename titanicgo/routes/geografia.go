package routes

import (
	"go.laravel.com/routing"

	"app/handlers/listasprecio"
	"app/handlers/rutas"
	"app/handlers/ubigeo"
	"app/permisos"
)

// rutasGeografia registra ubigeo, rutas de reparto y listas de precios. publico va sin sesión; conSesion exige
// token.
func rutasGeografia(publico, conSesion *routing.Router) {
	conSesion.Get("/ubigeo/departamentos", ubigeo.Departamentos)
	conSesion.Get("/ubigeo/provincias", ubigeo.Provincias)
	conSesion.Get("/ubigeo/distritos", ubigeo.Distritos)

	// También la lee quien ve Despachos: la pantalla pinta el nombre de la ruta de cada camión.
	conSesion.Middleware(permisos.Alguno("tms.rutas:ver", "tms.despachos:ver")).Get("/ruta", rutas.Index)
	conSesion.Middleware(permisos.Exige("tms.rutas", permisos.Ver)).Get("/ruta/{id}", rutas.Show).Where("id", routing.Number)
	conSesion.Middleware(permisos.Exige("tms.rutas", permisos.Crear)).Post("/ruta", rutas.Store)
	conSesion.Middleware(permisos.Exige("tms.rutas", permisos.Editar)).Put("/ruta/{id}", rutas.Update).Where("id", routing.Number)

	const precios = "fact.precios"
	// Las listas sin sus precios: quien toma un pedido o arma una venta elige con cuál vende.
	vende := permisos.Alguno("fact.precios:ver", "fact.pedidos:ver", "fact.notaventa:ver")
	conSesion.Middleware(vende).Get("/listaprecio", listasprecio.Index)
	conSesion.Middleware(vende).Get("/listaprecio/precio-venta", listasprecio.PrecioVenta)
	conSesion.Middleware(permisos.Exige(precios, permisos.Ver)).Get("/listaprecio/{id}", listasprecio.Show).Where("id", routing.Number)
	conSesion.Middleware(permisos.Exige(precios, permisos.Crear)).Post("/listaprecio", listasprecio.Store)
	conSesion.Middleware(permisos.Exige(precios, permisos.Editar)).Put("/listaprecio/{id}", listasprecio.Update).Where("id", routing.Number)
	conSesion.Middleware(permisos.Exige(precios, permisos.Editar)).Patch("/listaprecio/{id}/predeterminada", listasprecio.Predeterminada).Where("id", routing.Number)
	conSesion.Middleware(permisos.Exige(precios, permisos.Eliminar)).Delete("/listaprecio/{id}", listasprecio.Destroy).Where("id", routing.Number)
	conSesion.Middleware(permisos.Exige(precios, permisos.Ver)).Get("/listaprecio/{id}/precios", listasprecio.Precios).Where("id", routing.Number)
	conSesion.Middleware(permisos.Exige(precios, permisos.Editar)).Put("/listaprecio/{id}/precios", listasprecio.GuardarPrecios).Where("id", routing.Number)
	conSesion.Middleware(permisos.Exige(precios, permisos.Eliminar)).Delete("/listaprecio/precios/{precioId}", listasprecio.EliminarPrecio).Where("precioId", routing.Number)
	conSesion.Middleware(permisos.Exige(precios, permisos.Ver)).Get("/listaprecio/{id}/resolver", listasprecio.Resolver).Where("id", routing.Number)
}
