package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createGastosRecurrentesTable(ctx context.Context) error {
	return schema.Create(ctx, "GastosRecurrentes", func(table *schema.Blueprint) {
		table.Integer("Id").AutoIncrement()
		table.String("Nombre").Length(100)
		table.Integer("MotivoGastoId")
		table.Decimal("MontoEstimado", 18, 4)
		table.Integer("DiaVencimiento")
		table.Integer("CuentaFinancieraSugeridaId").Nullable()
		table.Boolean("Activo")
		table.DateTime("FechaCreacion").Precision(6)
		table.Index("CuentaFinancieraSugeridaId").Name("IX_GastosRecurrentes_CuentaFinancieraSugeridaId")
		table.Index("MotivoGastoId").Name("IX_GastosRecurrentes_MotivoGastoId")
		table.Foreign("CuentaFinancieraSugeridaId").References("CuentasFinancieras", "Id").Name("FK_GastosRecurrentes_CuentasFinancieras_CuentaFinancieraSugerid~").NullOnDelete().RestrictOnUpdate()
		table.Foreign("MotivoGastoId").References("MotivosGasto", "Id").Name("FK_GastosRecurrentes_MotivosGasto_MotivoGastoId").RestrictOnDelete().RestrictOnUpdate()
	})
}
