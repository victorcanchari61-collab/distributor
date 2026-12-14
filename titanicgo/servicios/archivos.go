package servicios

// Subida de imágenes: la foto de un vehículo, de un conductor (ArchivoController en .NET). El archivo queda en
// disco y en la base solo su ruta; se sirve desde /uploads.

import (
	"crypto/rand"
	"encoding/hex"
	"io"
	"os"
	"path/filepath"
	"strings"

	"app/support/errores"
)

// ArchivoTamanoMaximo es 5 MB: una foto de teléfono cabe de sobra y no llena el disco.
const ArchivoTamanoMaximo = 5 * 1024 * 1024

// ArchivosDirectorio es donde quedan las subidas (lo sirve GET /uploads).
var ArchivosDirectorio = filepath.Join("storage", "uploads")

// archivoTipos es la lista blanca: con una lista negra, cualquier extensión que no se nos ocurriera entraría.
var archivoTipos = map[string]string{
	".jpg":  "image/jpeg",
	".jpeg": "image/jpeg",
	".png":  "image/png",
	".webp": "image/webp",
}

type ArchivoSubidoRespuesta struct {
	Ruta string `json:"ruta"`
}

// ArchivoImagen es lo que llegó en el formulario: el nombre y el tipo que dijo el navegador.
type ArchivoImagen struct {
	Nombre    string
	Tipo      string
	Tamano    int64
	Contenido io.Reader
}

// SubirImagen guarda la imagen con un nombre nuevo (nunca el del usuario, que podría traer "../" o pisar otra
// foto) en una de las carpetas conocidas, y devuelve su ruta pública.
func SubirImagen(a ArchivoImagen, carpeta string) (ArchivoSubidoRespuesta, error) {
	if a.Tamano == 0 {
		return ArchivoSubidoRespuesta{}, errores.Invalido("No llegó ningún archivo")
	}
	if a.Tamano > ArchivoTamanoMaximo {
		return ArchivoSubidoRespuesta{}, errores.Invalido("La imagen no puede pesar más de 5 MB")
	}
	extension := strings.ToLower(archivoExtension(a.Nombre))
	esperado, ok := archivoTipos[extension]
	if !ok {
		return ArchivoSubidoRespuesta{}, errores.Invalido("Solo se aceptan imágenes JPG, PNG o WEBP")
	}
	// Lo que dice el navegador no es garantía, pero descarta renombrar un .exe a .jpg.
	if !strings.EqualFold(a.Tipo, esperado) {
		return ArchivoSubidoRespuesta{}, errores.Invalido("El archivo no parece una imagen")
	}

	destino := archivoCarpeta(carpeta)
	aleatorio := make([]byte, 16)
	if _, err := rand.Read(aleatorio); err != nil {
		return ArchivoSubidoRespuesta{}, err
	}
	nombre := hex.EncodeToString(aleatorio) + extension

	raiz := filepath.Join(ArchivosDirectorio, destino)
	if err := os.MkdirAll(raiz, 0o755); err != nil {
		return ArchivoSubidoRespuesta{}, err
	}
	archivo, err := os.Create(filepath.Join(raiz, nombre))
	if err != nil {
		return ArchivoSubidoRespuesta{}, err
	}
	if _, err := io.Copy(archivo, a.Contenido); err != nil {
		archivo.Close()
		os.Remove(archivo.Name())
		return ArchivoSubidoRespuesta{}, err
	}
	if err := archivo.Close(); err != nil {
		return ArchivoSubidoRespuesta{}, err
	}
	return ArchivoSubidoRespuesta{Ruta: "/uploads/" + destino + "/" + nombre}, nil
}

// archivoExtension es Path.GetExtension: desde el último punto del nombre, si va después de la última barra.
func archivoExtension(nombre string) string {
	i := strings.LastIndexAny(nombre, `./\:`)
	if i < 0 || nombre[i] != '.' || i == len(nombre)-1 {
		return ""
	}
	return nombre[i:]
}

// archivoCarpeta es una de las carpetas conocidas; cualquier otra cosa va a "general".
func archivoCarpeta(carpeta string) string {
	switch carpeta {
	case "vehiculos", "conductores", "usuarios", "productos":
		return carpeta
	}
	return "general"
}
