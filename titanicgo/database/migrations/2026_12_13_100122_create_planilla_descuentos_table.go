package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createPlanillaDescuentosTable(ctx context.Context) error {
	return schema.Create(ctx, "PlanillaDescuentos", func(table *schema.Blueprint) {
		table.Integer("Id").AutoIncrement()
		table.Integer("PlanillaDetalleId")
		table.Integer("DescuentoFaltanteId")
		table.Decimal("Monto", 18, 2)
		table.Index("DescuentoFaltanteId").Name("IX_PlanillaDescuentos_DescuentoFaltanteId")
		table.Index("PlanillaDetalleId").Name("IX_PlanillaDescuentos_PlanillaDetalleId")
		table.Foreign("DescuentoFaltanteId").References("DescuentosFaltante", "Id").Name("FK_PlanillaDescuentos_DescuentosFaltante_DescuentoFaltanteId").RestrictOnDelete().RestrictOnUpdate()
		table.Foreign("PlanillaDetalleId").References("PlanillaDetalles", "Id").Name("FK_PlanillaDescuentos_PlanillaDetalles_PlanillaDetalleId").CascadeOnDelete().RestrictOnUpdate()
	})
}
