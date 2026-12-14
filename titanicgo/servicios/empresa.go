package servicios

// Empresa emisora (EmpresaService de .NET):
//
//   - Pueden registrarse varias, pero solo UNA está activa; la primera que se registra queda activa siempre.
//   - Activar una apaga a la anterior en una sola transacción; la activa no se apaga directamente.
//   - Habilitada es otra cosa que Activa: una deshabilitada se retira sin borrarla y no se puede activar.
//   - La activa no se puede deshabilitar ni eliminar.
//
// La clave SOL y el certificado nunca salen en las respuestas: solo si los tiene.

import (
	"context"
	"errors"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode/utf16"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/sunat"
	"app/support/errores"
	"app/support/net"
	"app/tiemporeal"
)

var errSinLlaveCifrado = errors.New("falta FACTURACION_CLAVE_CIFRADO (o JWT_KEY) para cifrar los certificados")

type EmpresaDatos struct {
	RazonSocial        string  `json:"razonSocial"`
	NombreComercial    string  `json:"nombreComercial"`
	Ruc                string  `json:"ruc"`
	Direccion          *string `json:"direccion"`
	Departamento       *string `json:"departamento"`
	Provincia          *string `json:"provincia"`
	Distrito           *string `json:"distrito"`
	Telefono           *string `json:"telefono"`
	Email              *string `json:"email"`
	SitioWeb           *string `json:"sitioWeb"`
	RepresentanteLegal *string `json:"representanteLegal"`
	Ubigeo             *string `json:"ubigeo"`
	UsuarioSol         *string `json:"usuarioSol"`
	ClaveSol           *string `json:"claveSol"`
	ModoPrueba         *bool   `json:"modoPrueba"`
	WhatsAppAutomatico bool    `json:"whatsAppAutomatico"`
	WhatsAppPlantilla  *string `json:"whatsAppPlantilla"`
	Activa             bool    `json:"activa"`
}

type EmpresaRespuesta struct {
	ID                 int64      `json:"id"`
	RazonSocial        string     `json:"razonSocial"`
	NombreComercial    string     `json:"nombreComercial"`
	Ruc                string     `json:"ruc"`
	Direccion          *string    `json:"direccion"`
	Departamento       *string    `json:"departamento"`
	Provincia          *string    `json:"provincia"`
	Distrito           *string    `json:"distrito"`
	Telefono           *string    `json:"telefono"`
	Email              *string    `json:"email"`
	SitioWeb           *string    `json:"sitioWeb"`
	RepresentanteLegal *string    `json:"representanteLegal"`
	Activa             bool       `json:"activa"`
	Habilitada         bool       `json:"habilitada"`
	Ubigeo             *string    `json:"ubigeo"`
	UsuarioSol         *string    `json:"usuarioSol"`
	TieneClaveSol      bool       `json:"tieneClaveSol"`
	ModoPrueba         bool       `json:"modoPrueba"`
	CertificadoTitular *string    `json:"certificadoTitular"`
	TieneCertificado   bool       `json:"tieneCertificado"`
	CertificadoVenceEl *net.Fecha `json:"certificadoVenceEl"`
	CertificadoVencido bool       `json:"certificadoVencido"`
	WhatsAppAutomatico bool       `json:"whatsAppAutomatico"`
	WhatsAppPlantilla  *string    `json:"whatsAppPlantilla"`
	FechaCreacion      net.Fecha  `json:"fechaCreacion"`
}

type CertificadoSubido struct {
	Mensaje      string           `json:"mensaje"`
	Advertencias []string         `json:"advertencias"`
	Empresa      EmpresaRespuesta `json:"empresa"`
}

func Empresas(ctx context.Context) ([]EmpresaRespuesta, error) {
	lista, err := db.Select[models.Empresa](ctx, "select * from Empresas order by Activa desc, RazonSocial, Id")
	if err != nil {
		return nil, err
	}
	respuestas := make([]EmpresaRespuesta, len(lista))
	for i, e := range lista {
		respuestas[i] = empresaRespuesta(e)
	}
	return respuestas, nil
}

func Empresa(ctx context.Context, id int64) (EmpresaRespuesta, error) {
	e, err := empresaOError(ctx, id)
	if err != nil {
		return EmpresaRespuesta{}, err
	}
	return empresaRespuesta(e), nil
}

func EmpresaActiva(ctx context.Context) (EmpresaRespuesta, error) {
	lista, err := db.Select[models.Empresa](ctx, "select * from Empresas where Activa = 1 order by Id limit 1")
	if err != nil {
		return EmpresaRespuesta{}, err
	}
	if len(lista) == 0 {
		return EmpresaRespuesta{}, errores.NoEncontrado("No hay una empresa activa configurada")
	}
	return empresaRespuesta(lista[0]), nil
}

func CrearEmpresa(ctx context.Context, d EmpresaDatos) (EmpresaRespuesta, error) {
	if err := d.validar(); err != nil {
		return EmpresaRespuesta{}, err
	}
	if err := empresaRucLibre(ctx, d.Ruc, 0); err != nil {
		return EmpresaRespuesta{}, err
	}
	hay, err := db.SelectOne[int](ctx, "select count(*) from Empresas")
	if err != nil {
		return EmpresaRespuesta{}, err
	}

	creada := net.Ahora()
	e := models.Empresa{Habilitada: true, FechaCreacion: creada}
	d.aplicar(&e)
	e.ClaveSol = limpiar(d.ClaveSol)
	if err := model.Create(ctx, &e); err != nil {
		return EmpresaRespuesta{}, err
	}
	e.FechaCreacion = creada
	if hay == 0 || d.Activa {
		if err := empresaActivar(ctx, e.ID); err != nil {
			return EmpresaRespuesta{}, err
		}
		e.Activa = true
	}
	r := empresaRespuesta(e)
	tiemporeal.Avisar("empresas", "creado", r)
	return r, nil
}

func EditarEmpresa(ctx context.Context, id int64, d EmpresaDatos) (EmpresaRespuesta, error) {
	if err := d.validar(); err != nil {
		return EmpresaRespuesta{}, err
	}
	e, err := empresaOError(ctx, id)
	if err != nil {
		return EmpresaRespuesta{}, err
	}
	if err := empresaRucLibre(ctx, d.Ruc, id); err != nil {
		return EmpresaRespuesta{}, err
	}
	// Apagar la activa dejaría al sistema sin empresa: se cambia activando otra.
	if e.Activa && !d.Activa {
		return EmpresaRespuesta{}, errores.Invalido("No se puede desactivar la empresa activa. Activa otra empresa para reemplazarla")
	}

	d.aplicar(&e)
	// La clave no vuelve al formulario: vacía significa "dejar la que está".
	if d.ClaveSol != nil && strings.TrimSpace(*d.ClaveSol) != "" {
		clave := strings.TrimSpace(*d.ClaveSol)
		e.ClaveSol = &clave
	}
	if err := model.Save(ctx, &e); err != nil {
		return EmpresaRespuesta{}, err
	}
	if d.Activa && !e.Activa {
		if err := empresaActivar(ctx, e.ID); err != nil {
			return EmpresaRespuesta{}, err
		}
		e.Activa = true
	}
	r := empresaRespuesta(e)
	tiemporeal.Avisar("empresas", "actualizado", r)
	return r, nil
}

// SubirCertificado revisa el .pem (clave legible, vigencia, de quién es) y lo guarda cifrado en la empresa.
func SubirCertificado(ctx context.Context, id int64, pem string) (CertificadoSubido, error) {
	e, err := empresaOError(ctx, id)
	if err != nil {
		return CertificadoSubido{}, err
	}
	if strings.TrimSpace(pem) == "" || !strings.Contains(pem, "-----BEGIN") {
		return CertificadoSubido{}, errores.Invalido("El archivo no parece un certificado .pem: debe traer la clave privada y el certificado")
	}
	cert, err := sunat.ValidarCertificado(e.Ruc, pem)
	if err != nil {
		return CertificadoSubido{}, errores.Invalido("%s", err.Error())
	}
	protegido, err := protegerSecreto(strings.TrimSpace(pem))
	if err != nil {
		return CertificadoSubido{}, err
	}

	e.CertificadoPem = &protegido
	e.CertificadoTitular = nil
	if strings.TrimSpace(cert.Titular) != "" {
		titular := cert.Titular
		e.CertificadoTitular = &titular
	}
	e.CertificadoVenceEl = nil
	if !cert.VigenteHasta.IsZero() {
		h := cert.VigenteHasta
		e.CertificadoVenceEl = &net.Fecha{Time: time.Date(h.Year(), h.Month(), h.Day(), 0, 0, 0, 0, time.UTC)}
	}
	if err := model.Save(ctx, &e); err != nil {
		return CertificadoSubido{}, err
	}

	r := empresaRespuesta(e)
	tiemporeal.Avisar("empresas", "actualizado", r)
	advertencias := cert.Advertencias
	if advertencias == nil {
		advertencias = []string{}
	}
	mensaje := cert.Mensaje
	if mensaje == "" {
		mensaje = "Certificado válido."
	}
	return CertificadoSubido{Mensaje: mensaje, Advertencias: advertencias, Empresa: r}, nil
}

func ActivarEmpresa(ctx context.Context, id int64) (EmpresaRespuesta, error) {
	e, err := empresaOError(ctx, id)
	if err != nil {
		return EmpresaRespuesta{}, err
	}
	if !e.Habilitada {
		return EmpresaRespuesta{}, errores.Invalido("La empresa está deshabilitada. Habilítala antes de activarla")
	}
	if !e.Activa {
		if err := empresaActivar(ctx, e.ID); err != nil {
			return EmpresaRespuesta{}, err
		}
		e.Activa = true
		// El panel recarga toda la lista con este aviso: la que quedó apagada no necesita el suyo.
		tiemporeal.Avisar("empresas", "activado", empresaRespuesta(e))
	}
	return empresaRespuesta(e), nil
}

func CambiarHabilitacionEmpresa(ctx context.Context, id int64, habilitada bool) (EmpresaRespuesta, error) {
	e, err := empresaOError(ctx, id)
	if err != nil {
		return EmpresaRespuesta{}, err
	}
	if e.Activa && !habilitada {
		return EmpresaRespuesta{}, errores.Invalido("No se puede deshabilitar la empresa activa. Activa otra empresa primero")
	}
	if e.Habilitada != habilitada {
		e.Habilitada = habilitada
		if err := model.Save(ctx, &e); err != nil {
			return EmpresaRespuesta{}, err
		}
		tiemporeal.Avisar("empresas", "estado", empresaRespuesta(e))
	}
	return empresaRespuesta(e), nil
}

func EliminarEmpresa(ctx context.Context, id int64) error {
	e, err := empresaOError(ctx, id)
	if err != nil {
		return err
	}
	if e.Activa {
		return errores.Conflicto("No se puede eliminar la empresa activa. Activa otra empresa antes de eliminarla")
	}
	if err := model.Delete(ctx, &e); err != nil {
		return err
	}
	tiemporeal.Avisar("empresas", "eliminado", struct {
		ID int64 `json:"id"`
	}{id})
	return nil
}

// empresaActivar apaga las demás y después enciende la elegida, en dos pasos: el índice único de la tabla no
// admite dos activas ni por un instante.
func empresaActivar(ctx context.Context, id int64) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		otras, err := db.Select[models.Empresa](ctx, "select * from Empresas where Activa = 1 and Id <> ?", id)
		if err != nil {
			return err
		}
		for i := range otras {
			otras[i].Activa = false
			if err := model.Save(ctx, &otras[i]); err != nil {
				return err
			}
		}
		elegida, err := empresaOError(ctx, id)
		if err != nil {
			return err
		}
		elegida.Activa = true
		return model.Save(ctx, &elegida)
	})
}

func empresaOError(ctx context.Context, id int64) (models.Empresa, error) {
	lista, err := db.Select[models.Empresa](ctx, "select * from Empresas where Id = ?", id)
	if err != nil {
		return models.Empresa{}, err
	}
	if len(lista) == 0 {
		return models.Empresa{}, errores.NoEncontrado("Empresa no encontrada")
	}
	return lista[0], nil
}

func empresaRucLibre(ctx context.Context, ruc string, excepto int64) error {
	n, err := db.SelectOne[int](ctx, "select count(*) from Empresas where Ruc = ? and Id <> ?", ruc, excepto)
	if err != nil {
		return err
	}
	if n > 0 {
		return errores.Conflicto("Ya existe una empresa con ese RUC")
	}
	return nil
}

func empresaRespuesta(e models.Empresa) EmpresaRespuesta {
	hoy := time.Now().UTC()
	hoy = time.Date(hoy.Year(), hoy.Month(), hoy.Day(), 0, 0, 0, 0, time.UTC)
	return EmpresaRespuesta{
		ID: e.ID, RazonSocial: e.RazonSocial, NombreComercial: e.NombreComercial, Ruc: e.Ruc, Direccion: e.Direccion,
		Departamento: e.Departamento, Provincia: e.Provincia, Distrito: e.Distrito, Telefono: e.Telefono, Email: e.Email,
		SitioWeb: e.SitioWeb, RepresentanteLegal: e.RepresentanteLegal, Activa: e.Activa, Habilitada: e.Habilitada,
		Ubigeo: e.Ubigeo, UsuarioSol: e.UsuarioSol, TieneClaveSol: e.ClaveSol != nil && *e.ClaveSol != "",
		ModoPrueba: e.ModoPrueba, CertificadoTitular: e.CertificadoTitular,
		TieneCertificado: e.CertificadoPem != nil && *e.CertificadoPem != "", CertificadoVenceEl: e.CertificadoVenceEl,
		CertificadoVencido: e.CertificadoVenceEl != nil && e.CertificadoVenceEl.UTC().Before(hoy),
		WhatsAppAutomatico: e.WhatsAppAutomatico, WhatsAppPlantilla: e.WhatsAppPlantilla, FechaCreacion: e.FechaCreacion,
	}
}

func (d EmpresaDatos) aplicar(e *models.Empresa) {
	e.RazonSocial = d.RazonSocial
	e.NombreComercial = d.NombreComercial
	e.Ruc = d.Ruc
	e.Direccion = d.Direccion
	e.Departamento = d.Departamento
	e.Provincia = d.Provincia
	e.Distrito = d.Distrito
	e.Telefono = d.Telefono
	e.Email = d.Email
	e.SitioWeb = empresaNormalizarWeb(d.SitioWeb)
	e.RepresentanteLegal = d.RepresentanteLegal
	e.Ubigeo = limpiar(d.Ubigeo)
	e.UsuarioSol = limpiar(d.UsuarioSol)
	e.ModoPrueba = d.ModoPrueba == nil || *d.ModoPrueba
	e.WhatsAppAutomatico = d.WhatsAppAutomatico
	e.WhatsAppPlantilla = limpiar(d.WhatsAppPlantilla)
}

// empresaNormalizarWeb guarda el sitio siempre con esquema: "titanicd.pe" queda "https://titanicd.pe".
func empresaNormalizarWeb(web *string) *string {
	limpio := limpiar(web)
	if limpio == nil {
		return nil
	}
	minusculas := strings.ToLower(*limpio)
	if strings.HasPrefix(minusculas, "http://") || strings.HasPrefix(minusculas, "https://") {
		return limpio
	}
	conEsquema := "https://" + *limpio
	return &conEsquema
}

var (
	empresaSoloDigitos = regexp.MustCompile(`^[0-9]+$`)
	empresaUbigeo      = regexp.MustCompile(`^[0-9]{6}$`)
	empresaWeb         = regexp.MustCompile(`^(https?://)?([\p{L}\p{Mn}\p{Nd}\p{Pc}-]+\.)+[\p{L}\p{Mn}\p{Nd}\p{Pc}-]{2,}(/\S*)?$`)
)

// validar son las reglas de EmpresaValidator, en el mismo orden y con los mensajes de FluentValidation.
func (d EmpresaDatos) validar() error {
	vacio := func(s *string) bool { return s == nil || strings.TrimSpace(*s) == "" }
	problemas := []string{
		catalogoNoVacio("Razon Social", d.RazonSocial),
		catalogoMaximo("Razon Social", d.RazonSocial, 200),
		catalogoNoVacio("Nombre Comercial", d.NombreComercial),
		catalogoMaximo("Nombre Comercial", d.NombreComercial, 150),
		catalogoNoVacio("Ruc", d.Ruc),
		empresaLargoExacto("Ruc", d.Ruc, 11),
		errores.Si(!empresaSoloDigitos.MatchString(d.Ruc), "'Ruc' no tiene el formato correcto."),
		catalogoMaximoNulo("Direccion", d.Direccion, 250),
		catalogoMaximoNulo("Telefono", d.Telefono, 20),
		errores.Si(d.Email != nil && *d.Email != "", proveedorEmailValido(d.Email)),
		catalogoMaximoNulo("Email", d.Email, 100),
		catalogoMaximoNulo("Departamento", d.Departamento, 60),
		catalogoMaximoNulo("Provincia", d.Provincia, 60),
		catalogoMaximoNulo("Distrito", d.Distrito, 60),
		catalogoMaximoNulo("Representante Legal", d.RepresentanteLegal, 150),
		errores.Si(!vacio(d.Ubigeo) && !empresaUbigeo.MatchString(*d.Ubigeo), "El ubigeo tiene 6 dígitos"),
		catalogoMaximoNulo("Usuario Sol", d.UsuarioSol, 30),
		catalogoMaximoNulo("Clave Sol", d.ClaveSol, 80),
		catalogoMaximoNulo("Whats App Plantilla", d.WhatsAppPlantilla, 1000),
	}
	if !vacio(d.SitioWeb) {
		problemas = append(problemas,
			catalogoMaximoNulo("Sitio Web", d.SitioWeb, 150),
			errores.Si(!empresaWeb.MatchString(*d.SitioWeb), "El sitio web no tiene un formato válido"))
	}
	return errores.Validar(problemas...)
}

func empresaLargoExacto(campo, valor string, largo int) string {
	n := largoUtf16(valor)
	if n == largo {
		return ""
	}
	return "'" + campo + "' debe tener una longitud de " + itoa(largo) + " caracteres. Actualmente tiene " + itoa(n) + " caracteres."
}

// largoUtf16 es string.Length de .NET: cuenta unidades UTF-16, no runas.
func largoUtf16(s string) int { return len(utf16.Encode([]rune(s))) }

func itoa(n int) string { return strconv.Itoa(n) }
