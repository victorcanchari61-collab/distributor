// Package comprobantepublico es el enlace que se manda por WhatsApp (ComprobantePublicoController): al abrirlo el
// navegador baja el PDF y ahí termina. Es público —el cliente no tiene cuenta—, así que no se identifica por la
// serie y el número (se adivinan) sino por un token aleatorio de 32 hexadecimales, y solo sirve comprobantes que
// SUNAT aceptó.
package comprobantepublico

import (
	"strings"
	"sync"
	"time"

	"go.laravel.com/web"

	"app/handlers/comprobantes"
	"app/handlers/problema"
	"app/servicios"
	"app/support/errores"
)

// vigencia es cuánto se guarda el PDF ya hecho: el cliente que vuelve a bajarlo o la vista previa que pide
// WhatsApp al recibir el mensaje no deben volver a armarlo.
const vigencia = 15 * time.Minute

type pdfGuardado struct {
	contenido []byte
	nombre    string
	vence     time.Time
}

var guardados sync.Map

func Show(r *web.Request) *web.Response {
	token := r.PathValue("token")
	if len(token) != 32 || strings.IndexFunc(token, func(c rune) bool { return !strings.ContainsRune("0123456789abcdefABCDEF", c) }) >= 0 {
		return problema.NoEncontrado()
	}
	ticket := strings.EqualFold(r.URL.Query().Get("formato"), "ticket")
	clave, formato := "cpe-pdf:"+token+":a", "a4"
	if ticket {
		clave, formato = "cpe-pdf:"+token+":t", "ticket"
	}

	pdf, ok := guardados.Load(clave)
	if !ok || time.Now().After(pdf.(pdfGuardado).vence) {
		id, err := servicios.ComprobantePorToken(r, token)
		if err != nil {
			return web.Fail(err)
		}
		if id == 0 {
			return problema.NoEncontrado()
		}
		if servicios.PdfComprobante == nil {
			return web.Fail(errores.Invalido("La representación impresa todavía no está disponible"))
		}
		contenido, nombre, err := servicios.PdfComprobante(r, id, formato)
		if err != nil {
			return web.Fail(err)
		}
		ahora := time.Now()
		guardados.Range(func(k, v any) bool {
			if ahora.After(v.(pdfGuardado).vence) {
				guardados.Delete(k)
			}
			return true
		})
		pdf = pdfGuardado{contenido: contenido, nombre: nombre, vence: ahora.Add(vigencia)}
		guardados.Store(clave, pdf)
	}

	g := pdf.(pdfGuardado)
	// Quien tiene el enlace baja el archivo; que ningún buscador o intermediario lo indexe ni lo guarde.
	return comprobantes.Archivo(g.contenido, "application/pdf", g.nombre).
		WithHeader("Cache-Control", "private, no-store").
		WithHeader("X-Robots-Tag", "noindex, nofollow").
		WithHeader("X-Content-Type-Options", "nosniff")
}
