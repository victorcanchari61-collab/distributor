package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createMercadosTable(ctx context.Context) error {
	return schema.Create(ctx, "Mercados", func(table *schema.Blueprint) {
		table.Integer("Id").AutoIncrement()
		table.String("Nombre").Length(80)
		table.Boolean("Activo")
		table.DateTime("FechaCreacion").Precision(6)
		table.String("Direccion").Length(250).Nullable()
		table.String("Distrito").Length(80).Nullable()
		table.Unique("Nombre").Name("IX_Mercados_Nombre")
	})
}
