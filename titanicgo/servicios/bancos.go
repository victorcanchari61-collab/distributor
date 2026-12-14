package servicios

import (
	"context"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/support/errores"
	"app/support/net"
	"app/tiemporeal"
)

// Bancos (BancoService en .NET): el catálogo de bancos del que cuelgan las cuentas bancarias.

type BancoDatos struct {
	Nombre string `json:"nombre"`
	Activo *bool  `json:"activo"`
}

type BancoRespuesta struct {
	ID              int64     `json:"id"`
	Nombre          string    `json:"nombre"`
	Activo          bool      `json:"activo"`
	FechaCreacion   net.Fecha `json:"fechaCreacion"`
	CantidadCuentas int       `json:"cantidadCuentas"`
}

func Bancos(ctx context.Context) ([]BancoRespuesta, error) {
	type fila struct {
		models.Banco
		Cuentas int `db:"Cuentas"`
	}
	filas, err := db.Select[fila](ctx, `select b.*, (select count(*) from CuentasFinancieras c where c.BancoId = b.Id) as Cuentas
		from Bancos b order by b.Activo desc, b.Nombre`)
	if err != nil {
		return nil, err
	}
	lista := make([]BancoRespuesta, len(filas))
	for i, f := range filas {
		lista[i] = bancoRespuesta(f.Banco, f.Cuentas)
	}
	return lista, nil
}

func CrearBanco(ctx context.Context, d BancoDatos) (BancoRespuesta, error) {
	if err := d.validar(); err != nil {
		return BancoRespuesta{}, err
	}
	nombre := strings.TrimSpace(d.Nombre)
	if err := bancoNombreLibre(ctx, nombre, 0); err != nil {
		return BancoRespuesta{}, err
	}
	banco := models.Banco{Nombre: nombre, Activo: d.Activo == nil || *d.Activo, FechaCreacion: net.Ahora()}
	if err := model.Create(ctx, &banco); err != nil {
		return BancoRespuesta{}, err
	}
	// La respuesta es la entidad recién guardada, con su fecha en memoria (por eso con "Z").
	banco.FechaCreacion = net.Ahora()
	r := bancoRespuesta(banco, 0)
	tiemporeal.Avisar("bancos", "creado", r)
	return r, nil
}

func EditarBanco(ctx context.Context, id int64, d BancoDatos) (BancoRespuesta, error) {
	if err := d.validar(); err != nil {
		return BancoRespuesta{}, err
	}
	bancos, err := db.Select[models.Banco](ctx, "select * from Bancos where Id = ?", id)
	if err != nil {
		return BancoRespuesta{}, err
	}
	if len(bancos) == 0 {
		return BancoRespuesta{}, errores.NoEncontrado("No existe el banco %d", id)
	}
	banco := bancos[0]
	nombre := strings.TrimSpace(d.Nombre)
	if err := bancoNombreLibre(ctx, nombre, id); err != nil {
		return BancoRespuesta{}, err
	}
	banco.Nombre = nombre
	banco.Activo = d.Activo == nil || *d.Activo
	if err := model.Save(ctx, &banco); err != nil {
		return BancoRespuesta{}, err
	}
	cuentas, err := db.SelectOne[int](ctx, "select count(*) from CuentasFinancieras where BancoId = ?", id)
	if err != nil {
		return BancoRespuesta{}, err
	}
	r := bancoRespuesta(banco, cuentas)
	tiemporeal.Avisar("bancos", "actualizado", r)
	return r, nil
}

func (d BancoDatos) validar() error {
	return errores.Validar(
		errores.Si(strings.TrimSpace(d.Nombre) == "", "Ponle un nombre al banco"),
		catalogoMaximo("Nombre", d.Nombre, 60),
	)
}

func bancoNombreLibre(ctx context.Context, nombre string, excepto int64) error {
	n, err := db.SelectOne[int](ctx, "select count(*) from Bancos where Nombre = ? and Id <> ?", nombre, excepto)
	if err != nil {
		return err
	}
	if n > 0 {
		return errores.Conflicto("Ya existe un banco con ese nombre")
	}
	return nil
}

func bancoRespuesta(b models.Banco, cuentas int) BancoRespuesta {
	return BancoRespuesta{ID: b.ID, Nombre: b.Nombre, Activo: b.Activo, FechaCreacion: b.FechaCreacion, CantidadCuentas: cuentas}
}
