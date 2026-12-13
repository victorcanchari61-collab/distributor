package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createSeriesCpeTable(ctx context.Context) error {
	return schema.Create(ctx, "SeriesCpe", func(table *schema.Blueprint) {
		table.Integer("Id").AutoIncrement()
		table.String("Tipo").Length(2)
		table.String("Serie").Length(4)
		table.String("AplicaA").Length(2).Nullable()
		table.Integer("UltimoNumero")
		table.Boolean("Activa")
		table.Integer("EmpresaId")
		table.Index("EmpresaId").Name("IX_SeriesCpe_EmpresaId")
		table.Unique("Serie").Name("IX_SeriesCpe_Serie")
		table.Foreign("EmpresaId").References("Empresas", "Id").Name("FK_SeriesCpe_Empresas_EmpresaId").CascadeOnDelete()
	})
}
