package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createUsuarioPermisosTable(ctx context.Context) error {
	return schema.Create(ctx, "UsuarioPermisos", func(table *schema.Blueprint) {
		table.Integer("Id").AutoIncrement()
		table.Integer("UsuarioId")
		table.String("Submodulo").Length(60)
		table.String("Accion").Length(20)
		table.Integer("Alcance")
		table.DateTime("ExpiraEn").Precision(6).Nullable()
		table.Integer("Usos")
		table.Integer("OtorgadoPorId").Nullable()
		table.String("Motivo").Length(300).Nullable()
		table.DateTime("FechaOtorgado").Precision(6)
		table.Boolean("Revocado")
		table.Index("OtorgadoPorId").Name("IX_UsuarioPermisos_OtorgadoPorId")
		table.Index("UsuarioId", "Submodulo", "Accion").Name("IX_UsuarioPermisos_UsuarioId_Submodulo_Accion")
		table.Foreign("OtorgadoPorId").References("Usuarios", "Id").Name("FK_UsuarioPermisos_Usuarios_OtorgadoPorId").NullOnDelete().RestrictOnUpdate()
		table.Foreign("UsuarioId").References("Usuarios", "Id").Name("FK_UsuarioPermisos_Usuarios_UsuarioId").CascadeOnDelete().RestrictOnUpdate()
	})
}
