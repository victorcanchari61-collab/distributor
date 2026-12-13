package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createMovimientosCuentaTable(ctx context.Context) error {
	return schema.Create(ctx, "MovimientosCuenta", func(table *schema.Blueprint) {
		table.Integer("Id").AutoIncrement()
		table.Integer("CuentaFinancieraId")
		table.String("Tipo").Length(20)
		table.Decimal("Monto", 18, 4)
		table.Decimal("SaldoResultante", 18, 4)
		table.DateTime("Fecha").Precision(6)
		table.String("DocumentoOrigen").Length(30)
		table.Integer("OrigenId").Nullable()
		table.Integer("MovimientoOrigenId").Nullable()
		table.Integer("UsuarioId").Nullable()
		table.String("Observacion").Length(250).Nullable()
		table.Index("CuentaFinancieraId", "Fecha").Name("IX_MovimientosCuenta_CuentaFinancieraId_Fecha")
		table.Index("UsuarioId").Name("IX_MovimientosCuenta_UsuarioId")
		table.Foreign("CuentaFinancieraId").References("CuentasFinancieras", "Id").Name("FK_MovimientosCuenta_CuentasFinancieras_CuentaFinancieraId").RestrictOnDelete().RestrictOnUpdate()
		table.Foreign("UsuarioId").References("Usuarios", "Id").Name("FK_MovimientosCuenta_Usuarios_UsuarioId").RestrictOnDelete().RestrictOnUpdate()
	})
}
