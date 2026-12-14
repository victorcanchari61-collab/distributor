// Package archivo es ArchivoController: la subida de imágenes (fotos de vehículos y conductores).
package archivo

import (
	"go.laravel.com/web"

	"app/servicios"
	"app/support/errores"
)

type formulario struct {
	Archivo *web.Upload `json:"archivo"`
}

// Imagen sube una imagen (campo "archivo") y devuelve su ruta. ?carpeta dice dónde agruparla.
//
// El tipo se toma de los bytes del archivo y no de la cabecera que mandó el navegador (Laravel no la
// conserva): es más estricto que .NET, que solo miraba la cabecera.
func Imagen(r *web.Request) *web.Response {
	var f formulario
	if err := r.BindInto(&f); err != nil {
		return web.Fail(err)
	}
	if f.Archivo == nil {
		return web.Fail(errores.Invalido("No llegó ningún archivo"))
	}
	contenido, err := f.Archivo.Open()
	if err != nil {
		return web.Fail(err)
	}
	defer contenido.Close()

	carpeta := r.URL.Query().Get("carpeta")
	if carpeta == "" {
		carpeta = "general"
	}
	subido, err := servicios.SubirImagen(servicios.ArchivoImagen{
		Nombre:    f.Archivo.Name,
		Tipo:      f.Archivo.ContentType(),
		Tamano:    f.Archivo.Size,
		Contenido: contenido,
	}, carpeta)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(subido)
}
