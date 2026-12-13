package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createUsuarioAlcancesTable(ctx context.Context) error {
	return schema.Create(ctx, "UsuarioAlcances", func(table *schema.Blueprint) {
		table.Integer("Id").AutoIncrement()
		table.Integer("UsuarioId")
		table.String("Submodulo").Length(60)
		table.String("Alcance").Length(20)
		table.Integer("ConcedidoPorId").Nullable()
		table.DateTime("ConcedidoEn").Precision(6)
		table.Index("ConcedidoPorId").Name("IX_UsuarioAlcances_ConcedidoPorId")
		table.Unique("UsuarioId", "Submodulo").Name("IX_UsuarioAlcances_UsuarioId_Submodulo")
		table.Foreign("ConcedidoPorId").References("Usuarios", "Id").Name("FK_UsuarioAlcances_Usuarios_ConcedidoPorId").RestrictOnDelete().RestrictOnUpdate()
		table.Foreign("UsuarioId").References("Usuarios", "Id").Name("FK_UsuarioAlcances_Usuarios_UsuarioId").CascadeOnDelete().RestrictOnUpdate()
	})
}
