package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createOrdenesCompraTable(ctx context.Context) error {
	return schema.Create(ctx, "OrdenesCompra", func(table *schema.Blueprint) {
		table.Integer("Id").AutoIncrement()
		table.String("Numero").Length(20)
		table.Integer("ProveedorId")
		table.DateTime("Fecha").Precision(6)
		table.DateTime("FechaEsperada").Precision(6).Nullable()
		table.String("Estado").Length(15)
		table.String("Observacion").Length(250).Nullable()
		table.Integer("UsuarioId").Nullable()
		table.DateTime("FechaCreacion").Precision(6)
		table.Integer("SolicitudCompraId").Nullable()
		table.Index("Estado").Name("IX_OrdenesCompra_Estado")
		table.Index("Fecha").Name("IX_OrdenesCompra_Fecha")
		table.Unique("Numero").Name("IX_OrdenesCompra_Numero")
		table.Index("ProveedorId").Name("IX_OrdenesCompra_ProveedorId")
		table.Index("SolicitudCompraId").Name("IX_OrdenesCompra_SolicitudCompraId")
		table.Index("UsuarioId").Name("IX_OrdenesCompra_UsuarioId")
		table.Foreign("ProveedorId").References("Proveedores", "Id").Name("FK_OrdenesCompra_Proveedores_ProveedorId").RestrictOnDelete().RestrictOnUpdate()
		table.Foreign("SolicitudCompraId").References("SolicitudesCompra", "Id").Name("FK_OrdenesCompra_SolicitudesCompra_SolicitudCompraId").NullOnDelete()
		table.Foreign("UsuarioId").References("Usuarios", "Id").Name("FK_OrdenesCompra_Usuarios_UsuarioId").NullOnDelete().RestrictOnUpdate()
	})
}
