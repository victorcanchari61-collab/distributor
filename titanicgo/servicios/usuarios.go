package servicios

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"unicode/utf16"

	"go.laravel.com/db"
	"go.laravel.com/event"
	"go.laravel.com/model"

	"app/models"
	"app/sesion"
	"app/support/errores"
	"app/support/net"
	"app/tiemporeal"
)

// Usuarios del sistema (UsuarioService en .NET): alta y edición desde Configuración, y el perfil propio.

type UsuarioDatos struct {
	Nombre        string  `json:"nombre"`
	Email         string  `json:"email"`
	Password      *string `json:"password"`
	Dni           *string `json:"dni"`
	NombreUsuario *string `json:"nombreUsuario"`
	RolID         int64   `json:"rolId"`
	RolIDs        []int64 `json:"rolIds"`
	EmpleadoID    *int64  `json:"empleadoId"`
	// Nil no toca las rutas: un APK anterior que solo conocía una no le borra las demás al guardar.
	RutaIDs *[]int64 `json:"rutaIds"`
	Activo  *bool    `json:"activo"`
}

type PerfilDatos struct {
	Nombre   string  `json:"nombre"`
	Email    string  `json:"email"`
	Dni      *string `json:"dni"`
	Telefono *string `json:"telefono"`
	Foto     *string `json:"foto"`
}

type CambioPassword struct {
	PasswordActual string `json:"passwordActual"`
	PasswordNueva  string `json:"passwordNueva"`
}

type UsuarioRespuesta struct {
	ID            int64     `json:"id"`
	Nombre        string    `json:"nombre"`
	Email         string    `json:"email"`
	Dni           *string   `json:"dni"`
	NombreUsuario *string   `json:"nombreUsuario"`
	Telefono      *string   `json:"telefono"`
	Foto          *string   `json:"foto"`
	RolID         int64     `json:"rolId"`
	Rol           string    `json:"rol"`
	RolIDs        []int64   `json:"rolIds"`
	Roles         []string  `json:"roles"`
	EmpleadoID    *int64    `json:"empleadoId"`
	Empleado      *string   `json:"empleado"`
	RutaIDs       []int64   `json:"rutaIds"`
	Rutas         []string  `json:"rutas"`
	Activo        bool      `json:"activo"`
	FechaCreacion net.Fecha `json:"fechaCreacion"`
}

// usuarioCompleto es el usuario con lo que su respuesta muestra: sus roles (el principal primero), su ficha
// de empleado y sus rutas.
type usuarioCompleto struct {
	models.Usuario
	roles    []models.Rol
	empleado *models.Empleado
	rutas    []models.Ruta
}

func Usuarios(ctx context.Context) ([]UsuarioRespuesta, error) {
	usuarios, err := db.Select[models.Usuario](ctx, "select * from Usuarios order by Activo desc, Nombre")
	if err != nil {
		return nil, err
	}
	lista := make([]UsuarioRespuesta, len(usuarios))
	for i, u := range usuarios {
		c, err := usuarioCargar(ctx, u)
		if err != nil {
			return nil, err
		}
		lista[i] = c.respuesta()
	}
	return lista, nil
}

func Usuario(ctx context.Context, id int64) (UsuarioRespuesta, error) {
	c, err := usuarioOError(ctx, id)
	if err != nil {
		return UsuarioRespuesta{}, err
	}
	return c.respuesta(), nil
}

func CrearUsuario(ctx context.Context, d UsuarioDatos) (UsuarioRespuesta, error) {
	if err := d.validar(true); err != nil {
		return UsuarioRespuesta{}, err
	}
	email, dni, nombreUsuario := limpiar(&d.Email), limpiar(d.Dni), limpiar(d.NombreUsuario)
	if err := usuarioIdentificadoresLibres(ctx, email, dni, nombreUsuario, 0); err != nil {
		return UsuarioRespuesta{}, err
	}
	roles, err := usuarioResolverRoles(ctx, d.RolIDs, d.RolID, nil)
	if err != nil {
		return UsuarioRespuesta{}, err
	}
	empleado, err := usuarioResolverEmpleado(ctx, d.EmpleadoID, 0)
	if err != nil {
		return UsuarioRespuesta{}, err
	}
	var rutas []models.Ruta
	if d.RutaIDs != nil {
		if rutas, err = usuarioResolverRutas(ctx, *d.RutaIDs); err != nil {
			return UsuarioRespuesta{}, err
		}
	}
	hash, err := sesion.Cifrar(texto(d.Password))
	if err != nil {
		return UsuarioRespuesta{}, err
	}

	u := models.Usuario{Nombre: d.Nombre, Email: email, Dni: dni, NombreUsuario: nombreUsuario, RolId: roles[0].ID,
		Activo: true, PasswordHash: hash, FechaCreacion: net.Ahora()}
	if empleado != nil {
		u.EmpleadoId = &empleado.ID
	}
	err = db.Transaction(ctx, func(ctx context.Context) error {
		if err := model.Create(ctx, &u); err != nil {
			return err
		}
		for _, r := range roles[1:] {
			if err := usuarioAgregarRol(ctx, u.ID, r.ID); err != nil {
				return err
			}
		}
		for _, r := range rutas {
			if err := usuarioAgregarRuta(ctx, u.ID, r.ID); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return UsuarioRespuesta{}, err
	}

	resp := usuarioCompleto{Usuario: u, roles: roles, empleado: empleado, rutas: rutas}.respuesta()
	tiemporeal.Avisar("usuarios", "creado", resp)
	return resp, nil
}

func EditarUsuario(ctx context.Context, id int64, d UsuarioDatos) (UsuarioRespuesta, error) {
	if err := d.validar(false); err != nil {
		return UsuarioRespuesta{}, err
	}
	c, err := usuarioOError(ctx, id)
	if err != nil {
		return UsuarioRespuesta{}, err
	}
	email, dni, nombreUsuario := limpiar(&d.Email), limpiar(d.Dni), limpiar(d.NombreUsuario)
	if err := usuarioIdentificadoresLibres(ctx, email, dni, nombreUsuario, id); err != nil {
		return UsuarioRespuesta{}, err
	}
	// Solo se exige rol activo a los que se agregan: si un rol se desactivó después, editar el teléfono del
	// usuario no debería fallar.
	roles, err := usuarioResolverRoles(ctx, d.RolIDs, d.RolID, &c)
	if err != nil {
		return UsuarioRespuesta{}, err
	}
	empleado, err := usuarioResolverEmpleado(ctx, d.EmpleadoID, id)
	if err != nil {
		return UsuarioRespuesta{}, err
	}
	var rutas []models.Ruta
	if d.RutaIDs != nil {
		if rutas, err = usuarioResolverRutas(ctx, *d.RutaIDs); err != nil {
			return UsuarioRespuesta{}, err
		}
	}

	u := c.Usuario
	u.Nombre, u.Email, u.Dni, u.NombreUsuario, u.RolId = d.Nombre, email, dni, nombreUsuario, roles[0].ID
	u.EmpleadoId = nil
	if empleado != nil {
		u.EmpleadoId = &empleado.ID
	}
	u.Activo = d.Activo == nil || *d.Activo
	if d.Password != nil && strings.TrimSpace(*d.Password) != "" {
		if u.PasswordHash, err = sesion.Cifrar(*d.Password); err != nil {
			return UsuarioRespuesta{}, err
		}
	}

	// Los adicionales se sincronizan: se quitan los que ya no van y se agregan los nuevos, en ese orden.
	adicionales, err := db.Select[int64](ctx, "select RolId from UsuarioRoles where UsuarioId = ? order by RolId", id)
	if err != nil {
		return UsuarioRespuesta{}, err
	}
	quedan := make([]int64, 0, len(roles))
	for _, r := range roles[1:] {
		quedan = append(quedan, r.ID)
	}
	var quitarRoles, agregarRoles []int64
	ordenRoles := []int64{}
	for _, a := range adicionales {
		if slices.Contains(quedan, a) {
			ordenRoles = append(ordenRoles, a)
		} else {
			quitarRoles = append(quitarRoles, a)
		}
	}
	for _, q := range quedan {
		if !slices.Contains(adicionales, q) {
			agregarRoles = append(agregarRoles, q)
			ordenRoles = append(ordenRoles, q)
		}
	}

	var quitarRutas, agregarRutas []int64
	if d.RutaIDs != nil {
		actuales := make([]int64, len(c.rutas))
		for i, r := range c.rutas {
			actuales[i] = r.ID
		}
		nuevas := make([]int64, len(rutas))
		for i, r := range rutas {
			nuevas[i] = r.ID
		}
		for _, a := range actuales {
			if !slices.Contains(nuevas, a) {
				quitarRutas = append(quitarRutas, a)
			}
		}
		for _, n := range nuevas {
			if !slices.Contains(actuales, n) {
				agregarRutas = append(agregarRutas, n)
			}
		}
	} else {
		rutas = c.rutas
	}

	err = db.Transaction(ctx, func(ctx context.Context) error {
		if err := model.Save(ctx, &u); err != nil {
			return err
		}
		for _, r := range quitarRoles {
			if err := usuarioQuitarRol(ctx, id, r); err != nil {
				return err
			}
		}
		for _, r := range agregarRoles {
			if err := usuarioAgregarRol(ctx, id, r); err != nil {
				return err
			}
		}
		for _, r := range quitarRutas {
			if err := usuarioQuitarRuta(ctx, id, r); err != nil {
				return err
			}
		}
		for _, r := range agregarRutas {
			if err := usuarioAgregarRuta(ctx, id, r); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return UsuarioRespuesta{}, err
	}

	// Los roles salen como quedó la colección: el principal, los adicionales que ya tenía y luego los nuevos.
	porID := map[int64]models.Rol{}
	for _, r := range roles {
		porID[r.ID] = r
	}
	enOrden := []models.Rol{roles[0]}
	for _, r := range ordenRoles {
		enOrden = append(enOrden, porID[r])
	}
	resp := usuarioCompleto{Usuario: u, roles: enOrden, empleado: empleado, rutas: rutas}.respuesta()
	tiemporeal.Avisar("usuarios", "actualizado", resp)
	return resp, nil
}

// Perfil es la cuenta de quien tiene la sesión abierta.
func Perfil(ctx context.Context, usuarioID int64) (UsuarioRespuesta, error) {
	return Usuario(ctx, usuarioID)
}

// EditarPerfil cambia lo que uno puede cambiar de sí mismo: nombre, correo, DNI, teléfono y foto. Ni rol ni
// estado: eso lo decide un administrador desde Usuarios.
func EditarPerfil(ctx context.Context, usuarioID int64, d PerfilDatos) (UsuarioRespuesta, error) {
	if err := d.validar(); err != nil {
		return UsuarioRespuesta{}, err
	}
	c, err := usuarioOError(ctx, usuarioID)
	if err != nil {
		return UsuarioRespuesta{}, err
	}
	email, dni := limpiar(&d.Email), limpiar(d.Dni)
	if err := usuarioIdentificadoresLibres(ctx, email, dni, c.NombreUsuario, usuarioID); err != nil {
		return UsuarioRespuesta{}, err
	}
	// El perfil no cambia el nombre de usuario, así que este cuenta como con lo que puede entrar.
	if email == nil && dni == nil && c.NombreUsuario == nil {
		return UsuarioRespuesta{}, errores.Invalido(
			"Deja al menos el correo o el DNI: sin ellos no podrás iniciar sesión.")
	}

	c.Nombre, c.Email, c.Dni = d.Nombre, email, dni
	c.Telefono, c.Foto = vacioANulo(d.Telefono), vacioANulo(d.Foto)
	if err := model.Save(ctx, &c.Usuario); err != nil {
		return UsuarioRespuesta{}, err
	}
	resp := c.respuesta()
	tiemporeal.Avisar("usuarios", "actualizado", resp)
	return resp, nil
}

// CambiarPassword exige la contraseña actual: sin eso, quien dejara una sesión abierta en una computadora
// ajena podría cambiarla y quedarse con la cuenta.
func CambiarPassword(ctx context.Context, usuarioID int64, d CambioPassword) error {
	if err := d.validar(); err != nil {
		return err
	}
	c, err := usuarioOError(ctx, usuarioID)
	if err != nil {
		return err
	}
	if !sesion.Coincide(c.PasswordHash, d.PasswordActual) {
		return errores.Invalido("La contraseña actual no es correcta")
	}
	hash, err := sesion.Cifrar(d.PasswordNueva)
	if err != nil {
		return err
	}
	c.PasswordHash = hash
	return model.Save(ctx, &c.Usuario)
}

// ------------------------------------------------------------------ Validación

func (d UsuarioDatos) validar(alta bool) error {
	problemas := []string{
		catalogoNoVacio("Nombre", d.Nombre),
		catalogoMaximo("Nombre", d.Nombre, 100),
	}
	problemas = append(problemas, usuarioValidarEmail(d.Email)...)
	if !vacio(d.NombreUsuario) {
		problemas = append(problemas, errores.Si(!usuarioNombreValido(*d.NombreUsuario),
			"El usuario debe tener de 3 a 30 caracteres —letras, números, punto, guion— y al menos una letra"))
	}
	problemas = append(problemas, errores.Si(strings.TrimSpace(d.Email) == "" && vacio(d.Dni) && vacio(d.NombreUsuario),
		"Ingresa el usuario, el correo o el DNI: sin uno de los tres no podrá iniciar sesión."))
	if alta {
		// En el alta la contraseña es un texto que nunca es nulo: si no llega, vale "" y no alcanza el mínimo.
		password := texto(d.Password)
		problemas = append(problemas,
			catalogoNoVacio("Password", password),
			usuarioMinimo("Password", &password, 6),
			catalogoMaximo("Password", password, 100))
	}
	algunRol := d.RolID > 0
	for _, id := range d.RolIDs {
		algunRol = algunRol || id > 0
	}
	problemas = append(problemas, errores.Si(!algunRol, "Selecciona al menos un rol"))
	problemas = append(problemas, usuarioValidarDni(d.Dni))
	if !alta && !vacio(d.Password) {
		problemas = append(problemas,
			usuarioMinimo("Password", d.Password, 6),
			catalogoMaximoNulo("Password", d.Password, 100))
	}
	return errores.Validar(problemas...)
}

func (d PerfilDatos) validar() error {
	problemas := []string{
		catalogoNoVacio("Nombre", d.Nombre),
		catalogoMaximo("Nombre", d.Nombre, 100),
	}
	problemas = append(problemas, usuarioValidarEmail(d.Email)...)
	problemas = append(problemas,
		usuarioValidarDni(d.Dni),
		catalogoMaximoNulo("Telefono", d.Telefono, 20),
		catalogoMaximoNulo("Foto", d.Foto, 250))
	return errores.Validar(problemas...)
}

func (d CambioPassword) validar() error {
	return errores.Validar(
		errores.Si(strings.TrimSpace(d.PasswordActual) == "", "Ingresa tu contraseña actual"),
		errores.Si(strings.TrimSpace(d.PasswordNueva) == "", "Ingresa la nueva contraseña"),
		errores.Si(largoNet(d.PasswordNueva) < 6, "La nueva contraseña debe tener al menos 6 caracteres"),
		catalogoMaximo("Password Nueva", d.PasswordNueva, 100),
		errores.Si(d.PasswordNueva == d.PasswordActual, "La nueva contraseña debe ser distinta a la actual"),
	)
}

// usuarioValidarEmail: el correo es opcional; si viene, tiene que ser un correo.
func usuarioValidarEmail(email string) []string {
	if strings.TrimSpace(email) == "" {
		return nil
	}
	i := strings.Index(email, "@")
	return []string{
		errores.Si(!(i > 0 && i != len(email)-1 && i == strings.LastIndex(email, "@")),
			"'Email' no es una dirección de correo electrónico válida."),
		catalogoMaximo("Email", email, 100),
	}
}

func usuarioValidarDni(dni *string) string {
	if vacio(dni) {
		return ""
	}
	valido := len(*dni) == 8
	for _, c := range *dni {
		valido = valido && c >= '0' && c <= '9'
	}
	return errores.Si(!valido, "El DNI debe tener 8 dígitos")
}

// usuarioNombreValido: de 3 a 30 caracteres —letras, números, punto, guion— y al menos una letra, para que
// nunca se confunda con un DNI (solo dígitos) ni con un correo (lleva arroba).
func usuarioNombreValido(s string) bool {
	if len(s) < 3 || len(s) > 30 {
		return false
	}
	letra := false
	for _, c := range s {
		esLetra := c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z'
		if !esLetra && !(c >= '0' && c <= '9') && c != '.' && c != '_' && c != '-' {
			return false
		}
		letra = letra || esLetra
	}
	return letra
}

func usuarioMinimo(campo string, valor *string, minimo int) string {
	if valor == nil {
		return ""
	}
	n := largoNet(*valor)
	return errores.Si(n < minimo,
		fmt.Sprintf("'%s' debe ser mayor o igual que %d caracteres. Ingresó %d caracteres.", campo, minimo, n))
}

// largoNet cuenta como string.Length de .NET: en unidades UTF-16.
func largoNet(s string) int { return len(utf16.Encode([]rune(s))) }

func vacio(s *string) bool { return s == nil || strings.TrimSpace(*s) == "" }

// vacioANulo guarda nulo en vez de un texto en blanco, sin recortar lo que sí trae.
func vacioANulo(s *string) *string {
	if vacio(s) {
		return nil
	}
	return s
}

// ------------------------------------------------------------------ Reglas

// usuarioIdentificadoresLibres: el usuario, el correo y el DNI sirven para iniciar sesión, así que
// repetirlos dejaría a dos personas entrando con lo mismo.
func usuarioIdentificadoresLibres(ctx context.Context, email, dni, nombreUsuario *string, usuarioID int64) error {
	ocupado := func(columna string, valor *string) (bool, error) {
		if valor == nil {
			return false, nil
		}
		ids, err := db.Select[int64](ctx, "select Id from Usuarios where "+columna+" = ? limit 1", *valor)
		return err == nil && len(ids) > 0 && ids[0] != usuarioID, err
	}
	if si, err := ocupado("NombreUsuario", nombreUsuario); err != nil || si {
		return cualquiera(err, errores.Conflicto("Ya existe un usuario con ese nombre de usuario"))
	}
	if si, err := ocupado("Email", email); err != nil || si {
		return cualquiera(err, errores.Conflicto("Ya existe un usuario con ese email"))
	}
	if si, err := ocupado("Dni", dni); err != nil || si {
		return cualquiera(err, errores.Conflicto("Ya existe un usuario con ese DNI"))
	}
	return nil
}

func cualquiera(err, otro error) error {
	if err != nil {
		return err
	}
	return otro
}

// usuarioResolverRoles son los roles pedidos, el primero como principal; acepta el RolId de los clientes
// anteriores a los roles múltiples. Cada uno tiene que existir, y estar activo si es nuevo para esa persona.
func usuarioResolverRoles(ctx context.Context, pedidos []int64, rolUnico int64, existente *usuarioCompleto) ([]models.Rol, error) {
	var ids []int64
	for _, id := range pedidos {
		if id > 0 && !slices.Contains(ids, id) {
			ids = append(ids, id)
		}
	}
	if len(ids) == 0 && rolUnico > 0 {
		ids = append(ids, rolUnico)
	}
	if len(ids) == 0 {
		return nil, errores.Invalido("Selecciona al menos un rol")
	}
	var actuales []int64
	if existente != nil {
		for _, r := range existente.roles {
			actuales = append(actuales, r.ID)
		}
	}
	roles := make([]models.Rol, 0, len(ids))
	for _, id := range ids {
		lista, err := db.Select[models.Rol](ctx, "select * from Roles where Id = ?", id)
		if err != nil {
			return nil, err
		}
		if len(lista) == 0 {
			return nil, errores.Invalido("El rol indicado no existe")
		}
		if !lista[0].Activo && !slices.Contains(actuales, id) {
			return nil, errores.Invalido("El rol %s está desactivado", lista[0].Nombre)
		}
		roles = append(roles, lista[0])
	}
	return roles, nil
}

// usuarioResolverEmpleado es la ficha que se enlaza, ya comprobada: que exista, esté activa y no la tenga
// otra cuenta. Sin id no hay enlace.
func usuarioResolverEmpleado(ctx context.Context, empleadoID *int64, usuarioEditado int64) (*models.Empleado, error) {
	if empleadoID == nil || *empleadoID <= 0 {
		return nil, nil
	}
	lista, err := db.Select[models.Empleado](ctx, "select * from Empleados where Id = ?", *empleadoID)
	if err != nil {
		return nil, err
	}
	if len(lista) == 0 {
		return nil, errores.Invalido("El empleado indicado no existe")
	}
	e := lista[0]
	if !e.Activo {
		return nil, errores.Invalido("El empleado indicado está desactivado")
	}
	otros, err := db.Select[models.Usuario](ctx,
		"select * from Usuarios where EmpleadoId = ? and Id <> ? limit 1", e.ID, usuarioEditado)
	if err != nil {
		return nil, err
	}
	if len(otros) > 0 {
		return nil, errores.Conflicto("%s ya tiene la cuenta de %s",
			EmpleadoNombreCompleto(e.Nombres, e.Apellidos), otros[0].Nombre)
	}
	return &e, nil
}

// usuarioResolverRutas son las rutas pedidas, en el orden en que se eligieron.
func usuarioResolverRutas(ctx context.Context, rutaIDs []int64) ([]models.Ruta, error) {
	var ids []int64
	for _, id := range rutaIDs {
		if id > 0 && !slices.Contains(ids, id) {
			ids = append(ids, id)
		}
	}
	rutas := make([]models.Ruta, 0, len(ids))
	for _, id := range ids {
		lista, err := db.Select[models.Ruta](ctx, "select * from Rutas where Id = ?", id)
		if err != nil {
			return nil, err
		}
		if len(lista) == 0 {
			return nil, errores.Invalido("Una de las rutas indicadas no existe")
		}
		rutas = append(rutas, lista[0])
	}
	return rutas, nil
}

// UsuarioRoles y UsuarioRutas tienen clave compuesta: se escriben a mano y se avisa a la auditoría con los
// mismos eventos que dispara model.

func usuarioAgregarRol(ctx context.Context, usuarioID, rolID int64) error {
	if _, err := db.Exec(ctx, "insert into UsuarioRoles (UsuarioId, RolId) values (?, ?)", usuarioID, rolID); err != nil {
		return err
	}
	return event.Dispatch(ctx, model.Created[models.UsuarioRol]{Model: models.UsuarioRol{UsuarioId: usuarioID, RolId: rolID}})
}

func usuarioQuitarRol(ctx context.Context, usuarioID, rolID int64) error {
	if _, err := db.Exec(ctx, "delete from UsuarioRoles where UsuarioId = ? and RolId = ?", usuarioID, rolID); err != nil {
		return err
	}
	return event.Dispatch(ctx, model.Deleted[models.UsuarioRol]{Model: models.UsuarioRol{UsuarioId: usuarioID, RolId: rolID}})
}

func usuarioAgregarRuta(ctx context.Context, usuarioID, rutaID int64) error {
	if _, err := db.Exec(ctx, "insert into UsuarioRutas (UsuarioId, RutaId) values (?, ?)", usuarioID, rutaID); err != nil {
		return err
	}
	return event.Dispatch(ctx, model.Created[models.UsuarioRuta]{Model: models.UsuarioRuta{UsuarioId: usuarioID, RutaId: rutaID}})
}

func usuarioQuitarRuta(ctx context.Context, usuarioID, rutaID int64) error {
	if _, err := db.Exec(ctx, "delete from UsuarioRutas where UsuarioId = ? and RutaId = ?", usuarioID, rutaID); err != nil {
		return err
	}
	return event.Dispatch(ctx, model.Deleted[models.UsuarioRuta]{Model: models.UsuarioRuta{UsuarioId: usuarioID, RutaId: rutaID}})
}

// ------------------------------------------------------------------ Lectura

func usuarioOError(ctx context.Context, id int64) (usuarioCompleto, error) {
	lista, err := db.Select[models.Usuario](ctx, "select * from Usuarios where Id = ?", id)
	if err != nil {
		return usuarioCompleto{}, err
	}
	if len(lista) == 0 {
		return usuarioCompleto{}, errores.NoEncontrado("No existe el usuario %d", id)
	}
	return usuarioCargar(ctx, lista[0])
}

func usuarioCargar(ctx context.Context, u models.Usuario) (usuarioCompleto, error) {
	c := usuarioCompleto{Usuario: u}
	roles, err := db.Select[models.Rol](ctx, "select * from Roles where Id = ?", u.RolId)
	if err != nil {
		return c, err
	}
	adicionales, err := db.Select[models.Rol](ctx,
		"select r.* from UsuarioRoles ur join Roles r on r.Id = ur.RolId where ur.UsuarioId = ? and r.Id <> ? order by ur.RolId",
		u.ID, u.RolId)
	if err != nil {
		return c, err
	}
	c.roles = append(roles, adicionales...)
	if u.EmpleadoId != nil {
		empleados, err := db.Select[models.Empleado](ctx, "select * from Empleados where Id = ?", *u.EmpleadoId)
		if err != nil {
			return c, err
		}
		if len(empleados) > 0 {
			c.empleado = &empleados[0]
		}
	}
	c.rutas, err = db.Select[models.Ruta](ctx,
		"select r.* from UsuarioRutas ur join Rutas r on r.Id = ur.RutaId where ur.UsuarioId = ? order by r.Nombre", u.ID)
	return c, err
}

func (c usuarioCompleto) respuesta() UsuarioRespuesta {
	nombres := make([]string, len(c.roles))
	ids := make([]int64, len(c.roles))
	for i, r := range c.roles {
		nombres[i], ids[i] = r.Nombre, r.ID
	}
	rutas := slices.Clone(c.rutas)
	slices.SortStableFunc(rutas, func(a, b models.Ruta) int { return strings.Compare(a.Nombre, b.Nombre) })
	rutaIDs := make([]int64, len(rutas))
	rutaNombres := make([]string, len(rutas))
	for i, r := range rutas {
		rutaIDs[i], rutaNombres[i] = r.ID, r.Nombre
	}
	email := ""
	if c.Email != nil {
		email = *c.Email
	}
	var empleado *string
	if c.empleado != nil {
		nombre := EmpleadoNombreCompleto(c.empleado.Nombres, c.empleado.Apellidos)
		empleado = &nombre
	}
	return UsuarioRespuesta{ID: c.ID, Nombre: c.Nombre, Email: email, Dni: c.Dni, NombreUsuario: c.NombreUsuario,
		Telefono: c.Telefono, Foto: c.Foto, RolID: c.RolId, Rol: strings.Join(nombres, ", "), RolIDs: ids,
		Roles: nombres, EmpleadoID: c.EmpleadoId, Empleado: empleado, RutaIDs: rutaIDs, Rutas: rutaNombres,
		Activo: c.Activo, FechaCreacion: c.FechaCreacion}
}
