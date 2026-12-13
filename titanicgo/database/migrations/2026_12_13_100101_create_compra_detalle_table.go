package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createCompraDetalleTable(ctx context.Context) error {
	return schema.Create(ctx, "CompraDetalle", func(table *schema.Blueprint) {
		table.Integer("Id").AutoIncrement()
		table.Integer("CompraId")
		table.Integer("ProductoId")
		table.Integer("PresentacionId").Nullable()
		table.Decimal("CantidadPresentacion", 18, 4)
		table.Decimal("Cantidad", 18, 4)
		table.Decimal("CostoUnitario", 18, 4)
		table.Decimal("CantidadRecibida", 18, 4)
		table.Index("CompraId").Name("IX_CompraDetalle_CompraId")
		table.Index("PresentacionId").Name("IX_CompraDetalle_PresentacionId")
		table.Index("ProductoId").Name("IX_CompraDetalle_ProductoId")
		table.Foreign("CompraId").References("Compras", "Id").Name("FK_CompraDetalle_Compras_CompraId").CascadeOnDelete().RestrictOnUpdate()
		table.Foreign("PresentacionId").References("ProductoPresentaciones", "Id").Name("FK_CompraDetalle_ProductoPresentaciones_PresentacionId").RestrictOnDelete().RestrictOnUpdate()
		table.Foreign("ProductoId").References("Productos", "Id").Name("FK_CompraDetalle_Productos_ProductoId").RestrictOnDelete().RestrictOnUpdate()
	})
}
