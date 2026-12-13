package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createEmpresasTable(ctx context.Context) error {
	return schema.Create(ctx, "Empresas", func(table *schema.Blueprint) {
		table.Integer("Id").AutoIncrement()
		table.String("RazonSocial").Length(200)
		table.String("NombreComercial").Length(150)
		table.String("Ruc").Length(11)
		table.String("Direccion").Length(250).Nullable()
		table.String("Telefono").Length(20).Nullable()
		table.String("Email").Length(100).Nullable()
		table.Boolean("Activa")
		table.DateTime("FechaCreacion").Precision(6)
		table.Boolean("ActivaUnica").Nullable().StoredAs("(case when (`Activa` = 1) then 1 end)")
		table.String("Departamento").Length(60).Nullable()
		table.String("Distrito").Length(60).Nullable()
		table.String("Provincia").Length(60).Nullable()
		table.String("RepresentanteLegal").Length(150).Nullable()
		table.String("SitioWeb").Length(150).Nullable()
		table.Boolean("Habilitada").Default(true)
		table.String("CertificadoTitular").Length(250).Nullable()
		table.DateTime("CertificadoVenceEl").Precision(6).Nullable()
		table.String("ClaveSol").Length(80).Nullable()
		table.Boolean("ModoPrueba").Default(true)
		table.String("Ubigeo").Length(6).Nullable()
		table.String("UsuarioSol").Length(30).Nullable()
		table.LongText("CertificadoPem").Nullable()
		table.Boolean("WhatsAppAutomatico").Default(false)
		table.String("WhatsAppPlantilla").Length(1000).Nullable()
		table.Unique("ActivaUnica").Name("IX_Empresas_ActivaUnica")
		table.Unique("Ruc").Name("IX_Empresas_Ruc")
	})
}
