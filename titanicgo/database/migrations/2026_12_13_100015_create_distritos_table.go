package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createDistritosTable(ctx context.Context) error {
	return schema.Create(ctx, "Distritos", func(table *schema.Blueprint) {
		table.Integer("Id").AutoIncrement()
		table.String("Codigo").Length(6)
		table.String("Nombre").Length(80)
		table.Integer("ProvinciaId")
		table.Index("ProvinciaId").Name("IX_Distritos_ProvinciaId")
		table.Foreign("ProvinciaId").References("Provincias", "Id").Name("FK_Distritos_Provincias_ProvinciaId").RestrictOnDelete().RestrictOnUpdate()
	})
}
