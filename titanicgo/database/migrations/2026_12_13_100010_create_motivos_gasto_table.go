package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createMotivosGastoTable(ctx context.Context) error {
	return schema.Create(ctx, "MotivosGasto", func(table *schema.Blueprint) {
		table.Integer("Id").AutoIncrement()
		table.String("Nombre").Length(60)
		table.String("Descripcion").Length(250).Nullable()
		table.Boolean("Activo")
		table.DateTime("FechaCreacion").Precision(6)
		table.String("Origen").Length(20).Default("")
		table.String("Tipo").Length(20).Default("")
		table.Boolean("EsSistema").Default(false)
		table.Unique("Nombre").Name("IX_MotivosGasto_Nombre")
	})
}
