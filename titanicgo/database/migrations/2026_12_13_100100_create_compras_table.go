package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createComprasTable(ctx context.Context) error {
	return schema.Create(ctx, "Compras", func(table *schema.Blueprint) {
		table.Integer("Id").AutoIncrement()
		table.String("Numero").Length(20)
		table.Integer("ProveedorId")
		table.Integer("OrdenCompraId").Nullable()
		table.DateTime("Fecha").Precision(6)
		table.String("Estado").Length(20)
		table.String("Observacion").Length(250).Nullable()
		table.Integer("UsuarioId").Nullable()
		table.DateTime("FechaCreacion").Precision(6)
		table.String("FormaPago").Length(10).Default("")
		table.String("NumeroComprobante").Length(20).Nullable()
		table.String("SerieComprobante").Length(10).Nullable()
		table.String("TipoComprobante").Length(10).Default("")
		table.Index("Estado").Name("IX_Compras_Estado")
		table.Index("Fecha").Name("IX_Compras_Fecha")
		table.Unique("Numero").Name("IX_Compras_Numero")
		table.Index("OrdenCompraId").Name("IX_Compras_OrdenCompraId")
		table.Index("ProveedorId").Name("IX_Compras_ProveedorId")
		table.Index("UsuarioId").Name("IX_Compras_UsuarioId")
		table.Foreign("OrdenCompraId").References("OrdenesCompra", "Id").Name("FK_Compras_OrdenesCompra_OrdenCompraId").RestrictOnDelete().RestrictOnUpdate()
		table.Foreign("ProveedorId").References("Proveedores", "Id").Name("FK_Compras_Proveedores_ProveedorId").RestrictOnDelete().RestrictOnUpdate()
		table.Foreign("UsuarioId").References("Usuarios", "Id").Name("FK_Compras_Usuarios_UsuarioId").NullOnDelete().RestrictOnUpdate()
	})
}
