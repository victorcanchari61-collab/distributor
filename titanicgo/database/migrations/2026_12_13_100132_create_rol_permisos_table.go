package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createRolPermisosTable(ctx context.Context) error {
	return schema.Create(ctx, "RolPermisos", func(table *schema.Blueprint) {
		table.Integer("Id").AutoIncrement()
		table.Integer("RolId")
		table.String("Accion").Length(20).Default("")
		table.String("Submodulo").Length(60).Default("")
		table.Time("HoraDesde").Precision(6).Nullable()
		table.Time("HoraHasta").Precision(6).Nullable()
		table.Unique("RolId", "Submodulo", "Accion").Name("IX_RolPermisos_RolId_Submodulo_Accion")
		table.Foreign("RolId").References("Roles", "Id").Name("FK_RolPermisos_Roles_RolId").CascadeOnDelete().RestrictOnUpdate()
	})
}
