package servicios

import (
	"context"
	"encoding/json"
	"strings"
	"time"

	"go.laravel.com/db"

	"app/support/errores"
	"app/support/net"
	"app/support/zona"
	"app/tiemporeal"
)

// AuditoriaFila es un registro de la bitácora como fila del listado: cuántos campos tocó, sin los valores
// (AuditoriaFilaResponse). El registro completo se pide al verlo.
type AuditoriaFila struct {
	ID        int64     `json:"id" db:"Id"`
	Fecha     net.Fecha `json:"fecha" db:"Fecha"`
	UsuarioID *int64    `json:"usuarioId" db:"UsuarioId"`
	Usuario   string    `json:"usuario" db:"Usuario"`
	Entidad   string    `json:"entidad" db:"Entidad"`
	EntidadID string    `json:"entidadId" db:"EntidadId"`
	Accion    string    `json:"accion" db:"Accion"`
	Campos    int       `json:"campos" db:"Campos"`
}

// ResumenAuditoria son los contadores de toda la bitácora y los valores de los filtros de columna.
type ResumenAuditoria struct {
	Total        int      `json:"total"`
	Creados      int      `json:"creados"`
	Actualizados int      `json:"actualizados"`
	Eliminados   int      `json:"eliminados"`
	Entidades    []string `json:"entidades"`
	Usuarios     []string `json:"usuarios"`
}

// AuditoriaFiltros son los de GET /auditoria; nil es "sin filtro".
type AuditoriaFiltros struct {
	Entidad   *string
	Accion    *string
	UsuarioID *int64
	Desde     *time.Time
	Hasta     *time.Time
}

const auditoriaSqlRegistro = `select a.Id, a.Fecha, a.UsuarioId, u.Nombre as Usuario, a.Entidad, a.EntidadId, a.Accion,
	a.ValoresAnteriores, a.ValoresNuevos from Auditoria a left join Usuarios u on u.Id = a.UsuarioId `

// Auditoria son los últimos 300 cambios que casan con los filtros, lo más nuevo primero.
func Auditoria(ctx context.Context, f AuditoriaFiltros) ([]AuditoriaRespuesta, error) {
	where, args := "1 = 1", []any{}
	if f.Entidad != nil {
		where += " and a.Entidad = ?"
		args = append(args, *f.Entidad)
	}
	if f.Accion != nil {
		where += " and a.Accion = ?"
		args = append(args, *f.Accion)
	}
	if f.UsuarioID != nil {
		where += " and a.UsuarioId = ?"
		args = append(args, *f.UsuarioID)
	}
	if f.Desde != nil {
		where += " and a.Fecha >= ?"
		args = append(args, *f.Desde)
	}
	if f.Hasta != nil {
		where += " and a.Fecha <= ?"
		args = append(args, *f.Hasta)
	}
	filas, err := db.Select[ventaAuditoriaFila](ctx, auditoriaSqlRegistro+"where "+where+
		" order by a.Fecha desc, a.Id desc limit 300", args...)
	if err != nil {
		return nil, err
	}
	resultado := make([]AuditoriaRespuesta, 0, len(filas))
	for _, fila := range filas {
		resultado = append(resultado, auditoriaRespuesta(fila))
	}
	return resultado, nil
}

// AuditoriaPorID es un registro con sus valores: lo que muestra "Ver cambios".
func AuditoriaPorID(ctx context.Context, id int64) (AuditoriaRespuesta, error) {
	filas, err := db.Select[ventaAuditoriaFila](ctx, auditoriaSqlRegistro+"where a.Id = ?", id)
	if err != nil {
		return AuditoriaRespuesta{}, err
	}
	if len(filas) == 0 {
		return AuditoriaRespuesta{}, errores.NoEncontrado("No existe el registro de auditoría %d", id)
	}
	return auditoriaRespuesta(filas[0]), nil
}

func auditoriaRespuesta(f ventaAuditoriaFila) AuditoriaRespuesta {
	r := AuditoriaRespuesta{ID: f.ID, Fecha: f.Fecha, UsuarioID: f.UsuarioID, Usuario: "Sistema", Entidad: f.Entidad,
		EntidadID: f.EntidadID, Accion: f.Accion, ValoresAnteriores: ventaLeerValores(f.ValoresAnteriores),
		ValoresNuevos: ventaLeerValores(f.ValoresNuevos)}
	if f.Usuario != nil {
		r.Usuario = *f.Usuario
	}
	return r
}

// ListarAuditoria es una página del listado, buscada, filtrada y ordenada en la base.
func ListarAuditoria(ctx context.Context, c ConsultaTabla) (Pagina[AuditoriaFila], error) {
	where, args := auditoriaFiltrar(c)
	desde := "from Auditoria a left join Usuarios u on u.Id = a.UsuarioId where " + where
	total, err := db.SelectOne[int](ctx, "select count(*) "+desde, args...)
	if err != nil {
		return Pagina[AuditoriaFila]{}, err
	}
	sentido := " asc"
	if c.Descendente() {
		sentido = " desc"
	}
	columna, ok := map[string]string{"usuario": "u.Nombre", "entidad": "a.Entidad", "entidadId": "a.EntidadId",
		"accion": "a.Accion"}[c.Columna()]
	if !ok {
		columna = "a.Fecha"
	}
	filas, err := db.Select[AuditoriaFila](ctx, `select a.Id, a.Fecha, a.UsuarioId, coalesce(u.Nombre, 'Sistema') as Usuario,
		a.Entidad, a.EntidadId, a.Accion, coalesce(json_length(coalesce(a.ValoresNuevos, a.ValoresAnteriores)), 0) as Campos `+
		desde+" order by "+columna+sentido+", a.Id"+sentido+" limit ? offset ?",
		append(args, c.PorPaginaSegura(), c.Desplazamiento())...)
	if err != nil {
		return Pagina[AuditoriaFila]{}, err
	}
	if filas == nil {
		filas = []AuditoriaFila{}
	}
	return Pagina[AuditoriaFila]{Items: filas, Total: total, Pagina: c.PaginaSegura(), PorPagina: c.PorPaginaSegura()}, nil
}

// auditoriaFiltrar son el buscador y los filtros de la tabla. Lo comparten el listado y la depuración: esta
// tiene que borrar exactamente lo que el listado mostraba. Los valores (JSON) quedan fuera del buscador.
func auditoriaFiltrar(c ConsultaTabla) (string, []any) {
	where, args := "1 = 1", []any{}
	if texto := c.TextoBuscado(); texto != "" {
		where += " and (a.Entidad like ? or a.EntidadId like ? or a.Accion like ? or u.Nombre like ?)"
		args = append(args, Like(texto), Like(texto), Like(texto), Like(texto))
	}
	if entidad := c.ValorDe("entidad"); entidad != "" {
		where += " and a.Entidad = ?"
		args = append(args, entidad)
	}
	if accion := c.ValorDe("accion"); accion != "" {
		where += " and a.Accion = ?"
		args = append(args, accion)
	}
	if entidadID := c.ValorDe("entidadId"); entidadID != "" {
		where += " and a.EntidadId like ?"
		args = append(args, Like(entidadID))
	}
	if usuario := c.ValorDe("usuario"); usuario != "" {
		where += " and u.Nombre = ?"
		args = append(args, usuario)
	}
	// La fecha se guarda en UTC pero se filtra por día de calle: con el borrado por fecha, no convertirla
	// sería borrar el día equivocado.
	desde, hasta := inventarioRangoFechas(c, "fecha")
	if desde != nil {
		where += " and a.Fecha >= ?"
		args = append(args, zona.AUtc(*desde))
	}
	if hasta != nil {
		where += " and a.Fecha <= ?"
		args = append(args, zona.AUtc(*hasta))
	}
	return where, args
}

// auditoriaLoteBorrado: un solo DELETE de cientos de miles de filas bloquea la tabla a quien esté guardando.
const auditoriaLoteBorrado = 5000

// EliminarAuditoria borra lo que el buscador y los filtros dejan a la vista y deja un registro que dice qué
// se depuró. Ese registro va después del borrado: antes, un borrado sin filtros se lo llevaría también.
func EliminarAuditoria(ctx context.Context, c ConsultaTabla, usuarioID *int64) (int, error) {
	where, args := auditoriaFiltrar(c)
	eliminados := 0
	for {
		// Primero los ids: MySQL no deja borrar de una tabla filtrando con un join sobre ella misma.
		ids, err := db.Select[int64](ctx, "select a.Id from Auditoria a left join Usuarios u on u.Id = a.UsuarioId where "+
			where+" order by a.Id limit ?", append(args, auditoriaLoteBorrado)...)
		if err != nil {
			return eliminados, err
		}
		if len(ids) == 0 {
			break
		}
		res, err := db.Exec(ctx, "delete from Auditoria where Id in (?)", db.In(ids))
		if err != nil {
			return eliminados, err
		}
		borrados, _ := res.RowsAffected()
		// Otra persona pudo borrarlos a la vez; sin esto el ciclo no termina.
		if borrados == 0 {
			break
		}
		eliminados += int(borrados)
	}
	if eliminados == 0 {
		return 0, nil
	}

	valores := struct {
		Registros int     `json:"Registros eliminados"`
		Busqueda  *string `json:"Búsqueda"`
		Filtros   string  `json:"Filtros"`
	}{eliminados, nil, auditoriaDescribirFiltros(c)}
	if texto := c.TextoBuscado(); texto != "" {
		valores.Busqueda = &texto
	}
	crudo, err := json.Marshal(valores)
	if err != nil {
		return eliminados, err
	}
	if _, err := db.Exec(ctx, "insert into Auditoria (Fecha, UsuarioId, Entidad, EntidadId, Accion, ValoresAnteriores, ValoresNuevos) "+
		"values (utc_timestamp(6), ?, 'Auditoria', 'depuración', 'ELIMINADO', ?, null)", usuarioID, string(crudo)); err != nil {
		return eliminados, err
	}
	tiemporeal.Avisar("auditoria", "depurada", struct {
		Eliminados int `json:"eliminados"`
	}{eliminados})
	return eliminados, nil
}

// auditoriaDescribirFiltros son los filtros puestos en una línea legible; "Ninguno" si se borró todo.
func auditoriaDescribirFiltros(c ConsultaTabla) string {
	nombres := map[string]string{"fecha": "Fecha", "usuario": "Usuario", "entidad": "Entidad", "accion": "Acción",
		"entidadId": "Registro"}
	var partes []string
	for _, f := range c.Filtros {
		if f.Valor == nil || strings.TrimSpace(*f.Valor) == "" {
			continue
		}
		nombre, ok := nombres[f.Columna]
		if !ok {
			nombre = f.Columna
		}
		if f.ValorHasta == nil || strings.TrimSpace(*f.ValorHasta) == "" {
			partes = append(partes, nombre+": "+*f.Valor)
		} else {
			partes = append(partes, nombre+": "+*f.Valor+" → "+*f.ValorHasta)
		}
	}
	if len(partes) == 0 {
		return "Ninguno"
	}
	return strings.Join(partes, " · ")
}

// ResumenDeAuditoria son los contadores de toda la bitácora, por acción, y los valores de los filtros.
func ResumenDeAuditoria(ctx context.Context) (ResumenAuditoria, error) {
	type porAccion struct {
		Accion   string `db:"Accion"`
		Cantidad int    `db:"Cantidad"`
	}
	grupos, err := db.Select[porAccion](ctx, "select Accion, count(*) as Cantidad from Auditoria group by Accion")
	if err != nil {
		return ResumenAuditoria{}, err
	}
	var r ResumenAuditoria
	for _, g := range grupos {
		r.Total += g.Cantidad
		switch g.Accion {
		case "CREADO":
			r.Creados = g.Cantidad
		case "ACTUALIZADO":
			r.Actualizados = g.Cantidad
		case "ELIMINADO":
			r.Eliminados = g.Cantidad
		}
	}
	if r.Entidades, err = EntidadesAuditadas(ctx); err != nil {
		return ResumenAuditoria{}, err
	}
	r.Usuarios, err = db.Select[string](ctx, `select distinct u.Nombre from Usuarios u
		where exists (select 1 from Auditoria a where a.UsuarioId = u.Id) order by u.Nombre`)
	if r.Usuarios == nil {
		r.Usuarios = []string{}
	}
	return r, err
}

// EntidadesAuditadas son las entidades que ya tienen algún cambio.
func EntidadesAuditadas(ctx context.Context) ([]string, error) {
	entidades, err := db.Select[string](ctx, "select distinct Entidad from Auditoria order by Entidad")
	if entidades == nil {
		entidades = []string{}
	}
	return entidades, err
}
