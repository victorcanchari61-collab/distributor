package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createAdelantosEmpleadoTable(ctx context.Context) error {
	return schema.Create(ctx, "AdelantosEmpleado", func(table *schema.Blueprint) {
		table.Integer("Id").AutoIncrement()
		table.Integer("EmpleadoId")
		table.DateTime("Fecha").Precision(6)
		table.Decimal("Monto", 18, 2)
		table.DateTime("DescontarDesde").Precision(6)
		table.Decimal("CuotaSemanal", 18, 2).Nullable()
		table.Decimal("MontoDescontado", 18, 2)
		table.String("Estado").Length(20)
		table.Integer("CuentaFinancieraId")
		table.Integer("MovimientoCuentaId").Nullable()
		table.String("Observacion").Length(250).Nullable()
		table.Integer("UsuarioId").Nullable()
		table.DateTime("FechaCreacion").Precision(6)
		table.Index("CuentaFinancieraId").Name("IX_AdelantosEmpleado_CuentaFinancieraId")
		table.Index("EmpleadoId", "Estado").Name("IX_AdelantosEmpleado_EmpleadoId_Estado")
		table.Index("MovimientoCuentaId").Name("IX_AdelantosEmpleado_MovimientoCuentaId")
		table.Index("UsuarioId").Name("IX_AdelantosEmpleado_UsuarioId")
		table.Foreign("CuentaFinancieraId").References("CuentasFinancieras", "Id").Name("FK_AdelantosEmpleado_CuentasFinancieras_CuentaFinancieraId").RestrictOnDelete().RestrictOnUpdate()
		table.Foreign("EmpleadoId").References("Empleados", "Id").Name("FK_AdelantosEmpleado_Empleados_EmpleadoId").RestrictOnDelete().RestrictOnUpdate()
		table.Foreign("MovimientoCuentaId").References("MovimientosCuenta", "Id").Name("FK_AdelantosEmpleado_MovimientosCuenta_MovimientoCuentaId").RestrictOnDelete().RestrictOnUpdate()
		table.Foreign("UsuarioId").References("Usuarios", "Id").Name("FK_AdelantosEmpleado_Usuarios_UsuarioId").NullOnDelete().RestrictOnUpdate()
	})
}
