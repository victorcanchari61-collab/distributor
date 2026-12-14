package routes

import (
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/archivo"
	"app/handlers/flota"
	"app/permisos"
	"app/servicios"
)

// rutasTmsFlota registra la flota (tipos de vehículo, vehículos con su recorrido y conductores) y la subida
// de imágenes. publico va sin sesión; conSesion exige token.
func rutasTmsFlota(publico, conSesion *routing.Router) {
	const flotaSub, conductores = "tms.flota", "tms.conductores"

	conSesion.Middleware(permisos.Exige(flotaSub, permisos.Ver)).Get("/tipovehiculo", flota.TiposIndex)
	conSesion.Middleware(permisos.Exige(flotaSub, permisos.Ver)).
		Get("/tipovehiculo/{id}", flota.TiposShow).Where("id", routing.Number)
	conSesion.Middleware(permisos.Exige(flotaSub, permisos.Crear)).Post("/tipovehiculo", flota.TiposStore)
	conSesion.Middleware(permisos.Exige(flotaSub, permisos.Editar)).
		Put("/tipovehiculo/{id}", flota.TiposUpdate).Where("id", routing.Number)

	// La lista la lee también quien ve Despachos: la pantalla pinta la placa de cada camión.
	conSesion.Middleware(permisos.Alguno("tms.flota:ver", "tms.despachos:ver")).Get("/vehiculo", flota.VehiculosIndex)
	conSesion.Middleware(permisos.Exige(flotaSub, permisos.Ver)).Get("/vehiculo/resumen", flota.VehiculosResumen)
	conSesion.Middleware(permisos.Exige(flotaSub, permisos.Ver)).
		Get("/vehiculo/{id}", flota.VehiculosShow).Where("id", routing.Number)
	conSesion.Middleware(permisos.Exige(flotaSub, permisos.Crear)).Post("/vehiculo", flota.VehiculosStore)
	conSesion.Middleware(permisos.Exige(flotaSub, permisos.Editar)).
		Put("/vehiculo/{id}", flota.VehiculosUpdate).Where("id", routing.Number)
	// Quien arma despachos llena las rutas del día desde aquí sin entrar a Flota.
	conSesion.Middleware(permisos.Alguno("tms.flota:ver", "tms.despachos:crear", "tms.despachos:editar")).
		Get("/vehiculo/{id}/recorrido", flota.Recorrido).Where("id", routing.Number)
	conSesion.Middleware(permisos.Exige(flotaSub, permisos.Editar)).
		Put("/vehiculo/{id}/recorrido", flota.GuardarRecorrido).Where("id", routing.Number)

	conSesion.Middleware(permisos.Alguno("tms.conductores:ver", "tms.despachos:ver")).Get("/conductor", flota.ConductoresIndex)
	conSesion.Middleware(permisos.Exige(conductores, permisos.Ver)).Get("/conductor/resumen", flota.ConductoresResumen)
	conSesion.Middleware(permisos.Exige(conductores, permisos.Ver)).
		Get("/conductor/{id}", flota.ConductoresShow).Where("id", routing.Number)
	conSesion.Middleware(permisos.Exige(conductores, permisos.Crear)).Post("/conductor", flota.ConductoresStore)
	conSesion.Middleware(permisos.Exige(conductores, permisos.Editar)).
		Put("/conductor/{id}", flota.ConductoresUpdate).Where("id", routing.Number)

	// Cualquiera con sesión puede subir una imagen ([Authorize] sin permiso en .NET).
	conSesion.Post("/archivo/imagen", archivo.Imagen).
		Limits(web.Limits{Uploads: servicios.ArchivoTamanoMaximo})
}
