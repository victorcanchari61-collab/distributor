package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createVehiculosTable(ctx context.Context) error {
	return schema.Create(ctx, "Vehiculos", func(table *schema.Blueprint) {
		table.Integer("Id").AutoIncrement()
		table.String("Placa").Length(20)
		table.Integer("TipoVehiculoId")
		table.String("Marca").Length(60).Nullable()
		table.String("Modelo").Length(60).Nullable()
		table.Integer("Anio").Nullable()
		table.String("Color").Length(40).Nullable()
		table.Decimal("CapacidadKg", 12, 2).Nullable()
		table.String("SoatNumero").Length(60).Nullable()
		table.DateTime("SoatVence").Precision(6).Nullable()
		table.DateTime("RevisionTecnicaVence").Precision(6).Nullable()
		table.DateTime("PermisoCirculacionVence").Precision(6).Nullable()
		table.String("Foto").Length(250).Nullable()
		table.Integer("ConductorId").Nullable()
		table.String("Observacion").Length(300).Nullable()
		table.Boolean("Activo")
		table.DateTime("FechaCreacion").Precision(6)
		table.Index("ConductorId").Name("IX_Vehiculos_ConductorId")
		table.Unique("Placa").Name("IX_Vehiculos_Placa")
		table.Index("TipoVehiculoId").Name("IX_Vehiculos_TipoVehiculoId")
		table.Foreign("ConductorId").References("Conductores", "Id").Name("FK_Vehiculos_Conductores_ConductorId").NullOnDelete().RestrictOnUpdate()
		table.Foreign("TipoVehiculoId").References("TiposVehiculo", "Id").Name("FK_Vehiculos_TiposVehiculo_TipoVehiculoId").RestrictOnDelete().RestrictOnUpdate()
	})
}
