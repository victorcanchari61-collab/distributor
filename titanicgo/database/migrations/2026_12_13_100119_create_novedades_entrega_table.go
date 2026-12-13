package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createNovedadesEntregaTable(ctx context.Context) error {
	return schema.Create(ctx, "NovedadesEntrega", func(table *schema.Blueprint) {
		table.Integer("Id").AutoIncrement()
		table.String("Tipo").Length(10)
		table.Integer("PedidoId")
		table.Integer("PedidoDetalleId").Nullable()
		table.Integer("NotaVentaId").Nullable()
		table.Integer("DespachoId").Nullable()
		table.Integer("ProductoId")
		table.Integer("PresentacionId").Nullable()
		table.Decimal("CantidadPedida", 18, 4)
		table.Decimal("CantidadEntregada", 18, 4)
		table.Decimal("Importe", 18, 2)
		table.Integer("MotivoId")
		table.String("Observacion").Length(250).Nullable()
		table.Integer("UsuarioId").Nullable()
		table.DateTime("Fecha").Precision(6)
		table.String("Estado").Length(15)
		table.Decimal("CantidadRegresada", 18, 4).Nullable()
		table.Integer("VerificadoPorId").Nullable()
		table.DateTime("VerificadoEn").Precision(6).Nullable()
		table.String("ObservacionVerificacion").Length(250).Nullable()
		table.Integer("ResultadoRevisionId").Nullable()
		table.Index("DespachoId", "Estado").Name("IX_NovedadesEntrega_DespachoId_Estado")
		table.Index("MotivoId").Name("IX_NovedadesEntrega_MotivoId")
		table.Index("NotaVentaId").Name("IX_NovedadesEntrega_NotaVentaId")
		table.Index("PedidoId", "Tipo").Name("IX_NovedadesEntrega_PedidoId_Tipo")
		table.Index("PresentacionId").Name("IX_NovedadesEntrega_PresentacionId")
		table.Index("ProductoId").Name("IX_NovedadesEntrega_ProductoId")
		table.Index("ResultadoRevisionId").Name("IX_NovedadesEntrega_ResultadoRevisionId")
		table.Index("UsuarioId").Name("IX_NovedadesEntrega_UsuarioId")
		table.Index("VerificadoPorId").Name("IX_NovedadesEntrega_VerificadoPorId")
		table.Foreign("DespachoId").References("Despachos", "Id").Name("FK_NovedadesEntrega_Despachos_DespachoId").RestrictOnDelete().RestrictOnUpdate()
		table.Foreign("MotivoId").References("MotivosNovedad", "Id").Name("FK_NovedadesEntrega_MotivosNovedad_MotivoId").RestrictOnDelete().RestrictOnUpdate()
		table.Foreign("NotaVentaId").References("NotasVenta", "Id").Name("FK_NovedadesEntrega_NotasVenta_NotaVentaId").RestrictOnDelete().RestrictOnUpdate()
		table.Foreign("PedidoId").References("Pedidos", "Id").Name("FK_NovedadesEntrega_Pedidos_PedidoId").RestrictOnDelete().RestrictOnUpdate()
		table.Foreign("PresentacionId").References("ProductoPresentaciones", "Id").Name("FK_NovedadesEntrega_ProductoPresentaciones_PresentacionId").RestrictOnDelete().RestrictOnUpdate()
		table.Foreign("ProductoId").References("Productos", "Id").Name("FK_NovedadesEntrega_Productos_ProductoId").RestrictOnDelete().RestrictOnUpdate()
		table.Foreign("ResultadoRevisionId").References("ResultadosRevision", "Id").Name("FK_NovedadesEntrega_ResultadosRevision_ResultadoRevisionId").RestrictOnDelete().RestrictOnUpdate()
		table.Foreign("UsuarioId").References("Usuarios", "Id").Name("FK_NovedadesEntrega_Usuarios_UsuarioId").NullOnDelete().RestrictOnUpdate()
		table.Foreign("VerificadoPorId").References("Usuarios", "Id").Name("FK_NovedadesEntrega_Usuarios_VerificadoPorId").NullOnDelete().RestrictOnUpdate()
	})
}
