package models

import (
	"context"
	"strconv"

	"go.laravel.com/auth"
)

func (u Usuario) AuthIdentifier() string    { return strconv.FormatInt(u.ID, 10) }
func (u Usuario) AuthPassword() string      { return u.PasswordHash }
func (u Usuario) AuthRememberToken() string { return "" }

// UsuarioActual es quien hace la petición, leído del token (IUsuarioActual en .NET). Solo trae el Id: el
// resto se consulta cuando hace falta, igual que allá.
func UsuarioActual(ctx context.Context) *Usuario {
	return auth.User[Usuario](ctx)
}
