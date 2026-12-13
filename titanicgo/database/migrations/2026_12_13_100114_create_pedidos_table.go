package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createPedidosTable(ctx context.Context) error {
	return schema.Create(ctx, "Pedidos", func(table *schema.Blueprint) {
		table.Integer("Id").AutoIncrement()
		table.String("Numero").Length(20)
		table.Integer("ClienteId")
		table.Integer("ListaPrecioId").Nullable()
		table.DateTime("Fecha").Precision(6)
		table.String("Estado").Length(15)
		table.String("Observacion").Length(250).Nullable()
		table.Integer("UsuarioId").Nullable()
		table.DateTime("FechaCreacion").Precision(6)
		table.Integer("AlmacenId").Nullable()
		table.Boolean("ReservaStock").Default(false)
		table.LongText("CondicionPago")
		table.Integer("CotizacionId").Nullable()
		table.Index("AlmacenId").Name("IX_Pedidos_AlmacenId")
		table.Index("ClienteId").Name("IX_Pedidos_ClienteId")
		table.Unique("CotizacionId").Name("IX_Pedidos_CotizacionId")
		table.Index("Estado", "ReservaStock").Name("IX_Pedidos_Estado_ReservaStock")
		table.Index("Fecha").Name("IX_Pedidos_Fecha")
		table.Index("ListaPrecioId").Name("IX_Pedidos_ListaPrecioId")
		table.Unique("Numero").Name("IX_Pedidos_Numero")
		table.Index("UsuarioId").Name("IX_Pedidos_UsuarioId")
		table.Foreign("AlmacenId").References("Almacenes", "Id").Name("FK_Pedidos_Almacenes_AlmacenId").RestrictOnDelete().RestrictOnUpdate()
		table.Foreign("ClienteId").References("Clientes", "Id").Name("FK_Pedidos_Clientes_ClienteId").RestrictOnDelete().RestrictOnUpdate()
		table.Foreign("CotizacionId").References("Cotizaciones", "Id").Name("FK_Pedidos_Cotizaciones_CotizacionId").RestrictOnDelete()
		table.Foreign("ListaPrecioId").References("ListasPrecio", "Id").Name("FK_Pedidos_ListasPrecio_ListaPrecioId").RestrictOnDelete().RestrictOnUpdate()
		table.Foreign("UsuarioId").References("Usuarios", "Id").Name("FK_Pedidos_Usuarios_UsuarioId").NullOnDelete().RestrictOnUpdate()
	})
}
