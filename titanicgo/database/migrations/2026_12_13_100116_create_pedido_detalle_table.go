package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createPedidoDetalleTable(ctx context.Context) error {
	return schema.Create(ctx, "PedidoDetalle", func(table *schema.Blueprint) {
		table.Integer("Id").AutoIncrement()
		table.Integer("PedidoId")
		table.Integer("ProductoId")
		table.Integer("PresentacionId").Nullable()
		table.Decimal("CantidadPresentacion", 18, 4)
		table.Decimal("Cantidad", 18, 4)
		table.Decimal("PrecioUnitario", 18, 4)
		table.Boolean("Anulado").Default(false)
		table.Decimal("PrecioPresentacion", 18, 4).Default("0.0000")
		table.Boolean("AfectoIgv").Default(false)
		table.Index("PedidoId").Name("IX_PedidoDetalle_PedidoId")
		table.Index("PresentacionId").Name("IX_PedidoDetalle_PresentacionId")
		table.Index("ProductoId").Name("IX_PedidoDetalle_ProductoId")
		table.Foreign("PedidoId").References("Pedidos", "Id").Name("FK_PedidoDetalle_Pedidos_PedidoId").CascadeOnDelete().RestrictOnUpdate()
		table.Foreign("PresentacionId").References("ProductoPresentaciones", "Id").Name("FK_PedidoDetalle_ProductoPresentaciones_PresentacionId").RestrictOnDelete().RestrictOnUpdate()
		table.Foreign("ProductoId").References("Productos", "Id").Name("FK_PedidoDetalle_Productos_ProductoId").RestrictOnDelete().RestrictOnUpdate()
	})
}
