package servicios

// Asistencia: un empleado, un día. Se marca a mano y no se corrige en el sitio sin
// rastro: una marca equivocada se anula y, si hacía falta otra, se registra de nuevo. Todo cambio pasa por la
// planilla de esa semana: si ya está pagada se rechaza, y si está en borrador se recalcula en la misma
// transacción.

import (
	"context"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/support/errores"
	"app/support/net"
	"app/support/zona"
	"app/tiemporeal"
)

const (
	AsistenciaPresente = "PRESENTE"
	AsistenciaTardanza = "TARDANZA"
	AsistenciaFalta    = "FALTA"
	AsistenciaPermiso  = "PERMISO"
)

var asistenciaEstados = []string{AsistenciaPresente, AsistenciaTardanza, AsistenciaFalta, AsistenciaPermiso}

type AsistenciaRespuesta struct {
	ID            int64     `json:"id" db:"Id"`
	EmpleadoID    int64     `json:"empleadoId" db:"EmpleadoId"`
	Empleado      string    `json:"empleado" db:"Empleado"`
	Cargo         *string   `json:"cargo" db:"Cargo"`
	Fecha         net.Fecha `json:"fecha" db:"Fecha"`
	Estado        string    `json:"estado" db:"Estado"`
	Observacion   *string   `json:"observacion" db:"Observacion"`
	Usuario       *string   `json:"usuario" db:"Usuario"`
	FechaRegistro net.Fecha `json:"fechaRegistro" db:"FechaRegistro"`
	Anulado       bool      `json:"anulado" db:"Anulado"`
}

// EmpleadoAsistencia es un empleado para pasar lista o filtrar. Van también los desactivados: quien cesó a mitad de
// semana se marca hasta su fecha de cese.
type EmpleadoAsistencia struct {
	ID             int64      `json:"id" db:"Id"`
	NombreCompleto string     `json:"nombreCompleto" db:"NombreCompleto"`
	Cargo          *string    `json:"cargo" db:"Cargo"`
	Activo         bool       `json:"activo" db:"Activo"`
	FechaIngreso   *net.Fecha `json:"fechaIngreso" db:"FechaIngreso"`
	FechaCese      *net.Fecha `json:"fechaCese" db:"FechaCese"`
}

type ResumenAsistencia struct {
	Presentes int `json:"presentes"`
	Tardanzas int `json:"tardanzas"`
	Faltas    int `json:"faltas"`
	Permisos  int `json:"permisos"`
}

type AsistenciaDatos struct {
	EmpleadoID  int64     `json:"empleadoId"`
	Fecha       net.Fecha `json:"fecha"`
	Estado      string    `json:"estado"`
	Observacion *string   `json:"observacion"`
}

type AsistenciaEdicion struct {
	Estado      string  `json:"estado"`
	Observacion *string `json:"observacion"`
}

// PaseDeLista es la marca de varios empleados de un día: al que ya tiene marca se le corrige; al que no, se le
// registra.
type PaseDeLista struct {
	Fecha  net.Fecha  `json:"fecha"`
	Marcas []MarcaDia `json:"marcas"`
}

type MarcaDia struct {
	EmpleadoID  int64   `json:"empleadoId"`
	Estado      string  `json:"estado"`
	Observacion *string `json:"observacion"`
}

type PaseDeListaRespuesta struct {
	Creadas    int `json:"creadas"`
	Corregidas int `json:"corregidas"`
}

type asistenciaAvisoDia struct {
	Fecha      net.Fecha `json:"fecha"`
	Creadas    int       `json:"creadas"`
	Corregidas int       `json:"corregidas"`
}

const asistenciaSelect = `
	select a.Id, a.EmpleadoId, trim(concat(e.Nombres, ' ', e.Apellidos)) as Empleado, e.Cargo, a.Fecha, a.Estado,
		a.Observacion, u.Nombre as Usuario, a.FechaRegistro, a.Anulado
	from Asistencias a
	inner join Empleados e on e.Id = a.EmpleadoId
	left join Usuarios u on u.Id = a.UsuarioId`

// AsistenciaDia es el día de una fecha (sin la hora).
func AsistenciaDia(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
}

// Asistencias son las marcas del rango, por fecha y apellido. Salen también las anuladas.
func Asistencias(ctx context.Context, desde, hasta time.Time, empleadoID *int64) ([]AsistenciaRespuesta, error) {
	consulta := asistenciaSelect + " where a.Fecha >= ? and a.Fecha <= ?"
	args := []any{AsistenciaDia(desde), AsistenciaDia(hasta)}
	if empleadoID != nil {
		consulta += " and a.EmpleadoId = ?"
		args = append(args, *empleadoID)
	}
	return db.Select[AsistenciaRespuesta](ctx, consulta+" order by a.Fecha, e.Apellidos", args...)
}

// AsistenciaEmpleados son todos, primero los activos.
func AsistenciaEmpleados(ctx context.Context) ([]EmpleadoAsistencia, error) {
	return db.Select[EmpleadoAsistencia](ctx, `
		select Id, trim(concat(Nombres, ' ', Apellidos)) as NombreCompleto, Cargo, Activo, FechaIngreso, FechaCese
		from Empleados order by Activo desc, Nombres, Apellidos`)
}

// ResumenDeAsistencia cuenta, sin las anuladas, cuántas hay de cada estado en el rango.
func ResumenDeAsistencia(ctx context.Context, desde, hasta time.Time, empleadoID *int64) (ResumenAsistencia, error) {
	consulta := "select Estado, count(*) as Cantidad from Asistencias where Anulado = 0 and Fecha >= ? and Fecha <= ?"
	args := []any{AsistenciaDia(desde), AsistenciaDia(hasta)}
	if empleadoID != nil {
		consulta += " and EmpleadoId = ?"
		args = append(args, *empleadoID)
	}
	filas, err := db.Select[struct {
		Estado   string `db:"Estado"`
		Cantidad int    `db:"Cantidad"`
	}](ctx, consulta+" group by Estado", args...)
	if err != nil {
		return ResumenAsistencia{}, err
	}
	var r ResumenAsistencia
	for _, f := range filas {
		switch f.Estado {
		case AsistenciaPresente:
			r.Presentes = f.Cantidad
		case AsistenciaTardanza:
			r.Tardanzas = f.Cantidad
		case AsistenciaFalta:
			r.Faltas = f.Cantidad
		case AsistenciaPermiso:
			r.Permisos = f.Cantidad
		}
	}
	return r, nil
}

func CrearAsistencia(ctx context.Context, d AsistenciaDatos, usuarioID *int64) (AsistenciaRespuesta, error) {
	if err := errores.Validar(
		errores.Si(d.EmpleadoID <= 0, "Elige el empleado"),
		asistenciaNoFutura(d.Fecha),
		asistenciaEstadoValido(d.Estado),
		catalogoMaximoNulo("Observacion", d.Observacion, 300),
	); err != nil {
		return AsistenciaRespuesta{}, err
	}
	empleados, err := db.Select[models.Empleado](ctx, "select * from Empleados where Id = ?", d.EmpleadoID)
	if err != nil {
		return AsistenciaRespuesta{}, err
	}
	if len(empleados) == 0 {
		return AsistenciaRespuesta{}, errores.Invalido("No existe ese empleado")
	}
	empleado := empleados[0]
	fecha := AsistenciaDia(d.Fecha.Time)
	if err := asistenciaEnContrato(empleado, fecha); err != nil {
		return AsistenciaRespuesta{}, err
	}

	var nueva models.Asistencia
	err = asistenciaSinDuplicar(personalCambiarDias(ctx, []time.Time{fecha}, func(ctx context.Context) error {
		filas, err := db.Select[struct {
			N int64 `db:"N"`
		}](ctx, "select count(*) as N from Asistencias where EmpleadoId = ? and Fecha = ? and Anulado = 0",
			d.EmpleadoID, fecha)
		if err != nil {
			return err
		}
		if filas[0].N > 0 {
			return errores.Conflicto("Ya hay una marca de %s para el %s. Anúlala primero si está mal.",
				EmpleadoNombreCompleto(empleado.Nombres, empleado.Apellidos), fecha.Format("02/01/2006"))
		}
		nueva = models.Asistencia{EmpleadoId: d.EmpleadoID, Fecha: net.Fecha{Time: fecha}, Estado: d.Estado,
			Observacion: empleadoLimpiar(d.Observacion), UsuarioId: usuarioID, FechaRegistro: net.Ahora()}
		return model.Create(ctx, &nueva)
	}))
	if err != nil {
		return AsistenciaRespuesta{}, err
	}
	respuesta, err := asistenciaBuscar(ctx, nueva.ID)
	if err != nil {
		return AsistenciaRespuesta{}, err
	}
	tiemporeal.Avisar("asistencia", "creado", respuesta)
	return respuesta, nil
}

func EditarAsistencia(ctx context.Context, id int64, d AsistenciaEdicion) (AsistenciaRespuesta, error) {
	if err := errores.Validar(
		asistenciaEstadoValido(d.Estado),
		catalogoMaximoNulo("Observacion", d.Observacion, 300),
	); err != nil {
		return AsistenciaRespuesta{}, err
	}
	respuesta, err := asistenciaBuscar(ctx, id)
	if err != nil {
		return AsistenciaRespuesta{}, err
	}
	if respuesta.Anulado {
		return AsistenciaRespuesta{}, errores.Invalido("Esta marca está anulada: no se puede editar")
	}
	err = personalCambiarDias(ctx, []time.Time{respuesta.Fecha.Time}, func(ctx context.Context) error {
		marca, err := asistenciaModelo(ctx, id)
		if err != nil {
			return err
		}
		marca.Estado = d.Estado
		marca.Observacion = empleadoLimpiar(d.Observacion)
		return model.Save(ctx, &marca)
	})
	if err != nil {
		return AsistenciaRespuesta{}, err
	}
	respuesta.Estado = d.Estado
	respuesta.Observacion = empleadoLimpiar(d.Observacion)
	tiemporeal.Avisar("asistencia", "actualizado", respuesta)
	return respuesta, nil
}

// MarcarDia es el pase de lista. Todo se valida antes de guardar: o se guarda la lista entera o nada. Corregir una
// marca que ya existía pide además poder editar.
func MarcarDia(ctx context.Context, d PaseDeLista, usuarioID *int64, puedeCorregir bool) (PaseDeListaRespuesta, error) {
	problemas := []string{
		asistenciaNoFutura(d.Fecha),
		errores.Si(len(d.Marcas) == 0, "Marca al menos a un empleado"),
	}
	vistos := map[int64]bool{}
	for _, m := range d.Marcas {
		vistos[m.EmpleadoID] = true
	}
	problemas = append(problemas, errores.Si(len(vistos) != len(d.Marcas), "Un empleado aparece dos veces en la lista"))
	for _, m := range d.Marcas {
		problemas = append(problemas,
			errores.Si(m.EmpleadoID <= 0, "Falta el empleado"),
			asistenciaEstadoValido(m.Estado),
			catalogoMaximoNulo("Observacion", m.Observacion, 300),
		)
	}
	if err := errores.Validar(problemas...); err != nil {
		return PaseDeListaRespuesta{}, err
	}

	fecha := AsistenciaDia(d.Fecha.Time)
	ids := make([]int64, len(d.Marcas))
	for i, m := range d.Marcas {
		ids[i] = m.EmpleadoID
	}
	var r PaseDeListaRespuesta
	err := asistenciaSinDuplicar(personalCambiarDias(ctx, []time.Time{fecha}, func(ctx context.Context) error {
		r = PaseDeListaRespuesta{}
		lista, err := db.Select[models.Empleado](ctx, "select * from Empleados where Id in (?)", db.In(ids))
		if err != nil {
			return err
		}
		empleados := make(map[int64]models.Empleado, len(lista))
		for _, e := range lista {
			empleados[e.ID] = e
		}
		marcas, err := db.Select[models.Asistencia](ctx,
			"select * from Asistencias where EmpleadoId in (?) and Fecha = ? and Anulado = 0 order by Id",
			db.In(ids), fecha)
		if err != nil {
			return err
		}
		existentes := map[int64]*models.Asistencia{}
		for i := range marcas {
			if _, ya := existentes[marcas[i].EmpleadoId]; !ya {
				existentes[marcas[i].EmpleadoId] = &marcas[i]
			}
		}

		var corregir []*models.Asistencia
		var crear []models.Asistencia
		for _, m := range d.Marcas {
			empleado, ok := empleados[m.EmpleadoID]
			if !ok {
				return errores.Invalido("Uno de los empleados de la lista no existe")
			}
			observacion := empleadoLimpiar(m.Observacion)
			if actual, ok := existentes[m.EmpleadoID]; ok {
				if actual.Estado == m.Estado && textoIgual(actual.Observacion, observacion) {
					continue
				}
				if !puedeCorregir {
					return errores.Prohibido("No tienes permiso para corregir la marca de %s",
						EmpleadoNombreCompleto(empleado.Nombres, empleado.Apellidos))
				}
				actual.Estado = m.Estado
				actual.Observacion = observacion
				corregir = append(corregir, actual)
				r.Corregidas++
				continue
			}
			if err := asistenciaEnContrato(empleado, fecha); err != nil {
				return err
			}
			crear = append(crear, models.Asistencia{EmpleadoId: empleado.ID, Fecha: net.Fecha{Time: fecha},
				Estado: m.Estado, Observacion: observacion, UsuarioId: usuarioID, FechaRegistro: net.Ahora()})
			r.Creadas++
		}
		for _, a := range corregir {
			if err := model.Save(ctx, a); err != nil {
				return err
			}
		}
		for i := range crear {
			if err := model.Create(ctx, &crear[i]); err != nil {
				return err
			}
		}
		return nil
	}))
	if err != nil {
		return PaseDeListaRespuesta{}, err
	}
	if r.Creadas+r.Corregidas > 0 {
		tiemporeal.Avisar("asistencia", "dia", asistenciaAvisoDia{Fecha: net.Fecha{Time: fecha}, Creadas: r.Creadas,
			Corregidas: r.Corregidas})
	}
	return r, nil
}

func AnularAsistencia(ctx context.Context, id int64) (AsistenciaRespuesta, error) {
	respuesta, err := asistenciaBuscar(ctx, id)
	if err != nil {
		return AsistenciaRespuesta{}, err
	}
	if respuesta.Anulado {
		return AsistenciaRespuesta{}, errores.Invalido("Esta marca ya está anulada")
	}
	err = personalCambiarDias(ctx, []time.Time{respuesta.Fecha.Time}, func(ctx context.Context) error {
		marca, err := asistenciaModelo(ctx, id)
		if err != nil {
			return err
		}
		marca.Anulado = true
		return model.Save(ctx, &marca)
	})
	if err != nil {
		return AsistenciaRespuesta{}, err
	}
	respuesta.Anulado = true
	tiemporeal.Avisar("asistencia", "anulado", respuesta)
	return respuesta, nil
}

// personalCambiarDias pasa el cambio por la planilla de esos días.
func personalCambiarDias(ctx context.Context, dias []time.Time, cambio func(ctx context.Context) error) error {
	if PlanillaCambiarDias == nil {
		return errores.Invalido("La planilla todavía no está disponible")
	}
	return PlanillaCambiarDias(ctx, dias, cambio)
}

func asistenciaBuscar(ctx context.Context, id int64) (AsistenciaRespuesta, error) {
	filas, err := db.Select[AsistenciaRespuesta](ctx, asistenciaSelect+" where a.Id = ?", id)
	if err != nil {
		return AsistenciaRespuesta{}, err
	}
	if len(filas) == 0 {
		return AsistenciaRespuesta{}, errores.NoEncontrado("No existe la asistencia %d", id)
	}
	return filas[0], nil
}

func asistenciaModelo(ctx context.Context, id int64) (models.Asistencia, error) {
	filas, err := db.Select[models.Asistencia](ctx, "select * from Asistencias where Id = ? for update", id)
	if err != nil {
		return models.Asistencia{}, err
	}
	if len(filas) == 0 {
		return models.Asistencia{}, errores.NoEncontrado("No existe la asistencia %d", id)
	}
	return filas[0], nil
}

// asistenciaNoFutura: no se marca un día que no ha llegado. Se compara la fecha tal como llegó, con su hora, contra
// el inicio de hoy en Perú.
func asistenciaNoFutura(f net.Fecha) string {
	return errores.Si(f.After(zona.Hoy()), "No se puede marcar asistencia de un día que no ha llegado")
}

func asistenciaEstadoValido(estado string) string {
	for _, e := range asistenciaEstados {
		if e == estado {
			return ""
		}
	}
	return "Estado no válido"
}

// asistenciaEnContrato: solo se marca un día en que trabajaba aquí. Quien está desactivado sin fecha de cese no se
// marca: no se sabe hasta cuándo trabajó.
func asistenciaEnContrato(e models.Empleado, fecha time.Time) error {
	nombre := EmpleadoNombreCompleto(e.Nombres, e.Apellidos)
	if e.FechaIngreso != nil && fecha.Before(AsistenciaDia(e.FechaIngreso.Time)) {
		return errores.Invalido("%s entró el %s: el %s todavía no trabajaba", nombre,
			e.FechaIngreso.Format("02/01/2006"), fecha.Format("02/01/2006"))
	}
	if e.FechaCese != nil && fecha.After(AsistenciaDia(e.FechaCese.Time)) {
		return errores.Invalido("%s cesó el %s: el %s ya no trabajaba", nombre,
			e.FechaCese.Format("02/01/2006"), fecha.Format("02/01/2006"))
	}
	if !e.Activo && e.FechaCese == nil {
		return errores.Invalido("'%s' está desactivado: ponle su fecha de cese para marcarle los días que trabajó", nombre)
	}
	return nil
}

// asistenciaSinDuplicar: dos personas marcando al mismo empleado el mismo día a la vez. La base deja pasar una sola
// marca y a la otra se le explica.
func asistenciaSinDuplicar(err error) error {
	if err != nil && db.IsUniqueViolation(err) {
		return errores.Conflicto("Alguien acaba de marcar a ese empleado ese mismo día: vuelve a cargar la lista")
	}
	return err
}

func textoIgual(a, b *string) bool {
	if a == nil || b == nil {
		return a == b
	}
	return *a == *b
}
