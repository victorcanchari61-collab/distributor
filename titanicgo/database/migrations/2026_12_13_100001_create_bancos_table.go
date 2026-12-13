package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createBancosTable(ctx context.Context) error {
	return schema.Create(ctx, "Bancos", func(table *schema.Blueprint) {
		table.Integer("Id").AutoIncrement()
		table.String("Nombre").Length(60)
		table.Boolean("Activo")
		table.DateTime("FechaCreacion").Precision(6)
		table.Unique("Nombre").Name("IX_Bancos_Nombre")
	})
}
