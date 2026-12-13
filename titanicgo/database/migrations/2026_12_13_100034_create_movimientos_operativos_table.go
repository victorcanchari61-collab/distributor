package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createMovimientosOperativosTable(ctx context.Context) error {
	return schema.Create(ctx, "MovimientosOperativos", func(table *schema.Blueprint) {
		table.Integer("Id").AutoIncrement()
		table.Integer("CuentaFinancieraId")
		table.String("Tipo").Length(20)
		table.Integer("MotivoGastoId")
		table.Decimal("Monto", 18, 4)
		table.DateTime("Fecha").Precision(6)
		table.String("Descripcion").Length(250).Nullable()
		table.Integer("GastoRecurrenteId").Nullable()
		table.Integer("UsuarioId").Nullable()
		table.Boolean("Anulado")
		table.Integer("MovimientoCuentaId").Nullable()
		table.Index("CuentaFinancieraId").Name("IX_MovimientosOperativos_CuentaFinancieraId")
		table.Index("GastoRecurrenteId").Name("IX_MovimientosOperativos_GastoRecurrenteId")
		table.Index("MotivoGastoId").Name("IX_MovimientosOperativos_MotivoGastoId")
		table.Index("UsuarioId").Name("IX_MovimientosOperativos_UsuarioId")
		table.Foreign("CuentaFinancieraId").References("CuentasFinancieras", "Id").Name("FK_MovimientosOperativos_CuentasFinancieras_CuentaFinancieraId").RestrictOnDelete().RestrictOnUpdate()
		table.Foreign("GastoRecurrenteId").References("GastosRecurrentes", "Id").Name("FK_MovimientosOperativos_GastosRecurrentes_GastoRecurrenteId").RestrictOnDelete().RestrictOnUpdate()
		table.Foreign("MotivoGastoId").References("MotivosGasto", "Id").Name("FK_MovimientosOperativos_MotivosGasto_MotivoGastoId").RestrictOnDelete().RestrictOnUpdate()
		table.Foreign("UsuarioId").References("Usuarios", "Id").Name("FK_MovimientosOperativos_Usuarios_UsuarioId").RestrictOnDelete().RestrictOnUpdate()
	})
}
