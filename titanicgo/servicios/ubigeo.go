package servicios

import (
	"context"

	"go.laravel.com/db"
)

// Ubigeo: la división política oficial del Perú (departamento, provincia, distrito), precargada y solo de
// lectura (UbigeoService en .NET).

type DepartamentoRespuesta struct {
	ID     int64  `json:"id" db:"Id"`
	Codigo string `json:"codigo" db:"Codigo"`
	Nombre string `json:"nombre" db:"Nombre"`
}

type ProvinciaRespuesta struct {
	ID             int64  `json:"id" db:"Id"`
	Codigo         string `json:"codigo" db:"Codigo"`
	Nombre         string `json:"nombre" db:"Nombre"`
	DepartamentoID int64  `json:"departamentoId" db:"DepartamentoId"`
}

type DistritoRespuesta struct {
	ID             int64  `json:"id" db:"Id"`
	Codigo         string `json:"codigo" db:"Codigo"`
	Nombre         string `json:"nombre" db:"Nombre"`
	ProvinciaID    int64  `json:"provinciaId" db:"ProvinciaId"`
	DepartamentoID int64  `json:"departamentoId" db:"DepartamentoId"`
}

func Departamentos(ctx context.Context) ([]DepartamentoRespuesta, error) {
	return db.Select[DepartamentoRespuesta](ctx, "select Id, Codigo, Nombre from Departamentos order by Nombre")
}

func Provincias(ctx context.Context, departamentoID *int64) ([]ProvinciaRespuesta, error) {
	return db.Select[ProvinciaRespuesta](ctx, `select Id, Codigo, Nombre, DepartamentoId from Provincias
		where ? is null or DepartamentoId = ? order by Nombre`, departamentoID, departamentoID)
}

func Distritos(ctx context.Context, provinciaID *int64) ([]DistritoRespuesta, error) {
	return db.Select[DistritoRespuesta](ctx, `select d.Id, d.Codigo, d.Nombre, d.ProvinciaId, p.DepartamentoId
		from Distritos d join Provincias p on p.Id = d.ProvinciaId
		where ? is null or d.ProvinciaId = ? order by d.Nombre`, provinciaID, provinciaID)
}
