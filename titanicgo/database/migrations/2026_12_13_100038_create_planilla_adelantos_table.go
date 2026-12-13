package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createPlanillaAdelantosTable(ctx context.Context) error {
	return schema.Create(ctx, "PlanillaAdelantos", func(table *schema.Blueprint) {
		table.Integer("Id").AutoIncrement()
		table.Integer("PlanillaDetalleId")
		table.Integer("AdelantoEmpleadoId")
		table.Decimal("Monto", 18, 2)
		table.Index("AdelantoEmpleadoId").Name("IX_PlanillaAdelantos_AdelantoEmpleadoId")
		table.Index("PlanillaDetalleId").Name("IX_PlanillaAdelantos_PlanillaDetalleId")
		table.Foreign("AdelantoEmpleadoId").References("AdelantosEmpleado", "Id").Name("FK_PlanillaAdelantos_AdelantosEmpleado_AdelantoEmpleadoId").RestrictOnDelete().RestrictOnUpdate()
		table.Foreign("PlanillaDetalleId").References("PlanillaDetalles", "Id").Name("FK_PlanillaAdelantos_PlanillaDetalles_PlanillaDetalleId").CascadeOnDelete().RestrictOnUpdate()
	})
}
