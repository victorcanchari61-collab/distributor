package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createAccesosClienteTable(ctx context.Context) error {
	return schema.Create(ctx, "AccesosCliente", func(table *schema.Blueprint) {
		table.Integer("Id").AutoIncrement()
		table.Integer("ClienteId")
		table.String("Usuario").Length(40).Nullable()
		table.String("PasswordHash").Length(200).Nullable()
		table.Boolean("Activo")
		table.String("TokenHash").Length(64).Nullable()
		table.String("TokenTipo").Length(15).Nullable()
		table.DateTime("TokenExpira").Precision(6).Nullable()
		table.Integer("VersionSesion")
		table.DateTime("FechaInvitacion").Precision(6).Nullable()
		table.Integer("InvitadoPorId").Nullable()
		table.DateTime("FechaActivacion").Precision(6).Nullable()
		table.DateTime("UltimoIngreso").Precision(6).Nullable()
		table.DateTime("FechaCreacion").Precision(6)
		table.Unique("ClienteId").Name("IX_AccesosCliente_ClienteId")
		table.Index("InvitadoPorId").Name("IX_AccesosCliente_InvitadoPorId")
		table.Index("TokenHash").Name("IX_AccesosCliente_TokenHash")
		table.Unique("Usuario").Name("IX_AccesosCliente_Usuario")
		table.Foreign("ClienteId").References("Clientes", "Id").Name("FK_AccesosCliente_Clientes_ClienteId").CascadeOnDelete()
		table.Foreign("InvitadoPorId").References("Usuarios", "Id").Name("FK_AccesosCliente_Usuarios_InvitadoPorId").NullOnDelete()
	})
}
