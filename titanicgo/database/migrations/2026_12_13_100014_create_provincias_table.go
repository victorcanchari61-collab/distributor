package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createProvinciasTable(ctx context.Context) error {
	return schema.Create(ctx, "Provincias", func(table *schema.Blueprint) {
		table.Integer("Id").AutoIncrement()
		table.String("Codigo").Length(4)
		table.String("Nombre").Length(80)
		table.Integer("DepartamentoId")
		table.Index("DepartamentoId").Name("IX_Provincias_DepartamentoId")
		table.Foreign("DepartamentoId").References("Departamentos", "Id").Name("FK_Provincias_Departamentos_DepartamentoId").RestrictOnDelete().RestrictOnUpdate()
	})
}
