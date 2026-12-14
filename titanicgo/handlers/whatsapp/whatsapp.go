// Package whatsapp es WhatsAppController: el celular de la empresa que manda los comprobantes, vinculado por QR.
// Se maneja desde Configuración > Empresa, así que pide los permisos de esa pantalla.
package whatsapp

import (
	"net/http"

	"go.laravel.com/web"

	"app/servicios"
	"app/support/errores"
)

func Estado(r *web.Request) *web.Response {
	return web.JSON(servicios.EstadoDeWhatsApp())
}

// Desvincular cierra la sesión vinculada y pide un QR nuevo, para cambiar de celular.
func Desvincular(r *web.Request) *web.Response {
	if err := servicios.DesvincularWhatsApp(r); err != nil {
		return web.JSON(errores.Cuerpo{StatusCode: http.StatusBadGateway,
			Message: "No se pudo desvincular: revisa que el servicio de WhatsApp esté corriendo."}).WithStatus(http.StatusBadGateway)
	}
	return web.JSON(struct {
		Mensaje string `json:"mensaje"`
	}{"Sesión cerrada. Escanea el QR nuevo con el celular de la empresa."})
}
