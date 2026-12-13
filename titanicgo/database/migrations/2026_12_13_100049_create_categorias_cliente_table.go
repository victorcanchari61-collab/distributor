package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createCategoriasClienteTable(ctx context.Context) error {
	return schema.Create(ctx, "CategoriasCliente", func(table *schema.Blueprint) {
		table.Integer("Id").AutoIncrement()
		table.String("Codigo").Length(1)
		table.String("Nombre").Length(30)
		table.String("Color").Length(12)
		table.Decimal("Desde", 18, 2)
		table.Unique("Codigo").Name("IX_CategoriasCliente_Codigo")
	})
}
