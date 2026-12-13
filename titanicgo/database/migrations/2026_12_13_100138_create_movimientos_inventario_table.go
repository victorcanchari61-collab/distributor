package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createMovimientosInventarioTable(ctx context.Context) error {
	return schema.Create(ctx, "MovimientosInventario", func(table *schema.Blueprint) {
		table.Integer("Id").AutoIncrement()
		table.Integer("DocumentoId")
		table.Integer("ProductoId")
		table.Integer("AlmacenId")
		table.Integer("MotivoId")
		table.String("Tipo").Length(10)
		table.Integer("PresentacionId").Nullable()
		table.Decimal("CantidadPresentacion", 18, 4)
		table.Decimal("Cantidad", 18, 4)
		table.Decimal("CostoUnitario", 18, 4)
		table.Decimal("CostoTotal", 18, 4)
		table.DateTime("Fecha").Precision(6)
		table.Integer("MovimientoOrigenId").Nullable()
		table.Integer("CompraDetalleId").Nullable()
		table.Integer("NotaVentaDetalleId").Nullable()
		table.Integer("RecojoVentaId").Nullable()
		table.Integer("PrestamoDetalleId").Nullable()
		table.Index("AlmacenId").Name("IX_MovimientosInventario_AlmacenId")
		table.Index("CompraDetalleId").Name("IX_MovimientosInventario_CompraDetalleId")
		table.Index("DocumentoId").Name("IX_MovimientosInventario_DocumentoId")
		table.Index("Fecha").Name("IX_MovimientosInventario_Fecha")
		table.Index("MotivoId").Name("IX_MovimientosInventario_MotivoId")
		table.Index("NotaVentaDetalleId").Name("IX_MovimientosInventario_NotaVentaDetalleId")
		table.Index("PresentacionId").Name("IX_MovimientosInventario_PresentacionId")
		table.Index("PrestamoDetalleId").Name("IX_MovimientosInventario_PrestamoDetalleId")
		table.Index("ProductoId", "AlmacenId", "Fecha").Name("IX_MovimientosInventario_ProductoId_AlmacenId_Fecha")
		table.Index("ProductoId", "Tipo", "AlmacenId", "Fecha").Name("IX_MovimientosInventario_ProductoId_Tipo_AlmacenId_Fecha")
		table.Index("RecojoVentaId").Name("IX_MovimientosInventario_RecojoVentaId")
		table.Foreign("AlmacenId").References("Almacenes", "Id").Name("FK_MovimientosInventario_Almacenes_AlmacenId").RestrictOnDelete().RestrictOnUpdate()
		table.Foreign("CompraDetalleId").References("CompraDetalle", "Id").Name("FK_MovimientosInventario_CompraDetalle_CompraDetalleId").RestrictOnDelete().RestrictOnUpdate()
		table.Foreign("DocumentoId").References("DocumentosInventario", "Id").Name("FK_MovimientosInventario_DocumentosInventario_DocumentoId").CascadeOnDelete().RestrictOnUpdate()
		table.Foreign("MotivoId").References("MotivosMovimiento", "Id").Name("FK_MovimientosInventario_MotivosMovimiento_MotivoId").RestrictOnDelete().RestrictOnUpdate()
		table.Foreign("NotaVentaDetalleId").References("NotaVentaDetalle", "Id").Name("FK_MovimientosInventario_NotaVentaDetalle_NotaVentaDetalleId").RestrictOnDelete().RestrictOnUpdate()
		table.Foreign("PresentacionId").References("ProductoPresentaciones", "Id").Name("FK_MovimientosInventario_ProductoPresentaciones_PresentacionId").RestrictOnDelete().RestrictOnUpdate()
		table.Foreign("ProductoId").References("Productos", "Id").Name("FK_MovimientosInventario_Productos_ProductoId").RestrictOnDelete().RestrictOnUpdate()
		table.Foreign("RecojoVentaId").References("RecojosVenta", "Id").Name("FK_MovimientosInventario_RecojosVenta_RecojoVentaId").RestrictOnDelete().RestrictOnUpdate()
	})
}
