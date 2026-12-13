package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createProveedoresTable(ctx context.Context) error {
	return schema.Create(ctx, "Proveedores", func(table *schema.Blueprint) {
		table.Integer("Id").AutoIncrement()
		table.String("Nombre").Length(200)
		table.String("Documento").Length(15)
		table.String("Direccion").Length(250).Nullable()
		table.String("Telefono").Length(40).Nullable()
		table.String("Email").Length(100).Nullable()
		table.Boolean("Activo")
		table.DateTime("FechaCreacion").Precision(6)
		table.String("Departamento").Length(80).Nullable()
		table.String("Distrito").Length(80).Nullable()
		table.String("NombreComercial").Length(150).Nullable()
		table.String("Rubro").Length(120).Nullable()
		table.String("Telefono2").Length(40).Nullable()
		table.String("TipoDoc").Length(10).Default("")
		table.String("Provincia").Length(80).Nullable()
		table.Unique("Documento").Name("IX_Proveedores_Documento")
	})
}
