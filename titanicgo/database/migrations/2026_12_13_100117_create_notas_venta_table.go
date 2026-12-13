package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createNotasVentaTable(ctx context.Context) error {
	return schema.Create(ctx, "NotasVenta", func(table *schema.Blueprint) {
		table.Integer("Id").AutoIncrement()
		table.String("Numero").Length(20)
		table.Integer("ClienteId")
		table.Integer("PedidoId").Nullable()
		table.Integer("AlmacenId")
		table.DateTime("Fecha").Precision(6)
		table.String("Estado").Length(15)
		table.String("FormaPago").Length(10)
		table.String("Observacion").Length(250).Nullable()
		table.Integer("UsuarioId").Nullable()
		table.Integer("DocumentoInventarioId").Nullable()
		table.DateTime("FechaCreacion").Precision(6)
		table.Boolean("SoloComprobante").Default(false)
		table.Index("AlmacenId").Name("IX_NotasVenta_AlmacenId")
		table.Index("ClienteId").Name("IX_NotasVenta_ClienteId")
		table.Index("Estado").Name("IX_NotasVenta_Estado")
		table.Index("Fecha").Name("IX_NotasVenta_Fecha")
		table.Unique("Numero").Name("IX_NotasVenta_Numero")
		table.Index("PedidoId").Name("IX_NotasVenta_PedidoId")
		table.Index("UsuarioId").Name("IX_NotasVenta_UsuarioId")
		table.Foreign("AlmacenId").References("Almacenes", "Id").Name("FK_NotasVenta_Almacenes_AlmacenId").RestrictOnDelete().RestrictOnUpdate()
		table.Foreign("ClienteId").References("Clientes", "Id").Name("FK_NotasVenta_Clientes_ClienteId").RestrictOnDelete().RestrictOnUpdate()
		table.Foreign("PedidoId").References("Pedidos", "Id").Name("FK_NotasVenta_Pedidos_PedidoId").RestrictOnDelete().RestrictOnUpdate()
		table.Foreign("UsuarioId").References("Usuarios", "Id").Name("FK_NotasVenta_Usuarios_UsuarioId").NullOnDelete().RestrictOnUpdate()
	})
}
