package routes

import (
	"go.laravel.com/routing"

	"app/handlers/perfil"
	"app/handlers/roles"
	"app/handlers/usuarios"
	"app/permisos"
)

// rutasConfigUsuarios registra RolController, UsuarioController y PerfilController. publico va sin sesión;
// conSesion exige token. El perfil solo exige sesión: cada uno edita lo suyo.
func rutasConfigUsuarios(publico, conSesion *routing.Router) {
	const rol, usuario = "config.roles", "config.usuarios"
	conSesion.Middleware(permisos.Exige(rol, permisos.Ver)).Get("/rol", roles.Index)
	conSesion.Middleware(permisos.Exige(rol, permisos.Ver)).Get("/rol/{id}", roles.Show).Where("id", routing.Number)
	conSesion.Middleware(permisos.Exige(rol, permisos.Crear)).Post("/rol", roles.Store)
	conSesion.Middleware(permisos.Exige(rol, permisos.Editar)).Put("/rol/{id}", roles.Update).Where("id", routing.Number)
	conSesion.Middleware(permisos.Exige("config.accesos", permisos.Editar)).
		Put("/rol/{id}/permisos", roles.Permisos).Where("id", routing.Number)
	conSesion.Middleware(permisos.Exige(rol, permisos.Eliminar)).Delete("/rol/{id}", roles.Destroy).Where("id", routing.Number)

	conSesion.Middleware(permisos.Exige(usuario, permisos.Ver)).Get("/usuario", usuarios.Index)
	conSesion.Middleware(permisos.Exige(usuario, permisos.Ver)).Get("/usuario/{id}", usuarios.Show).Where("id", routing.Number)
	conSesion.Middleware(permisos.Exige(usuario, permisos.Crear)).Post("/usuario", usuarios.Store)
	conSesion.Middleware(permisos.Exige(usuario, permisos.Editar)).Put("/usuario/{id}", usuarios.Update).Where("id", routing.Number)

	conSesion.Get("/perfil", perfil.Show)
	conSesion.Put("/perfil", perfil.Update)
	conSesion.Put("/perfil/password", perfil.Password)
}
