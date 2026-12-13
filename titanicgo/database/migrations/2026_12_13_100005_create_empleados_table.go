package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createEmpleadosTable(ctx context.Context) error {
	return schema.Create(ctx, "Empleados", func(table *schema.Blueprint) {
		table.Integer("Id").AutoIncrement()
		table.String("Documento").Length(15)
		table.String("TipoDoc").Length(10)
		table.String("Nombres").Length(100)
		table.String("Apellidos").Length(100)
		table.String("Telefono").Length(40).Nullable()
		table.String("Email").Length(100).Nullable()
		table.String("Direccion").Length(250).Nullable()
		table.String("Cargo").Length(80).Nullable()
		table.String("Area").Length(80).Nullable()
		table.DateTime("FechaIngreso").Precision(6).Nullable()
		table.DateTime("FechaCese").Precision(6).Nullable()
		table.String("Observacion").Length(500).Nullable()
		table.Boolean("Activo")
		table.DateTime("FechaCreacion").Precision(6)
		table.Decimal("SueldoSemanal", 18, 2).Nullable()
		table.Unique("Documento").Name("IX_Empleados_Documento")
	})
}
