package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createCapasCostoTable(ctx context.Context) error {
	return schema.Create(ctx, "CapasCosto", func(table *schema.Blueprint) {
		table.Integer("Id").AutoIncrement()
		table.Integer("ProductoId")
		table.Integer("AlmacenId")
		table.Integer("MovimientoId")
		table.Decimal("CantidadInicial", 18, 4)
		table.Decimal("CantidadDisponible", 18, 4)
		table.Decimal("CostoUnitario", 18, 4)
		table.String("Origen").Length(20)
		table.DateTime("Fecha").Precision(6)
		table.DateTime("FechaVencimiento").Precision(6).Nullable()
		table.String("Lote").Length(40).Nullable()
		table.Index("AlmacenId").Name("IX_CapasCosto_AlmacenId")
		table.Index("FechaVencimiento").Name("IX_CapasCosto_FechaVencimiento")
		table.Index("MovimientoId").Name("IX_CapasCosto_MovimientoId")
		table.Index("ProductoId", "AlmacenId", "Fecha").Name("IX_CapasCosto_ProductoId_AlmacenId_Fecha")
		table.Foreign("AlmacenId").References("Almacenes", "Id").Name("FK_CapasCosto_Almacenes_AlmacenId").RestrictOnDelete().RestrictOnUpdate()
		table.Foreign("ProductoId").References("Productos", "Id").Name("FK_CapasCosto_Productos_ProductoId").RestrictOnDelete().RestrictOnUpdate()
	})
}
