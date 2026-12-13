package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createCompraPagoTable(ctx context.Context) error {
	return schema.Create(ctx, "CompraPago", func(table *schema.Blueprint) {
		table.Integer("Id").AutoIncrement()
		table.Integer("CompraId")
		table.Integer("MetodoPagoId").Nullable()
		table.Decimal("Monto", 18, 4)
		table.Boolean("Anulado").Default(false)
		table.DateTime("Fecha").Precision(6).Default("0001-01-01 00:00:00.000000")
		table.Integer("UsuarioId").Nullable()
		table.Integer("MovimientoCuentaId").Nullable()
		table.Boolean("DesdeBoveda").Default(false)
		table.Boolean("SaldoFavor").Default(false)
		table.Index("CompraId").Name("IX_CompraPago_CompraId")
		table.Index("MetodoPagoId").Name("IX_CompraPago_MetodoPagoId")
		table.Index("MovimientoCuentaId").Name("IX_CompraPago_MovimientoCuentaId")
		table.Index("UsuarioId", "Fecha").Name("IX_CompraPago_UsuarioId_Fecha")
		table.Foreign("CompraId").References("Compras", "Id").Name("FK_CompraPago_Compras_CompraId").CascadeOnDelete().RestrictOnUpdate()
		table.Foreign("MetodoPagoId").References("MetodosPago", "Id").Name("FK_CompraPago_MetodosPago_MetodoPagoId").RestrictOnDelete().RestrictOnUpdate()
		table.Foreign("MovimientoCuentaId").References("MovimientosCuenta", "Id").Name("FK_CompraPago_MovimientosCuenta_MovimientoCuentaId").RestrictOnDelete().RestrictOnUpdate()
		table.Foreign("UsuarioId").References("Usuarios", "Id").Name("FK_CompraPago_Usuarios_UsuarioId").NullOnDelete().RestrictOnUpdate()
	})
}
