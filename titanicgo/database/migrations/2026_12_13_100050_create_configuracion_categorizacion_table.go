package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createConfiguracionCategorizacionTable(ctx context.Context) error {
	return schema.Create(ctx, "ConfiguracionCategorizacion", func(table *schema.Blueprint) {
		table.Integer("Id").AutoIncrement()
		table.String("Ciclo").Length(20)
		table.DateTime("ActualizadoEn").Precision(6)
		table.Integer("UsuarioId").Nullable()
		table.Index("UsuarioId").Name("IX_ConfiguracionCategorizacion_UsuarioId")
		table.Foreign("UsuarioId").References("Usuarios", "Id").Name("FK_ConfiguracionCategorizacion_Usuarios_UsuarioId").NullOnDelete()
	})
}
