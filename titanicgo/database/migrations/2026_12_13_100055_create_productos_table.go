package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createProductosTable(ctx context.Context) error {
	return schema.Create(ctx, "Productos", func(table *schema.Blueprint) {
		table.Integer("Id").AutoIncrement()
		table.String("Codigo").Length(30)
		table.String("Nombre").Length(150)
		table.String("Descripcion").Length(500).Nullable()
		table.Integer("CategoriaId").Nullable()
		table.Integer("MarcaId").Nullable()
		table.Integer("UnidadBaseId")
		table.Decimal("Contenido", 18, 4).Nullable()
		table.Integer("ContenidoUnidadId").Nullable()
		table.Boolean("ControlaStock")
		table.Decimal("StockMinimo", 18, 4)
		table.Boolean("Activo")
		table.DateTime("FechaCreacion").Precision(6)
		table.Decimal("CostoReferencia", 18, 8).Nullable()
		table.Decimal("PesoUnidadBase", 18, 4).Nullable()
		table.Decimal("PrecioReferencia", 18, 8).Nullable()
		table.Boolean("AfectoIgv").Default(false)
		table.String("Foto").Length(250).Nullable()
		table.Index("CategoriaId").Name("IX_Productos_CategoriaId")
		table.Unique("Codigo").Name("IX_Productos_Codigo")
		table.Index("ContenidoUnidadId").Name("IX_Productos_ContenidoUnidadId")
		table.Index("MarcaId").Name("IX_Productos_MarcaId")
		table.Index("UnidadBaseId").Name("IX_Productos_UnidadBaseId")
		table.Foreign("CategoriaId").References("Categorias", "Id").Name("FK_Productos_Categorias_CategoriaId").RestrictOnDelete().RestrictOnUpdate()
		table.Foreign("MarcaId").References("Marcas", "Id").Name("FK_Productos_Marcas_MarcaId").RestrictOnDelete().RestrictOnUpdate()
		table.Foreign("ContenidoUnidadId").References("UnidadesMedida", "Id").Name("FK_Productos_UnidadesMedida_ContenidoUnidadId").RestrictOnDelete().RestrictOnUpdate()
		table.Foreign("UnidadBaseId").References("UnidadesMedida", "Id").Name("FK_Productos_UnidadesMedida_UnidadBaseId").RestrictOnDelete().RestrictOnUpdate()
	})
}
