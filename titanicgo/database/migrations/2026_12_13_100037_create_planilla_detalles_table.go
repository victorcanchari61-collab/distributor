package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createPlanillaDetallesTable(ctx context.Context) error {
	return schema.Create(ctx, "PlanillaDetalles", func(table *schema.Blueprint) {
		table.Integer("Id").AutoIncrement()
		table.Integer("PlanillaSemanalId")
		table.Integer("EmpleadoId")
		table.Decimal("SueldoSemanal", 18, 2)
		table.Integer("DiasNoPagados")
		table.Decimal("DescuentoInasistencias", 18, 2)
		table.Decimal("ExtraFeriados", 18, 2)
		table.Decimal("Bonos", 18, 2)
		table.Decimal("OtrosDescuentos", 18, 2)
		table.String("NotaAjuste").Length(250).Nullable()
		table.Decimal("DescuentoFaltantes", 18, 2)
		table.Integer("MovimientoOperativoId").Nullable()
		table.Integer("MovimientoRecuperoId").Nullable()
		table.Integer("DiasSinMarcar").Default(0)
		table.Decimal("AdelantosManual", 18, 2).Nullable()
		table.Decimal("AdelantosSaldo", 18, 2).Default("0.00")
		table.Decimal("AdelantosSugerido", 18, 2).Default("0.00")
		table.Decimal("DescuentoAdelantos", 18, 2).Default("0.00")
		table.Integer("MovimientoAdelantoId").Nullable()
		table.Index("EmpleadoId").Name("IX_PlanillaDetalles_EmpleadoId")
		table.Index("MovimientoAdelantoId").Name("IX_PlanillaDetalles_MovimientoAdelantoId")
		table.Index("MovimientoOperativoId").Name("IX_PlanillaDetalles_MovimientoOperativoId")
		table.Index("MovimientoRecuperoId").Name("IX_PlanillaDetalles_MovimientoRecuperoId")
		table.Index("PlanillaSemanalId").Name("IX_PlanillaDetalles_PlanillaSemanalId")
		table.Foreign("EmpleadoId").References("Empleados", "Id").Name("FK_PlanillaDetalles_Empleados_EmpleadoId").RestrictOnDelete().RestrictOnUpdate()
		table.Foreign("MovimientoAdelantoId").References("MovimientosCuenta", "Id").Name("FK_PlanillaDetalles_MovimientosCuenta_MovimientoAdelantoId").RestrictOnDelete().RestrictOnUpdate()
		table.Foreign("MovimientoRecuperoId").References("MovimientosCuenta", "Id").Name("FK_PlanillaDetalles_MovimientosCuenta_MovimientoRecuperoId").RestrictOnDelete().RestrictOnUpdate()
		table.Foreign("MovimientoOperativoId").References("MovimientosOperativos", "Id").Name("FK_PlanillaDetalles_MovimientosOperativos_MovimientoOperativoId").RestrictOnDelete().RestrictOnUpdate()
		table.Foreign("PlanillaSemanalId").References("PlanillasSemanales", "Id").Name("FK_PlanillaDetalles_PlanillasSemanales_PlanillaSemanalId").CascadeOnDelete().RestrictOnUpdate()
	})
}
