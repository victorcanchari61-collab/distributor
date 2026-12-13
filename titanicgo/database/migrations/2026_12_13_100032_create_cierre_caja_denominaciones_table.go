package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createCierreCajaDenominacionesTable(ctx context.Context) error {
	return schema.Create(ctx, "CierreCajaDenominaciones", func(table *schema.Blueprint) {
		table.Integer("Id").AutoIncrement()
		table.Integer("CierreCajaId")
		table.Decimal("Valor", 10, 2)
		table.Integer("Cantidad")
		table.Index("CierreCajaId").Name("IX_CierreCajaDenominaciones_CierreCajaId")
		table.Foreign("CierreCajaId").References("CierresCaja", "Id").Name("FK_CierreCajaDenominaciones_CierresCaja_CierreCajaId").CascadeOnDelete().RestrictOnUpdate()
	})
}
