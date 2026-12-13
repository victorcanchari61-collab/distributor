package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createSolicitudesCompraTable(ctx context.Context) error {
	return schema.Create(ctx, "SolicitudesCompra", func(table *schema.Blueprint) {
		table.Integer("Id").AutoIncrement()
		table.String("Numero").Length(20)
		table.Integer("AlmacenId")
		table.DateTime("Fecha").Precision(6)
		table.String("Urgencia").Length(10)
		table.String("Estado").Length(15)
		table.String("Observacion").Length(250).Nullable()
		table.String("MotivoRechazo").Length(250).Nullable()
		table.Integer("UsuarioId").Nullable()
		table.DateTime("FechaCreacion").Precision(6)
		table.DateTime("FechaRespuesta").Precision(6).Nullable()
		table.Index("AlmacenId").Name("IX_SolicitudesCompra_AlmacenId")
		table.Index("Estado").Name("IX_SolicitudesCompra_Estado")
		table.Index("Fecha").Name("IX_SolicitudesCompra_Fecha")
		table.Unique("Numero").Name("IX_SolicitudesCompra_Numero")
		table.Index("UsuarioId").Name("IX_SolicitudesCompra_UsuarioId")
		table.Foreign("AlmacenId").References("Almacenes", "Id").Name("FK_SolicitudesCompra_Almacenes_AlmacenId").RestrictOnDelete()
		table.Foreign("UsuarioId").References("Usuarios", "Id").Name("FK_SolicitudesCompra_Usuarios_UsuarioId").NullOnDelete()
	})
}
