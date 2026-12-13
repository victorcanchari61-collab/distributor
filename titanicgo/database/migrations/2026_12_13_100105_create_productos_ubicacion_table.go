package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createProductosUbicacionTable(ctx context.Context) error {
	return schema.Create(ctx, "ProductosUbicacion", func(table *schema.Blueprint) {
		table.Integer("Id").AutoIncrement()
		table.Integer("ProductoId")
		table.Integer("UbicacionId")
		table.DateTime("FechaCreacion").Precision(6)
		table.Index("ProductoId").Name("IX_ProductosUbicacion_ProductoId")
		table.Unique("UbicacionId", "ProductoId").Name("IX_ProductosUbicacion_UbicacionId_ProductoId")
		table.Foreign("ProductoId").References("Productos", "Id").Name("FK_ProductosUbicacion_Productos_ProductoId").CascadeOnDelete()
		table.Foreign("UbicacionId").References("UbicacionesAlmacen", "Id").Name("FK_ProductosUbicacion_UbicacionesAlmacen_UbicacionId").CascadeOnDelete()
	})
}
