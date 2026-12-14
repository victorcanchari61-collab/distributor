package routes

import (
	"go.laravel.com/routing"

	"app/handlers/consulta"
)

// rutasConsulta registra ConsultaController (RUC y DNI). Basta con tener sesión.
func rutasConsulta(publico, conSesion *routing.Router) {
	conSesion.Get("/consulta/ruc/{ruc}", consulta.Ruc)
	conSesion.Get("/consulta/dni/{dni}", consulta.Dni)
}
