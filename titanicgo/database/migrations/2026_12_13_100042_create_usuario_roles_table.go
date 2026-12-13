package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createUsuarioRolesTable(ctx context.Context) error {
	return schema.Create(ctx, "UsuarioRoles", func(table *schema.Blueprint) {
		table.Integer("UsuarioId")
		table.Integer("RolId")
		table.Primary("UsuarioId", "RolId")
		table.Index("RolId").Name("IX_UsuarioRoles_RolId")
		table.Foreign("RolId").References("Roles", "Id").Name("FK_UsuarioRoles_Roles_RolId").RestrictOnDelete().RestrictOnUpdate()
		table.Foreign("UsuarioId").References("Usuarios", "Id").Name("FK_UsuarioRoles_Usuarios_UsuarioId").CascadeOnDelete().RestrictOnUpdate()
	})
}
