package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createUnidadesMedidaTable(ctx context.Context) error {
	return schema.Create(ctx, "UnidadesMedida", func(table *schema.Blueprint) {
		table.Integer("Id").AutoIncrement()
		table.String("Codigo").Length(10)
		table.String("Nombre").Length(60)
		table.String("Tipo").Length(10)
		table.Boolean("Fraccionable")
		table.Boolean("Activo")
		table.Boolean("DelSistema")
		table.DateTime("FechaCreacion").Precision(6)
		table.Unique("Codigo").Name("IX_UnidadesMedida_Codigo")
	})
}
