package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createDeudasAnterioresTable(ctx context.Context) error {
	return schema.Create(ctx, "DeudasAnteriores", func(table *schema.Blueprint) {
		table.Integer("Id").AutoIncrement()
		table.String("Tipo").Length(10)
		table.Integer("OrigenId")
		table.String("Documento").Length(40)
		table.String("Nombre").Length(200)
		table.DateTime("Fecha").Precision(6)
		table.DateTime("Vencimiento").Precision(6).Nullable()
		table.Decimal("Total", 18, 2)
		table.Decimal("Pagado", 18, 2)
		table.DateTime("FechaImportacion").Precision(6)
		table.Integer("ImportadoPorId").Nullable()
		table.Integer("RutaId").Nullable()
		table.Index("RutaId").Name("IX_DeudasAnteriores_RutaId")
		table.Index("Tipo", "Fecha").Name("IX_DeudasAnteriores_Tipo_Fecha")
		table.Unique("Tipo", "OrigenId").Name("IX_DeudasAnteriores_Tipo_OrigenId")
		table.Foreign("RutaId").References("Rutas", "Id").Name("FK_DeudasAnteriores_Rutas_RutaId").NullOnDelete()
	})
}
