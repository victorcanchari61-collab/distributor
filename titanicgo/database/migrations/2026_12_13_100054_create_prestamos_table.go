package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createPrestamosTable(ctx context.Context) error {
	return schema.Create(ctx, "Prestamos", func(table *schema.Blueprint) {
		table.Integer("Id").AutoIncrement()
		table.String("Numero").Length(20)
		table.String("Tipo").Length(10)
		table.String("Contraparte").Length(150)
		table.Integer("AlmacenId")
		table.DateTime("Fecha").Precision(6)
		table.String("Estado").Length(15)
		table.String("Observacion").Length(250).Nullable()
		table.Integer("UsuarioId").Nullable()
		table.DateTime("FechaCreacion").Precision(6)
		table.Index("AlmacenId").Name("IX_Prestamos_AlmacenId")
		table.Index("Estado").Name("IX_Prestamos_Estado")
		table.Index("Fecha").Name("IX_Prestamos_Fecha")
		table.Unique("Numero").Name("IX_Prestamos_Numero")
		table.Index("UsuarioId").Name("IX_Prestamos_UsuarioId")
		table.Foreign("AlmacenId").References("Almacenes", "Id").Name("FK_Prestamos_Almacenes_AlmacenId").RestrictOnDelete().RestrictOnUpdate()
		table.Foreign("UsuarioId").References("Usuarios", "Id").Name("FK_Prestamos_Usuarios_UsuarioId").NullOnDelete().RestrictOnUpdate()
	})
}
