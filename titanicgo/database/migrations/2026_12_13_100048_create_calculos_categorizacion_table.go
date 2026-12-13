package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createCalculosCategorizacionTable(ctx context.Context) error {
	return schema.Create(ctx, "CalculosCategorizacion", func(table *schema.Blueprint) {
		table.Integer("Id").AutoIncrement()
		table.String("Ciclo").Length(20)
		table.DateTime("EvaluadoDesde").Precision(6)
		table.DateTime("EvaluadoHasta").Precision(6)
		table.DateTime("VigenteDesde").Precision(6)
		table.DateTime("VigenteHasta").Precision(6)
		table.DateTime("CalculadoEn").Precision(6)
		table.Boolean("Automatico")
		table.Integer("UsuarioId").Nullable()
		table.Integer("Clientes")
		table.Index("UsuarioId").Name("IX_CalculosCategorizacion_UsuarioId")
		table.Index("VigenteDesde", "CalculadoEn").Name("IX_CalculosCategorizacion_VigenteDesde_CalculadoEn")
		table.Foreign("UsuarioId").References("Usuarios", "Id").Name("FK_CalculosCategorizacion_Usuarios_UsuarioId").NullOnDelete()
	})
}
