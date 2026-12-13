package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addForeignKeysToConsumosCapaTable(ctx context.Context) error {
	return schema.Alter(ctx, "ConsumosCapa", func(table *schema.Blueprint) {
		table.Foreign("MovimientoId").References("MovimientosInventario", "Id").Name("FK_ConsumosCapa_MovimientosInventario_MovimientoId").CascadeOnDelete().RestrictOnUpdate()
	})
}
