package servicios

import (
	"context"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"unicode/utf16"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"golang.org/x/text/collate"
	"golang.org/x/text/language"

	"app/models"
	"app/support/errores"
	"app/support/net"
	"app/tiemporeal"
)

// Proveedores (ProveedorService en .NET). El documento no se repite; si no se elige el tipo (importación) se
// deduce del largo, así un código interno de 8 dígitos no termina como DNI.

type ProveedorDatos struct {
	Documento       string  `json:"documento"`
	TipoDoc         *string `json:"tipoDoc"`
	Nombre          string  `json:"nombre"`
	NombreComercial *string `json:"nombreComercial"`
	Direccion       *string `json:"direccion"`
	Departamento    *string `json:"departamento"`
	Provincia       *string `json:"provincia"`
	Distrito        *string `json:"distrito"`
	Telefono        *string `json:"telefono"`
	Telefono2       *string `json:"telefono2"`
	Email           *string `json:"email"`
	Rubro           *string `json:"rubro"`
	// Activo solo cuenta al editar; si no viene queda en false, igual que en .NET.
	Activo bool `json:"activo"`
}

type ImportarProveedores struct {
	Filas                []ProveedorDatos `json:"filas"`
	ActualizarExistentes bool             `json:"actualizarExistentes"`
}

// ResultadoImportacion es ImportarResponse: qué pasó con cada fila del archivo.
type ResultadoImportacion struct {
	Creados      int                `json:"creados"`
	Actualizados int                `json:"actualizados"`
	Omitidos     int                `json:"omitidos"`
	Errores      []ErrorDeImportado `json:"errores"`
}

type ErrorDeImportado struct {
	Fila      int    `json:"fila"`
	Documento string `json:"documento"`
	Motivo    string `json:"motivo"`
}

type ProveedorRespuesta struct {
	ID              int64     `json:"id"`
	Codigo          string    `json:"codigo"`
	Documento       string    `json:"documento"`
	TipoDoc         string    `json:"tipoDoc"`
	Nombre          string    `json:"nombre"`
	NombreComercial *string   `json:"nombreComercial"`
	Direccion       *string   `json:"direccion"`
	Departamento    *string   `json:"departamento"`
	Provincia       *string   `json:"provincia"`
	Distrito        *string   `json:"distrito"`
	Telefono        *string   `json:"telefono"`
	Telefono2       *string   `json:"telefono2"`
	Email           *string   `json:"email"`
	Rubro           *string   `json:"rubro"`
	Activo          bool      `json:"activo"`
	FechaCreacion   net.Fecha `json:"fechaCreacion"`
}

var (
	proveedorDocumento = regexp.MustCompile(`^[0-9]{3,15}$`)
	proveedorEsCorreo  = regexp.MustCompile(`^[^@\s]+@[^@\s]+\.[^@\s]+$`)
)

// Proveedores devuelve también los inactivos: si no, uno desactivado desaparece de la pantalla y ya no hay
// forma de reactivarlo.
func Proveedores(ctx context.Context) ([]ProveedorRespuesta, error) {
	lista, err := db.Select[models.Proveedor](ctx, "select * from Proveedores")
	if err != nil {
		return nil, err
	}
	orden := collate.New(language.Spanish)
	slices.SortStableFunc(lista, func(a, b models.Proveedor) int {
		if a.Activo != b.Activo {
			if a.Activo {
				return -1
			}
			return 1
		}
		return orden.CompareString(a.Nombre, b.Nombre)
	})
	respuesta := make([]ProveedorRespuesta, len(lista))
	for i, p := range lista {
		respuesta[i] = proveedorRespuesta(p)
	}
	return respuesta, nil
}

func Proveedor(ctx context.Context, id int64) (ProveedorRespuesta, error) {
	p, err := proveedorOError(ctx, id)
	if err != nil {
		return ProveedorRespuesta{}, err
	}
	return proveedorRespuesta(p), nil
}

func CrearProveedor(ctx context.Context, d ProveedorDatos) (ProveedorRespuesta, error) {
	if err := errores.Validar(d.problemas()...); err != nil {
		return ProveedorRespuesta{}, err
	}
	if err := proveedorDocumentoLibre(ctx, d.Documento, 0); err != nil {
		return ProveedorRespuesta{}, err
	}
	p := models.Proveedor{Activo: true, FechaCreacion: net.Ahora()}
	proveedorAplicar(&p, d)
	if err := model.Create(ctx, &p); err != nil {
		return ProveedorRespuesta{}, err
	}
	r := proveedorRespuesta(p)
	tiemporeal.Avisar("proveedores", "creado", r)
	return r, nil
}

func EditarProveedor(ctx context.Context, id int64, d ProveedorDatos) (ProveedorRespuesta, error) {
	if err := errores.Validar(d.problemas()...); err != nil {
		return ProveedorRespuesta{}, err
	}
	p, err := proveedorOError(ctx, id)
	if err != nil {
		return ProveedorRespuesta{}, err
	}
	if err := proveedorDocumentoLibre(ctx, d.Documento, id); err != nil {
		return ProveedorRespuesta{}, err
	}
	proveedorAplicar(&p, d)
	p.Activo = d.Activo
	if err := model.Save(ctx, &p); err != nil {
		return ProveedorRespuesta{}, err
	}
	r := proveedorRespuesta(p)
	tiemporeal.Avisar("proveedores", "actualizado", r)
	return r, nil
}

func CambiarEstadoProveedor(ctx context.Context, id int64, activo bool) (ProveedorRespuesta, error) {
	p, err := proveedorOError(ctx, id)
	if err != nil {
		return ProveedorRespuesta{}, err
	}
	if p.Activo != activo {
		p.Activo = activo
		if err := model.Save(ctx, &p); err != nil {
			return ProveedorRespuesta{}, err
		}
		tiemporeal.Avisar("proveedores", "estado", proveedorRespuesta(p))
	}
	return proveedorRespuesta(p), nil
}

func EliminarProveedor(ctx context.Context, id int64) error {
	p, err := proveedorOError(ctx, id)
	if err != nil {
		return err
	}
	if err := model.Delete(ctx, &p); err != nil {
		return err
	}
	tiemporeal.Avisar("proveedores", "eliminado", map[string]int64{"id": id})
	return nil
}

// ImportarProveedoresDeArchivo da de alta fila por fila: las válidas se guardan aunque otras fallen.
func ImportarProveedoresDeArchivo(ctx context.Context, pedido ImportarProveedores) (ResultadoImportacion, error) {
	resultado := ResultadoImportacion{Errores: []ErrorDeImportado{}}
	omitir := func(fila int, documento, motivo string) {
		resultado.Omitidos++
		resultado.Errores = append(resultado.Errores, ErrorDeImportado{Fila: fila, Documento: documento, Motivo: motivo})
	}
	vistos := map[string]bool{}

	for i, fila := range pedido.Filas {
		numero := i + 1
		documento := strings.TrimSpace(fila.Documento)

		// Se limpia antes de validar: el archivo trae el rubro en la columna de correo y celdas con "NULL".
		fila = proveedorNormalizar(fila)
		if problemas := slices.DeleteFunc(fila.problemas(), func(p string) bool { return p == "" }); len(problemas) > 0 {
			omitir(numero, documento, strings.Join(problemas, " "))
			continue
		}
		if vistos[documento] {
			omitir(numero, documento, "El documento se repite dentro del archivo")
			continue
		}
		vistos[documento] = true

		existentes, err := db.Select[models.Proveedor](ctx, "select * from Proveedores where Documento = ? limit 1", documento)
		if err != nil {
			return resultado, err
		}
		if len(existentes) > 0 {
			if !pedido.ActualizarExistentes {
				omitir(numero, documento, "Ya existe un proveedor con ese documento")
				continue
			}
			existente := existentes[0]
			proveedorAplicar(&existente, fila)
			existente.Activo = true
			if err := model.Save(ctx, &existente); err != nil {
				return resultado, err
			}
			resultado.Actualizados++
			continue
		}

		p := models.Proveedor{Activo: true, FechaCreacion: net.Ahora()}
		proveedorAplicar(&p, fila)
		if err := model.Create(ctx, &p); err != nil {
			return resultado, err
		}
		resultado.Creados++
	}

	if resultado.Creados > 0 || resultado.Actualizados > 0 {
		tiemporeal.Avisar("proveedores", "importado", resultado)
	}
	return resultado, nil
}

// problemas son las reglas de ProveedorValidator, en el mismo orden y con los mismos mensajes.
func (d ProveedorDatos) problemas() []string {
	tipo := ""
	if d.TipoDoc != nil {
		tipo = *d.TipoDoc
	}
	largoDoc := len(utf16.Encode([]rune(d.Documento)))
	return []string{
		errores.Si(strings.TrimSpace(d.Documento) == "", "Falta el documento"),
		errores.Si(!proveedorDocumento.MatchString(d.Documento), "El documento debe tener entre 3 y 15 dígitos"),
		errores.Si(d.TipoDoc != nil && !slices.Contains([]string{"DNI", "RUC", "CODIGO"}, tipo), "Tipo de documento no válido"),
		errores.Si(tipo == "DNI" && largoDoc != 8, "El DNI debe tener 8 dígitos"),
		errores.Si(tipo == "RUC" && largoDoc != 11, "El RUC debe tener 11 dígitos"),
		errores.Si(strings.TrimSpace(d.Nombre) == "", "Falta la razón social"),
		catalogoMaximo("Nombre", d.Nombre, 200),
		catalogoMaximoNulo("Nombre Comercial", d.NombreComercial, 150),
		catalogoMaximoNulo("Direccion", d.Direccion, 250),
		catalogoMaximoNulo("Departamento", d.Departamento, 80),
		catalogoMaximoNulo("Provincia", d.Provincia, 80),
		catalogoMaximoNulo("Distrito", d.Distrito, 80),
		catalogoMaximoNulo("Telefono", d.Telefono, 40),
		catalogoMaximoNulo("Telefono2", d.Telefono2, 40),
		catalogoMaximoNulo("Rubro", d.Rubro, 120),
		proveedorEmailValido(d.Email),
		catalogoMaximoNulo("Email", d.Email, 100),
	}
}

// proveedorEmailValido es el EmailAddress() de FluentValidation: una sola arroba, ni al principio ni al final.
func proveedorEmailValido(email *string) string {
	if email == nil || strings.TrimSpace(*email) == "" {
		return ""
	}
	v := *email
	i := strings.Index(v, "@")
	if i > 0 && i != len(v)-1 && i == strings.LastIndex(v, "@") {
		return ""
	}
	return "'Email' no es una dirección de correo electrónico válida."
}

func proveedorNormalizar(d ProveedorDatos) ProveedorDatos {
	d.Documento = strings.TrimSpace(d.Documento)
	d.Nombre = strings.TrimSpace(d.Nombre)
	d.NombreComercial = proveedorLimpiar(d.NombreComercial)
	d.Direccion = proveedorLimpiar(d.Direccion)
	d.Departamento = proveedorLimpiar(d.Departamento)
	d.Provincia = proveedorLimpiar(d.Provincia)
	d.Distrito = proveedorLimpiar(d.Distrito)
	d.Telefono = proveedorLimpiar(d.Telefono)
	d.Telefono2 = proveedorLimpiar(d.Telefono2)
	d.Rubro = proveedorLimpiar(d.Rubro)
	d.Email, d.Rubro = proveedorSepararCorreo(proveedorLimpiar(d.Email), d.Rubro)
	return d
}

func proveedorAplicar(p *models.Proveedor, d ProveedorDatos) {
	p.Documento = strings.TrimSpace(d.Documento)
	if d.TipoDoc == nil || strings.TrimSpace(*d.TipoDoc) == "" {
		p.TipoDoc = proveedorTipoDocumento(p.Documento)
	} else {
		p.TipoDoc = strings.ToUpper(strings.TrimSpace(*d.TipoDoc))
	}
	p.Nombre = strings.TrimSpace(d.Nombre)
	p.NombreComercial = proveedorLimpiar(d.NombreComercial)
	p.Direccion = proveedorLimpiar(d.Direccion)
	p.Departamento = proveedorLimpiar(d.Departamento)
	p.Provincia = proveedorLimpiar(d.Provincia)
	p.Distrito = proveedorLimpiar(d.Distrito)
	p.Telefono = proveedorLimpiar(d.Telefono)
	p.Telefono2 = proveedorLimpiar(d.Telefono2)
	p.Rubro = proveedorLimpiar(d.Rubro)
	p.Email, p.Rubro = proveedorSepararCorreo(proveedorLimpiar(d.Email), p.Rubro)
}

// proveedorSepararCorreo deja en Email solo lo que es un correo; lo demás pasa a Rubro si estaba vacío.
func proveedorSepararCorreo(email, rubro *string) (*string, *string) {
	if email != nil && !proveedorEsCorreo.MatchString(*email) {
		if rubro == nil {
			rubro = email
		}
		return nil, rubro
	}
	return email, rubro
}

// proveedorLimpiar recorta y deja en nulo lo vacío y el texto "NULL" que traen algunos archivos.
func proveedorLimpiar(texto *string) *string {
	limpio := limpiar(texto)
	if limpio != nil && strings.EqualFold(*limpio, "NULL") {
		return nil
	}
	return limpio
}

// proveedorTipoDocumento deduce el tipo del largo del número: 8 dígitos es DNI, 11 es RUC y cualquier otro largo es
// un código interno del negocio.
func proveedorTipoDocumento(documento string) string {
	switch len(utf16.Encode([]rune(strings.TrimSpace(documento)))) {
	case 8:
		return "DNI"
	case 11:
		return "RUC"
	}
	return "CODIGO"
}

func proveedorDocumentoLibre(ctx context.Context, documento string, excepto int64) error {
	n, err := db.SelectOne[int64](ctx, "select count(*) from Proveedores where Documento = ? and Id <> ?", documento, excepto)
	if err != nil {
		return err
	}
	if n > 0 {
		return errores.Conflicto("Ya existe un proveedor con ese documento")
	}
	return nil
}

func proveedorOError(ctx context.Context, id int64) (models.Proveedor, error) {
	lista, err := db.Select[models.Proveedor](ctx, "select * from Proveedores where Id = ?", id)
	if err != nil {
		return models.Proveedor{}, err
	}
	if len(lista) == 0 {
		return models.Proveedor{}, errores.NoEncontrado("Proveedor no encontrado")
	}
	return lista[0], nil
}

func proveedorRespuesta(p models.Proveedor) ProveedorRespuesta {
	return ProveedorRespuesta{ID: p.ID, Codigo: fmt.Sprintf("PRV%05d", p.ID), Documento: p.Documento, TipoDoc: p.TipoDoc,
		Nombre: p.Nombre, NombreComercial: p.NombreComercial, Direccion: p.Direccion, Departamento: p.Departamento,
		Provincia: p.Provincia, Distrito: p.Distrito, Telefono: p.Telefono, Telefono2: p.Telefono2, Email: p.Email,
		Rubro: p.Rubro, Activo: p.Activo, FechaCreacion: p.FechaCreacion}
}
