package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createCotizacionesTable(ctx context.Context) error {
	return schema.Create(ctx, "Cotizaciones", func(table *schema.Blueprint) {
		table.Integer("Id").AutoIncrement()
		table.String("Numero").Length(20)
		table.Integer("ClienteId")
		table.Integer("VendedorId").Nullable()
		table.Integer("ListaPrecioId").Nullable()
		table.DateTime("Fecha").Precision(6)
		table.String("Estado").Length(15)
		table.String("Nota").Length(300).Nullable()
		table.Decimal("Total", 18, 2)
		table.DateTime("FechaCierre").Precision(6).Nullable()
		table.Integer("CerradaPorId").Nullable()
		table.String("MotivoDescarte").Length(250).Nullable()
		table.Index("CerradaPorId").Name("IX_Cotizaciones_CerradaPorId")
		table.Index("ClienteId").Name("IX_Cotizaciones_ClienteId")
		table.Index("Estado", "Fecha").Name("IX_Cotizaciones_Estado_Fecha")
		table.Index("ListaPrecioId").Name("IX_Cotizaciones_ListaPrecioId")
		table.Unique("Numero").Name("IX_Cotizaciones_Numero")
		table.Index("VendedorId").Name("IX_Cotizaciones_VendedorId")
		table.Foreign("ClienteId").References("Clientes", "Id").Name("FK_Cotizaciones_Clientes_ClienteId").RestrictOnDelete()
		table.Foreign("ListaPrecioId").References("ListasPrecio", "Id").Name("FK_Cotizaciones_ListasPrecio_ListaPrecioId").NullOnDelete()
		table.Foreign("CerradaPorId").References("Usuarios", "Id").Name("FK_Cotizaciones_Usuarios_CerradaPorId").NullOnDelete()
		table.Foreign("VendedorId").References("Usuarios", "Id").Name("FK_Cotizaciones_Usuarios_VendedorId").NullOnDelete()
	})
}
