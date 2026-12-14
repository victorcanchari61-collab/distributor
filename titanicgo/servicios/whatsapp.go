package servicios

import (
	"context"
	"encoding/base64"
	"fmt"
	"os"
	"regexp"
	"strings"

	"github.com/skip2/go-qrcode"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/support/errores"
	"app/support/net"
	"app/tiemporeal"
	"app/whatsapp"
)

// WhatsAppComprobanteService de .NET, ahora contra la sesión de WhatsApp del propio servidor (paquete whatsapp).

// PlantillaWhatsApp es el mensaje de siempre; la empresa lo cambia en Configuración > Empresa. Las {llaves} se reemplazan.
const PlantillaWhatsApp = "Hola {cliente} 👋\nTe enviamos tu {tipo} {numero} por {total}.\n\nDescárgala aquí:\n{url}\n\nGracias por tu compra. — {empresa}"

// Lo que queda anotado en el comprobante (EstadoWhatsApp de .NET).
const (
	WhatsAppEncolado    = "ENCOLADO"
	WhatsAppError       = "ERROR"
	WhatsAppSinTelefono = "SIN_TELEFONO"
)

// EstadoWhatsApp es GET /api/whatsapp/estado (EstadoWhatsAppResponse), con las claves en el orden de .NET.
type EstadoWhatsApp struct {
	Estado   string  `json:"estado"`
	EnCola   int     `json:"enCola"`
	QrImagen *string `json:"qrImagen"`
	Error    *string `json:"error"`
	// Ya no hay token: la sesión vive en el mismo servidor. Se deja para el panel, siempre en false.
	FaltaToken bool `json:"faltaToken"`
}

func init() {
	WhatsAppEnviarComprobante = EnviarComprobanteWhatsApp
	WhatsAppEnviarTexto = EnviarTextoWhatsApp
	ClienteWhatsApp = func(ctx context.Context, telefono, mensaje string) (bool, string) {
		enviado, motivo, err := EnviarTextoWhatsApp(ctx, telefono, mensaje)
		if err != nil {
			return false, err.Error()
		}
		return enviado, motivo
	}
}

// EstadoDeWhatsApp dice si el celular de la empresa está vinculado y, si espera, trae el QR como imagen.
func EstadoDeWhatsApp() EstadoWhatsApp {
	e := whatsapp.Default().Estado()
	r := EstadoWhatsApp{Estado: e.Estado, EnCola: e.EnCola}
	if e.QR != "" {
		if png, err := qrcode.Encode(e.QR, qrcode.High, -10); err == nil {
			imagen := "data:image/png;base64," + base64.StdEncoding.EncodeToString(png)
			r.QrImagen = &imagen
		}
	}
	if e.Error != "" {
		r.Error = &e.Error
	}
	return r
}

// DesvincularWhatsApp cierra la sesión vinculada y pide un QR nuevo, para cambiar de celular.
func DesvincularWhatsApp(ctx context.Context) error {
	return whatsapp.Default().Desvincular(ctx)
}

// EnviarTextoWhatsApp encola un mensaje. No enviado (con el motivo) si el teléfono no sirve o no hay sesión.
func EnviarTextoWhatsApp(_ context.Context, telefono, texto string) (bool, string, error) {
	if err := whatsapp.Default().Encolar(telefono, texto); err != nil {
		return false, err.Error(), nil
	}
	return true, "", nil
}

// EnviarComprobanteWhatsApp es el envío a mano (botón del comprobante): sin teléfono usa el del cliente. Puede
// repetirse, para reenviar o mandarlo a otro número. Deja anotado en el comprobante en qué quedó.
func EnviarComprobanteWhatsApp(ctx context.Context, comprobanteID int64, telefono *string) (bool, string, error) {
	c, err := comprobanteParaWhatsApp(ctx, comprobanteID)
	if err != nil {
		return false, "", err
	}
	if c == nil {
		return false, "", errores.NoEncontrado("No existe el comprobante %d", comprobanteID)
	}
	if c.Estado != CpeAceptado {
		return false, "", errores.Invalido("Solo se envía un comprobante que SUNAT ya aceptó")
	}
	empresa, err := empresaActivaWhatsApp(ctx)
	if err != nil {
		return false, "", err
	}
	if empresa == nil {
		return false, "", errores.Invalido("No hay una empresa activa")
	}
	motivo, err := procesarWhatsApp(ctx, c, empresa, telefono)
	if err != nil {
		return false, "", err
	}
	return motivo == "", motivo, nil
}

// EnviarComprobanteWhatsAppAutomatico es el envío al aceptarse el comprobante: solo si la empresa lo tiene activado
// y todavía no se intentó. Nunca falla: la emisión ya terminó bien y un fallo de WhatsApp no debe tumbarla.
func EnviarComprobanteWhatsAppAutomatico(ctx context.Context, comprobanteID int64) {
	c, err := comprobanteParaWhatsApp(ctx, comprobanteID)
	if err != nil || c == nil || c.Estado != CpeAceptado || c.WhatsAppEstado != nil {
		return
	}
	empresa, err := empresaActivaWhatsApp(ctx)
	if err != nil || empresa == nil || !empresa.WhatsAppAutomatico {
		return
	}
	_, _ = procesarWhatsApp(ctx, c, empresa, nil)
}

func comprobanteParaWhatsApp(ctx context.Context, id int64) (*models.ComprobanteElectronico, error) {
	filas, err := db.Select[models.ComprobanteElectronico](ctx, "select * from ComprobantesElectronicos where Id = ?", id)
	if err != nil || len(filas) == 0 {
		return nil, err
	}
	return &filas[0], nil
}

func empresaActivaWhatsApp(ctx context.Context) (*models.Empresa, error) {
	filas, err := db.Select[models.Empresa](ctx, "select * from Empresas where Activa = 1 limit 1")
	if err != nil || len(filas) == 0 {
		return nil, err
	}
	return &filas[0], nil
}

// procesarWhatsApp arma el mensaje, lo encola y anota en qué quedó. Devuelve el motivo si no salió.
func procesarWhatsApp(ctx context.Context, c *models.ComprobanteElectronico, empresa *models.Empresa, manual *string) (string, error) {
	telefono := soloDigitosWhatsApp(manual)
	if telefono == nil && c.ClienteId != nil {
		tels, err := db.Select[*string](ctx, "select Telefono from Clientes where Id = ?", *c.ClienteId)
		if err != nil {
			return "", err
		}
		if len(tels) > 0 {
			telefono = soloDigitosWhatsApp(tels[0])
		}
	}

	var motivo string
	valores := db.Values{}
	if telefono == nil {
		motivo = "El cliente no tiene teléfono: escríbelo para enviarlo"
		valores["WhatsAppEstado"] = WhatsAppSinTelefono
		valores["WhatsAppTelefono"] = nil
		valores["WhatsAppEnviadoEn"] = nil
	} else {
		enviado, fallo, _ := EnviarTextoWhatsApp(ctx, *telefono, mensajeWhatsApp(c, empresa))
		valores["WhatsAppTelefono"] = *telefono
		if enviado {
			valores["WhatsAppEstado"] = WhatsAppEncolado
			valores["WhatsAppEnviadoEn"] = net.Ahora()
		} else {
			motivo = fallo
			valores["WhatsAppEstado"] = WhatsAppError
			valores["WhatsAppEnviadoEn"] = nil
		}
	}
	if motivo == "" {
		valores["WhatsAppError"] = nil
	} else {
		valores["WhatsAppError"] = motivo
	}
	if err := model.Update(ctx, c, valores); err != nil {
		return "", err
	}
	tiemporeal.Avisar("comprobantes", "whatsapp", struct {
		ID             int64   `json:"id"`
		WhatsAppEstado *string `json:"whatsAppEstado"`
	}{c.ID, c.WhatsAppEstado})
	return motivo, nil
}

func mensajeWhatsApp(c *models.ComprobanteElectronico, empresa *models.Empresa) string {
	plantilla := PlantillaWhatsApp
	if empresa.WhatsAppPlantilla != nil && strings.TrimSpace(*empresa.WhatsAppPlantilla) != "" {
		plantilla = *empresa.WhatsAppPlantilla
	}
	url := urlPublicaComprobante(c)
	texto := plantilla
	for _, r := range [][2]string{
		{"{cliente}", strings.TrimSpace(c.ClienteNombre)},
		{"{tipo}", nombreCortoCpe(c.Tipo)},
		{"{numero}", fmt.Sprintf("%s-%08d", c.Serie, c.Numero)},
		{"{total}", "S/ " + c.Total.Round(2).String()},
		{"{empresa}", empresa.NombreComercial},
		{"{url}", url},
	} {
		texto = reemplazarSinMayusculas(texto, r[0], r[1])
	}
	// El enlace siempre va, aunque la plantilla lo haya borrado: es lo único que sirve del mensaje.
	if !strings.Contains(texto, url) {
		texto += "\n\n" + url
	}
	// Un comprobante de pruebas no vale: que quien lo recibe no lo tome por real.
	if c.Entorno != "produccion" {
		texto = "🧪 PRUEBA — sin validez tributaria\n" + texto
	}
	return texto
}

// urlPublicaComprobante es el enlace que baja el PDF directo. El token es aleatorio y no se adivina.
func urlPublicaComprobante(c *models.ComprobanteElectronico) string {
	base := ""
	for _, clave := range []string{"WHATSAPP_URL_PUBLICA", "PORTAL_URL_PUBLICA", "APP_URL"} {
		if base = strings.TrimRight(os.Getenv(clave), "/"); base != "" {
			break
		}
	}
	return base + "/api/publico/comprobante/" + c.TokenPublico
}

func nombreCortoCpe(tipo string) string {
	switch tipo {
	case CpeFactura:
		return "factura"
	case CpeBoleta:
		return "boleta"
	case CpeNotaCredito:
		return "nota de crédito"
	case CpeNotaDebito:
		return "nota de débito"
	}
	return "comprobante"
}

func reemplazarSinMayusculas(texto, clave, valor string) string {
	return regexp.MustCompile("(?i)"+regexp.QuoteMeta(clave)).ReplaceAllLiteralString(texto, valor)
}

var noDigitosWhatsApp = regexp.MustCompile(`\D`)

// soloDigitosWhatsApp deja el teléfono sin espacios ni guiones (puede quedar con el 51): la sesión completa el país.
func soloDigitosWhatsApp(telefono *string) *string {
	if telefono == nil || strings.TrimSpace(*telefono) == "" {
		return nil
	}
	limpio := noDigitosWhatsApp.ReplaceAllString(*telefono, "")
	if len(limpio) < 9 {
		return nil
	}
	return &limpio
}
