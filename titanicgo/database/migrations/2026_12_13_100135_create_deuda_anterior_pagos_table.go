package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createDeudaAnteriorPagosTable(ctx context.Context) error {
	return schema.Create(ctx, "DeudaAnteriorPagos", func(table *schema.Blueprint) {
		table.Integer("Id").AutoIncrement()
		table.Integer("DeudaAnteriorId")
		table.DateTime("Fecha").Precision(6)
		table.Decimal("Monto", 18, 2)
		table.String("Metodo").Length(100)
		table.Boolean("DelSistemaAnterior")
		table.Integer("MetodoPagoId").Nullable()
		table.Integer("MovimientoCuentaId").Nullable()
		table.Boolean("DesdeBoveda")
		table.String("Nota").Length(250).Nullable()
		table.Integer("UsuarioId").Nullable()
		table.Boolean("Anulado")
		table.Index("DeudaAnteriorId").Name("IX_DeudaAnteriorPagos_DeudaAnteriorId")
		table.Index("MetodoPagoId").Name("IX_DeudaAnteriorPagos_MetodoPagoId")
		table.Index("UsuarioId").Name("IX_DeudaAnteriorPagos_UsuarioId")
		table.Foreign("DeudaAnteriorId").References("DeudasAnteriores", "Id").Name("FK_DeudaAnteriorPagos_DeudasAnteriores_DeudaAnteriorId").CascadeOnDelete()
		table.Foreign("MetodoPagoId").References("MetodosPago", "Id").Name("FK_DeudaAnteriorPagos_MetodosPago_MetodoPagoId").RestrictOnDelete()
		table.Foreign("UsuarioId").References("Usuarios", "Id").Name("FK_DeudaAnteriorPagos_Usuarios_UsuarioId").NullOnDelete()
	})
}
