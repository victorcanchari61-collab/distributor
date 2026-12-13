package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createMovimientosSaldoProveedorTable(ctx context.Context) error {
	return schema.Create(ctx, "MovimientosSaldoProveedor", func(table *schema.Blueprint) {
		table.Integer("Id").AutoIncrement()
		table.Integer("ProveedorId")
		table.String("Tipo").Length(20)
		table.Decimal("Monto", 18, 2)
		table.DateTime("Fecha").Precision(6)
		table.Integer("DevolucionProveedorId").Nullable()
		table.Integer("CompraPagoId").Nullable()
		table.Integer("MetodoPagoId").Nullable()
		table.Integer("MovimientoCuentaId").Nullable()
		table.Boolean("Anulado")
		table.String("Observacion").Length(250).Nullable()
		table.Integer("UsuarioId").Nullable()
		table.Index("CompraPagoId").Name("IX_MovimientosSaldoProveedor_CompraPagoId")
		table.Index("DevolucionProveedorId").Name("IX_MovimientosSaldoProveedor_DevolucionProveedorId")
		table.Index("MetodoPagoId").Name("IX_MovimientosSaldoProveedor_MetodoPagoId")
		table.Index("MovimientoCuentaId").Name("IX_MovimientosSaldoProveedor_MovimientoCuentaId")
		table.Index("ProveedorId", "Fecha").Name("IX_MovimientosSaldoProveedor_ProveedorId_Fecha")
		table.Index("UsuarioId").Name("IX_MovimientosSaldoProveedor_UsuarioId")
		table.Foreign("CompraPagoId").References("CompraPago", "Id").Name("FK_MovimientosSaldoProveedor_CompraPago_CompraPagoId").RestrictOnDelete()
		table.Foreign("DevolucionProveedorId").References("DevolucionesProveedor", "Id").Name("FK_MovimientosSaldoProveedor_DevolucionesProveedor_DevolucionPr~").RestrictOnDelete()
		table.Foreign("MetodoPagoId").References("MetodosPago", "Id").Name("FK_MovimientosSaldoProveedor_MetodosPago_MetodoPagoId").RestrictOnDelete()
		table.Foreign("MovimientoCuentaId").References("MovimientosCuenta", "Id").Name("FK_MovimientosSaldoProveedor_MovimientosCuenta_MovimientoCuenta~").RestrictOnDelete()
		table.Foreign("ProveedorId").References("Proveedores", "Id").Name("FK_MovimientosSaldoProveedor_Proveedores_ProveedorId").RestrictOnDelete()
		table.Foreign("UsuarioId").References("Usuarios", "Id").Name("FK_MovimientosSaldoProveedor_Usuarios_UsuarioId").NullOnDelete()
	})
}
