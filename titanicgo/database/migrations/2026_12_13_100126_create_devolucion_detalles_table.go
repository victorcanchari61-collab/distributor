package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createDevolucionDetallesTable(ctx context.Context) error {
	return schema.Create(ctx, "DevolucionDetalles", func(table *schema.Blueprint) {
		table.Integer("Id").AutoIncrement()
		table.Integer("DevolucionId")
		table.Integer("NotaVentaDetalleId")
		table.Decimal("CantidadPresentacion", 18, 4)
		table.Decimal("Cantidad", 18, 4)
		table.Decimal("PrecioUnitario", 18, 4)
		table.Boolean("ReingresaStock")
		table.Index("DevolucionId").Name("IX_DevolucionDetalles_DevolucionId")
		table.Index("NotaVentaDetalleId").Name("IX_DevolucionDetalles_NotaVentaDetalleId")
		table.Foreign("DevolucionId").References("Devoluciones", "Id").Name("FK_DevolucionDetalles_Devoluciones_DevolucionId").CascadeOnDelete().RestrictOnUpdate()
		table.Foreign("NotaVentaDetalleId").References("NotaVentaDetalle", "Id").Name("FK_DevolucionDetalles_NotaVentaDetalle_NotaVentaDetalleId").RestrictOnDelete().RestrictOnUpdate()
	})
}
