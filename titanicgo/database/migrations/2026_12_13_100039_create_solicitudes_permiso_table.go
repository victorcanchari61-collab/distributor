package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createSolicitudesPermisoTable(ctx context.Context) error {
	return schema.Create(ctx, "SolicitudesPermiso", func(table *schema.Blueprint) {
		table.Integer("Id").AutoIncrement()
		table.Integer("UsuarioId")
		table.String("Submodulo").Length(60)
		table.String("Accion").Length(20)
		table.String("Motivo").Length(300).Nullable()
		table.String("Referencia").Length(60).Nullable()
		table.Integer("Estado")
		table.DateTime("FechaSolicitud").Precision(6)
		table.Integer("ResueltaPorId").Nullable()
		table.DateTime("FechaResolucion").Precision(6).Nullable()
		table.String("Respuesta").Length(300).Nullable()
		table.Integer("PermisoId").Nullable()
		table.Index("Estado", "FechaSolicitud").Name("IX_SolicitudesPermiso_Estado_FechaSolicitud")
		table.Index("ResueltaPorId").Name("IX_SolicitudesPermiso_ResueltaPorId")
		table.Index("UsuarioId").Name("IX_SolicitudesPermiso_UsuarioId")
		table.Foreign("ResueltaPorId").References("Usuarios", "Id").Name("FK_SolicitudesPermiso_Usuarios_ResueltaPorId").NullOnDelete().RestrictOnUpdate()
		table.Foreign("UsuarioId").References("Usuarios", "Id").Name("FK_SolicitudesPermiso_Usuarios_UsuarioId").CascadeOnDelete().RestrictOnUpdate()
	})
}
