package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createPrestamoDetalleTable(ctx context.Context) error {
	return schema.Create(ctx, "PrestamoDetalle", func(table *schema.Blueprint) {
		table.Integer("Id").AutoIncrement()
		table.Integer("PrestamoId")
		table.Integer("ProductoId")
		table.Integer("PresentacionId").Nullable()
		table.Decimal("CantidadPresentacion", 18, 4)
		table.Decimal("Cantidad", 18, 4)
		table.Decimal("CantidadDevuelta", 18, 4)
		table.Integer("MovimientoId")
		table.Index("MovimientoId").Name("IX_PrestamoDetalle_MovimientoId")
		table.Index("PresentacionId").Name("IX_PrestamoDetalle_PresentacionId")
		table.Index("PrestamoId").Name("IX_PrestamoDetalle_PrestamoId")
		table.Index("ProductoId").Name("IX_PrestamoDetalle_ProductoId")
		table.Foreign("MovimientoId").References("MovimientosInventario", "Id").Name("FK_PrestamoDetalle_MovimientosInventario_MovimientoId").RestrictOnDelete().RestrictOnUpdate()
		table.Foreign("PrestamoId").References("Prestamos", "Id").Name("FK_PrestamoDetalle_Prestamos_PrestamoId").CascadeOnDelete().RestrictOnUpdate()
		table.Foreign("PresentacionId").References("ProductoPresentaciones", "Id").Name("FK_PrestamoDetalle_ProductoPresentaciones_PresentacionId").RestrictOnDelete().RestrictOnUpdate()
		table.Foreign("ProductoId").References("Productos", "Id").Name("FK_PrestamoDetalle_Productos_ProductoId").RestrictOnDelete().RestrictOnUpdate()
	})
}
