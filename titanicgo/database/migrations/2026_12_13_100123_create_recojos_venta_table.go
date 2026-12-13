package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createRecojosVentaTable(ctx context.Context) error {
	return schema.Create(ctx, "RecojosVenta", func(table *schema.Blueprint) {
		table.Integer("Id").AutoIncrement()
		table.Integer("NotaVentaId")
		table.Integer("ProductoId")
		table.Integer("PresentacionId").Nullable()
		table.Decimal("CantidadPresentacion", 18, 4)
		table.Decimal("Cantidad", 18, 4)
		table.Decimal("PrecioUnitario", 18, 4)
		table.Decimal("Importe", 18, 4)
		table.Integer("AlmacenId").Nullable()
		table.Integer("MotivoId")
		table.String("Observacion").Length(250).Nullable()
		table.Integer("UsuarioId").Nullable()
		table.DateTime("Fecha").Precision(6)
		table.Integer("DocumentoInventarioId").Nullable()
		table.String("Estado").Length(15).Default("")
		table.DateTime("VerificadoEn").Precision(6).Nullable()
		table.Integer("VerificadoPorId").Nullable()
		table.Index("AlmacenId").Name("IX_RecojosVenta_AlmacenId")
		table.Index("Estado").Name("IX_RecojosVenta_Estado")
		table.Index("Fecha").Name("IX_RecojosVenta_Fecha")
		table.Index("MotivoId").Name("IX_RecojosVenta_MotivoId")
		table.Index("NotaVentaId").Name("IX_RecojosVenta_NotaVentaId")
		table.Index("PresentacionId").Name("IX_RecojosVenta_PresentacionId")
		table.Index("ProductoId").Name("IX_RecojosVenta_ProductoId")
		table.Index("UsuarioId").Name("IX_RecojosVenta_UsuarioId")
		table.Index("VerificadoPorId").Name("IX_RecojosVenta_VerificadoPorId")
		table.Foreign("AlmacenId").References("Almacenes", "Id").Name("FK_RecojosVenta_Almacenes_AlmacenId").RestrictOnDelete().RestrictOnUpdate()
		table.Foreign("MotivoId").References("MotivosNovedad", "Id").Name("FK_RecojosVenta_MotivosNovedad_MotivoId").RestrictOnDelete().RestrictOnUpdate()
		table.Foreign("NotaVentaId").References("NotasVenta", "Id").Name("FK_RecojosVenta_NotasVenta_NotaVentaId").CascadeOnDelete().RestrictOnUpdate()
		table.Foreign("PresentacionId").References("ProductoPresentaciones", "Id").Name("FK_RecojosVenta_ProductoPresentaciones_PresentacionId").RestrictOnDelete().RestrictOnUpdate()
		table.Foreign("ProductoId").References("Productos", "Id").Name("FK_RecojosVenta_Productos_ProductoId").RestrictOnDelete().RestrictOnUpdate()
		table.Foreign("UsuarioId").References("Usuarios", "Id").Name("FK_RecojosVenta_Usuarios_UsuarioId").NullOnDelete().RestrictOnUpdate()
		table.Foreign("VerificadoPorId").References("Usuarios", "Id").Name("FK_RecojosVenta_Usuarios_VerificadoPorId").NullOnDelete().RestrictOnUpdate()
	})
}
