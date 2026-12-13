package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createCotizacionDetalleTable(ctx context.Context) error {
	return schema.Create(ctx, "CotizacionDetalle", func(table *schema.Blueprint) {
		table.Integer("Id").AutoIncrement()
		table.Integer("CotizacionId")
		table.Integer("ProductoId")
		table.Integer("PresentacionId")
		table.Decimal("Cantidad", 18, 4)
		table.Decimal("PrecioPresentacion", 18, 4)
		table.Decimal("Subtotal", 18, 2)
		table.Index("CotizacionId").Name("IX_CotizacionDetalle_CotizacionId")
		table.Index("PresentacionId").Name("IX_CotizacionDetalle_PresentacionId")
		table.Index("ProductoId").Name("IX_CotizacionDetalle_ProductoId")
		table.Foreign("CotizacionId").References("Cotizaciones", "Id").Name("FK_CotizacionDetalle_Cotizaciones_CotizacionId").CascadeOnDelete()
		table.Foreign("PresentacionId").References("ProductoPresentaciones", "Id").Name("FK_CotizacionDetalle_ProductoPresentaciones_PresentacionId").RestrictOnDelete()
		table.Foreign("ProductoId").References("Productos", "Id").Name("FK_CotizacionDetalle_Productos_ProductoId").RestrictOnDelete()
	})
}
