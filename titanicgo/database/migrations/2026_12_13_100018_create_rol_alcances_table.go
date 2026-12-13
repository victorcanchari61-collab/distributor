package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createRolAlcancesTable(ctx context.Context) error {
	return schema.Create(ctx, "RolAlcances", func(table *schema.Blueprint) {
		table.Integer("Id").AutoIncrement()
		table.Integer("RolId")
		table.String("Submodulo").Length(60)
		table.String("Alcance").Length(20)
		table.Unique("RolId", "Submodulo").Name("IX_RolAlcances_RolId_Submodulo")
		table.Foreign("RolId").References("Roles", "Id").Name("FK_RolAlcances_Roles_RolId").CascadeOnDelete().RestrictOnUpdate()
	})
}
