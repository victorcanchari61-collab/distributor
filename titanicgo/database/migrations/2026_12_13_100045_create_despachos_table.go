package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createDespachosTable(ctx context.Context) error {
	return schema.Create(ctx, "Despachos", func(table *schema.Blueprint) {
		table.Integer("Id").AutoIncrement()
		table.String("Numero").Length(20)
		table.DateTime("Fecha").Precision(6)
		table.Integer("RutaId")
		table.Integer("VehiculoId")
		table.Integer("ConductorId")
		table.String("Estado").Length(20)
		table.String("Observacion").Length(250).Nullable()
		table.Integer("UsuarioId").Nullable()
		table.DateTime("FechaCreacion").Precision(6)
		table.DateTime("PedidosDesde").Precision(6).Nullable()
		table.DateTime("PedidosHasta").Precision(6).Nullable()
		table.String("DiaVisita").Length(12).Nullable()
		table.Index("ConductorId").Name("IX_Despachos_ConductorId")
		table.Unique("Numero").Name("IX_Despachos_Numero")
		table.Index("RutaId").Name("IX_Despachos_RutaId")
		table.Index("UsuarioId").Name("IX_Despachos_UsuarioId")
		table.Index("VehiculoId").Name("IX_Despachos_VehiculoId")
		table.Foreign("ConductorId").References("Conductores", "Id").Name("FK_Despachos_Conductores_ConductorId").RestrictOnDelete().RestrictOnUpdate()
		table.Foreign("RutaId").References("Rutas", "Id").Name("FK_Despachos_Rutas_RutaId").RestrictOnDelete().RestrictOnUpdate()
		table.Foreign("UsuarioId").References("Usuarios", "Id").Name("FK_Despachos_Usuarios_UsuarioId").NullOnDelete().RestrictOnUpdate()
		table.Foreign("VehiculoId").References("Vehiculos", "Id").Name("FK_Despachos_Vehiculos_VehiculoId").RestrictOnDelete().RestrictOnUpdate()
	})
}
