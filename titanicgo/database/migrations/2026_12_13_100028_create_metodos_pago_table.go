package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createMetodosPagoTable(ctx context.Context) error {
	return schema.Create(ctx, "MetodosPago", func(table *schema.Blueprint) {
		table.Integer("Id").AutoIncrement()
		table.String("Nombre").Length(60)
		table.Boolean("Activo")
		table.String("Tipo").Length(20).Default("")
		table.Integer("CuentaFinancieraId").Nullable()
		table.String("Numero").Length(20).Nullable()
		table.Index("CuentaFinancieraId").Name("IX_MetodosPago_CuentaFinancieraId")
		table.Unique("Nombre").Name("IX_MetodosPago_Nombre")
		table.Foreign("CuentaFinancieraId").References("CuentasFinancieras", "Id").Name("FK_MetodosPago_CuentasFinancieras_CuentaFinancieraId").RestrictOnDelete().RestrictOnUpdate()
	})
}
