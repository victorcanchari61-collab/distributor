package servicios

// Comunicación de baja de una factura: la anula ante SUNAT y, si la acepta, anula también su venta.

import (
	"context"
	"strconv"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/sunat"
	"app/support/errores"
	"app/support/net"
	"app/support/zona"
	"app/tiemporeal"
)

// SUNAT solo admite dar de baja una factura dentro de los 7 días de emitida.
const cpeDiasParaBaja = 7

func DarDeBajaComprobante(ctx context.Context, id int64, d DarDeBajaDatos) (ComprobanteRespuesta, error) {
	c, err := cpeObtener(ctx, id)
	if err != nil {
		return ComprobanteRespuesta{}, err
	}
	if c.Tipo != CpeFactura {
		return ComprobanteRespuesta{}, errores.Invalido("Solo las facturas se dan de baja; una boleta se corrige con una nota de crédito")
	}
	if c.Estado != CpeAceptado {
		return ComprobanteRespuesta{}, errores.Invalido("Solo se puede dar de baja una factura que SUNAT ya aceptó")
	}
	if c.BajaEstado != nil && *c.BajaEstado == BajaPendiente {
		return ComprobanteRespuesta{}, errores.Conflicto("La baja ya se envió y SUNAT todavía la procesa: consúltala")
	}
	if c.BajaEstado != nil && *c.BajaEstado == BajaAceptada {
		return ComprobanteRespuesta{}, errores.Conflicto("Esta factura ya se dio de baja")
	}
	motivo := ""
	if d.Motivo != nil {
		motivo = strings.TrimSpace(*d.Motivo)
	}
	if largoUtf16(motivo) < 3 {
		return ComprobanteRespuesta{}, errores.Invalido("Escribe el motivo de la baja")
	}
	if largoUtf16(motivo) > 100 {
		return ComprobanteRespuesta{}, errores.Invalido("El motivo de la baja admite hasta 100 caracteres")
	}
	hoy := zona.Hoy()
	emision := soloFecha(c.FechaEmision.Time)
	if hoy.Sub(emision).Hours()/24 > cpeDiasParaBaja {
		return ComprobanteRespuesta{}, errores.Invalido(
			"SUNAT solo admite la baja dentro de los %d días de emitida la factura: usa una nota de crédito", cpeDiasParaBaja)
	}
	conNota, err := db.SelectOne[int](ctx, "select count(*) from ComprobantesElectronicos where AfectadoId = ? and Tipo = ? and Estado = ?",
		c.ID, CpeNotaCredito, CpeAceptado)
	if err != nil {
		return ComprobanteRespuesta{}, err
	}
	if conNota > 0 {
		return ComprobanteRespuesta{}, errores.Invalido("La factura ya tiene una nota de crédito: no se puede dar de baja")
	}
	emisora, err := cpeEmisora(ctx)
	if err != nil {
		return ComprobanteRespuesta{}, err
	}
	correlativo, err := db.SelectOne[int64](ctx, "select coalesce(max(BajaCorrelativo), 0) + 1 from ComprobantesElectronicos where BajaFecha = ?", hoy)
	if err != nil {
		return ComprobanteRespuesta{}, err
	}

	// Una vez mandada a SUNAT hay que guardar lo que respondió aunque quien pidió ya se haya ido.
	ctx = context.WithoutCancel(ctx)
	baja := sunat.Baja{
		Empresa:     emisora.empresa,
		Correlativo: strconv.FormatInt(correlativo, 10),
		// La fecha de generación es la de emisión de la factura que se anula; la de comunicación, hoy.
		FechaGeneracion:   emision.Format("2006-01-02"),
		FechaComunicacion: hoy.Format("2006-01-02"),
		Detalles: []sunat.DetalleBaja{{TipoDoc: c.Tipo, Serie: c.Serie, Correlativo: strconv.FormatInt(c.Numero, 10),
			Motivo: motivo}},
	}
	r, err := sunat.EnviarBaja(ctx, emisora.credenciales(c.Entorno), baja, emisora.certificado)
	if err != nil {
		// No se pudo ni armar la baja (datos o certificado): SUNAT no la recibió y queda como rechazada.
		r = sunat.RespuestaBaja{Mensaje: err.Error()}
	}
	fecha := net.Fecha{Time: hoy}
	c.BajaMotivo, c.BajaFecha, c.BajaCorrelativo = &motivo, &fecha, &correlativo
	return cpeAplicarBaja(ctx, c, r)
}

func ConsultarBajaComprobante(ctx context.Context, id int64) (ComprobanteRespuesta, error) {
	c, err := cpeObtener(ctx, id)
	if err != nil {
		return ComprobanteRespuesta{}, err
	}
	if c.BajaEstado == nil || *c.BajaEstado != BajaPendiente || c.BajaTicket == nil || *c.BajaTicket == "" {
		return ComprobanteRespuesta{}, errores.Invalido("Esta factura no tiene una baja pendiente de consultar")
	}
	emisora, err := cpeEmisora(ctx)
	if err != nil {
		return ComprobanteRespuesta{}, err
	}
	ctx = context.WithoutCancel(ctx)
	r := sunat.ConsultarTicket(ctx, emisora.credenciales(c.Entorno), *c.BajaTicket)
	return cpeAplicarBaja(ctx, c, r)
}

// cpeAplicarBaja guarda lo que SUNAT respondió. Aceptada: el comprobante queda dado de baja y su venta se anula.
// Pendiente: queda el ticket para consultar. Rechazada: el comprobante sigue vigente.
func cpeAplicarBaja(ctx context.Context, c models.ComprobanteElectronico, r sunat.RespuestaBaja) (ComprobanteRespuesta, error) {
	c.BajaMensaje = textoONulo(cpeCorto(r.Mensaje, 500))
	if r.Ticket != "" {
		ticket := r.Ticket
		c.BajaTicket = &ticket
	}
	estado := BajaRechazada
	switch {
	case r.Aceptada:
		estado = BajaAceptada
		c.Estado = CpeBaja
		if len(r.CdrZip) > 0 {
			c.CdrZip = r.CdrZip
		}
	case r.Pendiente:
		estado = BajaPendiente
	}
	c.BajaEstado = &estado
	if err := model.Save(ctx, &c); err != nil {
		return ComprobanteRespuesta{}, err
	}
	tiemporeal.Avisar("comprobantes", "baja", struct {
		ID         int64   `json:"id"`
		Estado     string  `json:"estado"`
		BajaEstado *string `json:"bajaEstado"`
	}{c.ID, c.Estado, c.BajaEstado})

	if r.Aceptada && c.NotaVentaId != nil {
		cpeAnularVenta(ctx, *c.NotaVentaId)
	}
	return cpeRespuesta(ctx, c.ID, cpeMemoria{})
}
