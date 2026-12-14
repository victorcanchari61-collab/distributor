package servicios

import "context"

// Enlaces entre Comprobantes, PDFs y WhatsApp, que se escriben por separado. Cada módulo llena el suyo en un
// init(); mientras esté en nil, quien lo usa responde que esa parte todavía no está disponible.

// PdfComprobante arma el PDF de un comprobante electrónico (formato "a4" o "ticket"): bytes y nombre de archivo.
var PdfComprobante func(ctx context.Context, comprobanteID int64, formato string) ([]byte, string, error)

// WhatsAppEnviarComprobante manda por WhatsApp el enlace de descarga de un comprobante (WhatsAppComprobanteService
// en .NET). Devuelve si se envió y, si no, el motivo para mostrar.
var WhatsAppEnviarComprobante func(ctx context.Context, comprobanteID int64, telefono *string) (enviado bool, motivo string, err error)

// WhatsAppEnviarTexto manda un mensaje de texto a un número (lo usan la invitación al portal y otros avisos).
var WhatsAppEnviarTexto func(ctx context.Context, telefono, texto string) (enviado bool, motivo string, err error)
