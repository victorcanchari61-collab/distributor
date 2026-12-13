package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createDespachoDetallesTable(ctx context.Context) error {
	return schema.Create(ctx, "DespachoDetalles", func(table *schema.Blueprint) {
		table.Integer("Id").AutoIncrement()
		table.Integer("DespachoId")
		table.Integer("PedidoId")
		table.Unique("DespachoId", "PedidoId").Name("IX_DespachoDetalles_DespachoId_PedidoId")
		table.Index("PedidoId").Name("IX_DespachoDetalles_PedidoId")
		table.Foreign("DespachoId").References("Despachos", "Id").Name("FK_DespachoDetalles_Despachos_DespachoId").CascadeOnDelete().RestrictOnUpdate()
		table.Foreign("PedidoId").References("Pedidos", "Id").Name("FK_DespachoDetalles_Pedidos_PedidoId").RestrictOnDelete().RestrictOnUpdate()
	})
}
