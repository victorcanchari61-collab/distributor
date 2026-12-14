package permisos

import (
	"context"
	"fmt"
	"sync"
	"time"

	"go.laravel.com/db"

	"app/support/net"
)

// Alcances de una excepción (AlcancePermiso en .NET; se guarda como entero).
const (
	UnaVez     = 0
	Temporal   = 1
	Permanente = 2
)

// Alcances de datos: qué filas ve alguien en las pantallas que lo admiten.
const (
	AlcanceTodos       = "todos"
	AlcanceMisClientes = "misclientes"
	AlcancePropios     = "propios"
)

// SubmodulosConAlcance son las pantallas cuyas filas se pueden acotar por persona.
var SubmodulosConAlcance = []string{
	"fact.pedidos", "fact.notaventa", "maestros.clientes", "finanzas.ganancias", "crm.seguimiento",
	"finanzas.cierres", "compras.solicitudes", "finanzas.deudasanteriores",
}

// Veredicto dice si se puede y, si es por un permiso de un solo uso, cuál hay que gastar al terminar bien.
type Veredicto struct {
	Permitido bool
	UnicoID   int64
}

// DeUsuario son todas sus claves "submodulo:accion" vigentes ahora (GET /permiso/mios).
func DeUsuario(ctx context.Context, usuarioID int64) ([]string, error) {
	u, err := usuario(ctx, usuarioID)
	if err != nil || u == nil {
		return []string{}, err
	}
	if u.admin {
		return todas(), nil
	}

	vistas := map[string]bool{}
	var claves []string
	agregar := func(c string) {
		if !vistas[c] {
			vistas[c] = true
			claves = append(claves, c)
		}
	}
	for _, rolID := range u.roles {
		delRol, err := deRolAhora(ctx, rolID)
		if err != nil {
			return nil, err
		}
		for _, c := range delRol {
			agregar(c)
		}
	}
	excepciones, err := vigentes(ctx, usuarioID)
	if err != nil {
		return nil, err
	}
	for _, e := range excepciones {
		agregar(e.Submodulo + ":" + e.Accion)
	}
	return claves, nil
}

// Resolver decide si el usuario puede hacer la acción. El rol primero: si ya la cubre no se toca ninguna
// excepción, así un permiso de un solo uso no se gasta por algo que la persona podía hacer igual.
func Resolver(ctx context.Context, usuarioID int64, submodulo, accion string) (Veredicto, error) {
	u, err := usuario(ctx, usuarioID)
	if err != nil || u == nil {
		return Veredicto{}, err
	}
	if u.admin {
		return Veredicto{Permitido: true}, nil
	}

	clave := submodulo + ":" + accion
	for _, rolID := range u.roles {
		delRol, err := deRolAhora(ctx, rolID)
		if err != nil {
			return Veredicto{}, err
		}
		for _, c := range delRol {
			if c == clave {
				return Veredicto{Permitido: true}, nil
			}
		}
	}

	excepciones, err := vigentes(ctx, usuarioID)
	if err != nil {
		return Veredicto{}, err
	}
	var unica int64
	for _, e := range excepciones {
		if e.Submodulo != submodulo || e.Accion != accion {
			continue
		}
		// Entre varias vale la que no se gasta: quemar la de un solo uso teniendo una duradera sería tirarla.
		if e.Alcance != UnaVez {
			return Veredicto{Permitido: true}, nil
		}
		if unica == 0 {
			unica = e.ID
		}
	}
	if unica == 0 {
		return Veredicto{}, nil
	}
	return Veredicto{Permitido: true, UnicoID: unica}, nil
}

func Puede(ctx context.Context, usuarioID int64, submodulo, accion string) (bool, error) {
	v, err := Resolver(ctx, usuarioID, submodulo, accion)
	return v.Permitido, err
}

// Consumir gasta un permiso de un solo uso. La condición va en el WHERE: dos peticiones en paralelo con el
// mismo permiso pendiente entrarían las dos, y así la segunda no actualiza nada.
func Consumir(ctx context.Context, permisoID int64) error {
	_, err := db.Exec(ctx, "update UsuarioPermisos set Usos = 1 where Id = ? and Usos = 0 and Revocado = 0", permisoID)
	return err
}

// OlvidarRol descarta lo cacheado de un rol (tras editar sus permisos u horarios).
func OlvidarRol(rolID int64) { cache.Delete(rolID) }

func EsAdministrador(ctx context.Context, usuarioID int64) (bool, error) {
	u, err := usuario(ctx, usuarioID)
	return u != nil && u.admin, err
}

// FueraDeHorario explica el rechazo cuando el rol sí lo da, pero no a esta hora; vacío si no es por la hora.
func FueraDeHorario(ctx context.Context, usuarioID int64, submodulo, accion string) (string, error) {
	u, err := usuario(ctx, usuarioID)
	if err != nil || u == nil || u.admin {
		return "", err
	}

	clave := submodulo + ":" + accion
	ahora := HoraPeru()
	for _, rolID := range u.roles {
		rol, err := deRol(ctx, rolID)
		if err != nil {
			return "", err
		}
		h, ok := rol.horarios[clave]
		if !ok || EnHorario(h.desde, h.hasta, ahora) {
			continue
		}
		switch {
		case h.desde == nil && h.hasta != nil:
			return fmt.Sprintf("Fuera de horario: desde las %s ya no se puede. Mañana se habilita de nuevo.", horaBonita(*h.hasta)), nil
		case h.desde != nil && h.hasta == nil:
			return fmt.Sprintf("Fuera de horario: tu rol lo permite desde las %s.", horaBonita(*h.desde)), nil
		case h.desde != nil && h.hasta != nil:
			return fmt.Sprintf("Fuera de horario: tu rol lo permite de %s a %s.", horaBonita(*h.desde), horaBonita(*h.hasta)), nil
		}
	}
	return "", nil
}

// Alcance es qué filas ve el usuario en un submódulo. Lo de la persona manda sobre lo del rol; con varios
// roles gana el más amplio, y un rol sin fila para esa pantalla no restringe nada.
func Alcance(ctx context.Context, usuarioID int64, submodulo string) (string, error) {
	u, err := usuario(ctx, usuarioID)
	if err != nil {
		return "", err
	}
	if u == nil || u.admin {
		return AlcanceTodos, nil
	}

	propio, err := db.Select[string](ctx,
		"select Alcance from UsuarioAlcances where UsuarioId = ? and Submodulo = ? limit 1", usuarioID, submodulo)
	if err != nil {
		return "", err
	}
	if len(propio) > 0 {
		return propio[0], nil
	}

	type fila struct {
		RolID   int64  `db:"RolId"`
		Alcance string `db:"Alcance"`
	}
	delRol, err := db.Select[fila](ctx,
		"select RolId, Alcance from RolAlcances where Submodulo = ? and RolId in (?)", submodulo, db.In(u.roles))
	if err != nil {
		return "", err
	}
	niveles := map[string]bool{}
	for _, rolID := range u.roles {
		nivel := AlcanceTodos
		for _, f := range delRol {
			if f.RolID == rolID {
				nivel = f.Alcance
				break
			}
		}
		niveles[nivel] = true
	}
	switch {
	case niveles[AlcanceTodos]:
		return AlcanceTodos, nil
	case niveles[AlcanceMisClientes]:
		return AlcanceMisClientes, nil
	case niveles[AlcancePropios]:
		return AlcancePropios, nil
	}
	return AlcanceTodos, nil
}

// HoraPeru es la hora del día en Perú (UTC-5, sin horario de verano): los horarios se leen en hora de calle.
func HoraPeru() time.Duration {
	ahora := time.Now().UTC().Add(-5 * time.Hour)
	return time.Duration(ahora.Hour())*time.Hour + time.Duration(ahora.Minute())*time.Minute +
		time.Duration(ahora.Second())*time.Second
}

// EnHorario: sin límites, siempre; un horario que cruza la medianoche (22:00 a 06:00) vale a ambos lados.
func EnHorario(desde, hasta *time.Duration, ahora time.Duration) bool {
	switch {
	case desde == nil && hasta == nil:
		return true
	case desde == nil:
		return ahora < *hasta
	case hasta == nil:
		return ahora >= *desde
	case *desde <= *hasta:
		return ahora >= *desde && ahora < *hasta
	}
	return ahora >= *desde || ahora < *hasta
}

// horaBonita escribe la hora como se le dice a una persona en Perú: "8:00 p. m.".
func horaBonita(d time.Duration) string {
	h, m := int(d.Hours()), int(d.Minutes())%60
	// Como lo escribe .NET con es-PE: el espacio dentro de "a. m." es no separable (U+00A0).
	sufijo := "a.\u00a0m."
	if h >= 12 {
		sufijo = "p.\u00a0m."
	}
	h12 := h % 12
	if h12 == 0 {
		h12 = 12
	}
	return fmt.Sprintf("%d:%02d %s", h12, m, sufijo)
}

func todas() []string {
	var claves []string
	for _, s := range Catalogo {
		for _, a := range s.Acciones {
			claves = append(claves, s.Clave+":"+a)
		}
	}
	return claves
}

type usuarioMinimo struct {
	roles []int64
	admin bool
}

func usuario(ctx context.Context, usuarioID int64) (*usuarioMinimo, error) {
	type fila struct {
		RolID  int64  `db:"RolId"`
		Nombre string `db:"Nombre"`
	}
	// El rol principal primero y después los adicionales; con que uno sea Administrador, lo puede todo.
	filas, err := db.Select[fila](ctx, `
		select u.RolId, r.Nombre from Usuarios u join Roles r on r.Id = u.RolId where u.Id = ? and u.Activo = 1
		union all
		select ur.RolId, r.Nombre from UsuarioRoles ur join Roles r on r.Id = ur.RolId
			join Usuarios u on u.Id = ur.UsuarioId where ur.UsuarioId = ? and u.Activo = 1`, usuarioID, usuarioID)
	if err != nil || len(filas) == 0 {
		return nil, err
	}
	u := &usuarioMinimo{}
	for _, f := range filas {
		u.roles = append(u.roles, f.RolID)
		u.admin = u.admin || f.Nombre == "Administrador"
	}
	return u, nil
}

type excepcion struct {
	ID        int64      `db:"Id"`
	Submodulo string     `db:"Submodulo"`
	Accion    string     `db:"Accion"`
	Alcance   int        `db:"Alcance"`
	Usos      int        `db:"Usos"`
	Revocado  bool       `db:"Revocado"`
	ExpiraEn  *net.Fecha `db:"ExpiraEn"`
}

func vigentes(ctx context.Context, usuarioID int64) ([]excepcion, error) {
	ahora := time.Now().UTC()
	candidatas, err := db.Select[excepcion](ctx, `
		select Id, Submodulo, Accion, Alcance, Usos, Revocado, ExpiraEn from UsuarioPermisos
		where UsuarioId = ? and Revocado = 0 and (ExpiraEn is null or ExpiraEn > ?) and (Alcance <> ? or Usos = 0)
		order by Id`, usuarioID, ahora, UnaVez)
	if err != nil {
		return nil, err
	}
	var lista []excepcion
	for _, e := range candidatas {
		if vigente(e, ahora) {
			lista = append(lista, e)
		}
	}
	return lista, nil
}

func vigente(e excepcion, ahora time.Time) bool {
	if e.Revocado {
		return false
	}
	switch e.Alcance {
	case UnaVez:
		return e.Usos == 0
	case Temporal:
		return e.ExpiraEn != nil && e.ExpiraEn.After(ahora)
	}
	return true
}

type horario struct{ desde, hasta *time.Duration }

type permisosDeRol struct {
	claves   []string
	horarios map[string]horario
	vence    time.Time
}

// La caché es para no repetir la misma consulta en ráfagas, no para vivir de ella: si algo se escapa a
// OlvidarRol, se corrige solo en menos de un minuto.
const vigenciaCache = 30 * time.Second

var cache sync.Map

func deRol(ctx context.Context, rolID int64) (*permisosDeRol, error) {
	if v, ok := cache.Load(rolID); ok && time.Now().Before(v.(*permisosDeRol).vence) {
		return v.(*permisosDeRol), nil
	}

	type fila struct {
		Submodulo string    `db:"Submodulo"`
		Accion    string    `db:"Accion"`
		HoraDesde *net.Hora `db:"HoraDesde"`
		HoraHasta *net.Hora `db:"HoraHasta"`
	}
	filas, err := db.Select[fila](ctx,
		"select Submodulo, Accion, HoraDesde, HoraHasta from RolPermisos where RolId = ?", rolID)
	if err != nil {
		return nil, err
	}
	rol := &permisosDeRol{horarios: map[string]horario{}, vence: time.Now().Add(vigenciaCache)}
	for _, f := range filas {
		clave := f.Submodulo + ":" + f.Accion
		rol.claves = append(rol.claves, clave)
		if f.HoraDesde != nil || f.HoraHasta != nil {
			rol.horarios[clave] = horario{duracion(f.HoraDesde), duracion(f.HoraHasta)}
		}
	}
	cache.Store(rolID, rol)
	return rol, nil
}

// deRolAhora es lo que el rol da a esta hora: lo cacheado es la lista, no la hora, así a las 8:00 p. m. en
// punto deja de valer sin esperar a la caché.
func deRolAhora(ctx context.Context, rolID int64) ([]string, error) {
	rol, err := deRol(ctx, rolID)
	if err != nil || len(rol.horarios) == 0 {
		return rolClaves(rol), err
	}
	ahora := HoraPeru()
	var claves []string
	for _, c := range rol.claves {
		if h, ok := rol.horarios[c]; !ok || EnHorario(h.desde, h.hasta, ahora) {
			claves = append(claves, c)
		}
	}
	return claves, nil
}

func rolClaves(rol *permisosDeRol) []string {
	if rol == nil {
		return nil
	}
	return rol.claves
}

func duracion(h *net.Hora) *time.Duration {
	if h == nil {
		return nil
	}
	return &h.Duration
}
