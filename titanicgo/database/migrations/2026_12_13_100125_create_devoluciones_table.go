package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createDevolucionesTable(ctx context.Context) error {
	return schema.Create(ctx, "Devoluciones", func(table *schema.Blueprint) {
		table.Integer("Id").AutoIncrement()
		table.String("Numero").Length(20)
		table.Integer("NotaVentaId")
		table.DateTime("Fecha").Precision(6)
		table.String("Estado").Length(20)
		table.String("Motivo").Length(120).Nullable()
		table.String("Observacion").Length(250).Nullable()
		table.Integer("AlmacenId")
		table.Integer("UsuarioId").Nullable()
		table.Integer("AprobadoPorId").Nullable()
		table.DateTime("ResueltaEn").Precision(6).Nullable()
		table.String("MotivoRechazo").Length(250).Nullable()
		table.Integer("DocumentoInventarioId").Nullable()
		table.Index("AlmacenId").Name("IX_Devoluciones_AlmacenId")
		table.Index("AprobadoPorId").Name("IX_Devoluciones_AprobadoPorId")
		table.Index("DocumentoInventarioId").Name("IX_Devoluciones_DocumentoInventarioId")
		table.Index("NotaVentaId").Name("IX_Devoluciones_NotaVentaId")
		table.Unique("Numero").Name("IX_Devoluciones_Numero")
		table.Index("UsuarioId").Name("IX_Devoluciones_UsuarioId")
		table.Foreign("AlmacenId").References("Almacenes", "Id").Name("FK_Devoluciones_Almacenes_AlmacenId").RestrictOnDelete().RestrictOnUpdate()
		table.Foreign("DocumentoInventarioId").References("DocumentosInventario", "Id").Name("FK_Devoluciones_DocumentosInventario_DocumentoInventarioId").RestrictOnDelete().RestrictOnUpdate()
		table.Foreign("NotaVentaId").References("NotasVenta", "Id").Name("FK_Devoluciones_NotasVenta_NotaVentaId").RestrictOnDelete().RestrictOnUpdate()
		table.Foreign("AprobadoPorId").References("Usuarios", "Id").Name("FK_Devoluciones_Usuarios_AprobadoPorId").NullOnDelete().RestrictOnUpdate()
		table.Foreign("UsuarioId").References("Usuarios", "Id").Name("FK_Devoluciones_Usuarios_UsuarioId").NullOnDelete().RestrictOnUpdate()
	})
}
