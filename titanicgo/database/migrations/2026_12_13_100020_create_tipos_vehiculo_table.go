package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createTiposVehiculoTable(ctx context.Context) error {
	return schema.Create(ctx, "TiposVehiculo", func(table *schema.Blueprint) {
		table.Integer("Id").AutoIncrement()
		table.String("Nombre").Length(60)
		table.String("Descripcion").Length(250).Nullable()
		table.Decimal("CapacidadKgReferencia", 12, 2).Nullable()
		table.Boolean("Activo")
		table.DateTime("FechaCreacion").Precision(6)
		table.Unique("Nombre").Name("IX_TiposVehiculo_Nombre")
	})
}
