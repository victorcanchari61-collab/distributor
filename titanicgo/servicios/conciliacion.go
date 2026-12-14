package servicios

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

// Conciliación bancaria (ConciliacionBancariaService en .NET): el saldo del extracto del banco a una fecha,
// contra el saldo que dice el libro a esa misma fecha.

const (
	ConciliacionPendiente  = "PENDIENTE"
	ConciliacionConciliado = "CONCILIADO"
)

type ConciliacionDatos struct {
	CuentaFinancieraID int64       `json:"cuentaFinancieraId"`
	Fecha              net.Fecha   `json:"fecha"`
	SaldoExtracto      net.Decimal `json:"saldoExtracto"`
	Observacion        *string     `json:"observacion"`
}

type ConciliacionRespuesta struct {
	ID                 int64       `json:"id"`
	CuentaFinancieraID int64       `json:"cuentaFinancieraId"`
	CuentaFinanciera   string      `json:"cuentaFinanciera"`
	Fecha              net.Fecha   `json:"fecha"`
	SaldoExtracto      net.Decimal `json:"saldoExtracto"`
	SaldoContable      net.Decimal `json:"saldoContable"`
	Diferencia         net.Decimal `json:"diferencia"`
	Observacion        *string     `json:"observacion"`
	Estado             string      `json:"estado"`
	Usuario            *string     `json:"usuario"`
	FechaCreacion      net.Fecha   `json:"fechaCreacion"`
}

type conciliacionFila struct {
	models.ConciliacionBancaria
	Cuenta  *string `db:"Cuenta"`
	Usuario *string `db:"Usuario"`
}

const conciliacionSelect = `select c.*, cf.Nombre as Cuenta, u.Nombre as Usuario from ConciliacionesBancarias c
	left join CuentasFinancieras cf on cf.Id = c.CuentaFinancieraId left join Usuarios u on u.Id = c.UsuarioId`

func Conciliaciones(ctx context.Context, cuentaID int64) ([]ConciliacionRespuesta, error) {
	filas, err := db.Select[conciliacionFila](ctx, conciliacionSelect+" where c.CuentaFinancieraId = ? order by c.Fecha desc", cuentaID)
	if err != nil {
		return nil, err
	}
	lista := make([]ConciliacionRespuesta, len(filas))
	for i, f := range filas {
		lista[i] = conciliacionRespuesta(f)
	}
	return lista, nil
}

func CrearConciliacion(ctx context.Context, d ConciliacionDatos) (ConciliacionRespuesta, error) {
	if err := errores.Validar(
		errores.Si(d.CuentaFinancieraID <= 0, "Elige la cuenta"),
		catalogoMaximoNulo("Observacion", d.Observacion, 250),
	); err != nil {
		return ConciliacionRespuesta{}, err
	}
	cuenta, err := CuentaObtener(ctx, d.CuentaFinancieraID)
	if err != nil {
		return ConciliacionRespuesta{}, err
	}
	if cuenta.Naturaleza == CuentaNaturalezaCaja {
		return ConciliacionRespuesta{}, errores.Invalido("La Bóveda y las cajas no se concilian contra un extracto bancario")
	}
	contable, err := CuentaSaldoAFecha(ctx, cuenta.ID, d.Fecha.Time)
	if err != nil {
		return ConciliacionRespuesta{}, err
	}
	var observacion *string
	if d.Observacion != nil {
		o := strings.TrimSpace(*d.Observacion)
		observacion = &o
	}
	f := d.Fecha.Time
	c := models.ConciliacionBancaria{CuentaFinancieraId: cuenta.ID,
		Fecha:         net.Fecha{Time: time.Date(f.Year(), f.Month(), f.Day(), 0, 0, 0, 0, time.UTC)},
		SaldoExtracto: d.SaldoExtracto, SaldoContable: contable, Observacion: observacion, Estado: ConciliacionPendiente,
		UsuarioId: compraActor(ctx), FechaCreacion: net.Ahora()}
	if err := model.Create(ctx, &c); err != nil {
		return ConciliacionRespuesta{}, err
	}
	r, err := conciliacion(ctx, c.ID)
	if err != nil {
		return ConciliacionRespuesta{}, err
	}
	tiemporeal.Avisar("conciliaciones", "creada", r)
	return r, nil
}

func MarcarConciliada(ctx context.Context, id int64) (ConciliacionRespuesta, error) {
	lista, err := db.Select[models.ConciliacionBancaria](ctx, "select * from ConciliacionesBancarias where Id = ?", id)
	if err != nil {
		return ConciliacionRespuesta{}, err
	}
	if len(lista) == 0 {
		return ConciliacionRespuesta{}, errores.NoEncontrado("No existe la conciliación %d", id)
	}
	c := lista[0]
	if c.Estado == ConciliacionConciliado {
		return ConciliacionRespuesta{}, errores.Invalido("Esa conciliación ya está marcada como conciliada")
	}
	c.Estado = ConciliacionConciliado
	if err := model.Save(ctx, &c); err != nil {
		return ConciliacionRespuesta{}, err
	}
	r, err := conciliacion(ctx, id)
	if err != nil {
		return ConciliacionRespuesta{}, err
	}
	tiemporeal.Avisar("conciliaciones", "conciliada", r)
	return r, nil
}

func conciliacion(ctx context.Context, id int64) (ConciliacionRespuesta, error) {
	filas, err := db.Select[conciliacionFila](ctx, conciliacionSelect+" where c.Id = ?", id)
	if err != nil {
		return ConciliacionRespuesta{}, err
	}
	if len(filas) == 0 {
		return ConciliacionRespuesta{}, errores.NoEncontrado("No existe la conciliación %d", id)
	}
	return conciliacionRespuesta(filas[0]), nil
}

func conciliacionRespuesta(f conciliacionFila) ConciliacionRespuesta {
	cuenta := ""
	if f.Cuenta != nil {
		cuenta = *f.Cuenta
	}
	return ConciliacionRespuesta{ID: f.ID, CuentaFinancieraID: f.CuentaFinancieraId, CuentaFinanciera: cuenta,
		Fecha: f.Fecha, SaldoExtracto: f.SaldoExtracto, SaldoContable: f.SaldoContable,
		Diferencia: f.SaldoExtracto.Menos(f.SaldoContable), Observacion: f.Observacion, Estado: f.Estado,
		Usuario: f.Usuario, FechaCreacion: f.FechaCreacion}
}
