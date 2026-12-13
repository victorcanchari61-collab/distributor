package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createPagosFinanciamientoTable(ctx context.Context) error {
	return schema.Create(ctx, "PagosFinanciamiento", func(table *schema.Blueprint) {
		table.Integer("Id").AutoIncrement()
		table.Integer("FinanciamientoId")
		table.DateTime("Fecha").Precision(6)
		table.Decimal("Monto", 18, 2)
		table.Integer("CuentaFinancieraId")
		table.Integer("MovimientoCuentaId").Nullable()
		table.Boolean("Anulado")
		table.Integer("UsuarioId").Nullable()
		table.String("Observacion").Length(250).Nullable()
		table.Index("CuentaFinancieraId").Name("IX_PagosFinanciamiento_CuentaFinancieraId")
		table.Index("FinanciamientoId").Name("IX_PagosFinanciamiento_FinanciamientoId")
		table.Index("MovimientoCuentaId").Name("IX_PagosFinanciamiento_MovimientoCuentaId")
		table.Index("UsuarioId").Name("IX_PagosFinanciamiento_UsuarioId")
		table.Foreign("CuentaFinancieraId").References("CuentasFinancieras", "Id").Name("FK_PagosFinanciamiento_CuentasFinancieras_CuentaFinancieraId").RestrictOnDelete().RestrictOnUpdate()
		table.Foreign("FinanciamientoId").References("Financiamientos", "Id").Name("FK_PagosFinanciamiento_Financiamientos_FinanciamientoId").RestrictOnDelete().RestrictOnUpdate()
		table.Foreign("MovimientoCuentaId").References("MovimientosCuenta", "Id").Name("FK_PagosFinanciamiento_MovimientosCuenta_MovimientoCuentaId").RestrictOnDelete().RestrictOnUpdate()
		table.Foreign("UsuarioId").References("Usuarios", "Id").Name("FK_PagosFinanciamiento_Usuarios_UsuarioId").NullOnDelete().RestrictOnUpdate()
	})
}
