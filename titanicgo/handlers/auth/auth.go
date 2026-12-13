// Package auth es el inicio de sesión (AuthController de .NET).
package auth

import (
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/web"

	"app/models"
	"app/sesion"
	"app/support/errores"
	"app/support/net"
)

type Credenciales struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type Respuesta struct {
	Token   string        `json:"token"`
	Usuario UsuarioSesion `json:"usuario"`
}

// UsuarioSesion es el UsuarioResponse del login. Empleado y rutas van vacíos, como en .NET: el login no
// los carga y el panel los pide después si los necesita.
type UsuarioSesion struct {
	ID            int64     `json:"id"`
	Nombre        string    `json:"nombre"`
	Email         string    `json:"email"`
	Dni           *string   `json:"dni"`
	NombreUsuario *string   `json:"nombreUsuario"`
	Telefono      *string   `json:"telefono"`
	Foto          *string   `json:"foto"`
	RolID         int64     `json:"rolId"`
	Rol           string    `json:"rol"`
	RolIDs        []int64   `json:"rolIds"`
	Roles         []string  `json:"roles"`
	EmpleadoID    *int64    `json:"empleadoId"`
	Empleado      *string   `json:"empleado"`
	RutaIDs       []int64   `json:"rutaIds"`
	Rutas         []string  `json:"rutas"`
	Activo        bool      `json:"activo"`
	FechaCreacion net.Fecha `json:"fechaCreacion"`
}

// Store es POST /api/auth/login: entra con correo, DNI o nombre de usuario.
func Store(r *web.Request) *web.Response {
	var c Credenciales
	if err := r.BindInto(&c); err != nil {
		return web.Fail(err)
	}
	if err := errores.Validar(
		errores.Si(strings.TrimSpace(c.Email) == "", "'Email' no debería estar vacío."),
		errores.Si(len(c.Email) > 100, "Ingresa tu correo o tu DNI"),
		errores.Si(c.Password == "", "'Password' no debería estar vacío."),
	); err != nil {
		return web.Fail(err)
	}

	texto := strings.TrimSpace(c.Email)
	usuarios, err := db.Select[models.Usuario](r,
		"select * from Usuarios where Email = ? or (Dni is not null and Dni = ?) or (NombreUsuario is not null and NombreUsuario = ?) limit 1",
		texto, texto, texto)
	if err != nil {
		return web.Fail(err)
	}
	if len(usuarios) == 0 || !sesion.Coincide(usuarios[0].PasswordHash, c.Password) {
		return web.Fail(errores.NoAutorizado("Credenciales inválidas"))
	}
	u := usuarios[0]
	if !u.Activo {
		return web.Fail(errores.NoAutorizado("El usuario está desactivado"))
	}

	roles, err := rolesDe(r, u)
	if err != nil {
		return web.Fail(err)
	}
	// Desactivar un rol tiene que significar algo: con varios roles basta con que uno siga activo.
	algunoActivo := false
	for _, rol := range roles {
		algunoActivo = algunoActivo || rol.Activo
	}
	if !algunoActivo {
		return web.Fail(errores.NoAutorizado("El rol de este usuario está desactivado"))
	}

	nombres := make([]string, len(roles))
	ids := make([]int64, len(roles))
	for i, rol := range roles {
		nombres[i], ids[i] = rol.Nombre, rol.ID
	}
	token, err := sesion.Emitir(u, nombres)
	if err != nil {
		return web.Fail(err)
	}

	email := ""
	if u.Email != nil {
		email = *u.Email
	}
	return web.JSON(Respuesta{Token: token, Usuario: UsuarioSesion{
		ID: u.ID, Nombre: u.Nombre, Email: email, Dni: u.Dni, NombreUsuario: u.NombreUsuario,
		Telefono: u.Telefono, Foto: u.Foto, RolID: u.RolId, Rol: strings.Join(nombres, ", "),
		RolIDs: ids, Roles: nombres, EmpleadoID: u.EmpleadoId, RutaIDs: []int64{}, Rutas: []string{},
		Activo: u.Activo, FechaCreacion: u.FechaCreacion,
	}})
}

// rolesDe es el rol principal primero y luego los adicionales, sin repetir.
func rolesDe(r *web.Request, u models.Usuario) ([]models.Rol, error) {
	roles, err := db.Select[models.Rol](r, "select * from Roles where Id = ?", u.RolId)
	if err != nil {
		return nil, err
	}
	adicionales, err := db.Select[models.Rol](r,
		"select r.* from UsuarioRoles ur join Roles r on r.Id = ur.RolId where ur.UsuarioId = ? and r.Id <> ? order by ur.RolId",
		u.ID, u.RolId)
	return append(roles, adicionales...), err
}
