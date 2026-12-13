package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createClientesCategoriaTable(ctx context.Context) error {
	return schema.Create(ctx, "ClientesCategoria", func(table *schema.Blueprint) {
		table.Integer("Id").AutoIncrement()
		table.Integer("CalculoId")
		table.Integer("ClienteId")
		table.String("Codigo").Length(1)
		table.Decimal("Monto", 18, 2)
		table.Unique("CalculoId", "ClienteId").Name("IX_ClientesCategoria_CalculoId_ClienteId")
		table.Index("ClienteId").Name("IX_ClientesCategoria_ClienteId")
		table.Foreign("CalculoId").References("CalculosCategorizacion", "Id").Name("FK_ClientesCategoria_CalculosCategorizacion_CalculoId").CascadeOnDelete()
		table.Foreign("ClienteId").References("Clientes", "Id").Name("FK_ClientesCategoria_Clientes_ClienteId").RestrictOnDelete()
	})
}
