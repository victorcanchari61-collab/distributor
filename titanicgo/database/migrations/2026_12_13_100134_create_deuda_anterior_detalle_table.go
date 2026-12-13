package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createDeudaAnteriorDetalleTable(ctx context.Context) error {
	return schema.Create(ctx, "DeudaAnteriorDetalle", func(table *schema.Blueprint) {
		table.Integer("Id").AutoIncrement()
		table.Integer("DeudaAnteriorId")
		table.String("Producto").Length(250)
		table.String("Unidad").Length(60).Nullable()
		table.Decimal("Cantidad", 18, 4)
		table.Decimal("Precio", 18, 4)
		table.Decimal("Subtotal", 18, 2)
		table.Index("DeudaAnteriorId").Name("IX_DeudaAnteriorDetalle_DeudaAnteriorId")
		table.Foreign("DeudaAnteriorId").References("DeudasAnteriores", "Id").Name("FK_DeudaAnteriorDetalle_DeudasAnteriores_DeudaAnteriorId").CascadeOnDelete()
	})
}
