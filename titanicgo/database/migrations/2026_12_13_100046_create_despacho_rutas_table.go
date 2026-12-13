package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createDespachoRutasTable(ctx context.Context) error {
	return schema.Create(ctx, "DespachoRutas", func(table *schema.Blueprint) {
		table.Integer("Id").AutoIncrement()
		table.Integer("DespachoId")
		table.Integer("RutaId")
		table.Unique("DespachoId", "RutaId").Name("IX_DespachoRutas_DespachoId_RutaId")
		table.Index("RutaId").Name("IX_DespachoRutas_RutaId")
		table.Foreign("DespachoId").References("Despachos", "Id").Name("FK_DespachoRutas_Despachos_DespachoId").CascadeOnDelete().RestrictOnUpdate()
		table.Foreign("RutaId").References("Rutas", "Id").Name("FK_DespachoRutas_Rutas_RutaId").RestrictOnDelete().RestrictOnUpdate()
	})
}
