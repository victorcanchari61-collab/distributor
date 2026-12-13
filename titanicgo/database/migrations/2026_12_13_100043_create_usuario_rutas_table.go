package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createUsuarioRutasTable(ctx context.Context) error {
	return schema.Create(ctx, "UsuarioRutas", func(table *schema.Blueprint) {
		table.Integer("UsuarioId")
		table.Integer("RutaId")
		table.Primary("UsuarioId", "RutaId")
		table.Index("RutaId").Name("IX_UsuarioRutas_RutaId")
		table.Foreign("RutaId").References("Rutas", "Id").Name("FK_UsuarioRutas_Rutas_RutaId").RestrictOnDelete().RestrictOnUpdate()
		table.Foreign("UsuarioId").References("Usuarios", "Id").Name("FK_UsuarioRutas_Usuarios_UsuarioId").CascadeOnDelete().RestrictOnUpdate()
	})
}
