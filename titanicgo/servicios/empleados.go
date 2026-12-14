package servicios

// Empleados: el maestro de las personas que trabajan en el negocio. Es la ficha, no la
// cuenta de acceso: hay empleados sin usuario y usuarios sin empleado, y el que se va se desactiva sin borrarse.

import (
	"context"
	"regexp"
	"sort"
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

type EmpleadoDatos struct {
	Documento     string       `json:"documento"`
	TipoDoc       *string      `json:"tipoDoc"`
	Nombres       string       `json:"nombres"`
	Apellidos     string       `json:"apellidos"`
	Telefono      *string      `json:"telefono"`
	Email         *string      `json:"email"`
	Direccion     *string      `json:"direccion"`
	Cargo         *string      `json:"cargo"`
	Area          *string      `json:"area"`
	FechaIngreso  *net.Fecha   `json:"fechaIngreso"`
	FechaCese     *net.Fecha   `json:"fechaCese"`
	SueldoSemanal *net.Decimal `json:"sueldoSemanal"`
	Observacion   *string      `json:"observacion"`
	// Activo solo lo lee la edición; al crear, la ficha nace activa.
	Activo bool `json:"activo"`
}

type EmpleadoRespuesta struct {
	ID             int64        `json:"id"`
	Documento      string       `json:"documento"`
	TipoDoc        string       `json:"tipoDoc"`
	Nombres        string       `json:"nombres"`
	Apellidos      string       `json:"apellidos"`
	NombreCompleto string       `json:"nombreCompleto"`
	Telefono       *string      `json:"telefono"`
	Email          *string      `json:"email"`
	Direccion      *string      `json:"direccion"`
	Cargo          *string      `json:"cargo"`
	Area           *string      `json:"area"`
	FechaIngreso   *net.Fecha   `json:"fechaIngreso"`
	FechaCese      *net.Fecha   `json:"fechaCese"`
	SueldoSemanal  *net.Decimal `json:"sueldoSemanal"`
	Observacion    *string      `json:"observacion"`
	Activo         bool         `json:"activo"`
	FechaCreacion  net.Fecha    `json:"fechaCreacion"`
	UsuarioID      *int64       `json:"usuarioId"`
	Usuario        *string      `json:"usuario"`
}

// EmpleadoOpcion es lo justo para elegir un empleado al crear un usuario.
type EmpleadoOpcion struct {
	ID             int64   `json:"id"`
	Documento      string  `json:"documento"`
	TipoDoc        string  `json:"tipoDoc"`
	NombreCompleto string  `json:"nombreCompleto"`
	Cargo          *string `json:"cargo"`
	Email          *string `json:"email"`
	UsuarioID      *int64  `json:"usuarioId"`
}

type empleadoUsuario struct {
	EmpleadoID int64  `db:"EmpleadoId"`
	ID         int64  `db:"Id"`
	Nombre     string `db:"Nombre"`
}

type empleadoAviso struct {
	ID int64 `json:"id"`
}

var empleadoDocumento = regexp.MustCompile(`^[0-9A-Za-z-]{3,15}$`)

// EmpleadoNombreCompleto es "Nombres Apellidos", como se lo nombra en una lista.
func EmpleadoNombreCompleto(nombres, apellidos string) string {
	return strings.TrimSpace(nombres + " " + apellidos)
}

// Empleados son todos, también los inactivos (si desaparecieran no habría cómo reactivarlos): primero los activos
// y luego por apellidos y nombres.
func Empleados(ctx context.Context) ([]EmpleadoRespuesta, error) {
	lista, err := db.Select[models.Empleado](ctx, "select * from Empleados")
	if err != nil {
		return nil, err
	}
	usuarios, err := empleadoUsuarios(ctx)
	if err != nil {
		return nil, err
	}
	cultura := collate.New(language.Spanish)
	sort.SliceStable(lista, func(i, j int) bool {
		a, b := lista[i], lista[j]
		if a.Activo != b.Activo {
			return a.Activo
		}
		if c := cultura.CompareString(a.Apellidos, b.Apellidos); c != 0 {
			return c < 0
		}
		return cultura.CompareString(a.Nombres, b.Nombres) < 0
	})
	respuesta := make([]EmpleadoRespuesta, len(lista))
	for i, e := range lista {
		respuesta[i] = empleadoRespuesta(e, usuarios)
	}
	return respuesta, nil
}

func Empleado(ctx context.Context, id int64) (EmpleadoRespuesta, error) {
	e, err := empleadoBuscar(ctx, id)
	if err != nil {
		return EmpleadoRespuesta{}, err
	}
	usuarios, err := empleadoUsuarios(ctx)
	if err != nil {
		return EmpleadoRespuesta{}, err
	}
	return empleadoRespuesta(e, usuarios), nil
}

// EmpleadoOpciones son los activos, con quien ya tiene cuenta marcado en vez de escondido: al editar un usuario su
// propio empleado tiene que seguir en la lista.
func EmpleadoOpciones(ctx context.Context) ([]EmpleadoOpcion, error) {
	lista, err := db.Select[models.Empleado](ctx, "select * from Empleados where Activo = 1")
	if err != nil {
		return nil, err
	}
	usuarios, err := empleadoUsuarios(ctx)
	if err != nil {
		return nil, err
	}
	cultura := collate.New(language.Spanish)
	sort.SliceStable(lista, func(i, j int) bool {
		if c := cultura.CompareString(lista[i].Apellidos, lista[j].Apellidos); c != 0 {
			return c < 0
		}
		return cultura.CompareString(lista[i].Nombres, lista[j].Nombres) < 0
	})
	opciones := make([]EmpleadoOpcion, len(lista))
	for i, e := range lista {
		o := EmpleadoOpcion{ID: e.ID, Documento: e.Documento, TipoDoc: e.TipoDoc,
			NombreCompleto: EmpleadoNombreCompleto(e.Nombres, e.Apellidos), Cargo: e.Cargo, Email: e.Email}
		if u, ok := usuarios[e.ID]; ok {
			o.UsuarioID = &u.ID
		}
		opciones[i] = o
	}
	return opciones, nil
}

func CrearEmpleado(ctx context.Context, d EmpleadoDatos) (EmpleadoRespuesta, error) {
	if err := empleadoValidar(d); err != nil {
		return EmpleadoRespuesta{}, err
	}
	if err := empleadoDocumentoLibre(ctx, strings.TrimSpace(d.Documento), 0); err != nil {
		return EmpleadoRespuesta{}, err
	}
	empleado := models.Empleado{Activo: true, FechaCreacion: net.Ahora()}
	empleadoAplicar(&empleado, d)
	// La respuesta es la ficha tal como se armó (con el sueldo como llegó y la fecha de alta recién hecha), no
	// como vuelve a leerse de la base.
	enMemoria := empleado
	if err := model.Create(ctx, &empleado); err != nil {
		return EmpleadoRespuesta{}, err
	}
	enMemoria.ID = empleado.ID
	respuesta := empleadoRespuesta(enMemoria, nil)
	tiemporeal.Avisar("empleados", "creado", respuesta)
	return respuesta, nil
}

func EditarEmpleado(ctx context.Context, id int64, d EmpleadoDatos) (EmpleadoRespuesta, error) {
	if err := empleadoValidar(d); err != nil {
		return EmpleadoRespuesta{}, err
	}
	empleado, err := empleadoBuscar(ctx, id)
	if err != nil {
		return EmpleadoRespuesta{}, err
	}
	if err := empleadoDocumentoLibre(ctx, strings.TrimSpace(d.Documento), id); err != nil {
		return EmpleadoRespuesta{}, err
	}
	empleadoAplicar(&empleado, d)
	empleado.Activo = d.Activo
	enMemoria := empleado
	if err := model.Save(ctx, &empleado); err != nil {
		return EmpleadoRespuesta{}, err
	}
	usuarios, err := empleadoUsuarios(ctx)
	if err != nil {
		return EmpleadoRespuesta{}, err
	}
	respuesta := empleadoRespuesta(enMemoria, usuarios)
	tiemporeal.Avisar("empleados", "actualizado", respuesta)
	return respuesta, nil
}

// CambiarEstadoEmpleado activa o desactiva la ficha. Si ya estaba así, no guarda ni avisa.
func CambiarEstadoEmpleado(ctx context.Context, id int64, activo bool) (EmpleadoRespuesta, error) {
	empleado, err := empleadoBuscar(ctx, id)
	if err != nil {
		return EmpleadoRespuesta{}, err
	}
	if empleado.Activo != activo {
		empleado.Activo = activo
		if err := model.Save(ctx, &empleado); err != nil {
			return EmpleadoRespuesta{}, err
		}
		tiemporeal.Avisar("empleados", "estado", empleadoRespuesta(empleado, nil))
	}
	usuarios, err := empleadoUsuarios(ctx)
	if err != nil {
		return EmpleadoRespuesta{}, err
	}
	return empleadoRespuesta(empleado, usuarios), nil
}

// EliminarEmpleado borra la ficha, salvo que una cuenta la use: quedaría apuntando a una ficha que ya no existe.
func EliminarEmpleado(ctx context.Context, id int64) error {
	empleado, err := empleadoBuscar(ctx, id)
	if err != nil {
		return err
	}
	usuarios, err := db.Select[empleadoUsuario](ctx,
		"select EmpleadoId, Id, Nombre from Usuarios where EmpleadoId = ? limit 1", id)
	if err != nil {
		return err
	}
	if len(usuarios) > 0 {
		return errores.Conflicto("La cuenta de %s usa esta ficha. Quítale el empleado a ese usuario, "+
			"o desactiva la ficha en vez de eliminarla.", usuarios[0].Nombre)
	}
	if err := model.Delete(ctx, &empleado); err != nil {
		return err
	}
	tiemporeal.Avisar("empleados", "eliminado", empleadoAviso{id})
	return nil
}

func empleadoBuscar(ctx context.Context, id int64) (models.Empleado, error) {
	lista, err := db.Select[models.Empleado](ctx, "select * from Empleados where Id = ?", id)
	if err != nil {
		return models.Empleado{}, err
	}
	if len(lista) == 0 {
		return models.Empleado{}, errores.NoEncontrado("No existe el empleado %d", id)
	}
	return lista[0], nil
}

// empleadoUsuarios es, de una sola consulta, la cuenta enlazada a cada ficha.
func empleadoUsuarios(ctx context.Context) (map[int64]empleadoUsuario, error) {
	filas, err := db.Select[empleadoUsuario](ctx,
		"select EmpleadoId, Id, Nombre from Usuarios where EmpleadoId is not null")
	if err != nil {
		return nil, err
	}
	m := make(map[int64]empleadoUsuario, len(filas))
	for _, f := range filas {
		m[f.EmpleadoID] = f
	}
	return m, nil
}

func empleadoDocumentoLibre(ctx context.Context, documento string, excepto int64) error {
	filas, err := db.Select[struct {
		N int64 `db:"N"`
	}](ctx, "select count(*) as N from Empleados where Documento = ? and Id <> ?", documento, excepto)
	if err != nil {
		return err
	}
	if filas[0].N > 0 {
		return errores.Conflicto("Ya existe un empleado con ese documento")
	}
	return nil
}

func empleadoValidar(d EmpleadoDatos) error {
	problemas := []string{
		errores.Si(strings.TrimSpace(d.Documento) == "", "Falta el documento"),
		errores.Si(!empleadoDocumento.MatchString(d.Documento), "El documento tiene entre 3 y 15 caracteres"),
		errores.Si(d.TipoDoc != nil && *d.TipoDoc != "DNI" && *d.TipoDoc != "CODIGO", "Tipo de documento no válido"),
		errores.Si(d.TipoDoc != nil && *d.TipoDoc == "DNI" && largoUtf16(d.Documento) != 8, "El DNI debe tener 8 dígitos"),
		errores.Si(strings.TrimSpace(d.Nombres) == "", "Faltan los nombres"),
		catalogoMaximo("Nombres", d.Nombres, 100),
		errores.Si(strings.TrimSpace(d.Apellidos) == "", "Faltan los apellidos"),
		catalogoMaximo("Apellidos", d.Apellidos, 100),
		catalogoMaximoNulo("Telefono", d.Telefono, 40),
		catalogoMaximoNulo("Direccion", d.Direccion, 250),
		catalogoMaximoNulo("Cargo", d.Cargo, 80),
		catalogoMaximoNulo("Area", d.Area, 80),
		catalogoMaximoNulo("Observacion", d.Observacion, 500),
	}
	if d.Email != nil && strings.TrimSpace(*d.Email) != "" {
		e := *d.Email
		i := strings.Index(e, "@")
		problemas = append(problemas, errores.Si(!(i > 0 && i != len(e)-1 && i == strings.LastIndex(e, "@")),
			"'Email' no es una dirección de correo electrónico válida."))
	}
	problemas = append(problemas,
		catalogoMaximoNulo("Email", d.Email, 100),
		errores.Si(d.SueldoSemanal != nil && d.SueldoSemanal.Signo() < 0, "El sueldo semanal no puede ser negativo"),
		errores.Si(d.FechaIngreso != nil && d.FechaCese != nil && d.FechaCese.Before(d.FechaIngreso.Time),
			"La fecha de cese no puede ser anterior a la de ingreso"),
	)
	return errores.Validar(problemas...)
}

func empleadoAplicar(e *models.Empleado, d EmpleadoDatos) {
	e.Documento = strings.TrimSpace(d.Documento)
	// El tipo elegido manda; sin tipo se deduce del largo, igual que en clientes y proveedores.
	if d.TipoDoc == nil {
		e.TipoDoc = empleadoDeducirTipo(e.Documento)
	} else {
		e.TipoDoc = *d.TipoDoc
	}
	e.Nombres = strings.TrimSpace(d.Nombres)
	e.Apellidos = strings.TrimSpace(d.Apellidos)
	e.Telefono = empleadoLimpiar(d.Telefono)
	e.Email = empleadoLimpiar(d.Email)
	e.Direccion = empleadoLimpiar(d.Direccion)
	e.Cargo = empleadoLimpiar(d.Cargo)
	e.Area = empleadoLimpiar(d.Area)
	e.FechaIngreso = d.FechaIngreso
	e.FechaCese = d.FechaCese
	e.SueldoSemanal = nil
	if d.SueldoSemanal != nil {
		s := d.SueldoSemanal.Redondear(2)
		e.SueldoSemanal = &s
	}
	e.Observacion = empleadoLimpiar(d.Observacion)
}

func empleadoDeducirTipo(documento string) string {
	switch len(utf16.Encode([]rune(strings.TrimSpace(documento)))) {
	case 8:
		return "DNI"
	case 11:
		return "RUC"
	}
	return "CODIGO"
}

// empleadoLimpiar: en blanco es nulo; si no, sin espacios a los lados.
func empleadoLimpiar(s *string) *string {
	if s == nil || strings.TrimSpace(*s) == "" {
		return nil
	}
	t := strings.TrimSpace(*s)
	return &t
}

func empleadoRespuesta(e models.Empleado, usuarios map[int64]empleadoUsuario) EmpleadoRespuesta {
	r := EmpleadoRespuesta{
		ID: e.ID, Documento: e.Documento, TipoDoc: e.TipoDoc, Nombres: e.Nombres, Apellidos: e.Apellidos,
		NombreCompleto: EmpleadoNombreCompleto(e.Nombres, e.Apellidos),
		Telefono:       e.Telefono, Email: e.Email, Direccion: e.Direccion, Cargo: e.Cargo, Area: e.Area,
		FechaIngreso: e.FechaIngreso, FechaCese: e.FechaCese, SueldoSemanal: e.SueldoSemanal,
		Observacion: e.Observacion, Activo: e.Activo, FechaCreacion: e.FechaCreacion,
	}
	if u, ok := usuarios[e.ID]; ok {
		id, nombre := u.ID, u.Nombre
		r.UsuarioID, r.Usuario = &id, &nombre
	}
	return r
}
