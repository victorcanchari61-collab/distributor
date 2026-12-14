package servicios

// Feriados: los días no laborables que el negocio decide a mano. Quien trabaja un feriado
// cobra ese día doble, así que agregar, mover o quitar uno pasa por la planilla de esa semana.

import (
	"context"
	"strings"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/support/errores"
	"app/support/net"
	"app/tiemporeal"
)

type FeriadoDatos struct {
	Fecha  net.Fecha `json:"fecha"`
	Nombre string    `json:"nombre"`
}

type FeriadoRespuesta struct {
	ID     int64     `json:"id" db:"Id"`
	Fecha  net.Fecha `json:"fecha" db:"Fecha"`
	Nombre string    `json:"nombre" db:"Nombre"`
}

type feriadoAviso struct {
	ID int64 `json:"id"`
}

func Feriados(ctx context.Context) ([]FeriadoRespuesta, error) {
	return db.Select[FeriadoRespuesta](ctx, "select Id, Fecha, Nombre from Feriados order by Fecha")
}

func CrearFeriado(ctx context.Context, d FeriadoDatos) (FeriadoRespuesta, error) {
	if err := feriadoValidar(d); err != nil {
		return FeriadoRespuesta{}, err
	}
	fecha := AsistenciaDia(d.Fecha.Time)
	if err := feriadoFechaLibre(ctx, fecha, 0); err != nil {
		return FeriadoRespuesta{}, err
	}
	nuevo := models.Feriado{Fecha: net.Fecha{Time: fecha}, Nombre: strings.TrimSpace(d.Nombre), FechaCreacion: net.Ahora()}
	err := personalCambiarDias(ctx, []time.Time{fecha}, func(ctx context.Context) error {
		return model.Create(ctx, &nuevo)
	})
	if err != nil {
		return FeriadoRespuesta{}, err
	}
	respuesta := FeriadoRespuesta{ID: nuevo.ID, Fecha: net.Fecha{Time: fecha}, Nombre: strings.TrimSpace(d.Nombre)}
	tiemporeal.Avisar("feriados", "creado", respuesta)
	return respuesta, nil
}

func EditarFeriado(ctx context.Context, id int64, d FeriadoDatos) (FeriadoRespuesta, error) {
	if err := feriadoValidar(d); err != nil {
		return FeriadoRespuesta{}, err
	}
	feriado, err := feriadoBuscar(ctx, id)
	if err != nil {
		return FeriadoRespuesta{}, err
	}
	fecha := AsistenciaDia(d.Fecha.Time)
	if err := feriadoFechaLibre(ctx, fecha, id); err != nil {
		return FeriadoRespuesta{}, err
	}
	// Si se mueve de fecha toca dos semanas: la que deja y la que recibe.
	anterior := feriado.Fecha.Time
	feriado.Fecha = net.Fecha{Time: fecha}
	feriado.Nombre = strings.TrimSpace(d.Nombre)
	err = personalCambiarDias(ctx, []time.Time{anterior, fecha}, func(ctx context.Context) error {
		return model.Save(ctx, &feriado)
	})
	if err != nil {
		return FeriadoRespuesta{}, err
	}
	respuesta := FeriadoRespuesta{ID: id, Fecha: net.Fecha{Time: fecha}, Nombre: strings.TrimSpace(d.Nombre)}
	tiemporeal.Avisar("feriados", "actualizado", respuesta)
	return respuesta, nil
}

func EliminarFeriado(ctx context.Context, id int64) error {
	feriado, err := feriadoBuscar(ctx, id)
	if err != nil {
		return err
	}
	err = personalCambiarDias(ctx, []time.Time{feriado.Fecha.Time}, func(ctx context.Context) error {
		return model.Delete(ctx, &feriado)
	})
	if err != nil {
		return err
	}
	tiemporeal.Avisar("feriados", "eliminado", feriadoAviso{id})
	return nil
}

func feriadoValidar(d FeriadoDatos) error {
	return errores.Validar(
		errores.Si(strings.TrimSpace(d.Nombre) == "", "Falta el nombre"),
		catalogoMaximo("Nombre", d.Nombre, 100),
	)
}

func feriadoBuscar(ctx context.Context, id int64) (models.Feriado, error) {
	filas, err := db.Select[models.Feriado](ctx, "select * from Feriados where Id = ?", id)
	if err != nil {
		return models.Feriado{}, err
	}
	if len(filas) == 0 {
		return models.Feriado{}, errores.NoEncontrado("No existe el feriado %d", id)
	}
	return filas[0], nil
}

func feriadoFechaLibre(ctx context.Context, fecha time.Time, excepto int64) error {
	filas, err := db.Select[struct {
		N int64 `db:"N"`
	}](ctx, "select count(*) as N from Feriados where Fecha = ? and Id <> ?", fecha, excepto)
	if err != nil {
		return err
	}
	if filas[0].N > 0 {
		return errores.Conflicto("Ya hay un feriado registrado ese día")
	}
	return nil
}
