package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createClientesTable(ctx context.Context) error {
	return schema.Create(ctx, "Clientes", func(table *schema.Blueprint) {
		table.Integer("Id").AutoIncrement()
		table.String("Nombre").Length(150)
		table.String("Documento").Length(15)
		table.String("Direccion").Length(250).Nullable()
		table.String("Telefono").Length(40).Nullable()
		table.String("Email").Length(100).Nullable()
		table.Boolean("Activo")
		table.DateTime("FechaCreacion").Precision(6)
		table.String("DiaVisita").Length(20).Nullable()
		table.String("TipoDoc").Length(10).Default("")
		table.Integer("MercadoId").Nullable()
		table.Integer("RutaId").Nullable()
		table.Integer("DistritoId").Nullable()
		table.Integer("VendedorId").Nullable()
		table.Integer("ListaPrecioId").Nullable()
		table.LongText("DocumentoAlterno").Nullable()
		table.LongText("TipoDocAlterno").Nullable()
		table.String("NombreAlterno").Length(150).Nullable()
		table.Index("DistritoId").Name("IX_Clientes_DistritoId")
		table.Unique("Documento").Name("IX_Clientes_Documento")
		table.Index("ListaPrecioId").Name("IX_Clientes_ListaPrecioId")
		table.Index("MercadoId").Name("IX_Clientes_MercadoId")
		table.Index("RutaId").Name("IX_Clientes_RutaId")
		table.Index("VendedorId").Name("IX_Clientes_VendedorId")
		table.Foreign("DistritoId").References("Distritos", "Id").Name("FK_Clientes_Distritos_DistritoId").RestrictOnDelete().RestrictOnUpdate()
		table.Foreign("ListaPrecioId").References("ListasPrecio", "Id").Name("FK_Clientes_ListasPrecio_ListaPrecioId").RestrictOnDelete().RestrictOnUpdate()
		table.Foreign("MercadoId").References("Mercados", "Id").Name("FK_Clientes_Mercados_MercadoId").RestrictOnDelete().RestrictOnUpdate()
		table.Foreign("RutaId").References("Rutas", "Id").Name("FK_Clientes_Rutas_RutaId").RestrictOnDelete().RestrictOnUpdate()
		table.Foreign("VendedorId").References("Usuarios", "Id").Name("FK_Clientes_Usuarios_VendedorId").RestrictOnDelete().RestrictOnUpdate()
	})
}
