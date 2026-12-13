package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createFeriadosTable(ctx context.Context) error {
	return schema.Create(ctx, "Feriados", func(table *schema.Blueprint) {
		table.Integer("Id").AutoIncrement()
		table.DateTime("Fecha").Precision(6)
		table.String("Nombre").Length(100)
		table.DateTime("FechaCreacion").Precision(6)
		table.Unique("Fecha").Name("IX_Feriados_Fecha")
	})
}
