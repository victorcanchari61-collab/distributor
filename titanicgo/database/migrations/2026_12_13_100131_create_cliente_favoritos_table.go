package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createClienteFavoritosTable(ctx context.Context) error {
	return schema.Create(ctx, "ClienteFavoritos", func(table *schema.Blueprint) {
		table.Integer("Id").AutoIncrement()
		table.Integer("ClienteId")
		table.Integer("ProductoId")
		table.DateTime("Fecha").Precision(6)
		table.Integer("PresentacionId").Default(0)
		table.Unique("ClienteId", "PresentacionId").Name("IX_ClienteFavoritos_ClienteId_PresentacionId")
		table.Index("PresentacionId").Name("IX_ClienteFavoritos_PresentacionId")
		table.Index("ProductoId").Name("IX_ClienteFavoritos_ProductoId")
		table.Foreign("ClienteId").References("Clientes", "Id").Name("FK_ClienteFavoritos_Clientes_ClienteId").CascadeOnDelete()
		table.Foreign("PresentacionId").References("ProductoPresentaciones", "Id").Name("FK_ClienteFavoritos_ProductoPresentaciones_PresentacionId").CascadeOnDelete()
		table.Foreign("ProductoId").References("Productos", "Id").Name("FK_ClienteFavoritos_Productos_ProductoId").CascadeOnDelete()
	})
}
