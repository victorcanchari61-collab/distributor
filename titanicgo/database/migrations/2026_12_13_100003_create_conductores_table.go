package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createConductoresTable(ctx context.Context) error {
	return schema.Create(ctx, "Conductores", func(table *schema.Blueprint) {
		table.Integer("Id").AutoIncrement()
		table.String("Nombre").Length(120)
		table.String("Documento").Length(20)
		table.String("Telefono").Length(30).Nullable()
		table.String("Direccion").Length(250).Nullable()
		table.String("LicenciaNumero").Length(40).Nullable()
		table.String("LicenciaCategoria").Length(20).Nullable()
		table.DateTime("LicenciaVence").Precision(6).Nullable()
		table.String("Foto").Length(250).Nullable()
		table.DateTime("FechaIngreso").Precision(6).Nullable()
		table.String("Observacion").Length(300).Nullable()
		table.Boolean("Activo")
		table.DateTime("FechaCreacion").Precision(6)
		table.Unique("Documento").Name("IX_Conductores_Documento")
	})
}
