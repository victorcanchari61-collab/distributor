package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createOrdenCompraDetalleTable(ctx context.Context) error {
	return schema.Create(ctx, "OrdenCompraDetalle", func(table *schema.Blueprint) {
		table.Integer("Id").AutoIncrement()
		table.Integer("OrdenCompraId")
		table.Integer("ProductoId")
		table.Integer("PresentacionId").Nullable()
		table.Decimal("CantidadPresentacion", 18, 4)
		table.Decimal("Cantidad", 18, 4)
		table.Decimal("CostoUnitario", 18, 4)
		table.Index("OrdenCompraId").Name("IX_OrdenCompraDetalle_OrdenCompraId")
		table.Index("PresentacionId").Name("IX_OrdenCompraDetalle_PresentacionId")
		table.Index("ProductoId").Name("IX_OrdenCompraDetalle_ProductoId")
		table.Foreign("OrdenCompraId").References("OrdenesCompra", "Id").Name("FK_OrdenCompraDetalle_OrdenesCompra_OrdenCompraId").CascadeOnDelete().RestrictOnUpdate()
		table.Foreign("PresentacionId").References("ProductoPresentaciones", "Id").Name("FK_OrdenCompraDetalle_ProductoPresentaciones_PresentacionId").RestrictOnDelete().RestrictOnUpdate()
		table.Foreign("ProductoId").References("Productos", "Id").Name("FK_OrdenCompraDetalle_Productos_ProductoId").RestrictOnDelete().RestrictOnUpdate()
	})
}
