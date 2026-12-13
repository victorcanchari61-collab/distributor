package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createPagoVentaTable(ctx context.Context) error {
	return schema.Create(ctx, "PagoVenta", func(table *schema.Blueprint) {
		table.Integer("Id").AutoIncrement()
		table.Integer("NotaVentaId")
		table.Integer("MetodoPagoId")
		table.Decimal("Monto", 18, 4)
		table.DateTime("Fecha").Precision(6).Default("0001-01-01 00:00:00.000000")
		table.Integer("UsuarioId").Nullable()
		table.Boolean("Anulado").Default(false)
		table.Integer("MovimientoCuentaId").Nullable()
		table.String("EstadoVerificacion").Length(20).Nullable()
		table.String("NumeroOperacion").Length(30).Nullable()
		table.String("ObservacionVerificacion").Length(250).Nullable()
		table.DateTime("VerificadoEn").Precision(6).Nullable()
		table.Integer("VerificadoPorId").Nullable()
		table.Index("EstadoVerificacion", "Fecha").Name("IX_PagoVenta_EstadoVerificacion_Fecha")
		table.Index("MetodoPagoId").Name("IX_PagoVenta_MetodoPagoId")
		table.Index("MovimientoCuentaId").Name("IX_PagoVenta_MovimientoCuentaId")
		table.Index("NotaVentaId").Name("IX_PagoVenta_NotaVentaId")
		table.Index("NumeroOperacion").Name("IX_PagoVenta_NumeroOperacion")
		table.Index("UsuarioId", "Fecha").Name("IX_PagoVenta_UsuarioId_Fecha")
		table.Index("VerificadoPorId").Name("IX_PagoVenta_VerificadoPorId")
		table.Foreign("MetodoPagoId").References("MetodosPago", "Id").Name("FK_PagoVenta_MetodosPago_MetodoPagoId").RestrictOnDelete().RestrictOnUpdate()
		table.Foreign("MovimientoCuentaId").References("MovimientosCuenta", "Id").Name("FK_PagoVenta_MovimientosCuenta_MovimientoCuentaId").RestrictOnDelete().RestrictOnUpdate()
		table.Foreign("NotaVentaId").References("NotasVenta", "Id").Name("FK_PagoVenta_NotasVenta_NotaVentaId").CascadeOnDelete().RestrictOnUpdate()
		table.Foreign("UsuarioId").References("Usuarios", "Id").Name("FK_PagoVenta_Usuarios_UsuarioId").NullOnDelete().RestrictOnUpdate()
		table.Foreign("VerificadoPorId").References("Usuarios", "Id").Name("FK_PagoVenta_Usuarios_VerificadoPorId").NullOnDelete().RestrictOnUpdate()
	})
}
