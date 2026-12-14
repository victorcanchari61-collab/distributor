package servicios

// Comprobantes electrónicos: factura, boleta y notas de crédito y débito (ComprobanteElectronicoService de .NET).
// Se emiten desde una nota de venta (o sobre otro comprobante), se firman y se mandan a SUNAT con el paquete
// sunat, sin API intermedia. Lo que SUNAT responde queda en el comprobante; sin respuesta queda en ERROR y se
// reenvía con el mismo XML.

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"log/slog"
	"os"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf16"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/sunat"
	"app/support/errores"
	"app/support/net"
	"app/support/zona"
	"app/tiemporeal"
)

const (
	CpeGenerado = "GENERADO"
	CpeError    = "ERROR"
	CpeBaja     = "BAJA"

	BajaPendiente = "PENDIENTE"
	BajaAceptada  = "ACEPTADA"
	BajaRechazada = "RECHAZADA"

	// Desde este monto una boleta necesita el documento del cliente (regla de SUNAT).
	cpeMontoBoletaConDocumento = 700
)

var (
	cpeMotivosCredito = []string{"01", "02", "03", "04", "05", "06", "07", "08", "09", "10", "11", "12", "13"}
	cpeMotivosDebito  = []string{"01", "02", "03"}
	cpeTasaMasIgv     = net.D("1.18")
)

// CpeTipos son los tipos que se emiten, en el orden de .NET (TipoCpe.Todos).
var CpeTipos = []string{CpeFactura, CpeBoleta, CpeNotaCredito, CpeNotaDebito}

func cpeTipoValido(tipo string) bool {
	return tipo == CpeFactura || tipo == CpeBoleta || tipo == CpeNotaCredito || tipo == CpeNotaDebito
}

func cpeEsNota(tipo string) bool { return tipo == CpeNotaCredito || tipo == CpeNotaDebito }

func CpeNombre(tipo string) string {
	switch tipo {
	case CpeFactura:
		return "Factura electrónica"
	case CpeBoleta:
		return "Boleta de venta electrónica"
	case CpeNotaCredito:
		return "Nota de crédito electrónica"
	case CpeNotaDebito:
		return "Nota de débito electrónica"
	}
	return tipo
}

// CpeSubmodulo es el submódulo de permisos de cada tipo (los mismos ids del menú).
func CpeSubmodulo(tipo string) string {
	switch tipo {
	case CpeFactura:
		return "fact.facturas"
	case CpeBoleta:
		return "fact.boletas"
	case CpeNotaCredito:
		return "fact.notascredito"
	case CpeNotaDebito:
		return "fact.notasdebito"
	}
	return ""
}

// cpeParaSunat es la palabra con la que el paquete sunat (como antes api-factu) llama a cada tipo.
func cpeParaSunat(tipo string) string {
	switch tipo {
	case CpeFactura:
		return "factura"
	case CpeBoleta:
		return "boleta"
	case CpeNotaCredito:
		return "credito"
	case CpeNotaDebito:
		return "debito"
	}
	return tipo
}

// ------------------------------------------------------------------ Contrato

type EmitirComprobanteDatos struct {
	NotaVentaID int64  `json:"notaVentaId"`
	Tipo        string `json:"tipo"`
}

type EmitirDirectoDatos struct {
	NotaVentaDatos
	Tipo string `json:"tipo"`
}

type LineaNotaDatos struct {
	Descripcion string      `json:"descripcion"`
	Cantidad    net.Decimal `json:"cantidad"`
	Precio      net.Decimal `json:"precio"`
	AfectoIgv   *bool       `json:"afectoIgv"`
}

type EmitirNotaDatos struct {
	Tipo      string           `json:"tipo"`
	CodMotivo string           `json:"codMotivo"`
	DesMotivo string           `json:"desMotivo"`
	Lineas    []LineaNotaDatos `json:"lineas"`
}

type DarDeBajaDatos struct {
	Motivo *string `json:"motivo"`
}

type LineaComprobante struct {
	Descripcion string      `json:"descripcion"`
	Cantidad    net.Decimal `json:"cantidad"`
	Precio      net.Decimal `json:"precio"`
	AfectoIgv   bool        `json:"afectoIgv"`
}

type NotaDeComprobante struct {
	ID             int64       `json:"id"`
	Tipo           string      `json:"tipo"`
	NumeroCompleto string      `json:"numeroCompleto"`
	Estado         string      `json:"estado"`
	Total          net.Decimal `json:"total"`
}

type ComprobanteRespuesta struct {
	ID                int64               `json:"id"`
	Tipo              string              `json:"tipo"`
	TipoNombre        string              `json:"tipoNombre"`
	Serie             string              `json:"serie"`
	Numero            int64               `json:"numero"`
	NumeroCompleto    string              `json:"numeroCompleto"`
	NotaVentaID       *int64              `json:"notaVentaId"`
	NotaVentaNumero   *string             `json:"notaVentaNumero"`
	VentaDirecta      bool                `json:"ventaDirecta"`
	AfectadoID        *int64              `json:"afectadoId"`
	AfectadoNumero    *string             `json:"afectadoNumero"`
	FechaEmision      net.Fecha           `json:"fechaEmision"`
	ClienteTipoDoc    string              `json:"clienteTipoDoc"`
	ClienteDocumento  string              `json:"clienteDocumento"`
	ClienteNombre     string              `json:"clienteNombre"`
	ClienteDireccion  *string             `json:"clienteDireccion"`
	ClienteID         *int64              `json:"clienteId"`
	ClienteTelefono   *string             `json:"clienteTelefono"`
	Moneda            string              `json:"moneda"`
	OpGravada         net.Decimal         `json:"opGravada"`
	OpExonerada       net.Decimal         `json:"opExonerada"`
	Igv               net.Decimal         `json:"igv"`
	Total             net.Decimal         `json:"total"`
	CodMotivo         *string             `json:"codMotivo"`
	DesMotivo         *string             `json:"desMotivo"`
	Estado            string              `json:"estado"`
	CodigoSunat       *string             `json:"codigoSunat"`
	MensajeSunat      *string             `json:"mensajeSunat"`
	NotasSunat        *string             `json:"notasSunat"`
	NombreArchivo     string              `json:"nombreArchivo"`
	Hash              string              `json:"hash"`
	QrInfo            string              `json:"qrInfo"`
	TieneCdr          bool                `json:"tieneCdr"`
	Entorno           string              `json:"entorno"`
	Usuario           *string             `json:"usuario"`
	FechaCreacion     net.Fecha           `json:"fechaCreacion"`
	EnviadoEn         *net.Fecha          `json:"enviadoEn"`
	BajaEstado        *string             `json:"bajaEstado"`
	BajaMotivo        *string             `json:"bajaMotivo"`
	BajaFecha         *net.Fecha          `json:"bajaFecha"`
	BajaMensaje       *string             `json:"bajaMensaje"`
	WhatsAppEstado    *string             `json:"whatsAppEstado"`
	WhatsAppTelefono  *string             `json:"whatsAppTelefono"`
	WhatsAppEnviadoEn *net.Fecha          `json:"whatsAppEnviadoEn"`
	WhatsAppError     *string             `json:"whatsAppError"`
	Lineas            []LineaComprobante  `json:"lineas"`
	Notas             []NotaDeComprobante `json:"notas"`
}

// ------------------------------------------------------------------ Consultas

type ComprobanteFiltro struct {
	Tipos       []string
	Estado      string
	Desde       *time.Time
	Hasta       *time.Time
	NotaVentaID *int64
	AfectadoID  *int64
}

func Comprobantes(ctx context.Context, f ComprobanteFiltro) ([]ComprobanteRespuesta, error) {
	where := []string{"c.Tipo in (?)"}
	args := []any{db.In(f.Tipos)}
	if e := strings.TrimSpace(f.Estado); e != "" {
		where, args = append(where, "c.Estado = ?"), append(args, strings.ToUpper(e))
	}
	if f.Desde != nil {
		where, args = append(where, "c.FechaEmision >= ?"), append(args, soloFecha(*f.Desde))
	}
	if f.Hasta != nil {
		where, args = append(where, "c.FechaEmision <= ?"), append(args, soloFecha(*f.Hasta))
	}
	if f.NotaVentaID != nil {
		where, args = append(where, "c.NotaVentaId = ?"), append(args, *f.NotaVentaID)
	}
	if f.AfectadoID != nil {
		where, args = append(where, "c.AfectadoId = ?"), append(args, *f.AfectadoID)
	}
	filas, err := db.Select[cpeFila](ctx, cpeConsulta+" where "+strings.Join(where, " and ")+" order by c.Id desc limit 500", args...)
	if err != nil {
		return nil, err
	}
	lista := make([]ComprobanteRespuesta, len(filas))
	for i, fila := range filas {
		lista[i] = fila.respuesta()
	}
	if err := cpeAgregarNotas(ctx, lista); err != nil {
		return nil, err
	}
	return lista, cpeAgregarTelefonos(ctx, lista)
}

// Comprobante es el comprobante con sus notas y el teléfono del cliente.
func Comprobante(ctx context.Context, id int64) (ComprobanteRespuesta, error) {
	return cpeConExtras(ctx, id, cpeMemoria{})
}

// ComprobanteTipo es el tipo del comprobante: con él se decide qué permiso pedir.
func ComprobanteTipo(ctx context.Context, id int64) (string, error) {
	tipos, err := db.Select[string](ctx, "select Tipo from ComprobantesElectronicos where Id = ?", id)
	if err != nil {
		return "", err
	}
	if len(tipos) == 0 {
		return "", errores.NoEncontrado("No existe el comprobante %d", id)
	}
	return tipos[0], nil
}

// ComprobantePorToken es el id del comprobante aceptado con ese token público, o 0 si no hay.
func ComprobantePorToken(ctx context.Context, token string) (int64, error) {
	ids, err := db.Select[int64](ctx, "select Id from ComprobantesElectronicos where TokenPublico = ? and Estado = ? limit 1", token, CpeAceptado)
	if err != nil || len(ids) == 0 {
		return 0, err
	}
	return ids[0], nil
}

func ComprobanteXml(ctx context.Context, id int64) ([]byte, string, error) {
	c, err := cpeObtener(ctx, id)
	if err != nil {
		return nil, "", err
	}
	return []byte(c.XmlFirmado), c.NombreArchivo + ".xml", nil
}

func ComprobanteCdr(ctx context.Context, id int64) ([]byte, string, error) {
	c, err := cpeObtener(ctx, id)
	if err != nil {
		return nil, "", err
	}
	if len(c.CdrZip) == 0 {
		return nil, "", errores.NoEncontrado("Este comprobante todavía no tiene CDR: SUNAT no ha respondido")
	}
	return c.CdrZip, "R-" + c.NombreArchivo + ".zip", nil
}

// ------------------------------------------------------------ Factura y boleta

// EmitirDirecto registra la venta, descuenta el stock y emite el comprobante en un paso. La venta no sale en
// Notas de venta: el documento es el comprobante.
func EmitirDirecto(ctx context.Context, d EmitirDirectoDatos) (ComprobanteRespuesta, error) {
	if d.Tipo != CpeFactura && d.Tipo != CpeBoleta {
		return ComprobanteRespuesta{}, errores.Invalido("El tipo debe ser 01 (factura) o 03 (boleta)")
	}
	if len(d.Recojos) > 0 {
		return ComprobanteRespuesta{}, errores.Invalido("Una factura o boleta no admite recojos: el comprobante no tendría de dónde restarlos")
	}
	venta, err := CrearNotaVenta(ctx, d.NotaVentaDatos, true)
	if err != nil {
		return ComprobanteRespuesta{}, err
	}
	r, mem, err := cpeEmitir(ctx, EmitirComprobanteDatos{NotaVentaID: venta.ID, Tipo: d.Tipo})
	if err != nil {
		// Sin comprobante la venta no tiene dónde verse: se anula y el stock vuelve, en vez de dejarla escondida.
		emitido, errConsulta := db.SelectOne[int](ctx, "select count(*) from ComprobantesElectronicos where NotaVentaId = ? and Tipo in (?, ?)",
			venta.ID, CpeFactura, CpeBoleta)
		if errConsulta != nil {
			return ComprobanteRespuesta{}, errConsulta
		}
		if emitido == 0 {
			if errAnular := AnularNotaVenta(ctx, venta.ID); errAnular != nil {
				return ComprobanteRespuesta{}, errAnular
			}
		}
		return ComprobanteRespuesta{}, err
	}
	return cpeConWhatsApp(ctx, r, mem)
}

func EmitirComprobante(ctx context.Context, d EmitirComprobanteDatos) (ComprobanteRespuesta, error) {
	r, mem, err := cpeEmitir(ctx, d)
	if err != nil {
		return ComprobanteRespuesta{}, err
	}
	return cpeConWhatsApp(ctx, r, mem)
}

func cpeEmitir(ctx context.Context, d EmitirComprobanteDatos) (ComprobanteRespuesta, cpeMemoria, error) {
	if d.Tipo != CpeFactura && d.Tipo != CpeBoleta {
		return ComprobanteRespuesta{}, cpeMemoria{}, errores.Invalido("El tipo debe ser 01 (factura) o 03 (boleta)")
	}
	venta, err := VentaCargarNota(ctx, d.NotaVentaID)
	if err != nil {
		return ComprobanteRespuesta{}, cpeMemoria{}, err
	}
	if venta.Nota.Estado == models.NotaVentaAnulada {
		return ComprobanteRespuesta{}, cpeMemoria{}, errores.Invalido("La nota de venta está anulada: no se puede facturar")
	}
	// Una venta se factura una sola vez. Si el comprobante anterior fue rechazado, se puede emitir otro.
	previos, err := db.Select[string](ctx, `select concat(Serie, '-', Numero) from ComprobantesElectronicos
		where NotaVentaId = ? and Estado <> ? and Tipo in (?, ?) order by Id limit 1`, venta.Nota.ID, CpeRechazado, CpeFactura, CpeBoleta)
	if err != nil {
		return ComprobanteRespuesta{}, cpeMemoria{}, err
	}
	if len(previos) > 0 {
		return ComprobanteRespuesta{}, cpeMemoria{}, errores.Conflicto("Esta venta ya tiene el comprobante %s", previos[0])
	}
	// Un recojo se descuenta de la venta pero no es una línea de ella: el comprobante no tendría de dónde restarlo.
	for _, r := range venta.Recojos {
		if r.Estado != models.RecojoAnulado {
			return ComprobanteRespuesta{}, cpeMemoria{}, errores.Invalido("Esta venta tiene recojos descontados y todavía no se puede facturar")
		}
	}

	lineas, err := cpeLineasDeVenta(ctx, venta)
	if err != nil {
		return ComprobanteRespuesta{}, cpeMemoria{}, err
	}
	if len(lineas) == 0 {
		return ComprobanteRespuesta{}, cpeMemoria{}, errores.Invalido("La venta no tiene líneas para facturar")
	}
	totales := cpeCalcularTotales(lineas)
	clientes, err := db.Select[models.Cliente](ctx, "select * from Clientes where Id = ?", venta.Nota.ClienteId)
	if err != nil {
		return ComprobanteRespuesta{}, cpeMemoria{}, err
	}
	if len(clientes) == 0 {
		return ComprobanteRespuesta{}, cpeMemoria{}, errores.NoEncontrado("No existe el cliente %d", venta.Nota.ClienteId)
	}
	cliente, err := cpeClienteDe(clientes[0], d.Tipo, totales.total)
	if err != nil {
		return ComprobanteRespuesta{}, cpeMemoria{}, err
	}
	emisora, err := cpeEmisora(ctx)
	if err != nil {
		return ComprobanteRespuesta{}, cpeMemoria{}, err
	}
	hoy := zona.Hoy()
	credito := venta.Nota.FormaPago == models.PagoCredito
	ventaID, clienteID := venta.Nota.ID, venta.Nota.ClienteId

	c := models.ComprobanteElectronico{
		Tipo: d.Tipo, NotaVentaId: &ventaID, ClienteId: &clienteID, FechaEmision: net.Fecha{Time: hoy},
		ClienteTipoDoc: cliente.tipoDoc, ClienteDocumento: cliente.documento, ClienteNombre: cliente.nombre,
		ClienteDireccion: cliente.direccion, OpGravada: totales.gravada, OpExonerada: totales.exonerada, Igv: totales.igv,
		Total: totales.total, DetalleJson: cpeDetalleJson(lineas), Entorno: emisora.entorno, UsuarioId: compraActor(ctx),
	}
	mem, err := cpeGenerarYGuardar(ctx, &c, emisora.empresaID, nil, func(numero int64) (sunat.XmlGenerado, error) {
		comprobante := sunat.Comprobante{
			Documento: cpeParaSunat(d.Tipo), Empresa: emisora.empresa, Serie: c.Serie, Numero: strconv.FormatInt(numero, 10),
			FechaEmision: hoy.Format("2006-01-02"), Moneda: "PEN", FormaPago: "contado",
			Cliente:  sunat.Cliente{NumDoc: cliente.documento, RznSocial: cliente.nombre, TipoDoc: cliente.tipoDoc},
			Detalles: cpeDetallesSunat(lineas), Totales: totales.sunat(),
		}
		if credito {
			comprobante.FormaPago = "credito"
			comprobante.CuotasCredito = []sunat.Cuota{{Fecha: hoy.AddDate(0, 0, cpeDiasCredito()).Format("2006-01-02"),
				Monto: cpeFlotante(totales.total)}}
		}
		return sunat.GenerarComprobante(comprobante, emisora.certificado)
	})
	if err != nil {
		return ComprobanteRespuesta{}, cpeMemoria{}, err
	}
	r, err := cpeEnviarYResponder(ctx, c.ID, &mem)
	return r, mem, err
}

// ----------------------------------------------------------- Crédito y débito

func EmitirNota(ctx context.Context, afectadoID int64, d EmitirNotaDatos) (ComprobanteRespuesta, error) {
	if d.Tipo != CpeNotaCredito && d.Tipo != CpeNotaDebito {
		return ComprobanteRespuesta{}, errores.Invalido("El tipo debe ser 07 (nota de crédito) o 08 (nota de débito)")
	}
	motivos := cpeMotivosDebito
	if d.Tipo == CpeNotaCredito {
		motivos = cpeMotivosCredito
	}
	if !contiene(motivos, d.CodMotivo) {
		return ComprobanteRespuesta{}, errores.Invalido("El motivo no es válido para este tipo de nota")
	}
	if strings.TrimSpace(d.DesMotivo) == "" {
		return ComprobanteRespuesta{}, errores.Invalido("Escribe el motivo de la nota")
	}
	afectado, err := cpeObtener(ctx, afectadoID)
	if err != nil {
		return ComprobanteRespuesta{}, err
	}
	if afectado.Tipo != CpeFactura && afectado.Tipo != CpeBoleta {
		return ComprobanteRespuesta{}, errores.Invalido("Solo se corrigen facturas y boletas")
	}
	if afectado.Estado != CpeAceptado {
		return ComprobanteRespuesta{}, errores.Invalido("Solo se puede corregir un comprobante que SUNAT ya aceptó")
	}

	var lineas []cpeLinea
	switch {
	case len(d.Lineas) > 0:
		for _, l := range d.Lineas {
			lineas = append(lineas, cpeLinea{descripcion: strings.TrimSpace(l.Descripcion), cantidad: l.Cantidad, precio: l.Precio,
				afectoIgv: l.AfectoIgv == nil || *l.AfectoIgv})
		}
		for _, l := range lineas {
			if l.descripcion == "" || l.cantidad.Signo() <= 0 || l.precio.Signo() <= 0 {
				return ComprobanteRespuesta{}, errores.Invalido("Cada línea necesita descripción, cantidad y precio mayores que cero")
			}
		}
	case d.Tipo == CpeNotaCredito:
		// Sin líneas se repiten las del comprobante: es la anulación o devolución total.
		lineas = cpeLineasDe(afectado.DetalleJson)
	default:
		return ComprobanteRespuesta{}, errores.Invalido("Una nota de débito necesita al menos una línea con el cargo")
	}
	totales := cpeCalcularTotales(lineas)

	// Entre todas las notas de crédito no se puede devolver más de lo que se facturó.
	if d.Tipo == CpeNotaCredito {
		ya, err := db.SelectOne[net.Decimal](ctx, `select coalesce(sum(Total), 0) from ComprobantesElectronicos
			where AfectadoId = ? and Tipo = ? and Estado <> ?`, afectado.ID, CpeNotaCredito, CpeRechazado)
		if err != nil {
			return ComprobanteRespuesta{}, err
		}
		if ya.Mas(totales.total).Cmp(afectado.Total.Mas(net.D("0.01")).Decimal) > 0 {
			return ComprobanteRespuesta{}, errores.Invalido("Las notas de crédito no pueden pasar de lo facturado (%s); ya se corrigió %s",
				afectado.Total.StringFixed(2), ya.StringFixed(2))
		}
	}

	emisora, err := cpeEmisora(ctx)
	if err != nil {
		return ComprobanteRespuesta{}, err
	}
	hoy := zona.Hoy()
	codMotivo, desMotivo := d.CodMotivo, strings.TrimSpace(d.DesMotivo)
	afectadoNumero := afectado.Serie + "-" + strconv.FormatInt(afectado.Numero, 10)
	nota := models.ComprobanteElectronico{
		Tipo: d.Tipo, AfectadoId: &afectado.ID, NotaVentaId: afectado.NotaVentaId, ClienteId: afectado.ClienteId,
		FechaEmision: net.Fecha{Time: hoy}, ClienteTipoDoc: afectado.ClienteTipoDoc, ClienteDocumento: afectado.ClienteDocumento,
		ClienteNombre: afectado.ClienteNombre, ClienteDireccion: afectado.ClienteDireccion, OpGravada: totales.gravada,
		OpExonerada: totales.exonerada, Igv: totales.igv, Total: totales.total, CodMotivo: &codMotivo, DesMotivo: &desMotivo,
		DetalleJson: cpeDetalleJson(lineas), Entorno: emisora.entorno, UsuarioId: compraActor(ctx),
	}
	aplicaA := afectado.Tipo
	mem, err := cpeGenerarYGuardar(ctx, &nota, emisora.empresaID, &aplicaA, func(numero int64) (sunat.XmlGenerado, error) {
		return sunat.GenerarNota(sunat.Nota{
			Documento: cpeParaSunat(d.Tipo), DocAfectado: cpeParaSunat(afectado.Tipo), SerieNumeroAfectado: afectadoNumero,
			CodMotivo: codMotivo, DesMotivo: desMotivo, Empresa: emisora.empresa, Serie: nota.Serie,
			Numero: strconv.FormatInt(numero, 10), FechaEmision: hoy.Format("2006-01-02"), Moneda: "PEN",
			Cliente:  sunat.Cliente{NumDoc: nota.ClienteDocumento, RznSocial: nota.ClienteNombre, TipoDoc: nota.ClienteTipoDoc},
			Detalles: cpeDetallesSunat(lineas), Totales: totales.sunat(),
		}, emisora.certificado)
	})
	if err != nil {
		return ComprobanteRespuesta{}, err
	}
	r, err := cpeEnviarYResponder(ctx, nota.ID, &mem)
	if err != nil {
		return ComprobanteRespuesta{}, err
	}
	return cpeConWhatsApp(ctx, r, mem)
}

// ------------------------------------------------------------------ Reenvío

func ReenviarComprobante(ctx context.Context, id int64) (ComprobanteRespuesta, error) {
	c, err := cpeObtener(ctx, id)
	if err != nil {
		return ComprobanteRespuesta{}, err
	}
	if c.Estado != CpeGenerado && c.Estado != CpeError {
		return ComprobanteRespuesta{}, errores.Invalido("Este comprobante ya tiene respuesta de SUNAT")
	}
	var mem cpeMemoria
	r, err := cpeEnviarYResponder(ctx, id, &mem)
	if err != nil {
		return ComprobanteRespuesta{}, err
	}
	return cpeConWhatsApp(ctx, r, mem)
}

// ------------------------------------------------------------------ WhatsApp

// EnviarComprobanteWhatsApp manda el enlace de descarga al teléfono del cliente, o al que se indique.
func EnviarComprobanteWhatsApp(ctx context.Context, id int64, telefono *string) (ComprobanteRespuesta, error) {
	c, err := cpeObtener(ctx, id)
	if err != nil {
		return ComprobanteRespuesta{}, err
	}
	if c.Estado != CpeAceptado {
		return ComprobanteRespuesta{}, errores.Invalido("Solo se envía un comprobante que SUNAT ya aceptó")
	}
	activas, err := db.SelectOne[int](ctx, "select count(*) from Empresas where Activa = 1")
	if err != nil {
		return ComprobanteRespuesta{}, err
	}
	if activas == 0 {
		return ComprobanteRespuesta{}, errores.Invalido("No hay una empresa activa")
	}
	if WhatsAppEnviarComprobante == nil {
		return ComprobanteRespuesta{}, errores.Invalido("El envío por WhatsApp todavía no está disponible")
	}
	enviado, motivo, err := WhatsAppEnviarComprobante(ctx, id, telefono)
	if err != nil {
		return ComprobanteRespuesta{}, err
	}
	if !enviado {
		return ComprobanteRespuesta{}, errores.Invalido("%s", motivo)
	}
	return Comprobante(ctx, id)
}

// cpeConWhatsApp: si SUNAT aceptó y la empresa tiene el envío automático, lo manda (una sola vez) y devuelve el
// comprobante ya con sus notas y teléfono. Un fallo del envío nunca tumba la emisión.
func cpeConWhatsApp(ctx context.Context, r ComprobanteRespuesta, mem cpeMemoria) (ComprobanteRespuesta, error) {
	if r.Estado != CpeAceptado {
		return r, nil
	}
	cpeWhatsAppAutomatico(ctx, r)
	return cpeConExtras(ctx, r.ID, mem)
}

func cpeWhatsAppAutomatico(ctx context.Context, r ComprobanteRespuesta) {
	if WhatsAppEnviarComprobante == nil || r.WhatsAppEstado != nil {
		return
	}
	automatico, err := db.Select[bool](ctx, "select WhatsAppAutomatico from Empresas where Activa = 1 order by Id limit 1")
	if err != nil || len(automatico) == 0 || !automatico[0] {
		return
	}
	if _, _, err := WhatsAppEnviarComprobante(ctx, r.ID, nil); err != nil {
		slog.ErrorContext(ctx, "Falló el envío automático por WhatsApp del comprobante", "id", r.ID, "error", err)
	}
}

// ------------------------------------------------------------------ Internos

// cpeMemoria son las fechas que .NET devolvía tal como las tenía en memoria (con "Z") dentro de la misma
// petición en que las puso, antes de volver a leerlas de la base.
type cpeMemoria struct {
	creado  *net.Fecha
	enviado *net.Fecha
}

func (m cpeMemoria) aplicar(r *ComprobanteRespuesta) {
	if m.creado != nil {
		r.FechaCreacion = *m.creado
	}
	if m.enviado != nil {
		r.EnviadoEn = m.enviado
	}
}

const cpeConsulta = `select c.Id, c.Tipo, c.Serie, c.Numero, c.NotaVentaId, c.AfectadoId, c.FechaEmision, c.ClienteId,
		c.ClienteTipoDoc, c.ClienteDocumento, c.ClienteNombre, c.ClienteDireccion, c.Moneda, c.OpGravada, c.OpExonerada,
		c.Igv, c.Total, c.CodMotivo, c.DesMotivo, c.DetalleJson, c.Estado, c.CodigoSunat, c.MensajeSunat, c.NotasSunat,
		c.NombreArchivo, c.Hash, c.QrInfo, c.Entorno, c.UsuarioId, c.FechaCreacion, c.EnviadoEn, c.TokenPublico,
		c.WhatsAppEnviadoEn, c.WhatsAppError, c.WhatsAppEstado, c.WhatsAppTelefono, c.BajaCorrelativo, c.BajaEstado,
		c.BajaFecha, c.BajaMensaje, c.BajaMotivo, c.BajaTicket,
		coalesce(length(c.CdrZip), 0) > 0 as TieneCdr, nv.Numero as NvNumero, nv.SoloComprobante as NvSolo,
		a.Serie as AfSerie, a.Numero as AfNumero, u.Nombre as UsNombre
	from ComprobantesElectronicos c
	left join NotasVenta nv on nv.Id = c.NotaVentaId
	left join ComprobantesElectronicos a on a.Id = c.AfectadoId
	left join Usuarios u on u.Id = c.UsuarioId`

type cpeFila struct {
	models.ComprobanteElectronico
	TieneCdr bool    `db:"TieneCdr"`
	NvNumero *string `db:"NvNumero"`
	NvSolo   *bool   `db:"NvSolo"`
	AfSerie  *string `db:"AfSerie"`
	AfNumero *int64  `db:"AfNumero"`
	UsNombre *string `db:"UsNombre"`
}

func (f cpeFila) respuesta() ComprobanteRespuesta {
	c := f.ComprobanteElectronico
	r := ComprobanteRespuesta{
		ID: c.ID, Tipo: c.Tipo, TipoNombre: CpeNombre(c.Tipo), Serie: c.Serie, Numero: c.Numero,
		NumeroCompleto: c.Serie + "-" + strconv.FormatInt(c.Numero, 10), NotaVentaID: c.NotaVentaId,
		VentaDirecta: f.NvSolo != nil && *f.NvSolo, AfectadoID: c.AfectadoId, FechaEmision: c.FechaEmision,
		ClienteTipoDoc: c.ClienteTipoDoc, ClienteDocumento: c.ClienteDocumento, ClienteNombre: c.ClienteNombre,
		ClienteDireccion: c.ClienteDireccion, ClienteID: c.ClienteId, Moneda: c.Moneda, OpGravada: c.OpGravada,
		OpExonerada: c.OpExonerada, Igv: c.Igv, Total: c.Total, CodMotivo: c.CodMotivo, DesMotivo: c.DesMotivo,
		Estado: c.Estado, CodigoSunat: c.CodigoSunat, MensajeSunat: c.MensajeSunat, NotasSunat: c.NotasSunat,
		NombreArchivo: c.NombreArchivo, Hash: c.Hash, QrInfo: c.QrInfo, TieneCdr: f.TieneCdr, Entorno: c.Entorno,
		Usuario: f.UsNombre, FechaCreacion: c.FechaCreacion, EnviadoEn: c.EnviadoEn, BajaEstado: c.BajaEstado,
		BajaMotivo: c.BajaMotivo, BajaFecha: c.BajaFecha, BajaMensaje: c.BajaMensaje, WhatsAppEstado: c.WhatsAppEstado,
		WhatsAppTelefono: c.WhatsAppTelefono, WhatsAppEnviadoEn: c.WhatsAppEnviadoEn, WhatsAppError: c.WhatsAppError,
		Lineas: []LineaComprobante{}, Notas: []NotaDeComprobante{},
	}
	if f.NvSolo != nil && !*f.NvSolo {
		r.NotaVentaNumero = f.NvNumero
	}
	if f.AfSerie != nil && f.AfNumero != nil {
		numero := *f.AfSerie + "-" + strconv.FormatInt(*f.AfNumero, 10)
		r.AfectadoNumero = &numero
	}
	if err := json.Unmarshal([]byte(c.DetalleJson), &r.Lineas); err != nil || r.Lineas == nil {
		r.Lineas = []LineaComprobante{}
	}
	return r
}

// cpeRespuesta es el comprobante como lo devolvía Mapear: sin sus notas ni el teléfono del cliente.
func cpeRespuesta(ctx context.Context, id int64, mem cpeMemoria) (ComprobanteRespuesta, error) {
	filas, err := db.Select[cpeFila](ctx, cpeConsulta+" where c.Id = ?", id)
	if err != nil {
		return ComprobanteRespuesta{}, err
	}
	if len(filas) == 0 {
		return ComprobanteRespuesta{}, errores.NoEncontrado("No existe el comprobante %d", id)
	}
	r := filas[0].respuesta()
	mem.aplicar(&r)
	return r, nil
}

func cpeConExtras(ctx context.Context, id int64, mem cpeMemoria) (ComprobanteRespuesta, error) {
	r, err := cpeRespuesta(ctx, id, mem)
	if err != nil {
		return ComprobanteRespuesta{}, err
	}
	lista := []ComprobanteRespuesta{r}
	if err := cpeAgregarNotas(ctx, lista); err != nil {
		return ComprobanteRespuesta{}, err
	}
	if err := cpeAgregarTelefonos(ctx, lista); err != nil {
		return ComprobanteRespuesta{}, err
	}
	return lista[0], nil
}

// cpeAgregarNotas cuelga de cada factura o boleta las notas que la corrigen, en una sola consulta.
func cpeAgregarNotas(ctx context.Context, lista []ComprobanteRespuesta) error {
	var ids []int64
	for _, c := range lista {
		if !cpeEsNota(c.Tipo) {
			ids = append(ids, c.ID)
		}
	}
	if len(ids) == 0 {
		return nil
	}
	type fila struct {
		ID         int64       `db:"Id"`
		Tipo       string      `db:"Tipo"`
		Serie      string      `db:"Serie"`
		Numero     int64       `db:"Numero"`
		Estado     string      `db:"Estado"`
		Total      net.Decimal `db:"Total"`
		AfectadoID int64       `db:"AfectadoId"`
	}
	notas, err := db.Select[fila](ctx, `select Id, Tipo, Serie, Numero, Estado, Total, AfectadoId from ComprobantesElectronicos
		where AfectadoId in (?) order by Id`, db.In(ids))
	if err != nil {
		return err
	}
	for i := range lista {
		for _, n := range notas {
			if n.AfectadoID == lista[i].ID {
				lista[i].Notas = append(lista[i].Notas, NotaDeComprobante{ID: n.ID, Tipo: n.Tipo,
					NumeroCompleto: n.Serie + "-" + strconv.FormatInt(n.Numero, 10), Estado: n.Estado, Total: n.Total})
			}
		}
	}
	return nil
}

// cpeAgregarTelefonos pone el teléfono actual de cada cliente: es el que se propone al enviar por WhatsApp.
func cpeAgregarTelefonos(ctx context.Context, lista []ComprobanteRespuesta) error {
	var ids []int64
	for _, c := range lista {
		if c.ClienteID != nil {
			ids = append(ids, *c.ClienteID)
		}
	}
	if len(ids) == 0 {
		return nil
	}
	type fila struct {
		ID       int64  `db:"Id"`
		Telefono string `db:"Telefono"`
	}
	filas, err := db.Select[fila](ctx, "select Id, Telefono from Clientes where Id in (?) and Telefono is not null and Telefono <> ''", db.In(ids))
	if err != nil {
		return err
	}
	for i := range lista {
		for _, f := range filas {
			if lista[i].ClienteID != nil && *lista[i].ClienteID == f.ID {
				telefono := f.Telefono
				lista[i].ClienteTelefono = &telefono
			}
		}
	}
	return nil
}

func cpeObtener(ctx context.Context, id int64) (models.ComprobanteElectronico, error) {
	lista, err := db.Select[models.ComprobanteElectronico](ctx, "select * from ComprobantesElectronicos where Id = ?", id)
	if err != nil {
		return models.ComprobanteElectronico{}, err
	}
	if len(lista) == 0 {
		return models.ComprobanteElectronico{}, errores.NoEncontrado("No existe el comprobante %d", id)
	}
	return lista[0], nil
}

// cpeGenerarYGuardar toma el siguiente número de la serie, firma el XML con él y guarda el comprobante, todo en
// una transacción: si la firma falla el número no se gasta y no quedan huecos en la numeración.
func cpeGenerarYGuardar(ctx context.Context, c *models.ComprobanteElectronico, empresaID int64, aplicaA *string,
	generar func(numero int64) (sunat.XmlGenerado, error)) (cpeMemoria, error) {
	creado := net.Ahora()
	err := db.Transaction(ctx, func(ctx context.Context) error {
		series, err := db.Select[models.SerieCpe](ctx, `select * from SeriesCpe
			where EmpresaId = ? and Activa = 1 and Tipo = ? and AplicaA <=> ? order by Id limit 1`, empresaID, c.Tipo, aplicaA)
		if err != nil {
			return err
		}
		if len(series) == 0 {
			return errores.Invalido("%s", cpeSinSerie(c.Tipo, aplicaA))
		}
		serie := series[0]
		// El número sale de un UPDATE de la base: dos emisiones al mismo tiempo no pueden recibir el mismo.
		if _, err := db.Exec(ctx, "UPDATE SeriesCpe SET UltimoNumero = UltimoNumero + 1 WHERE Id = ?", serie.ID); err != nil {
			return err
		}
		numero, err := db.SelectOne[int64](ctx, "select UltimoNumero from SeriesCpe where Id = ?", serie.ID)
		if err != nil {
			return err
		}
		c.Serie, c.Numero = serie.Serie, numero

		xml, err := generar(numero)
		if err != nil {
			return errores.Invalido("No se pudo generar el comprobante: %s", err.Error())
		}
		c.NombreArchivo, c.Hash, c.QrInfo, c.XmlFirmado = xml.NombreArchivo, xml.Hash, xml.QrInfo, xml.Xml
		c.Estado = CpeGenerado
		c.Moneda = "PEN"
		c.TokenPublico = cpeToken()
		c.FechaCreacion = creado
		return model.Create(ctx, c)
	})
	return cpeMemoria{creado: &creado}, err
}

// cpeEnviarYResponder manda el XML a SUNAT y guarda lo que respondió. Sin respuesta (red, SUNAT caído) queda en
// ERROR y se puede reenviar: el XML ya está firmado. Se manda al entorno con el que se firmó: cambiar el modo de
// la empresa después no lo mueve de SUNAT.
func cpeEnviarYResponder(ctx context.Context, id int64, mem *cpeMemoria) (ComprobanteRespuesta, error) {
	// Una vez enviado a SUNAT hay que guardar la respuesta aunque quien pidió ya se haya ido.
	ctx = context.WithoutCancel(ctx)
	c, err := cpeObtener(ctx, id)
	if err != nil {
		return ComprobanteRespuesta{}, err
	}
	emisora, err := cpeEmisora(ctx)
	if err != nil {
		return ComprobanteRespuesta{}, err
	}

	r := sunat.Enviar(ctx, emisora.credenciales(c.Entorno), c.NombreArchivo, c.XmlFirmado)
	enviado := net.Ahora()
	c.EnviadoEn = &enviado
	c.CodigoSunat = textoONulo(r.Codigo)
	c.MensajeSunat = textoONulo(cpeCorto(r.Mensaje, 500))
	c.NotasSunat = nil
	if len(r.Notas) > 0 {
		c.NotasSunat = textoONulo(cpeCorto(strings.Join(r.Notas, "\n"), 1000))
	}
	if r.Recibida {
		c.CdrZip = r.CdrZip
		c.Estado = CpeRechazado
		if r.Aceptado {
			c.Estado = CpeAceptado
		}
	} else {
		c.Estado = CpeError
	}
	if err := model.Save(ctx, &c); err != nil {
		return ComprobanteRespuesta{}, err
	}
	mem.enviado = &enviado
	tiemporeal.Avisar("comprobantes", "emitido", struct {
		ID     int64  `json:"id"`
		Estado string `json:"estado"`
	}{c.ID, c.Estado})

	if c.Estado == CpeAceptado && c.Tipo == CpeNotaCredito {
		cpeAnularVentaSiSeCorrigioTodo(ctx, c)
	}
	return cpeRespuesta(ctx, id, *mem)
}

// cpeAnularVentaSiSeCorrigioTodo: una nota de crédito de anulación (01) o devolución total (06) aceptada que, con
// las demás, cubre todo lo facturado deshace la venta: se anula, el stock vuelve y deja de contar en reportes.
// Los motivos parciales no dicen qué productos volvieron y no se tocan. Si anular falla, la nota ya fue
// aceptada y queda en el registro para anular la venta a mano.
func cpeAnularVentaSiSeCorrigioTodo(ctx context.Context, nota models.ComprobanteElectronico) {
	if nota.CodMotivo == nil || (*nota.CodMotivo != "01" && *nota.CodMotivo != "06") || nota.AfectadoId == nil || nota.NotaVentaId == nil {
		return
	}
	facturado, err := db.SelectOne[net.Decimal](ctx, "select Total from ComprobantesElectronicos where Id = ?", *nota.AfectadoId)
	if err != nil {
		slog.WarnContext(ctx, "No se pudo revisar la venta tras aceptarse la nota de crédito", "venta", *nota.NotaVentaId, "error", err)
		return
	}
	corregido, err := db.SelectOne[net.Decimal](ctx, `select coalesce(sum(Total), 0) from ComprobantesElectronicos
		where AfectadoId = ? and Tipo = ? and Estado = ?`, *nota.AfectadoId, CpeNotaCredito, CpeAceptado)
	if err != nil {
		slog.WarnContext(ctx, "No se pudo revisar la venta tras aceptarse la nota de crédito", "venta", *nota.NotaVentaId, "error", err)
		return
	}
	if corregido.Mas(net.D("0.01")).Cmp(facturado.Decimal) < 0 {
		return
	}
	cpeAnularVenta(ctx, *nota.NotaVentaId)
}

// cpeAnularVenta anula la venta de un comprobante que SUNAT dio por deshecho, si no lo estaba. Nunca tumba la respuesta.
func cpeAnularVenta(ctx context.Context, ventaID int64) {
	estados, err := db.Select[string](ctx, "select Estado from NotasVenta where Id = ?", ventaID)
	if err == nil && len(estados) > 0 && estados[0] == models.NotaVentaAnulada {
		return
	}
	if err == nil {
		err = AnularNotaVenta(ctx, ventaID)
	}
	if err != nil {
		slog.WarnContext(ctx, "No se pudo anular la venta del comprobante", "venta", ventaID, "error", err)
	}
}

func cpeSinSerie(tipo string, aplicaA *string) string {
	que := strings.ToLower(CpeNombre(tipo))
	if aplicaA != nil {
		if *aplicaA == CpeFactura {
			que += " de facturas"
		} else {
			que += " de boletas"
		}
	}
	return "La empresa no tiene una serie activa para " + que + ". Créala en Configuración > Empresas > Series"
}

// cpeEmisoraDatos es la empresa activa lista para emitir: sus datos para SUNAT, el entorno y el certificado.
type cpeEmisoraDatos struct {
	empresaID   int64
	empresa     sunat.Empresa
	usuario     string
	clave       string
	entorno     string
	certificado string
}

func (e cpeEmisoraDatos) credenciales(entorno string) sunat.Credenciales {
	return sunat.Credenciales{Entorno: entorno, Ruc: e.empresa.Ruc, Usuario: e.usuario, Clave: e.clave}
}

func cpeEmisora(ctx context.Context) (cpeEmisoraDatos, error) {
	lista, err := db.Select[models.Empresa](ctx, "select * from Empresas where Activa = 1 order by Id limit 1")
	if err != nil {
		return cpeEmisoraDatos{}, err
	}
	if len(lista) == 0 {
		return cpeEmisoraDatos{}, errores.Invalido("No hay una empresa activa: configúrala antes de facturar")
	}
	e := lista[0]
	if largoUtf16(e.Ruc) != 11 {
		return cpeEmisoraDatos{}, errores.Invalido("La empresa activa no tiene un RUC de 11 dígitos")
	}
	// Sin estos datos SUNAT no recibe nada: se pide completarlos donde se configuran, no se inventan.
	var faltan []string
	vacio := func(s *string) bool { return s == nil || strings.TrimSpace(*s) == "" }
	if vacio(e.UsuarioSol) {
		faltan = append(faltan, "el usuario SOL")
	}
	if vacio(e.ClaveSol) {
		faltan = append(faltan, "la clave SOL")
	}
	if vacio(e.Ubigeo) {
		faltan = append(faltan, "el ubigeo")
	}
	if len(faltan) > 0 {
		return cpeEmisoraDatos{}, errores.Invalido("Falta %s de la empresa para facturar. Complétalo en Configuración > Empresas",
			strings.Join(faltan, ", "))
	}
	if e.CertificadoPem == nil || *e.CertificadoPem == "" {
		return cpeEmisoraDatos{}, errores.Invalido("La empresa no tiene certificado digital. Súbelo en Configuración > Empresas")
	}
	certificado, ok := desprotegerSecreto(*e.CertificadoPem)
	if !ok {
		return cpeEmisoraDatos{}, errores.Invalido("No se pudo leer el certificado de la empresa. Vuelve a subirlo en Configuración > Empresas")
	}
	o := func(s *string) string {
		if s == nil {
			return "-"
		}
		return *s
	}
	entorno := "produccion"
	if e.ModoPrueba {
		entorno = "beta"
	}
	return cpeEmisoraDatos{
		empresaID: e.ID,
		empresa: sunat.Empresa{Ruc: e.Ruc, RazonSocial: e.RazonSocial, NombreComercial: e.NombreComercial,
			Direccion: o(e.Direccion), Ubigeo: *e.Ubigeo, Distrito: o(e.Distrito), Provincia: o(e.Provincia), Departamento: o(e.Departamento)},
		usuario: *e.UsuarioSol, clave: *e.ClaveSol, entorno: entorno, certificado: certificado,
	}, nil
}

// ------------------------------------------------------------------- Cálculo

type cpeLinea struct {
	descripcion      string
	cantidad, precio net.Decimal
	afectoIgv        bool
	codigo           string
}

type cpeTotales struct {
	gravada, igv, exonerada, total net.Decimal
}

// cpeCalcularTotales separa lo cobrado en base gravada + IGV + exonerado, igual que la nota de venta: cada línea
// ya trae el IGV incluido si es afecta, así que no se agrega plata, solo se desglosa.
func cpeCalcularTotales(lineas []cpeLinea) cpeTotales {
	gravadoConIgv, exonerado := net.DeEntero(0), net.DeEntero(0)
	for _, l := range lineas {
		if l.afectoIgv {
			gravadoConIgv = gravadoConIgv.Mas(l.cantidad.Por(l.precio))
		} else {
			exonerado = exonerado.Mas(l.cantidad.Por(l.precio))
		}
	}
	gravada := compraDividir(gravadoConIgv, cpeTasaMasIgv).Redondear(2)
	igv := gravadoConIgv.Menos(gravada).Redondear(2)
	exo := exonerado.Redondear(2)
	return cpeTotales{gravada: gravada, igv: igv, exonerada: exo, total: gravada.Mas(igv).Mas(exo)}
}

// sunat son los totales ya redondeados: el comprobante dice lo mismo que la venta y no lo que saldría de volver a
// dividir cada línea entre 1.18.
func (t cpeTotales) sunat() sunat.Totales {
	f := func(d net.Decimal) *float64 { v := cpeFlotante(d); return &v }
	r := sunat.Totales{Total: f(t.total), MtoOperGravadas: f(t.gravada), MtoIGV: f(t.igv), TotalImpuestos: f(t.igv),
		ValorVenta: f(t.gravada.Mas(t.exonerada)), SubTotal: f(t.total), MtoImpVenta: f(t.total)}
	if t.exonerada.Signo() > 0 {
		r.MtoOperExoneradas = f(t.exonerada)
	}
	return r
}

func cpeDetallesSunat(lineas []cpeLinea) []sunat.Detalle {
	detalles := make([]sunat.Detalle, len(lineas))
	for i, l := range lineas {
		codigo := l.codigo
		if strings.TrimSpace(codigo) == "" {
			codigo = strconv.Itoa(i + 1)
		}
		tipo := "exonerado"
		if l.afectoIgv {
			tipo = "gravado"
		}
		detalles[i] = sunat.Detalle{CodProducto: codigo, Unidad: "NIU", Descripcion: l.descripcion,
			Cantidad: cpeFlotante(l.cantidad), Precio: cpeFlotante(l.precio), TipoIgv: tipo}
	}
	return detalles
}

func cpeDetalleJson(lineas []cpeLinea) string {
	lista := make([]LineaComprobante, len(lineas))
	for i, l := range lineas {
		lista[i] = LineaComprobante{Descripcion: l.descripcion, Cantidad: l.cantidad, Precio: l.precio, AfectoIgv: l.afectoIgv}
	}
	texto, _ := json.Marshal(lista)
	return string(texto)
}

func cpeLineasDe(detalleJson string) []cpeLinea {
	var lista []LineaComprobante
	_ = json.Unmarshal([]byte(detalleJson), &lista)
	lineas := make([]cpeLinea, len(lista))
	for i, l := range lista {
		lineas[i] = cpeLinea{descripcion: l.Descripcion, cantidad: l.Cantidad, precio: l.Precio, afectoIgv: l.AfectoIgv}
	}
	return lineas
}

// cpeLineasDeVenta son las líneas vigentes de la venta. La descripción dice cómo se vendió: "ACEITE 1L - Caja
// x12"; si es la unidad base no agrega nada.
func cpeLineasDeVenta(ctx context.Context, venta VentaNota) ([]cpeLinea, error) {
	var productoIDs, presentacionIDs []int64
	for _, d := range venta.Detalle {
		productoIDs = append(productoIDs, d.ProductoId)
		if d.PresentacionId != nil {
			presentacionIDs = append(presentacionIDs, *d.PresentacionId)
		}
	}
	productos := map[int64]models.Producto{}
	if len(productoIDs) > 0 {
		lista, err := db.Select[models.Producto](ctx, "select * from Productos where Id in (?)", db.In(productoIDs))
		if err != nil {
			return nil, err
		}
		for _, p := range lista {
			productos[p.ID] = p
		}
	}
	presentaciones := map[int64]models.ProductoPresentacion{}
	if len(presentacionIDs) > 0 {
		lista, err := db.Select[models.ProductoPresentacion](ctx, "select * from ProductoPresentaciones where Id in (?)", db.In(presentacionIDs))
		if err != nil {
			return nil, err
		}
		for _, p := range lista {
			presentaciones[p.ID] = p
		}
	}
	var lineas []cpeLinea
	for _, d := range venta.Detalle {
		if d.Anulado {
			continue
		}
		nombre, codigo := "PRODUCTO", ""
		if p, ok := productos[d.ProductoId]; ok {
			nombre, codigo = p.Nombre, p.Codigo
		}
		if d.PresentacionId != nil {
			if pr, ok := presentaciones[*d.PresentacionId]; ok && pr.Factor.Cmp(net.DeEntero(1).Decimal) != 0 {
				nombre += " - " + pr.Nombre
			}
		}
		lineas = append(lineas, cpeLinea{descripcion: nombre, cantidad: d.CantidadPresentacion, precio: d.PrecioPresentacion,
			afectoIgv: d.AfectoIgv, codigo: codigo})
	}
	return lineas, nil
}

type cpeCliente struct {
	tipoDoc, documento, nombre string
	direccion                  *string
}

// cpeClienteDe es el cliente como lo pide SUNAT. La factura exige RUC; la boleta prefiere el DNI, si no el RUC,
// y bajo S/ 700 admite "clientes varios". Cada documento va con su nombre: el principal con Nombre y el segundo
// con NombreAlterno (o el principal si no tiene, que es lo correcto con un RUC 10).
func cpeClienteDe(c models.Cliente, tipo string, total net.Decimal) (cpeCliente, error) {
	valido := func(numero *string, tipoDoc *string, esperado string, largo int) (string, bool) {
		if tipoDoc == nil || *tipoDoc != esperado || numero == nil {
			return "", false
		}
		n := strings.TrimSpace(*numero)
		if largoUtf16(n) != largo || strings.IndexFunc(n, func(r rune) bool { return !unicode.IsDigit(r) }) >= 0 {
			return "", false
		}
		return n, true
	}
	nombreAlterno := c.Nombre
	if c.NombreAlterno != nil && strings.TrimSpace(*c.NombreAlterno) != "" {
		nombreAlterno = strings.TrimSpace(*c.NombreAlterno)
	}
	buscar := func(tipoDoc string, largo int) (string, string, bool) {
		if n, ok := valido(&c.Documento, &c.TipoDoc, tipoDoc, largo); ok {
			return n, c.Nombre, true
		}
		if n, ok := valido(c.DocumentoAlterno, c.TipoDocAlterno, tipoDoc, largo); ok {
			return n, nombreAlterno, true
		}
		return "", "", false
	}
	rucNumero, rucNombre, hayRuc := buscar("RUC", 11)
	dniNumero, dniNombre, hayDni := buscar("DNI", 8)

	if tipo == CpeFactura {
		if !hayRuc {
			return cpeCliente{}, errores.Invalido("Para emitir una factura el cliente necesita un RUC de 11 dígitos")
		}
		return cpeCliente{"6", rucNumero, rucNombre, c.Direccion}, nil
	}
	if hayDni {
		return cpeCliente{"1", dniNumero, dniNombre, c.Direccion}, nil
	}
	if hayRuc {
		return cpeCliente{"6", rucNumero, rucNombre, c.Direccion}, nil
	}
	if total.Cmp(net.DeEntero(cpeMontoBoletaConDocumento).Decimal) >= 0 {
		return cpeCliente{}, errores.Invalido("Una boleta desde S/ %d necesita el DNI del cliente", cpeMontoBoletaConDocumento)
	}
	return cpeCliente{"0", "-", "CLIENTES VARIOS", nil}, nil
}

// cpeDiasCredito es el plazo de la cuota de una venta al crédito (FACTURACION_DIAS_CREDITO, 30 por defecto).
func cpeDiasCredito() int {
	if n, err := strconv.Atoi(strings.TrimSpace(os.Getenv("FACTURACION_DIAS_CREDITO"))); err == nil && n > 0 {
		return n
	}
	return 30
}

func cpeFlotante(d net.Decimal) float64 {
	f, _ := strconv.ParseFloat(d.String(), 64)
	return f
}

// cpeToken es el token público del enlace de descarga: 32 hexadecimales aleatorios (un Guid "N" en .NET).
func cpeToken() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

// cpeCorto recorta a largo unidades UTF-16, como texto[..largo] en .NET.
func cpeCorto(texto string, largo int) string {
	u := utf16.Encode([]rune(texto))
	if len(u) <= largo {
		return texto
	}
	return string(utf16.Decode(u[:largo]))
}

func textoONulo(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

func soloFecha(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
}

func contiene(lista []string, valor string) bool {
	for _, v := range lista {
		if v == valor {
			return true
		}
	}
	return false
}
