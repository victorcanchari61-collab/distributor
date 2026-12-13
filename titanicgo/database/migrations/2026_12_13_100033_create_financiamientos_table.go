package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createFinanciamientosTable(ctx context.Context) error {
	return schema.Create(ctx, "Financiamientos", func(table *schema.Blueprint) {
		table.Integer("Id").AutoIncrement()
		table.String("Acreedor").Length(120)
		table.String("Descripcion").Length(250).Nullable()
		table.DateTime("Fecha").Precision(6)
		table.Decimal("MontoRecibido", 18, 2)
		table.Decimal("TotalADevolver", 18, 2)
		table.Integer("CuentaFinancieraId")
		table.Integer("MovimientoCuentaId").Nullable()
		table.String("Estado").Length(20)
		table.Integer("UsuarioId").Nullable()
		table.DateTime("FechaCreacion").Precision(6)
		table.Index("CuentaFinancieraId").Name("IX_Financiamientos_CuentaFinancieraId")
		table.Index("MovimientoCuentaId").Name("IX_Financiamientos_MovimientoCuentaId")
		table.Index("UsuarioId").Name("IX_Financiamientos_UsuarioId")
		table.Foreign("CuentaFinancieraId").References("CuentasFinancieras", "Id").Name("FK_Financiamientos_CuentasFinancieras_CuentaFinancieraId").RestrictOnDelete().RestrictOnUpdate()
		table.Foreign("MovimientoCuentaId").References("MovimientosCuenta", "Id").Name("FK_Financiamientos_MovimientosCuenta_MovimientoCuentaId").RestrictOnDelete().RestrictOnUpdate()
		table.Foreign("UsuarioId").References("Usuarios", "Id").Name("FK_Financiamientos_Usuarios_UsuarioId").NullOnDelete().RestrictOnUpdate()
	})
}
