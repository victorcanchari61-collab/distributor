package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createCuentasFinancierasTable(ctx context.Context) error {
	return schema.Create(ctx, "CuentasFinancieras", func(table *schema.Blueprint) {
		table.Integer("Id").AutoIncrement()
		table.String("Nombre").Length(100)
		table.String("Naturaleza").Length(20)
		table.String("NumeroCuenta").Length(30).Nullable()
		table.String("Cci").Length(30).Nullable()
		table.String("Titular").Length(120).Nullable()
		table.Decimal("SaldoActual", 18, 4)
		table.Boolean("Activo")
		table.DateTime("FechaCreacion").Precision(6)
		table.Integer("UsuarioResponsableId").Nullable()
		table.Integer("BancoId").Nullable()
		table.Index("BancoId").Name("IX_CuentasFinancieras_BancoId")
		table.Unique("Nombre").Name("IX_CuentasFinancieras_Nombre")
		table.Index("UsuarioResponsableId").Name("IX_CuentasFinancieras_UsuarioResponsableId")
		table.Foreign("BancoId").References("Bancos", "Id").Name("FK_CuentasFinancieras_Bancos_BancoId").RestrictOnDelete().RestrictOnUpdate()
		table.Foreign("UsuarioResponsableId").References("Usuarios", "Id").Name("FK_CuentasFinancieras_Usuarios_UsuarioResponsableId").RestrictOnDelete().RestrictOnUpdate()
	})
}
