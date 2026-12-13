package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createDepartamentosTable(ctx context.Context) error {
	return schema.Create(ctx, "Departamentos", func(table *schema.Blueprint) {
		table.Integer("Id").AutoIncrement()
		table.String("Codigo").Length(2)
		table.String("Nombre").Length(80)
	})
}
