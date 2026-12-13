package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createConciliacionesBancariasTable(ctx context.Context) error {
	return schema.Create(ctx, "ConciliacionesBancarias", func(table *schema.Blueprint) {
		table.Integer("Id").AutoIncrement()
		table.Integer("CuentaFinancieraId")
		table.DateTime("Fecha").Precision(6)
		table.Decimal("SaldoExtracto", 18, 4)
		table.Decimal("SaldoContable", 18, 4)
		table.String("Observacion").Length(250).Nullable()
		table.String("Estado").Length(20)
		table.Integer("UsuarioId").Nullable()
		table.DateTime("FechaCreacion").Precision(6)
		table.Index("CuentaFinancieraId").Name("IX_ConciliacionesBancarias_CuentaFinancieraId")
		table.Index("UsuarioId").Name("IX_ConciliacionesBancarias_UsuarioId")
		table.Foreign("CuentaFinancieraId").References("CuentasFinancieras", "Id").Name("FK_ConciliacionesBancarias_CuentasFinancieras_CuentaFinancieraId").RestrictOnDelete().RestrictOnUpdate()
		table.Foreign("UsuarioId").References("Usuarios", "Id").Name("FK_ConciliacionesBancarias_Usuarios_UsuarioId").RestrictOnDelete().RestrictOnUpdate()
	})
}
