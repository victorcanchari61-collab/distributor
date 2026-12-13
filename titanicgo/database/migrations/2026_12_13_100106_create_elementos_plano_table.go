package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createElementosPlanoTable(ctx context.Context) error {
	return schema.Create(ctx, "ElementosPlano", func(table *schema.Blueprint) {
		table.Integer("Id").AutoIncrement()
		table.Integer("AlmacenId")
		table.Integer("PisoId").Nullable()
		table.String("Tipo").Length(20)
		table.String("Nombre").Length(80)
		table.Integer("X")
		table.Integer("Y")
		table.Integer("Ancho")
		table.Integer("Alto")
		table.DateTime("FechaCreacion").Precision(6)
		table.Integer("HastaPisoId").Nullable()
		table.Index("AlmacenId", "PisoId").Name("IX_ElementosPlano_AlmacenId_PisoId")
		table.Index("HastaPisoId").Name("IX_ElementosPlano_HastaPisoId")
		table.Index("PisoId").Name("IX_ElementosPlano_PisoId")
		table.Foreign("AlmacenId").References("Almacenes", "Id").Name("FK_ElementosPlano_Almacenes_AlmacenId").RestrictOnDelete()
		table.Foreign("HastaPisoId").References("UbicacionesAlmacen", "Id").Name("FK_ElementosPlano_UbicacionesAlmacen_HastaPisoId").NullOnDelete()
		table.Foreign("PisoId").References("UbicacionesAlmacen", "Id").Name("FK_ElementosPlano_UbicacionesAlmacen_PisoId").CascadeOnDelete()
	})
}
