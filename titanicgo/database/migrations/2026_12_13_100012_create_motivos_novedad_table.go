package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createMotivosNovedadTable(ctx context.Context) error {
	return schema.Create(ctx, "MotivosNovedad", func(table *schema.Blueprint) {
		table.Integer("Id").AutoIncrement()
		table.String("Nombre").Length(60)
		table.String("Descripcion").Length(250).Nullable()
		table.Boolean("RegresaAlAlmacen")
		table.Boolean("Activo")
		table.DateTime("FechaCreacion").Precision(6)
		table.Unique("Nombre").Name("IX_MotivosNovedad_Nombre")
	})
}
