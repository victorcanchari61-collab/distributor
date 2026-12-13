package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createAuditoriaTable(ctx context.Context) error {
	return schema.Create(ctx, "Auditoria", func(table *schema.Blueprint) {
		table.Integer("Id").AutoIncrement()
		table.DateTime("Fecha").Precision(6)
		table.Integer("UsuarioId").Nullable()
		table.String("Entidad").Length(80)
		table.String("EntidadId").Length(80)
		table.String("Accion").Length(15)
		table.LongText("ValoresAnteriores").Nullable()
		table.LongText("ValoresNuevos").Nullable()
		table.Index("Entidad", "EntidadId").Name("IX_Auditoria_Entidad_EntidadId")
		table.Index("Fecha").Name("IX_Auditoria_Fecha")
		table.Index("UsuarioId").Name("IX_Auditoria_UsuarioId")
		table.Foreign("UsuarioId").References("Usuarios", "Id").Name("FK_Auditoria_Usuarios_UsuarioId").NullOnDelete().RestrictOnUpdate()
	})
}
