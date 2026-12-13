package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createAlmacenesTable(ctx context.Context) error {
	return schema.Create(ctx, "Almacenes", func(table *schema.Blueprint) {
		table.Integer("Id").AutoIncrement()
		table.String("Codigo").Length(15)
		table.String("Nombre").Length(80)
		table.String("Direccion").Length(250).Nullable()
		table.Boolean("EsPrincipal")
		table.Boolean("Activo")
		table.DateTime("FechaCreacion").Precision(6)
		table.Integer("DistritoId").Nullable()
		table.String("Referencia").Length(250).Nullable()
		table.String("Responsable").Length(80).Nullable()
		table.String("Telefono").Length(20).Nullable()
		table.String("Tipo").Length(20).Default("ALMACEN")
		table.Unique("Codigo").Name("IX_Almacenes_Codigo")
		table.Index("DistritoId").Name("IX_Almacenes_DistritoId")
		table.Foreign("DistritoId").References("Distritos", "Id").Name("FK_Almacenes_Distritos_DistritoId").NullOnDelete()
	})
}
