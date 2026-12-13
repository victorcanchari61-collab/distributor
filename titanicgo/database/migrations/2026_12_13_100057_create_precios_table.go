package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createPreciosTable(ctx context.Context) error {
	return schema.Create(ctx, "Precios", func(table *schema.Blueprint) {
		table.Integer("Id").AutoIncrement()
		table.Integer("ListaPrecioId")
		table.Integer("PresentacionId")
		table.Decimal("Precio", 18, 4)
		table.Decimal("CantidadMinima", 18, 4)
		table.Boolean("Activo")
		table.DateTime("FechaActualizacion").Precision(6)
		table.Unique("ListaPrecioId", "PresentacionId", "CantidadMinima").Name("IX_Precios_ListaPrecioId_PresentacionId_CantidadMinima")
		table.Index("PresentacionId").Name("IX_Precios_PresentacionId")
		table.Foreign("ListaPrecioId").References("ListasPrecio", "Id").Name("FK_Precios_ListasPrecio_ListaPrecioId").CascadeOnDelete().RestrictOnUpdate()
		table.Foreign("PresentacionId").References("ProductoPresentaciones", "Id").Name("FK_Precios_ProductoPresentaciones_PresentacionId").CascadeOnDelete().RestrictOnUpdate()
	})
}
