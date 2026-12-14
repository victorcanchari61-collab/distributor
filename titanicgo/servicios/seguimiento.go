package servicios

// Gestión y seguimiento de un cliente (SeguimientoClienteService en .NET): el historial de contactos, el siguiente
// contacto programado y la agenda de quien vende. Un cliente tiene un solo contacto programado a la vez: al
// programar uno nuevo, el anterior pasa a cumplido.

import (
	"context"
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
	"app/support/zona"
	"app/tiemporeal"
)

const (
	SeguimientoProgramado = "PROGRAMADO"
	SeguimientoCumplido   = "CUMPLIDO"
)

// seguimientoCuando es la guía de cuándo elegir cada resultado, en el orden de CaidaResultados.
var seguimientoCuando = map[string]string{
	"OPORTUNIDAD":    "Interesado en comprar, solicita cotización.",
	"SEGUIMIENTO":    "Solicita contactar después, sin necesidad de stock.",
	"CON_OBJECIONES": "Precio no competitivo, compra a la competencia, problema de crédito, reclamo pendiente.",
	"SIN_RESPUESTA":  "No contesta.",
	"NO_RECUPERABLE": "No está interesado, datos incorrectos, negocio cerrado.",
}

// ------------------------------------------------------------------ Catálogo y buscador

type TipoContactoRespuesta struct {
	Clave    string `json:"clave"`
	Etiqueta string `json:"etiqueta"`
}

type ResultadoGestionRespuesta struct {
	Clave    string `json:"clave"`
	Etiqueta string `json:"etiqueta"`
	Tono     string `json:"tono"`
	Cuando   string `json:"cuando"`
}

type CatalogoSeguimiento struct {
	Tipos      []TipoContactoRespuesta     `json:"tipos"`
	Resultados []ResultadoGestionRespuesta `json:"resultados"`
}

func SeguimientoCatalogo() CatalogoSeguimiento {
	c := CatalogoSeguimiento{}
	for _, t := range CaidaTiposContacto {
		c.Tipos = append(c.Tipos, TipoContactoRespuesta{t, CaidaTipoContactoEtiqueta(t)})
	}
	for _, r := range CaidaResultados {
		c.Resultados = append(c.Resultados, ResultadoGestionRespuesta{r.Clave, r.Etiqueta, r.Tono, seguimientoCuando[r.Clave]})
	}
	return c
}

type ClienteBuscado struct {
	ID        int64   `json:"id" db:"Id"`
	Codigo    string  `json:"codigo" db:"-"`
	Nombre    string  `json:"nombre" db:"Nombre"`
	Documento string  `json:"documento" db:"Documento"`
	Mercado   *string `json:"mercado" db:"Mercado"`
	Activo    bool    `json:"activo" db:"Activo"`
}

// SeguimientoBuscar son los clientes (de los que ve quien pregunta) que coinciden por nombre, documento o código.
func SeguimientoBuscar(ctx context.Context, texto string) ([]ClienteBuscado, error) {
	buscado := strings.TrimSpace(texto)
	if len([]rune(buscado)) < 2 {
		return []ClienteBuscado{}, nil
	}
	visibles, args, _, err := CaidaVisibles(ctx, "c")
	if err != nil {
		return nil, err
	}
	patron := "%" + caidaLikeEscapar(buscado) + "%"
	donde := "c.Nombre like ? or c.Documento like ?"
	filtro := []any{patron, patron}
	// "CLI00017" también sirve: el código es el id con ceros.
	if len(buscado) > 3 && strings.EqualFold(buscado[:3], "CLI") {
		if n, err := strconv.ParseInt(strings.TrimSpace(buscado[3:]), 10, 32); err == nil {
			donde += " or c.Id = ?"
			filtro = append(filtro, n)
		}
	}
	filas, err := db.Select[ClienteBuscado](ctx, `select c.Id, c.Nombre, c.Documento, m.Nombre as Mercado, c.Activo
		from Clientes c left join Mercados m on m.Id = c.MercadoId
		where `+visibles+` and (`+donde+`) order by c.Activo desc, c.Nombre limit 20`, append(args, filtro...)...)
	if err != nil {
		return nil, err
	}
	for i := range filas {
		filas[i].Codigo = CodigoCliente(filas[i].ID)
	}
	return filas, nil
}

// ------------------------------------------------------------------ Gestiones

type GestionRespuesta struct {
	ID                  int64      `json:"id"`
	ClienteID           int64      `json:"clienteId"`
	Fecha               net.Fecha  `json:"fecha"`
	TipoContacto        string     `json:"tipoContacto"`
	TipoEtiqueta        string     `json:"tipoEtiqueta"`
	Resultado           string     `json:"resultado"`
	ResultadoEtiqueta   string     `json:"resultadoEtiqueta"`
	Tono                string     `json:"tono"`
	Comentario          *string    `json:"comentario"`
	RegistradoPor       *string    `json:"registradoPor"`
	ProximoSeguimiento  *net.Fecha `json:"proximoSeguimiento"`
	ProximoTipoContacto *string    `json:"proximoTipoContacto"`
	ProximoTipoEtiqueta *string    `json:"proximoTipoEtiqueta"`
	ProximaAccion       *string    `json:"proximaAccion"`
	SeguimientoEstado   *string    `json:"seguimientoEstado"`
	Vencida             bool       `json:"vencida"`
}

type GestionesCliente struct {
	Items          []GestionRespuesta `json:"items"`
	ProximaGestion *GestionRespuesta  `json:"proximaGestion"`
	TotalAnio      int                `json:"totalAnio"`
	DesdeAnio      net.Fecha          `json:"desdeAnio"`
}

type gestionFila struct {
	models.GestionCliente
	Usuario *string `db:"Usuario"`
}

const gestionSelect = `select g.*, u.Nombre as Usuario from GestionesCliente g left join Usuarios u on u.Id = g.UsuarioId`

func gestionMapear(f gestionFila, ahora time.Time) GestionRespuesta {
	g := f.GestionCliente
	etiqueta, tono := CaidaResultadoDe(g.Resultado)
	r := GestionRespuesta{
		ID: g.ID, ClienteID: g.ClienteId, Fecha: g.Fecha, TipoContacto: g.TipoContacto,
		TipoEtiqueta: CaidaTipoContactoEtiqueta(g.TipoContacto), Resultado: g.Resultado, ResultadoEtiqueta: etiqueta,
		Tono: tono, Comentario: g.Comentario, RegistradoPor: f.Usuario, ProximoSeguimiento: g.ProximoSeguimiento,
		ProximaAccion: g.ProximaAccion, SeguimientoEstado: g.SeguimientoEstado,
	}
	if g.ProximoSeguimiento != nil {
		tipo := g.TipoContacto
		if g.ProximoTipoContacto != nil {
			tipo = *g.ProximoTipoContacto
		}
		etiquetaTipo := CaidaTipoContactoEtiqueta(tipo)
		r.ProximoTipoContacto, r.ProximoTipoEtiqueta = &tipo, &etiquetaTipo
	} else {
		r.ProximoTipoContacto = g.ProximoTipoContacto
	}
	r.Vencida = gestionProgramada(g) && g.ProximoSeguimiento != nil && g.ProximoSeguimiento.Before(ahora)
	return r
}

func gestionProgramada(g models.GestionCliente) bool {
	return g.SeguimientoEstado != nil && *g.SeguimientoEstado == SeguimientoProgramado
}

// SeguimientoGestiones es el historial de contactos con el cliente, del más nuevo al más viejo.
func SeguimientoGestiones(ctx context.Context, clienteID int64) (GestionesCliente, error) {
	if err := seguimientoExigirVisible(ctx, clienteID); err != nil {
		return GestionesCliente{}, err
	}
	return seguimientoGestiones(ctx, clienteID, zona.Hoy())
}

func seguimientoGestiones(ctx context.Context, clienteID int64, hoy time.Time) (GestionesCliente, error) {
	ahora := time.Now().UTC()
	filas, err := db.Select[gestionFila](ctx, gestionSelect+" where g.ClienteId = ? order by g.Fecha desc, g.Id desc", clienteID)
	if err != nil {
		return GestionesCliente{}, err
	}
	desdeAnio := time.Date(hoy.Year(), 1, 1, 0, 0, 0, 0, time.UTC)
	inicioAnio := zona.AUtc(desdeAnio)
	res := GestionesCliente{Items: make([]GestionRespuesta, 0, len(filas)), DesdeAnio: net.Fecha{Time: desdeAnio}}
	for _, f := range filas {
		res.Items = append(res.Items, gestionMapear(f, ahora))
		if !f.Fecha.Before(inicioAnio) {
			res.TotalAnio++
		}
	}
	for i, g := range res.Items {
		if g.SeguimientoEstado == nil || *g.SeguimientoEstado != SeguimientoProgramado || g.ProximoSeguimiento == nil {
			continue
		}
		if res.ProximaGestion == nil || g.ProximoSeguimiento.Before(res.ProximaGestion.ProximoSeguimiento.Time) {
			res.ProximaGestion = &res.Items[i]
		}
	}
	return res, nil
}

// GuardarGestionDatos es una gestión nueva o la corrección de una ya hecha. ProximoSeguimiento va en hora de
// Perú, sin zona; sin él no hay siguiente contacto.
type GuardarGestionDatos struct {
	TipoContacto        string     `json:"tipoContacto"`
	Resultado           string     `json:"resultado"`
	Comentario          *string    `json:"comentario"`
	ProximoSeguimiento  *net.Fecha `json:"proximoSeguimiento"`
	ProximoTipoContacto *string    `json:"proximoTipoContacto"`
	ProximaAccion       *string    `json:"proximaAccion"`
}

func (d GuardarGestionDatos) validar() error {
	return errores.Validar(
		errores.Si(!slices.Contains(CaidaTiposContacto, d.TipoContacto), "Elige cómo fue el contacto: llamada, WhatsApp, visita o correo"),
		errores.Si(!seguimientoResultadoValido(d.Resultado), "Elige el resultado de la gestión"),
		seguimientoMaximo("Comentario", d.Comentario, 500),
		errores.Si(d.ProximoTipoContacto != nil && !slices.Contains(CaidaTiposContacto, *d.ProximoTipoContacto),
			"Elige cómo será el próximo contacto: llamada, WhatsApp, visita o correo"),
		seguimientoMaximo("Proxima Accion", d.ProximaAccion, 150),
	)
}

func seguimientoResultadoValido(r string) bool {
	for _, x := range CaidaResultados {
		if x.Clave == r {
			return true
		}
	}
	return false
}

func seguimientoMaximo(campo string, s *string, maximo int) string {
	if s == nil || largo(*s) <= maximo {
		return ""
	}
	return "'" + campo + "' debe ser menor o igual que " + strconv.Itoa(maximo) + " caracteres. Ingresó " +
		strconv.Itoa(largo(*s)) + " caracteres."
}

// seguimientoProximoUtc es el día y la hora (de Perú) pasados a UTC. No puede ser un día que ya pasó.
func seguimientoProximoUtc(local *net.Fecha) (*net.Fecha, error) {
	if local == nil {
		return nil, nil
	}
	if caidaSoloDia(local.Time).Before(zona.Hoy()) {
		return nil, errores.Invalido("El día del próximo seguimiento no puede ser anterior a hoy")
	}
	return &net.Fecha{Time: zona.AUtc(local.Time)}, nil
}

func seguimientoAplicarProximo(g *models.GestionCliente, proximo *net.Fecha, d GuardarGestionDatos) {
	if proximo == nil {
		g.ProximoSeguimiento, g.ProximoTipoContacto, g.ProximaAccion, g.SeguimientoEstado = nil, nil, nil, nil
		return
	}
	tipo := d.TipoContacto
	if d.ProximoTipoContacto != nil {
		tipo = *d.ProximoTipoContacto
	}
	estado := SeguimientoProgramado
	g.ProximoSeguimiento, g.ProximoTipoContacto, g.ProximaAccion, g.SeguimientoEstado = proximo, &tipo, seguimientoLimpiar(d.ProximaAccion), &estado
}

// seguimientoCumplirProgramados da por cumplido el contacto que estaba programado: la gestión nueva ES ese contacto.
func seguimientoCumplirProgramados(ctx context.Context, clienteID int64, excepto *int64) error {
	previos, err := db.Select[models.GestionCliente](ctx,
		"select * from GestionesCliente where ClienteId = ? and SeguimientoEstado = ? for update", clienteID, SeguimientoProgramado)
	if err != nil {
		return err
	}
	for _, g := range previos {
		if excepto != nil && g.ID == *excepto {
			continue
		}
		cumplido := SeguimientoCumplido
		g.SeguimientoEstado = &cumplido
		if err := model.Save(ctx, &g); err != nil {
			return err
		}
	}
	return nil
}

func seguimientoLimpiar(s *string) *string {
	if s == nil || strings.TrimSpace(*s) == "" {
		return nil
	}
	t := strings.TrimSpace(*s)
	return &t
}

type gestionAviso struct {
	ClienteID int64 `json:"clienteId"`
	ID        int64 `json:"id"`
}

// RegistrarGestion anota un contacto con el cliente y, si se pide, programa el siguiente.
func RegistrarGestion(ctx context.Context, clienteID int64, d GuardarGestionDatos) (GestionRespuesta, error) {
	if err := d.validar(); err != nil {
		return GestionRespuesta{}, err
	}
	if err := seguimientoExigirVisible(ctx, clienteID); err != nil {
		return GestionRespuesta{}, err
	}
	proximo, err := seguimientoProximoUtc(d.ProximoSeguimiento)
	if err != nil {
		return GestionRespuesta{}, err
	}
	ahora := net.Ahora()
	g := models.GestionCliente{ClienteId: clienteID, Fecha: ahora, FechaCreacion: ahora, TipoContacto: d.TipoContacto,
		Resultado: d.Resultado, Comentario: seguimientoLimpiar(d.Comentario)}
	if u := models.UsuarioActual(ctx); u != nil {
		id := u.ID
		g.UsuarioId = &id
	}
	seguimientoAplicarProximo(&g, proximo, d)
	// Como .NET, la gestión nueva se guarda antes que el contacto que pasa a cumplido (así queda en la auditoría).
	err = db.Transaction(ctx, func(ctx context.Context) error {
		if err := model.Create(ctx, &g); err != nil {
			return err
		}
		return seguimientoCumplirProgramados(ctx, clienteID, &g.ID)
	})
	if err != nil {
		return GestionRespuesta{}, err
	}
	tiemporeal.Avisar("seguimientos", "creado", gestionAviso{clienteID, g.ID})
	return seguimientoUna(ctx, g.ID)
}

// ActualizarGestion corrige una gestión. Una que ya se cumplió es historia: solo se retoca lo que se iba a hacer.
func ActualizarGestion(ctx context.Context, gestionID int64, d GuardarGestionDatos) (GestionRespuesta, error) {
	if err := d.validar(); err != nil {
		return GestionRespuesta{}, err
	}
	var clienteID int64
	err := db.Transaction(ctx, func(ctx context.Context) error {
		g, err := seguimientoGestion(ctx, gestionID)
		if err != nil {
			return err
		}
		clienteID = g.ClienteId
		if err := seguimientoExigirVisible(ctx, g.ClienteId); err != nil {
			return err
		}
		g.TipoContacto, g.Resultado, g.Comentario = d.TipoContacto, d.Resultado, seguimientoLimpiar(d.Comentario)
		if g.SeguimientoEstado != nil && *g.SeguimientoEstado == SeguimientoCumplido {
			if g.ProximoSeguimiento != nil {
				g.ProximaAccion = seguimientoLimpiar(d.ProximaAccion)
			}
		} else {
			proximo, err := seguimientoProximoUtc(d.ProximoSeguimiento)
			if err != nil {
				return err
			}
			seguimientoAplicarProximo(&g, proximo, d)
			if err := model.Save(ctx, &g); err != nil {
				return err
			}
			if proximo != nil {
				return seguimientoCumplirProgramados(ctx, g.ClienteId, &g.ID)
			}
			return nil
		}
		return model.Save(ctx, &g)
	})
	if err != nil {
		return GestionRespuesta{}, err
	}
	tiemporeal.Avisar("seguimientos", "actualizado", gestionAviso{clienteID, gestionID})
	return seguimientoUna(ctx, gestionID)
}

// ReprogramarGestion cambia el día y la hora de un contacto que sigue programado.
func ReprogramarGestion(ctx context.Context, gestionID int64, proximoLocal net.Fecha) (GestionRespuesta, error) {
	var clienteID int64
	err := db.Transaction(ctx, func(ctx context.Context) error {
		g, err := seguimientoGestion(ctx, gestionID)
		if err != nil {
			return err
		}
		clienteID = g.ClienteId
		if err := seguimientoExigirVisible(ctx, g.ClienteId); err != nil {
			return err
		}
		if !gestionProgramada(g) {
			return errores.Invalido("Solo se puede reprogramar un contacto que sigue programado")
		}
		proximo, err := seguimientoProximoUtc(&proximoLocal)
		if err != nil {
			return err
		}
		g.ProximoSeguimiento = proximo
		return model.Save(ctx, &g)
	})
	if err != nil {
		return GestionRespuesta{}, err
	}
	tiemporeal.Avisar("seguimientos", "actualizado", gestionAviso{clienteID, gestionID})
	return seguimientoUna(ctx, gestionID)
}

func seguimientoGestion(ctx context.Context, id int64) (models.GestionCliente, error) {
	g, err := db.Select[models.GestionCliente](ctx, "select * from GestionesCliente where Id = ? for update", id)
	if err != nil {
		return models.GestionCliente{}, err
	}
	if len(g) == 0 {
		return models.GestionCliente{}, errores.NoEncontrado("Gestión no encontrada")
	}
	return g[0], nil
}

func seguimientoUna(ctx context.Context, id int64) (GestionRespuesta, error) {
	f, err := db.SelectOne[gestionFila](ctx, gestionSelect+" where g.Id = ?", id)
	if err != nil {
		return GestionRespuesta{}, err
	}
	return gestionMapear(f, time.Now().UTC()), nil
}

// seguimientoExigirVisible: el cliente existe y quien pregunta puede verlo (el alcance del CRM).
func seguimientoExigirVisible(ctx context.Context, clienteID int64) error {
	existe, err := db.Select[int64](ctx, "select Id from Clientes where Id = ? limit 1", clienteID)
	if err != nil {
		return err
	}
	if len(existe) == 0 {
		return errores.NoEncontrado("Cliente no encontrado")
	}
	visibles, args, soloPropios, err := CaidaVisibles(ctx, "c")
	if err != nil || !soloPropios {
		return err
	}
	ve, err := db.Select[int64](ctx, "select c.Id from Clientes c where c.Id = ? and "+visibles+" limit 1",
		append([]any{clienteID}, args...)...)
	if err != nil {
		return err
	}
	if len(ve) == 0 {
		return errores.Prohibido("Este cliente no es de tus rutas")
	}
	return nil
}

// ------------------------------------------------------------------ Agenda

type AgendaItem struct {
	GestionID         int64     `json:"gestionId"`
	ClienteID         int64     `json:"clienteId"`
	Codigo            string    `json:"codigo"`
	Cliente           string    `json:"cliente"`
	Telefono          *string   `json:"telefono"`
	Mercado           *string   `json:"mercado"`
	Ruta              *string   `json:"ruta"`
	Proximo           net.Fecha `json:"proximo"`
	TipoContacto      string    `json:"tipoContacto"`
	TipoEtiqueta      string    `json:"tipoEtiqueta"`
	ProximaAccion     *string   `json:"proximaAccion"`
	Vencida           bool      `json:"vencida"`
	EsHoy             bool      `json:"esHoy"`
	ResultadoEtiqueta string    `json:"resultadoEtiqueta"`
	Tono              string    `json:"tono"`
	ProgramadoPor     *string   `json:"programadoPor"`
}

type AgendaSeguimiento struct {
	Vencidos int          `json:"vencidos"`
	Hoy      int          `json:"hoy"`
	Proximos int          `json:"proximos"`
	Dias     int          `json:"dias"`
	SoloMios bool         `json:"soloMios"`
	Items    []AgendaItem `json:"items"`
}

// SeguimientoAgenda son los contactos programados (vencidos, de hoy y de los próximos días) que quien pregunta
// puede ver; con soloMios, los que registró o son de sus clientes (asignados o de sus rutas).
func SeguimientoAgenda(ctx context.Context, soloMios bool, dias int) (AgendaSeguimiento, error) {
	u := models.UsuarioActual(ctx)
	if u == nil {
		return AgendaSeguimiento{}, errores.NoAutorizado("Inicia sesión para ver tu agenda")
	}
	if dias < 0 || dias > 60 {
		return AgendaSeguimiento{}, errores.Invalido("Elige entre 0 y 60 días.")
	}
	alcance, err := permisos.Alcance(ctx, u.ID, CaidaSubmodulo)
	if err != nil {
		return AgendaSeguimiento{}, err
	}
	rutas, err := clienteRutasDe(ctx, u.ID)
	if err != nil {
		return AgendaSeguimiento{}, err
	}
	suyo := func(extra string) (string, []any) {
		if len(rutas) == 0 {
			return "(" + extra + "c.VendedorId = ?)", []any{u.ID}
		}
		return "(" + extra + "c.VendedorId = ? or c.RutaId in (?))", []any{u.ID, db.In(rutas)}
	}
	ahora := time.Now().UTC()
	hoy := zona.Hoy()
	limite := zona.AUtc(hoy.AddDate(0, 0, dias+1))
	donde := "g.SeguimientoEstado = ? and g.ProximoSeguimiento is not null and g.ProximoSeguimiento < ?"
	args := []any{SeguimientoProgramado, limite}
	if alcance != permisos.AlcanceTodos {
		cond, a := suyo("")
		donde, args = donde+" and "+cond, append(args, a...)
	}
	if soloMios {
		cond, a := suyo("g.UsuarioId = ? or ")
		donde, args = donde+" and "+cond, append(append(args, u.ID), a...)
	}
	type fila struct {
		ID                  int64     `db:"Id"`
		ClienteID           int64     `db:"ClienteId"`
		Cliente             string    `db:"Cliente"`
		Telefono            *string   `db:"Telefono"`
		Mercado             *string   `db:"Mercado"`
		Ruta                *string   `db:"Ruta"`
		Proximo             net.Fecha `db:"ProximoSeguimiento"`
		TipoContacto        string    `db:"TipoContacto"`
		ProximoTipoContacto *string   `db:"ProximoTipoContacto"`
		ProximaAccion       *string   `db:"ProximaAccion"`
		Resultado           string    `db:"Resultado"`
		Usuario             *string   `db:"Usuario"`
	}
	filas, err := db.Select[fila](ctx, `select g.Id, g.ClienteId, c.Nombre as Cliente, c.Telefono, m.Nombre as Mercado,
		r.Nombre as Ruta, g.ProximoSeguimiento, g.TipoContacto, g.ProximoTipoContacto, g.ProximaAccion, g.Resultado,
		u.Nombre as Usuario
		from GestionesCliente g join Clientes c on c.Id = g.ClienteId left join Mercados m on m.Id = c.MercadoId
		left join Rutas r on r.Id = c.RutaId left join Usuarios u on u.Id = g.UsuarioId
		where `+donde+` order by g.ProximoSeguimiento`, args...)
	if err != nil {
		return AgendaSeguimiento{}, err
	}
	res := AgendaSeguimiento{Dias: dias, SoloMios: soloMios, Items: make([]AgendaItem, 0, len(filas))}
	for _, f := range filas {
		tipo := f.TipoContacto
		if f.ProximoTipoContacto != nil {
			tipo = *f.ProximoTipoContacto
		}
		resultado, tono := CaidaResultadoDe(f.Resultado)
		item := AgendaItem{
			GestionID: f.ID, ClienteID: f.ClienteID, Codigo: CodigoCliente(f.ClienteID), Cliente: f.Cliente,
			Telefono: f.Telefono, Mercado: f.Mercado, Ruta: f.Ruta, Proximo: f.Proximo, TipoContacto: tipo,
			TipoEtiqueta: CaidaTipoContactoEtiqueta(tipo), ProximaAccion: f.ProximaAccion,
			Vencida: f.Proximo.Before(ahora), EsHoy: !f.Proximo.Before(ahora) && caidaDiaDe(f.Proximo.Time).Equal(hoy),
			ResultadoEtiqueta: resultado, Tono: tono, ProgramadoPor: f.Usuario,
		}
		switch {
		case item.Vencida:
			res.Vencidos++
		case item.EsHoy:
			res.Hoy++
		default:
			res.Proximos++
		}
		res.Items = append(res.Items, item)
	}
	return res, nil
}
