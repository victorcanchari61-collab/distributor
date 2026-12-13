package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createConsumosCapaTable(ctx context.Context) error {
	return schema.Create(ctx, "ConsumosCapa", func(table *schema.Blueprint) {
		table.Integer("Id").AutoIncrement()
		table.Integer("MovimientoId")
		table.Integer("CapaId")
		table.Decimal("Cantidad", 18, 4)
		table.Decimal("CostoUnitario", 18, 4)
		table.Index("CapaId").Name("IX_ConsumosCapa_CapaId")
		table.Index("MovimientoId").Name("IX_ConsumosCapa_MovimientoId")
		table.Foreign("CapaId").References("CapasCosto", "Id").Name("FK_ConsumosCapa_CapasCosto_CapaId").RestrictOnDelete().RestrictOnUpdate()
	})
}
