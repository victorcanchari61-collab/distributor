package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createProductoPresentacionesTable(ctx context.Context) error {
	return schema.Create(ctx, "ProductoPresentaciones", func(table *schema.Blueprint) {
		table.Integer("Id").AutoIncrement()
		table.Integer("ProductoId")
		table.Integer("UnidadId")
		table.String("Nombre").Length(80)
		table.Decimal("Factor", 18, 4)
		table.Boolean("EsCompra")
		table.Boolean("EsVenta")
		table.Boolean("PredeterminadaVenta")
		table.Boolean("PredeterminadaCompra")
		table.String("CodigoBarras").Length(40).Nullable()
		table.Boolean("Activo")
		table.Boolean("PrecioPorPresentacion").Default(false)
		table.Unique("ProductoId", "Factor").Name("IX_ProductoPresentaciones_ProductoId_Factor")
		table.Index("UnidadId").Name("IX_ProductoPresentaciones_UnidadId")
		table.Foreign("ProductoId").References("Productos", "Id").Name("FK_ProductoPresentaciones_Productos_ProductoId").CascadeOnDelete().RestrictOnUpdate()
		table.Foreign("UnidadId").References("UnidadesMedida", "Id").Name("FK_ProductoPresentaciones_UnidadesMedida_UnidadId").RestrictOnDelete().RestrictOnUpdate()
	})
}
