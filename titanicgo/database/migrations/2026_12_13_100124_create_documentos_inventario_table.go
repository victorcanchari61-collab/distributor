package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createDocumentosInventarioTable(ctx context.Context) error {
	return schema.Create(ctx, "DocumentosInventario", func(table *schema.Blueprint) {
		table.Integer("Id").AutoIncrement()
		table.String("Numero").Length(20)
		table.String("Tipo").Length(25)
		table.Integer("AlmacenId")
		table.Integer("MotivoId")
		table.DateTime("Fecha").Precision(6)
		table.String("Estado").Length(15)
		table.String("Observacion").Length(250).Nullable()
		table.Integer("UsuarioId").Nullable()
		table.Integer("DocumentoAnuladoId").Nullable()
		table.DateTime("FechaCreacion").Precision(6)
		table.Integer("AlmacenDestinoId").Nullable()
		table.Integer("CompraId").Nullable()
		table.Integer("NotaVentaId").Nullable()
		table.Integer("RecojoVentaId").Nullable()
		table.Index("AlmacenDestinoId").Name("IX_DocumentosInventario_AlmacenDestinoId")
		table.Index("AlmacenId").Name("IX_DocumentosInventario_AlmacenId")
		table.Index("CompraId").Name("IX_DocumentosInventario_CompraId")
		table.Index("DocumentoAnuladoId").Name("IX_DocumentosInventario_DocumentoAnuladoId")
		table.Index("Estado").Name("IX_DocumentosInventario_Estado")
		table.Index("MotivoId").Name("IX_DocumentosInventario_MotivoId")
		table.Index("NotaVentaId").Name("IX_DocumentosInventario_NotaVentaId")
		table.Unique("Numero").Name("IX_DocumentosInventario_Numero")
		table.Index("RecojoVentaId").Name("IX_DocumentosInventario_RecojoVentaId")
		table.Index("Tipo", "Fecha").Name("IX_DocumentosInventario_Tipo_Fecha")
		table.Index("UsuarioId").Name("IX_DocumentosInventario_UsuarioId")
		table.Foreign("AlmacenDestinoId").References("Almacenes", "Id").Name("FK_DocumentosInventario_Almacenes_AlmacenDestinoId").RestrictOnDelete().RestrictOnUpdate()
		table.Foreign("AlmacenId").References("Almacenes", "Id").Name("FK_DocumentosInventario_Almacenes_AlmacenId").RestrictOnDelete().RestrictOnUpdate()
		table.Foreign("CompraId").References("Compras", "Id").Name("FK_DocumentosInventario_Compras_CompraId").RestrictOnDelete().RestrictOnUpdate()
		table.Foreign("DocumentoAnuladoId").References("DocumentosInventario", "Id").Name("FK_DocumentosInventario_DocumentosInventario_DocumentoAnuladoId").RestrictOnDelete().RestrictOnUpdate()
		table.Foreign("MotivoId").References("MotivosMovimiento", "Id").Name("FK_DocumentosInventario_MotivosMovimiento_MotivoId").RestrictOnDelete().RestrictOnUpdate()
		table.Foreign("NotaVentaId").References("NotasVenta", "Id").Name("FK_DocumentosInventario_NotasVenta_NotaVentaId").RestrictOnDelete().RestrictOnUpdate()
		table.Foreign("RecojoVentaId").References("RecojosVenta", "Id").Name("FK_DocumentosInventario_RecojosVenta_RecojoVentaId").RestrictOnDelete().RestrictOnUpdate()
		table.Foreign("UsuarioId").References("Usuarios", "Id").Name("FK_DocumentosInventario_Usuarios_UsuarioId").NullOnDelete().RestrictOnUpdate()
	})
}
