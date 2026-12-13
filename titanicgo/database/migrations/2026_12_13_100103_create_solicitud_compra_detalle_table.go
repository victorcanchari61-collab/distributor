package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createSolicitudCompraDetalleTable(ctx context.Context) error {
	return schema.Create(ctx, "SolicitudCompraDetalle", func(table *schema.Blueprint) {
		table.Integer("Id").AutoIncrement()
		table.Integer("SolicitudCompraId")
		table.Integer("ProductoId")
		table.Integer("PresentacionId").Nullable()
		table.Decimal("CantidadPresentacion", 18, 4)
		table.Decimal("Cantidad", 18, 4)
		table.String("Nota").Length(150).Nullable()
		table.Index("PresentacionId").Name("IX_SolicitudCompraDetalle_PresentacionId")
		table.Index("ProductoId").Name("IX_SolicitudCompraDetalle_ProductoId")
		table.Index("SolicitudCompraId").Name("IX_SolicitudCompraDetalle_SolicitudCompraId")
		table.Foreign("PresentacionId").References("ProductoPresentaciones", "Id").Name("FK_SolicitudCompraDetalle_ProductoPresentaciones_PresentacionId").RestrictOnDelete()
		table.Foreign("ProductoId").References("Productos", "Id").Name("FK_SolicitudCompraDetalle_Productos_ProductoId").RestrictOnDelete()
		table.Foreign("SolicitudCompraId").References("SolicitudesCompra", "Id").Name("FK_SolicitudCompraDetalle_SolicitudesCompra_SolicitudCompraId").CascadeOnDelete()
	})
}
