package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createCierresCajaTable(ctx context.Context) error {
	return schema.Create(ctx, "CierresCaja", func(table *schema.Blueprint) {
		table.Integer("Id").AutoIncrement()
		table.Integer("CuentaFinancieraId")
		table.Integer("UsuarioId")
		table.DateTime("Fecha").Precision(6)
		table.Decimal("SaldoSistema", 18, 4)
		table.Decimal("Billetes", 18, 4)
		table.Decimal("Monedas", 18, 4)
		table.Integer("CuentaDestinoId")
		table.Integer("MovimientoSalidaId").Nullable()
		table.Integer("MovimientoEntradaId").Nullable()
		table.String("Observacion").Length(250).Nullable()
		table.Boolean("Anulado").Default(false)
		table.Integer("MovimientoAjusteId").Nullable()
		table.Index("CuentaDestinoId").Name("IX_CierresCaja_CuentaDestinoId")
		table.Index("CuentaFinancieraId", "Fecha").Name("IX_CierresCaja_CuentaFinancieraId_Fecha")
		table.Index("MovimientoAjusteId").Name("IX_CierresCaja_MovimientoAjusteId")
		table.Index("MovimientoEntradaId").Name("IX_CierresCaja_MovimientoEntradaId")
		table.Index("MovimientoSalidaId").Name("IX_CierresCaja_MovimientoSalidaId")
		table.Index("UsuarioId").Name("IX_CierresCaja_UsuarioId")
		table.Foreign("CuentaDestinoId").References("CuentasFinancieras", "Id").Name("FK_CierresCaja_CuentasFinancieras_CuentaDestinoId").RestrictOnDelete().RestrictOnUpdate()
		table.Foreign("CuentaFinancieraId").References("CuentasFinancieras", "Id").Name("FK_CierresCaja_CuentasFinancieras_CuentaFinancieraId").RestrictOnDelete().RestrictOnUpdate()
		table.Foreign("MovimientoAjusteId").References("MovimientosCuenta", "Id").Name("FK_CierresCaja_MovimientosCuenta_MovimientoAjusteId").RestrictOnDelete().RestrictOnUpdate()
		table.Foreign("MovimientoEntradaId").References("MovimientosCuenta", "Id").Name("FK_CierresCaja_MovimientosCuenta_MovimientoEntradaId").RestrictOnDelete().RestrictOnUpdate()
		table.Foreign("MovimientoSalidaId").References("MovimientosCuenta", "Id").Name("FK_CierresCaja_MovimientosCuenta_MovimientoSalidaId").RestrictOnDelete().RestrictOnUpdate()
		table.Foreign("UsuarioId").References("Usuarios", "Id").Name("FK_CierresCaja_Usuarios_UsuarioId").RestrictOnDelete().RestrictOnUpdate()
	})
}
