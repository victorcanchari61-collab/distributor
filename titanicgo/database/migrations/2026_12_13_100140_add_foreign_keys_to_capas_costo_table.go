package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addForeignKeysToCapasCostoTable(ctx context.Context) error {
	return schema.Alter(ctx, "CapasCosto", func(table *schema.Blueprint) {
		table.Foreign("MovimientoId").References("MovimientosInventario", "Id").Name("FK_CapasCosto_MovimientosInventario_MovimientoId").CascadeOnDelete().RestrictOnUpdate()
	})
}
