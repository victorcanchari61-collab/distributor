package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createUbicacionesAlmacenTable(ctx context.Context) error {
	return schema.Create(ctx, "UbicacionesAlmacen", func(table *schema.Blueprint) {
		table.Integer("Id").AutoIncrement()
		table.Integer("AlmacenId")
		table.Integer("PadreId").Nullable()
		table.String("Tipo").Length(20)
		table.String("Codigo").Length(20)
		table.String("Nombre").Length(80).Nullable()
		table.Boolean("Activo")
		table.DateTime("FechaCreacion").Precision(6)
		table.Integer("PlanoAlto").Nullable()
		table.Integer("PlanoAncho").Nullable()
		table.Integer("PlanoX").Nullable()
		table.Integer("PlanoY").Nullable()
		table.LongText("PlanoPartes").Nullable()
		table.Integer("PlanoHastaPisoId").Nullable()
		table.Unique("AlmacenId", "PadreId", "Codigo").Name("IX_UbicacionesAlmacen_AlmacenId_PadreId_Codigo")
		table.Index("PadreId").Name("IX_UbicacionesAlmacen_PadreId")
		table.Index("PlanoHastaPisoId").Name("IX_UbicacionesAlmacen_PlanoHastaPisoId")
		table.Foreign("AlmacenId").References("Almacenes", "Id").Name("FK_UbicacionesAlmacen_Almacenes_AlmacenId").RestrictOnDelete()
		table.Foreign("PadreId").References("UbicacionesAlmacen", "Id").Name("FK_UbicacionesAlmacen_UbicacionesAlmacen_PadreId").RestrictOnDelete()
		table.Foreign("PlanoHastaPisoId").References("UbicacionesAlmacen", "Id").Name("FK_UbicacionesAlmacen_UbicacionesAlmacen_PlanoHastaPisoId").NullOnDelete()
	})
}
