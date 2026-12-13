package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createDescuentosFaltanteTable(ctx context.Context) error {
	return schema.Create(ctx, "DescuentosFaltante", func(table *schema.Blueprint) {
		table.Integer("Id").AutoIncrement()
		table.Integer("CierreCajaId").Nullable()
		table.Integer("UsuarioId")
		table.Decimal("Monto", 18, 2)
		table.Decimal("MontoAplicado", 18, 2)
		table.String("Estado").Length(20)
		table.Integer("PagoVentaId").Nullable()
		table.Unique("CierreCajaId").Name("IX_DescuentosFaltante_CierreCajaId")
		table.Unique("PagoVentaId").Name("IX_DescuentosFaltante_PagoVentaId")
		table.Index("UsuarioId", "Estado").Name("IX_DescuentosFaltante_UsuarioId_Estado")
		table.Foreign("CierreCajaId").References("CierresCaja", "Id").Name("FK_DescuentosFaltante_CierresCaja_CierreCajaId").RestrictOnDelete().RestrictOnUpdate()
		table.Foreign("PagoVentaId").References("PagoVenta", "Id").Name("FK_DescuentosFaltante_PagoVenta_PagoVentaId").RestrictOnDelete().RestrictOnUpdate()
		table.Foreign("UsuarioId").References("Usuarios", "Id").Name("FK_DescuentosFaltante_Usuarios_UsuarioId").RestrictOnDelete().RestrictOnUpdate()
	})
}
