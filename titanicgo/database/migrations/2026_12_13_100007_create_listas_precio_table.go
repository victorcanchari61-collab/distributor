package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createListasPrecioTable(ctx context.Context) error {
	return schema.Create(ctx, "ListasPrecio", func(table *schema.Blueprint) {
		table.Integer("Id").AutoIncrement()
		table.String("Nombre").Length(80)
		table.String("Descripcion").Length(250).Nullable()
		table.Boolean("EsPredeterminada")
		table.Boolean("Activo")
		table.DateTime("FechaCreacion").Precision(6)
		table.Unique("Nombre").Name("IX_ListasPrecio_Nombre")
	})
}
