package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createUsuariosTable(ctx context.Context) error {
	return schema.Create(ctx, "Usuarios", func(table *schema.Blueprint) {
		table.Integer("Id").AutoIncrement()
		table.String("Nombre").Length(100)
		table.String("Email").Length(100).Nullable()
		table.String("PasswordHash").Length(256)
		table.Integer("RolId")
		table.Boolean("Activo")
		table.DateTime("FechaCreacion").Precision(6)
		table.String("Dni").Length(8).Nullable()
		table.String("Foto").Length(250).Nullable()
		table.String("Telefono").Length(20).Nullable()
		table.Integer("EmpleadoId").Nullable()
		table.String("NombreUsuario").Length(30).Nullable()
		table.Unique("Email").Name("IX_Usuarios_Email")
		table.Unique("EmpleadoId").Name("IX_Usuarios_EmpleadoId")
		table.Unique("NombreUsuario").Name("IX_Usuarios_NombreUsuario")
		table.Index("RolId").Name("IX_Usuarios_RolId")
		table.Foreign("EmpleadoId").References("Empleados", "Id").Name("FK_Usuarios_Empleados_EmpleadoId").RestrictOnDelete().RestrictOnUpdate()
		table.Foreign("RolId").References("Roles", "Id").Name("FK_Usuarios_Roles_RolId").RestrictOnDelete().RestrictOnUpdate()
	})
}
