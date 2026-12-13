package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createRolesTable(ctx context.Context) error {
	return schema.Create(ctx, "Roles", func(table *schema.Blueprint) {
		table.Integer("Id").AutoIncrement()
		table.String("Nombre").Length(60)
		table.String("Descripcion").Length(250).Nullable()
		table.Boolean("Activo")
		table.Boolean("DelSistema")
		table.DateTime("FechaCreacion").Precision(6)
		table.Unique("Nombre").Name("IX_Roles_Nombre")
	})
}
