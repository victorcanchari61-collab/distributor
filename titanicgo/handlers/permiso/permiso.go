// Package permiso son las consultas de permisos de quien está conectado (PermisoController de .NET).
package permiso

import (
	"strings"

	"go.laravel.com/web"

	"app/models"
	"app/permisos"
)

type submodulo struct {
	Submodulo string   `json:"submodulo"`
	Modulo    string   `json:"modulo"`
	Acciones  []string `json:"acciones"`
}

// Catalogo es GET /api/permiso/catalogo: de aquí dibuja la pantalla de Accesos su matriz.
func Catalogo(r *web.Request) *web.Response {
	lista := make([]submodulo, len(permisos.Catalogo))
	for i, s := range permisos.Catalogo {
		modulo, _, _ := strings.Cut(s.Clave, ".")
		lista[i] = submodulo{Submodulo: s.Clave, Modulo: modulo, Acciones: s.Acciones}
	}
	return web.JSON(lista)
}

// Mios es GET /api/permiso/mios: las claves "submodulo:accion" que tiene ahora quien pregunta.
func Mios(r *web.Request) *web.Response {
	claves, err := permisos.DeUsuario(r, models.UsuarioActual(r).ID)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(claves)
}

// CatalogoAlcances es GET /api/permiso/alcances/catalogo.
func CatalogoAlcances(r *web.Request) *web.Response {
	return web.JSON(struct {
		Submodulos []string `json:"submodulos"`
		Niveles    []string `json:"niveles"`
	}{permisos.SubmodulosConAlcance, []string{permisos.AlcanceTodos, permisos.AlcanceMisClientes, permisos.AlcancePropios}})
}

// MisAlcances es GET /api/permiso/alcances/mios: el alcance de quien pregunta en cada pantalla que lo admite.
func MisAlcances(r *web.Request) *web.Response {
	id := models.UsuarioActual(r).ID
	resultado := map[string]string{}
	for _, s := range permisos.SubmodulosConAlcance {
		alcance, err := permisos.Alcance(r, id, s)
		if err != nil {
			return web.Fail(err)
		}
		resultado[s] = alcance
	}
	return web.JSON(resultado)
}
