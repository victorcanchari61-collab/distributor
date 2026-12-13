package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createAsistenciasTable(ctx context.Context) error {
	return schema.Create(ctx, "Asistencias", func(table *schema.Blueprint) {
		table.Integer("Id").AutoIncrement()
		table.Integer("EmpleadoId")
		table.DateTime("Fecha").Precision(6)
		table.String("Estado").Length(20)
		table.String("Observacion").Length(300).Nullable()
		table.Integer("UsuarioId").Nullable()
		table.DateTime("FechaRegistro").Precision(6)
		table.Boolean("Anulado")
		table.DateTime("FechaVigente").Precision(6).Nullable().StoredAs("(case when (`Anulado` = 0) then `Fecha` end)")
		table.Index("EmpleadoId", "Fecha").Name("IX_Asistencias_EmpleadoId_Fecha")
		table.Unique("EmpleadoId", "FechaVigente").Name("IX_Asistencias_EmpleadoId_FechaVigente")
		table.Index("UsuarioId").Name("IX_Asistencias_UsuarioId")
		table.Foreign("EmpleadoId").References("Empleados", "Id").Name("FK_Asistencias_Empleados_EmpleadoId").RestrictOnDelete().RestrictOnUpdate()
		table.Foreign("UsuarioId").References("Usuarios", "Id").Name("FK_Asistencias_Usuarios_UsuarioId").RestrictOnDelete().RestrictOnUpdate()
	})
}
