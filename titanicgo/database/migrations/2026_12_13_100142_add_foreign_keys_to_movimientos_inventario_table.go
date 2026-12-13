package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addForeignKeysToMovimientosInventarioTable(ctx context.Context) error {
	return schema.Alter(ctx, "MovimientosInventario", func(table *schema.Blueprint) {
		table.Foreign("PrestamoDetalleId").References("PrestamoDetalle", "Id").Name("FK_MovimientosInventario_PrestamoDetalle_PrestamoDetalleId").RestrictOnDelete().RestrictOnUpdate()
	})
}
