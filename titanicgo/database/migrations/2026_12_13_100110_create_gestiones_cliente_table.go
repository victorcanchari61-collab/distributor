package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createGestionesClienteTable(ctx context.Context) error {
	return schema.Create(ctx, "GestionesCliente", func(table *schema.Blueprint) {
		table.Integer("Id").AutoIncrement()
		table.Integer("ClienteId")
		table.DateTime("Fecha").Precision(6)
		table.String("TipoContacto").Length(20)
		table.String("Resultado").Length(20)
		table.String("ProximaAccion").Length(150).Nullable()
		table.DateTime("ProximoSeguimiento").Precision(6).Nullable()
		table.Integer("UsuarioId").Nullable()
		table.DateTime("FechaCreacion").Precision(6)
		table.String("Comentario").Length(500).Nullable()
		table.String("ProximoTipoContacto").Length(20).Nullable()
		table.String("SeguimientoEstado").Length(20).Nullable()
		table.Index("ClienteId", "Fecha").Name("IX_GestionesCliente_ClienteId_Fecha")
		table.Index("SeguimientoEstado", "ProximoSeguimiento").Name("IX_GestionesCliente_SeguimientoEstado_ProximoSeguimiento")
		table.Index("UsuarioId").Name("IX_GestionesCliente_UsuarioId")
		table.Foreign("ClienteId").References("Clientes", "Id").Name("FK_GestionesCliente_Clientes_ClienteId").RestrictOnDelete()
		table.Foreign("UsuarioId").References("Usuarios", "Id").Name("FK_GestionesCliente_Usuarios_UsuarioId").NullOnDelete()
	})
}
