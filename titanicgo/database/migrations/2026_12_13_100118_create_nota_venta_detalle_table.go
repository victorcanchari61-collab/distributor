package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createNotaVentaDetalleTable(ctx context.Context) error {
	return schema.Create(ctx, "NotaVentaDetalle", func(table *schema.Blueprint) {
		table.Integer("Id").AutoIncrement()
		table.Integer("NotaVentaId")
		table.Integer("ProductoId")
		table.Integer("PresentacionId").Nullable()
		table.Decimal("CantidadPresentacion", 18, 4)
		table.Decimal("Cantidad", 18, 4)
		table.Decimal("PrecioUnitario", 18, 4)
		table.Boolean("Anulado").Default(false)
		table.Decimal("PrecioPresentacion", 18, 4).Default("0.0000")
		table.Boolean("AfectoIgv").Default(false)
		table.Index("NotaVentaId").Name("IX_NotaVentaDetalle_NotaVentaId")
		table.Index("PresentacionId").Name("IX_NotaVentaDetalle_PresentacionId")
		table.Index("ProductoId").Name("IX_NotaVentaDetalle_ProductoId")
		table.Foreign("NotaVentaId").References("NotasVenta", "Id").Name("FK_NotaVentaDetalle_NotasVenta_NotaVentaId").CascadeOnDelete().RestrictOnUpdate()
		table.Foreign("PresentacionId").References("ProductoPresentaciones", "Id").Name("FK_NotaVentaDetalle_ProductoPresentaciones_PresentacionId").RestrictOnDelete().RestrictOnUpdate()
		table.Foreign("ProductoId").References("Productos", "Id").Name("FK_NotaVentaDetalle_Productos_ProductoId").RestrictOnDelete().RestrictOnUpdate()
	})
}
