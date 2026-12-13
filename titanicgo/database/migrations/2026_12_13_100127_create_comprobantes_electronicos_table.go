package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

func createComprobantesElectronicosTable(ctx context.Context) error {
	err := schema.Create(ctx, "ComprobantesElectronicos", func(table *schema.Blueprint) {
		table.Integer("Id").AutoIncrement()
		table.String("Tipo").Length(2)
		table.String("Serie").Length(4)
		table.Integer("Numero")
		table.Integer("NotaVentaId").Nullable()
		table.Integer("AfectadoId").Nullable()
		table.DateTime("FechaEmision").Precision(6)
		table.Integer("ClienteId").Nullable()
		table.String("ClienteTipoDoc").Length(1)
		table.String("ClienteDocumento").Length(20)
		table.String("ClienteNombre").Length(250)
		table.String("ClienteDireccion").Length(250).Nullable()
		table.String("Moneda").Length(3)
		table.Decimal("OpGravada", 18, 2)
		table.Decimal("OpExonerada", 18, 2)
		table.Decimal("Igv", 18, 2)
		table.Decimal("Total", 18, 2)
		table.String("CodMotivo").Length(2).Nullable()
		table.String("DesMotivo").Length(250).Nullable()
		table.LongText("DetalleJson")
		table.String("Estado").Length(12)
		table.String("CodigoSunat").Length(10).Nullable()
		table.String("MensajeSunat").Length(500).Nullable()
		table.String("NotasSunat").Length(1000).Nullable()
		table.String("NombreArchivo").Length(60)
		table.String("Hash").Length(100)
		table.String("QrInfo").Length(250)
		table.LongText("XmlFirmado")
		table.Binary("CdrZip").Nullable()
		table.String("Entorno").Length(12)
		table.Integer("UsuarioId").Nullable()
		table.DateTime("FechaCreacion").Precision(6)
		table.DateTime("EnviadoEn").Precision(6).Nullable()
		table.String("TokenPublico").Length(32).Default("")
		table.DateTime("WhatsAppEnviadoEn").Precision(6).Nullable()
		table.String("WhatsAppError").Length(300).Nullable()
		table.String("WhatsAppEstado").Length(12).Nullable()
		table.String("WhatsAppTelefono").Length(20).Nullable()
		table.Integer("BajaCorrelativo").Nullable()
		table.LongText("BajaEstado").Nullable()
		table.DateTime("BajaFecha").Precision(6).Nullable()
		table.LongText("BajaMensaje").Nullable()
		table.LongText("BajaMotivo").Nullable()
		table.LongText("BajaTicket").Nullable()
		table.Index("AfectadoId").Name("IX_ComprobantesElectronicos_AfectadoId")
		table.Index("Estado", "FechaEmision").Name("IX_ComprobantesElectronicos_Estado_FechaEmision")
		table.Index("NotaVentaId").Name("IX_ComprobantesElectronicos_NotaVentaId")
		table.Unique("Serie", "Numero").Name("IX_ComprobantesElectronicos_Serie_Numero")
		table.Unique("TokenPublico").Name("IX_ComprobantesElectronicos_TokenPublico")
		table.Index("UsuarioId").Name("IX_ComprobantesElectronicos_UsuarioId")
		table.Foreign("AfectadoId").References("ComprobantesElectronicos", "Id").Name("FK_ComprobantesElectronicos_ComprobantesElectronicos_AfectadoId").RestrictOnDelete()
		table.Foreign("NotaVentaId").References("NotasVenta", "Id").Name("FK_ComprobantesElectronicos_NotasVenta_NotaVentaId").RestrictOnDelete()
		table.Foreign("UsuarioId").References("Usuarios", "Id").Name("FK_ComprobantesElectronicos_Usuarios_UsuarioId").NullOnDelete()
	})
	if err != nil {
		return err
	}

	// El builder solo crea blob (64 KB); el CDR necesita longblob.
	if _, err := db.Exec(ctx, "alter table `ComprobantesElectronicos` modify `CdrZip` longblob null"); err != nil {
		return err
	}

	return nil
}
