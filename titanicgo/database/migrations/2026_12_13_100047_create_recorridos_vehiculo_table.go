package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createRecorridosVehiculoTable(ctx context.Context) error {
	return schema.Create(ctx, "RecorridosVehiculo", func(table *schema.Blueprint) {
		table.Integer("Id").AutoIncrement()
		table.Integer("VehiculoId")
		table.String("Dia").Length(12)
		table.Integer("RutaId")
		table.Index("RutaId").Name("IX_RecorridosVehiculo_RutaId")
		table.Unique("VehiculoId", "Dia", "RutaId").Name("IX_RecorridosVehiculo_VehiculoId_Dia_RutaId")
		table.Foreign("RutaId").References("Rutas", "Id").Name("FK_RecorridosVehiculo_Rutas_RutaId").RestrictOnDelete().RestrictOnUpdate()
		table.Foreign("VehiculoId").References("Vehiculos", "Id").Name("FK_RecorridosVehiculo_Vehiculos_VehiculoId").CascadeOnDelete().RestrictOnUpdate()
	})
}
