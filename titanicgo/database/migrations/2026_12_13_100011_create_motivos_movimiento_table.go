package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createMotivosMovimientoTable(ctx context.Context) error {
	return schema.Create(ctx, "MotivosMovimiento", func(table *schema.Blueprint) {
		table.Integer("Id").AutoIncrement()
		table.String("Codigo").Length(25)
		table.String("Nombre").Length(80)
		table.String("Tipo").Length(10)
		table.Boolean("DelSistema")
		table.Boolean("PideCosto")
		table.Boolean("Activo")
		table.DateTime("FechaCreacion").Precision(6)
		table.Unique("Codigo").Name("IX_MotivosMovimiento_Codigo")
	})
}
