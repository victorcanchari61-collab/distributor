package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createDevolucionesProveedorTable(ctx context.Context) error {
	return schema.Create(ctx, "DevolucionesProveedor", func(table *schema.Blueprint) {
		table.Integer("Id").AutoIncrement()
		table.String("Numero").Length(20)
		table.Integer("CompraId")
		table.Integer("ProveedorId")
		table.DateTime("Fecha").Precision(6)
		table.String("Estado").Length(20)
		table.String("Motivo").Length(150)
		table.String("Observacion").Length(250).Nullable()
		table.Integer("AlmacenId").Nullable()
		table.Integer("DocumentoInventarioId").Nullable()
		table.DateTime("FechaReposicion").Precision(6).Nullable()
		table.String("SerieNotaCredito").Length(10).Nullable()
		table.String("NumeroNotaCredito").Length(20).Nullable()
		table.Decimal("MontoDescuento", 18, 2)
		table.Decimal("SaldoFavorGenerado", 18, 2)
		table.Integer("UsuarioId").Nullable()
		table.DateTime("FechaCreacion").Precision(6)
		table.Index("AlmacenId").Name("IX_DevolucionesProveedor_AlmacenId")
		table.Index("CompraId").Name("IX_DevolucionesProveedor_CompraId")
		table.Index("DocumentoInventarioId").Name("IX_DevolucionesProveedor_DocumentoInventarioId")
		table.Index("Estado").Name("IX_DevolucionesProveedor_Estado")
		table.Index("Fecha").Name("IX_DevolucionesProveedor_Fecha")
		table.Unique("Numero").Name("IX_DevolucionesProveedor_Numero")
		table.Index("ProveedorId").Name("IX_DevolucionesProveedor_ProveedorId")
		table.Index("UsuarioId").Name("IX_DevolucionesProveedor_UsuarioId")
		table.Foreign("AlmacenId").References("Almacenes", "Id").Name("FK_DevolucionesProveedor_Almacenes_AlmacenId").RestrictOnDelete()
		table.Foreign("CompraId").References("Compras", "Id").Name("FK_DevolucionesProveedor_Compras_CompraId").RestrictOnDelete()
		table.Foreign("DocumentoInventarioId").References("DocumentosInventario", "Id").Name("FK_DevolucionesProveedor_DocumentosInventario_DocumentoInventar~").RestrictOnDelete()
		table.Foreign("ProveedorId").References("Proveedores", "Id").Name("FK_DevolucionesProveedor_Proveedores_ProveedorId").RestrictOnDelete()
		table.Foreign("UsuarioId").References("Usuarios", "Id").Name("FK_DevolucionesProveedor_Usuarios_UsuarioId").NullOnDelete()
	})
}
