package servicios

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/permisos"
	"app/support/errores"
	"app/support/net"
	"app/tiemporeal"
)

// Gestión de permisos desde la pantalla de Accesos: alcances y horarios de cada rol, excepciones por persona y
// la bandeja de solicitudes (PermisoService de .NET). Las consultas de quien está conectado viven en permisos.

// Estados de una solicitud de permiso (EstadoSolicitud de .NET, guardado como número).
const (
	SolicitudPendiente = 0
	SolicitudAprobada  = 1
	SolicitudRechazada = 2
)

type UsuarioPermisoRespuesta struct {
	ID            int64      `json:"id"`
	UsuarioID     int64      `json:"usuarioId"`
	Submodulo     string     `json:"submodulo"`
	Accion        string     `json:"accion"`
	Alcance       int64      `json:"alcance"`
	ExpiraEn      *net.Fecha `json:"expiraEn"`
	Usos          int64      `json:"usos"`
	Revocado      bool       `json:"revocado"`
	Motivo        *string    `json:"motivo"`
	FechaOtorgado net.Fecha  `json:"fechaOtorgado"`
	Vigente       bool       `json:"vigente"`
}

type SolicitudPermisoRespuesta struct {
	ID              int64      `json:"id"`
	UsuarioID       int64      `json:"usuarioId"`
	Usuario         string     `json:"usuario"`
	Submodulo       string     `json:"submodulo"`
	Accion          string     `json:"accion"`
	Motivo          *string    `json:"motivo"`
	Referencia      *string    `json:"referencia"`
	Estado          int64      `json:"estado"`
	FechaSolicitud  net.Fecha  `json:"fechaSolicitud"`
	FechaResolucion *net.Fecha `json:"fechaResolucion"`
	Respuesta       *string    `json:"respuesta"`
}

type HorarioPermiso struct {
	Submodulo string  `json:"submodulo"`
	Accion    string  `json:"accion"`
	Desde     *string `json:"desde"`
	Hasta     *string `json:"hasta"`
}

type ConcederPermiso struct {
	UsuarioID int64           `json:"usuarioId"`
	Submodulo string          `json:"submodulo"`
	Accion    string          `json:"accion"`
	Alcance   int64           `json:"alcance"`
	ExpiraEn  json.RawMessage `json:"expiraEn"`
	Motivo    *string         `json:"motivo"`
}

type SolicitarPermiso struct {
	Submodulo  string  `json:"submodulo"`
	Accion     string  `json:"accion"`
	Motivo     *string `json:"motivo"`
	Referencia *string `json:"referencia"`
}

type AprobarSolicitud struct {
	Alcance   int64           `json:"alcance"`
	ExpiraEn  json.RawMessage `json:"expiraEn"`
	Respuesta *string         `json:"respuesta"`
}

type RechazarSolicitud struct {
	Respuesta *string `json:"respuesta"`
}

// Alcances es un mapa submódulo → alcance que recuerda el orden en que llegó: .NET valida y guarda en ese
// orden, y así el primer error que se informa es el mismo.
type Alcances struct {
	Claves  []string
	Valores map[string]string
}

func (a *Alcances) UnmarshalJSON(data []byte) error {
	a.Valores = map[string]string{}
	dec := json.NewDecoder(bytes.NewReader(data))
	if t, err := dec.Token(); err != nil || t != json.Delim('{') {
		return errores.Invalido("Se esperaba un objeto submódulo → alcance")
	}
	for dec.More() {
		t, err := dec.Token()
		if err != nil {
			return errores.Invalido("Se esperaba un objeto submódulo → alcance")
		}
		clave, _ := t.(string)
		var valor *string
		if err := dec.Decode(&valor); err != nil {
			return errores.Invalido("El alcance de %s debe ser texto", clave)
		}
		if _, repetida := a.Valores[clave]; !repetida {
			a.Claves = append(a.Claves, clave)
		}
		a.Valores[clave] = ""
		if valor != nil {
			a.Valores[clave] = *valor
		}
	}
	return nil
}

// ------------------------------------------------------------------ Alcances

func AlcancesDeRol(ctx context.Context, rolID int64) (map[string]string, error) {
	filas, err := db.Select[models.RolAlcance](ctx, "select * from RolAlcances where RolId = ?", rolID)
	if err != nil {
		return nil, err
	}
	resultado := map[string]string{}
	for _, f := range filas {
		resultado[f.Submodulo] = f.Alcance
	}
	return resultado, nil
}

func AlcancesDeUsuario(ctx context.Context, usuarioID int64) (map[string]string, error) {
	filas, err := db.Select[models.UsuarioAlcance](ctx, "select * from UsuarioAlcances where UsuarioId = ?", usuarioID)
	if err != nil {
		return nil, err
	}
	resultado := map[string]string{}
	for _, f := range filas {
		resultado[f.Submodulo] = f.Alcance
	}
	return resultado, nil
}

// GuardarAlcancesRol reemplaza los alcances del rol. "todos" es la ausencia de restricción: no se guarda, así
// la tabla contiene solo lo que de verdad limita algo.
func GuardarAlcancesRol(ctx context.Context, rolID int64, alcances Alcances) error {
	if err := permisoValidarAlcances(alcances); err != nil {
		return err
	}
	err := db.Transaction(ctx, func(ctx context.Context) error {
		actuales, err := db.Select[models.RolAlcance](ctx, "select * from RolAlcances where RolId = ?", rolID)
		if err != nil {
			return err
		}
		for i := range actuales {
			if err := model.Delete(ctx, &actuales[i]); err != nil {
				return err
			}
		}
		for _, submodulo := range alcances.Claves {
			alcance := alcances.Valores[submodulo]
			if alcance == permisos.AlcanceTodos {
				continue
			}
			fila := models.RolAlcance{RolId: rolID, Submodulo: submodulo, Alcance: alcance}
			if err := model.Create(ctx, &fila); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return err
	}
	tiemporeal.Avisar("permisos", "alcances", map[string]any{"rolId": rolID})
	return nil
}

func GuardarAlcancesUsuario(ctx context.Context, usuarioID int64, alcances Alcances, concedidoPor *int64) error {
	if err := permisoValidarAlcances(alcances); err != nil {
		return err
	}
	err := db.Transaction(ctx, func(ctx context.Context) error {
		actuales, err := db.Select[models.UsuarioAlcance](ctx, "select * from UsuarioAlcances where UsuarioId = ?", usuarioID)
		if err != nil {
			return err
		}
		for i := range actuales {
			if err := model.Delete(ctx, &actuales[i]); err != nil {
				return err
			}
		}
		for _, submodulo := range alcances.Claves {
			fila := models.UsuarioAlcance{UsuarioId: usuarioID, Submodulo: submodulo, Alcance: alcances.Valores[submodulo],
				ConcedidoPorId: concedidoPor, ConcedidoEn: net.Ahora()}
			if err := model.Create(ctx, &fila); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return err
	}
	tiemporeal.Avisar("permisos", "alcances", map[string]any{"usuarioId": usuarioID})
	return nil
}

// permisoValidarAlcances rechaza un submódulo mal escrito o un alcance inventado: guardado quedaría sin
// efecto y la pantalla mostraría una restricción que nunca se aplica.
func permisoValidarAlcances(alcances Alcances) error {
	niveles := []string{permisos.AlcanceTodos, permisos.AlcanceMisClientes, permisos.AlcancePropios}
	for _, submodulo := range alcances.Claves {
		if !slices.Contains(permisos.SubmodulosConAlcance, submodulo) {
			return errores.Invalido("El submódulo %s no admite alcance", submodulo)
		}
		if alcance := alcances.Valores[submodulo]; !slices.Contains(niveles, alcance) {
			return errores.Invalido("El alcance %s no existe", alcance)
		}
	}
	return nil
}

// ------------------------------------------------------------------ Horarios

// HorariosDeRol es hasta qué hora (o desde cuál) vale cada permiso del rol: "editar pedidos solo hasta las
// 8 p. m.".
func HorariosDeRol(ctx context.Context, rolID int64) ([]HorarioPermiso, error) {
	filas, err := db.Select[models.RolPermiso](ctx, `select * from RolPermisos
		where RolId = ? and (HoraDesde is not null or HoraHasta is not null) order by Submodulo, Accion`, rolID)
	if err != nil {
		return nil, err
	}
	lista := make([]HorarioPermiso, len(filas))
	for i, f := range filas {
		lista[i] = HorarioPermiso{Submodulo: f.Submodulo, Accion: f.Accion, Desde: permisoHoraTexto(f.HoraDesde), Hasta: permisoHoraTexto(f.HoraHasta)}
	}
	return lista, nil
}

// GuardarHorariosRol deja a cada permiso del rol el horario que llega; el que no viene queda sin horario.
func GuardarHorariosRol(ctx context.Context, rolID int64, horarios []HorarioPermiso) error {
	filas, err := db.Select[models.RolPermiso](ctx, "select * from RolPermisos where RolId = ?", rolID)
	if err != nil {
		return err
	}
	porClave := map[string]*models.RolPermiso{}
	for i := range filas {
		porClave[filas[i].Submodulo+":"+filas[i].Accion] = &filas[i]
	}

	type rango struct{ desde, hasta *net.Hora }
	nuevos := map[string]rango{}
	for _, h := range horarios {
		clave := h.Submodulo + ":" + h.Accion
		if porClave[clave] == nil {
			return errores.Invalido("Solo se le pone horario a lo que el rol ya puede hacer: márcalo primero.")
		}
		desde, err := permisoLeerHora(h.Desde, "inicio")
		if err != nil {
			return err
		}
		hasta, err := permisoLeerHora(h.Hasta, "fin")
		if err != nil {
			return err
		}
		if desde != nil && hasta != nil && *desde == *hasta {
			return errores.Invalido("La hora de inicio y la de fin no pueden ser la misma.")
		}
		nuevos[clave] = rango{desde, hasta}
	}

	err = db.Transaction(ctx, func(ctx context.Context) error {
		for clave, fila := range porClave {
			n := nuevos[clave]
			if mismaHora(fila.HoraDesde, n.desde) && mismaHora(fila.HoraHasta, n.hasta) {
				continue
			}
			if err := model.Update(ctx, fila, db.Values{"HoraDesde": n.desde, "HoraHasta": n.hasta}); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return err
	}
	permisos.OlvidarRol(rolID)
	tiemporeal.Avisar("permisos", "horarios", map[string]any{"rolId": rolID})
	return nil
}

func mismaHora(a, b *net.Hora) bool {
	if a == nil || b == nil {
		return a == b
	}
	return a.Duration == b.Duration
}

func permisoHoraTexto(h *net.Hora) *string {
	if h == nil {
		return nil
	}
	t := fmt.Sprintf("%02d:%02d", int(h.Hours()), int(h.Minutes())%60)
	return &t
}

// horaTimeSpan es lo que TimeSpan.TryParse acepta: "d", "hh:mm", "hh:mm:ss", "d.hh:mm:ss.fffffff".
var horaTimeSpan = regexp.MustCompile(`^\s*(-)?(?:(\d+)|(?:(\d+)\.)?(\d{1,2}):(\d{1,2})(?::(\d{1,2})(?:\.(\d{1,7}))?)?)\s*$`)

// permisoLeerHora lee "HH:mm" (o cualquier TimeSpan) dentro de un día; vacío es sin horario.
func permisoLeerHora(texto *string, campo string) (*net.Hora, error) {
	if texto == nil || strings.TrimSpace(*texto) == "" {
		return nil, nil
	}
	invalida := errores.Invalido("La hora \"%s\" de %s no es válida: usa HH:mm (por ejemplo 20:00).", *texto, campo)
	m := horaTimeSpan.FindStringSubmatch(*texto)
	if m == nil {
		return nil, invalida
	}
	numero := func(s string) int64 { n, _ := strconv.ParseInt(s, 10, 64); return n }
	var total time.Duration
	if m[2] != "" {
		total = time.Duration(numero(m[2])) * 24 * time.Hour
	} else {
		hh, mm, ss := numero(m[4]), numero(m[5]), numero(m[6])
		if hh > 23 || mm > 59 || ss > 59 {
			return nil, invalida
		}
		total = time.Duration(numero(m[3]))*24*time.Hour + time.Duration(hh)*time.Hour + time.Duration(mm)*time.Minute
	}
	if m[1] == "-" && total > 0 || total >= 24*time.Hour {
		return nil, invalida
	}
	return &net.Hora{Duration: total.Truncate(time.Minute)}, nil
}

// ------------------------------------------------------------------ Excepciones por persona

// Excepciones son los permisos que una persona tiene fuera de su rol, vigentes y pasados.
func Excepciones(ctx context.Context, usuarioID int64) ([]UsuarioPermisoRespuesta, error) {
	filas, err := db.Select[models.UsuarioPermiso](ctx,
		"select * from UsuarioPermisos where UsuarioId = ? order by FechaOtorgado desc, Id desc", usuarioID)
	if err != nil {
		return nil, err
	}
	lista := make([]UsuarioPermisoRespuesta, len(filas))
	for i, p := range filas {
		lista[i] = permisoRespuesta(p)
	}
	return lista, nil
}

// Conceder le da a una persona algo que su rol no le da.
func Conceder(ctx context.Context, d ConcederPermiso, otorgante *int64) (UsuarioPermisoRespuesta, error) {
	expira, err := permisoFecha(d.ExpiraEn)
	if err != nil {
		return UsuarioPermisoRespuesta{}, err
	}
	p, err := permisoConceder(ctx, models.UsuarioPermiso{UsuarioId: d.UsuarioID, Submodulo: d.Submodulo, Accion: d.Accion,
		Alcance: d.Alcance, ExpiraEn: expira, Motivo: d.Motivo, OtorgadoPorId: otorgante})
	if err != nil {
		return UsuarioPermisoRespuesta{}, err
	}
	return permisoRespuesta(p), nil
}

func permisoConceder(ctx context.Context, p models.UsuarioPermiso) (models.UsuarioPermiso, error) {
	if !permisos.EsValido(p.Submodulo, p.Accion) {
		return p, errores.Invalido("'%s' no es una acción de %s", p.Accion, p.Submodulo)
	}
	if p.Alcance == permisos.Temporal && p.ExpiraEn == nil {
		return p, errores.Invalido("Un permiso temporal necesita fecha de vencimiento")
	}
	// "Hasta las 8" cuando ya son las 9: nacería vencido y quien lo pidió seguiría bloqueado sin saber por qué.
	if p.Alcance == permisos.Temporal && !p.ExpiraEn.After(time.Now()) {
		return p, errores.Invalido("Esa hora ya pasó: elige una hora que todavía no llegue.")
	}
	// Fuera de Temporal la fecha no significa nada y guardada confundiría a quien revise por qué caducó.
	if p.Alcance != permisos.Temporal {
		p.ExpiraEn = nil
	}
	p.FechaOtorgado, p.Usos, p.Revocado = net.Ahora(), 0, false

	guardado := p
	if err := model.Create(ctx, &guardado); err != nil {
		return p, err
	}
	// Create relee la fila; la respuesta lleva las fechas como se armaron, igual que .NET.
	p.ID = guardado.ID
	tiemporeal.Avisar("permisos", "concedido", map[string]any{"id": p.ID, "usuarioId": p.UsuarioId})
	return p, nil
}

// Revocar retira una excepción antes de que venza o se gaste. No pasa por la auditoría, como el
// ExecuteUpdate de .NET.
func Revocar(ctx context.Context, id int64) error {
	n, err := db.SelectOne[int](ctx, "select count(*) from UsuarioPermisos where Id = ?", id)
	if err != nil {
		return err
	}
	if n == 0 {
		return errores.NoEncontrado("Permiso no encontrado")
	}
	if _, err := db.Exec(ctx, "update UsuarioPermisos set Revocado = 1 where Id = ?", id); err != nil {
		return err
	}
	tiemporeal.Avisar("permisos", "revocado", map[string]any{"id": id})
	return nil
}

func permisoRespuesta(p models.UsuarioPermiso) UsuarioPermisoRespuesta {
	vigente := !p.Revocado
	if vigente {
		switch p.Alcance {
		case permisos.UnaVez:
			vigente = p.Usos == 0
		case permisos.Temporal:
			vigente = p.ExpiraEn != nil && p.ExpiraEn.After(time.Now())
		}
	}
	return UsuarioPermisoRespuesta{ID: p.ID, UsuarioID: p.UsuarioId, Submodulo: p.Submodulo, Accion: p.Accion,
		Alcance: p.Alcance, ExpiraEn: p.ExpiraEn, Usos: p.Usos, Revocado: p.Revocado, Motivo: p.Motivo,
		FechaOtorgado: p.FechaOtorgado, Vigente: vigente}
}

// permisoFecha lee una fecha opcional del cuerpo. Con "Z" sale de vuelta con "Z", como el DateTime Utc que
// armaba .NET al leerla.
func permisoFecha(raw json.RawMessage) (*net.Fecha, error) {
	texto := strings.TrimSpace(string(raw))
	if texto == "" || texto == "null" {
		return nil, nil
	}
	var f net.Fecha
	if err := f.UnmarshalJSON(raw); err != nil || !strings.HasPrefix(texto, `"`) {
		return nil, errores.Invalido("La fecha %s no es válida", texto)
	}
	if strings.HasSuffix(texto, `Z"`) || strings.HasSuffix(texto, `z"`) {
		f.Time = f.Time.In(net.Ahora().Location())
	}
	return &f, nil
}

// ------------------------------------------------------------------ Solicitudes

// Solicitar pide una acción con la que uno se topó bloqueado. Pulsar dos veces no llena la bandeja del admin:
// se devuelve la que ya está abierta.
func Solicitar(ctx context.Context, usuarioID int64, d SolicitarPermiso) (SolicitudPermisoRespuesta, error) {
	if !permisos.EsValido(d.Submodulo, d.Accion) {
		return SolicitudPermisoRespuesta{}, errores.Invalido("'%s' no es una acción de %s", d.Accion, d.Submodulo)
	}
	abiertas, err := db.Select[models.SolicitudPermiso](ctx, `select * from SolicitudesPermiso
		where UsuarioId = ? and Submodulo = ? and Accion = ? and Estado = ? limit 1`,
		usuarioID, d.Submodulo, d.Accion, SolicitudPendiente)
	if err != nil {
		return SolicitudPermisoRespuesta{}, err
	}
	if len(abiertas) > 0 {
		return solicitudRespuesta(abiertas[0], ""), nil
	}

	s := models.SolicitudPermiso{UsuarioId: usuarioID, Submodulo: d.Submodulo, Accion: d.Accion, Motivo: d.Motivo,
		Referencia: d.Referencia, Estado: SolicitudPendiente, FechaSolicitud: net.Ahora()}
	guardada := s
	if err := model.Create(ctx, &guardada); err != nil {
		return SolicitudPermisoRespuesta{}, err
	}
	s.ID = guardada.ID
	tiemporeal.Avisar("permisos", "solicitada", map[string]any{"id": s.ID})
	return solicitudRespuesta(s, ""), nil
}

func MisSolicitudes(ctx context.Context, usuarioID int64) ([]SolicitudPermisoRespuesta, error) {
	filas, err := db.Select[models.SolicitudPermiso](ctx,
		"select * from SolicitudesPermiso where UsuarioId = ? order by FechaSolicitud desc limit 50", usuarioID)
	if err != nil {
		return nil, err
	}
	lista := make([]SolicitudPermisoRespuesta, len(filas))
	for i, s := range filas {
		lista[i] = solicitudRespuesta(s, "")
	}
	return lista, nil
}

// Solicitudes es la bandeja del admin: lo pendiente arriba aunque sea lo más viejo, que es lo único sobre lo
// que hay algo que hacer.
func Solicitudes(ctx context.Context, soloPendientes bool) ([]SolicitudPermisoRespuesta, error) {
	type fila struct {
		models.SolicitudPermiso
		NombreUsuario string `db:"NombreUsuario"`
	}
	filas, err := db.Select[fila](ctx, `select s.*, u.Nombre as NombreUsuario from SolicitudesPermiso s
		join Usuarios u on u.Id = s.UsuarioId
		where (? = 0 or s.Estado = ?)
		order by case when s.Estado = ? then 0 else 1 end, s.FechaSolicitud desc limit 200`,
		soloPendientes, SolicitudPendiente, SolicitudPendiente)
	if err != nil {
		return nil, err
	}
	lista := make([]SolicitudPermisoRespuesta, len(filas))
	for i, f := range filas {
		lista[i] = solicitudRespuesta(f.SolicitudPermiso, f.NombreUsuario)
	}
	return lista, nil
}

// Aprobar concede lo pedido y cierra la solicitud. El motivo lo escribió quien pidió: se arrastra al permiso
// para que diga para qué era sin abrir la solicitud.
func Aprobar(ctx context.Context, id, adminID int64, d AprobarSolicitud) (SolicitudPermisoRespuesta, error) {
	s, err := solicitudPendiente(ctx, id)
	if err != nil {
		return SolicitudPermisoRespuesta{}, err
	}
	expira, err := permisoFecha(d.ExpiraEn)
	if err != nil {
		return SolicitudPermisoRespuesta{}, err
	}
	p, err := permisoConceder(ctx, models.UsuarioPermiso{UsuarioId: s.UsuarioId, Submodulo: s.Submodulo, Accion: s.Accion,
		Alcance: d.Alcance, ExpiraEn: expira, Motivo: s.Motivo, OtorgadoPorId: &adminID})
	if err != nil {
		return SolicitudPermisoRespuesta{}, err
	}

	resuelta := net.Ahora()
	if err := model.Update(ctx, &s, db.Values{"Estado": int64(SolicitudAprobada), "ResueltaPorId": &adminID,
		"FechaResolucion": &resuelta, "Respuesta": d.Respuesta, "PermisoId": &p.ID}); err != nil {
		return SolicitudPermisoRespuesta{}, err
	}
	s.FechaResolucion = &resuelta
	tiemporeal.Avisar("permisos", "aprobada", map[string]any{"id": s.ID, "usuarioId": s.UsuarioId})
	return solicitudRespuesta(s, ""), nil
}

func Rechazar(ctx context.Context, id, adminID int64, d RechazarSolicitud) (SolicitudPermisoRespuesta, error) {
	s, err := solicitudPendiente(ctx, id)
	if err != nil {
		return SolicitudPermisoRespuesta{}, err
	}
	resuelta := net.Ahora()
	if err := model.Update(ctx, &s, db.Values{"Estado": int64(SolicitudRechazada), "ResueltaPorId": &adminID,
		"FechaResolucion": &resuelta, "Respuesta": d.Respuesta}); err != nil {
		return SolicitudPermisoRespuesta{}, err
	}
	s.FechaResolucion = &resuelta
	tiemporeal.Avisar("permisos", "rechazada", map[string]any{"id": s.ID, "usuarioId": s.UsuarioId})
	return solicitudRespuesta(s, ""), nil
}

// solicitudPendiente evita que dos admins con la bandeja abierta resuelvan dos veces lo mismo.
func solicitudPendiente(ctx context.Context, id int64) (models.SolicitudPermiso, error) {
	lista, err := db.Select[models.SolicitudPermiso](ctx, "select * from SolicitudesPermiso where Id = ?", id)
	if err != nil {
		return models.SolicitudPermiso{}, err
	}
	if len(lista) == 0 {
		return models.SolicitudPermiso{}, errores.NoEncontrado("Solicitud no encontrada")
	}
	if lista[0].Estado != SolicitudPendiente {
		return models.SolicitudPermiso{}, errores.Conflicto("Esa solicitud ya fue resuelta")
	}
	return lista[0], nil
}

func solicitudRespuesta(s models.SolicitudPermiso, usuario string) SolicitudPermisoRespuesta {
	return SolicitudPermisoRespuesta{ID: s.ID, UsuarioID: s.UsuarioId, Usuario: usuario, Submodulo: s.Submodulo,
		Accion: s.Accion, Motivo: s.Motivo, Referencia: s.Referencia, Estado: s.Estado, FechaSolicitud: s.FechaSolicitud,
		FechaResolucion: s.FechaResolucion, Respuesta: s.Respuesta}
}
