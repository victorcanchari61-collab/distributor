package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createPlanillasSemanalesTable(ctx context.Context) error {
	return schema.Create(ctx, "PlanillasSemanales", func(table *schema.Blueprint) {
		table.Integer("Id").AutoIncrement()
		table.DateTime("Desde").Precision(6)
		table.DateTime("Hasta").Precision(6)
		table.String("Estado").Length(20)
		table.Integer("CuentaFinancieraId").Nullable()
		table.DateTime("FechaPago").Precision(6).Nullable()
		table.Integer("UsuarioId").Nullable()
		table.DateTime("FechaCreacion").Precision(6)
		table.DateTime("SemanaVigente").Precision(6).Nullable().StoredAs("(case when (`Estado` <> 'ANULADA') then `Desde` end)")
		table.Index("CuentaFinancieraId").Name("IX_PlanillasSemanales_CuentaFinancieraId")
		table.Index("Desde").Name("IX_PlanillasSemanales_Desde")
		table.Unique("SemanaVigente").Name("IX_PlanillasSemanales_SemanaVigente")
		table.Index("UsuarioId").Name("IX_PlanillasSemanales_UsuarioId")
		table.Foreign("CuentaFinancieraId").References("CuentasFinancieras", "Id").Name("FK_PlanillasSemanales_CuentasFinancieras_CuentaFinancieraId").RestrictOnDelete().RestrictOnUpdate()
		table.Foreign("UsuarioId").References("Usuarios", "Id").Name("FK_PlanillasSemanales_Usuarios_UsuarioId").NullOnDelete().RestrictOnUpdate()
	})
}
