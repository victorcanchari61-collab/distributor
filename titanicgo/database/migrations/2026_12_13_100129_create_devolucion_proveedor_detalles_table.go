package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createDevolucionProveedorDetallesTable(ctx context.Context) error {
	return schema.Create(ctx, "DevolucionProveedorDetalles", func(table *schema.Blueprint) {
		table.Integer("Id").AutoIncrement()
		table.Integer("DevolucionProveedorId")
		table.Integer("CompraDetalleId")
		table.Integer("ProductoId")
		table.Decimal("Cantidad", 18, 4)
		table.Decimal("CostoUnitario", 18, 4)
		table.String("Origen").Length(20)
		table.String("Resolucion").Length(20)
		table.Decimal("CantidadPresentacionDescontada", 18, 4)
		table.Index("CompraDetalleId").Name("IX_DevolucionProveedorDetalles_CompraDetalleId")
		table.Index("DevolucionProveedorId").Name("IX_DevolucionProveedorDetalles_DevolucionProveedorId")
		table.Index("ProductoId").Name("IX_DevolucionProveedorDetalles_ProductoId")
		table.Foreign("CompraDetalleId").References("CompraDetalle", "Id").Name("FK_DevolucionProveedorDetalles_CompraDetalle_CompraDetalleId").RestrictOnDelete()
		table.Foreign("DevolucionProveedorId").References("DevolucionesProveedor", "Id").Name("FK_DevolucionProveedorDetalles_DevolucionesProveedor_Devolucion~").CascadeOnDelete()
		table.Foreign("ProductoId").References("Productos", "Id").Name("FK_DevolucionProveedorDetalles_Productos_ProductoId").RestrictOnDelete()
	})
}
