package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createRutasTable(ctx context.Context) error {
	return schema.Create(ctx, "Rutas", func(table *schema.Blueprint) {
		table.Integer("Id").AutoIncrement()
		table.String("Nombre").Length(80)
		table.Boolean("Activo")
		table.DateTime("FechaCreacion").Precision(6)
		table.Unique("Nombre").Name("IX_Rutas_Nombre")
	})
}
