// Package archivo es ArchivoController: la subida de imágenes (fotos de vehículos y conductores).
package archivo

import (
	"go.laravel.com/web"

	"app/servicios"
	"app/support/errores"
)

// Imagen sube una imagen (campo "archivo") y devuelve su ruta. ?carpeta dice dónde agruparla.
func Imagen(r *web.Request) *web.Response {
	if err := r.ParseMultipartForm(servicios.ArchivoTamanoMaximo); err != nil {
		return web.Fail(errores.Invalido("No llegó ningún archivo"))
	}
	archivo, cabecera, err := r.FormFile("archivo")
	if err != nil {
		return web.Fail(errores.Invalido("No llegó ningún archivo"))
	}
	defer archivo.Close()

	carpeta := r.URL.Query().Get("carpeta")
	if carpeta == "" {
		carpeta = "general"
	}
	subido, err := servicios.SubirImagen(servicios.ArchivoImagen{
		Nombre:    cabecera.Filename,
		Tipo:      cabecera.Header.Get("Content-Type"),
		Tamano:    cabecera.Size,
		Contenido: archivo,
	}, carpeta)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(subido)
}
