package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createResultadosRevisionTable(ctx context.Context) error {
	return schema.Create(ctx, "ResultadosRevision", func(table *schema.Blueprint) {
		table.Integer("Id").AutoIncrement()
		table.String("Nombre").Length(60)
		table.String("Descripcion").Length(250).Nullable()
		table.Boolean("VolvioTodo")
		table.Boolean("Activo")
		table.DateTime("FechaCreacion").Precision(6)
		table.Unique("Nombre").Name("IX_ResultadosRevision_Nombre")
	})
}
