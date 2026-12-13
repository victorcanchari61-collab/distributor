package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createCategoriasTable(ctx context.Context) error {
	return schema.Create(ctx, "Categorias", func(table *schema.Blueprint) {
		table.Integer("Id").AutoIncrement()
		table.String("Nombre").Length(80)
		table.String("Descripcion").Length(250).Nullable()
		table.Boolean("Activo")
		table.DateTime("FechaCreacion").Precision(6)
		table.Unique("Nombre").Name("IX_Categorias_Nombre")
	})
}
