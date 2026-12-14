package servicios

// Adelantos y préstamos al trabajador (AdelantoService en .NET): la plata sale ya de una cuenta y se le descuenta
// después en la planilla, todo de una vez o de a una cuota por semana, desde la semana que se elija.
//
// Todo cambio pasa por PlanillaCambiarAdelantos: con los borradores de planilla bloqueados, para que nadie pague
// uno con el adelanto a medias, y recalculados en la misma transacción.

import (
	"context"
	"strings"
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
	AdelantoPendiente  = "PENDIENTE"
	AdelantoDescontado = "DESCONTADO"
	AdelantoAnulado    = "ANULADO"

	planillaPagada = "PAGADA"
)

type AdelantoDatos struct {
	EmpleadoID         int64        `json:"empleadoId"`
	Monto              net.Decimal  `json:"monto"`
	Fecha              *net.Fecha   `json:"fecha"`
	CuentaFinancieraID int64        `json:"cuentaFinancieraId"`
	DescontarDesde     *net.Fecha   `json:"descontarDesde"`
	CuotaSemanal       *net.Decimal `json:"cuotaSemanal"`
	Observacion        *string      `json:"observacion"`
}

type PlanAdelantoDatos struct {
	DescontarDesde net.Fecha    `json:"descontarDesde"`
	CuotaSemanal   *net.Decimal `json:"cuotaSemanal"`
}

// AdelantoFila es una fila de la lista: solo lo que muestra la tabla.
type AdelantoFila struct {
	ID               int64        `json:"id" db:"Id"`
	EmpleadoID       int64        `json:"empleadoId" db:"EmpleadoId"`
	Empleado         string       `json:"empleado" db:"Empleado"`
	Fecha            net.Fecha    `json:"fecha" db:"Fecha"`
	Monto            net.Decimal  `json:"monto" db:"Monto"`
	Descontado       net.Decimal  `json:"descontado" db:"Descontado"`
	Saldo            net.Decimal  `json:"saldo" db:"Saldo"`
	DescontarDesde   net.Fecha    `json:"descontarDesde" db:"DescontarDesde"`
	CuotaSemanal     *net.Decimal `json:"cuotaSemanal" db:"CuotaSemanal"`
	Estado           string       `json:"estado" db:"Estado"`
	CuentaFinanciera *string      `json:"cuentaFinanciera" db:"CuentaFinanciera"`
}

// AdelantoRespuesta es un adelanto con lo descontado semana por semana. Lo propio del detalle va primero, como
// lo serializa .NET (la clase derivada antes que la fila de la que hereda).
type AdelantoRespuesta struct {
	Cargo            *string             `json:"cargo"`
	Observacion      *string             `json:"observacion"`
	Usuario          *string             `json:"usuario"`
	FechaCreacion    net.Fecha           `json:"fechaCreacion"`
	Descuentos       []AdelantoDescuento `json:"descuentos"`
	ID               int64               `json:"id"`
	EmpleadoID       int64               `json:"empleadoId"`
	Empleado         string              `json:"empleado"`
	Fecha            net.Fecha           `json:"fecha"`
	Monto            net.Decimal         `json:"monto"`
	Descontado       net.Decimal         `json:"descontado"`
	Saldo            net.Decimal         `json:"saldo"`
	DescontarDesde   net.Fecha           `json:"descontarDesde"`
	CuotaSemanal     *net.Decimal        `json:"cuotaSemanal"`
	Estado           string              `json:"estado"`
	CuentaFinanciera *string             `json:"cuentaFinanciera"`
}

// AdelantoDescuento es lo descontado de un adelanto en una planilla pagada.
type AdelantoDescuento struct {
	PlanillaID int64       `json:"planillaId" db:"PlanillaId"`
	Desde      net.Fecha   `json:"desde" db:"Desde"`
	Hasta      net.Fecha   `json:"hasta" db:"Hasta"`
	Monto      net.Decimal `json:"monto" db:"Monto"`
	FechaPago  *net.Fecha  `json:"fechaPago" db:"FechaPago"`
}

// ResumenAdelantos son las tarjetas de arriba.
type ResumenAdelantos struct {
	SaldoPendiente net.Decimal `json:"saldoPendiente"`
	Vigentes       int64       `json:"vigentes"`
	Empleados      int64       `json:"empleados"`
	EntregadoMes   net.Decimal `json:"entregadoMes"`
}

// EmpleadoAdelanto es un empleado para darle un adelanto: con su sueldo y lo que ya debe.
type EmpleadoAdelanto struct {
	ID             int64        `json:"id"`
	NombreCompleto string       `json:"nombreCompleto"`
	Cargo          *string      `json:"cargo"`
	SueldoSemanal  *net.Decimal `json:"sueldoSemanal"`
	SaldoAdelantos net.Decimal  `json:"saldoAdelantos"`
}

func Adelantos(ctx context.Context) ([]AdelantoFila, error) {
	// El cero de un anulado lo pone la base (como la proyección de EF): sale con la escala de la columna.
	lista, err := db.Select[AdelantoFila](ctx, `select a.Id, a.EmpleadoId, concat(e.Nombres, ' ', e.Apellidos) as Empleado,
			a.Fecha, a.Monto, a.MontoDescontado as Descontado,
			case when a.Estado = ? then 0.0 else a.Monto - a.MontoDescontado end as Saldo,
			a.DescontarDesde, a.CuotaSemanal, a.Estado, c.Nombre as CuentaFinanciera
		from AdelantosEmpleado a
		join Empleados e on e.Id = a.EmpleadoId
		join CuentasFinancieras c on c.Id = a.CuentaFinancieraId
		order by a.Fecha desc, a.Id desc`, AdelantoAnulado)
	if lista == nil {
		lista = []AdelantoFila{}
	}
	return lista, err
}

func ResumenDeAdelantos(ctx context.Context) (ResumenAdelantos, error) {
	type fila struct {
		Saldo     net.Decimal `db:"Saldo"`
		Vigentes  int64       `db:"Vigentes"`
		Empleados int64       `db:"Empleados"`
		Entregado net.Decimal `db:"Entregado"`
	}
	hoy := zona.Hoy()
	inicioMes := time.Date(hoy.Year(), hoy.Month(), 1, 0, 0, 0, 0, time.UTC)
	f, err := db.SelectOne[fila](ctx, `select
			coalesce((select sum(Monto - MontoDescontado) from AdelantosEmpleado where Estado = ?), 0.0) as Saldo,
			(select count(*) from AdelantosEmpleado where Estado = ?) as Vigentes,
			(select count(distinct EmpleadoId) from AdelantosEmpleado where Estado = ?) as Empleados,
			coalesce((select sum(Monto) from AdelantosEmpleado where Estado <> ? and Fecha >= ? and Fecha <= ?), 0.0) as Entregado`,
		AdelantoPendiente, AdelantoPendiente, AdelantoPendiente, AdelantoAnulado, inicioMes, hoy)
	if err != nil {
		return ResumenAdelantos{}, err
	}
	return ResumenAdelantos{SaldoPendiente: f.Saldo, Vigentes: f.Vigentes, Empleados: f.Empleados,
		EntregadoMes: f.Entregado}, nil
}

func Adelanto(ctx context.Context, id int64) (AdelantoRespuesta, error) {
	type fila struct {
		models.AdelantoEmpleado
		Nombres   *string `db:"Nombres"`
		Apellidos *string `db:"Apellidos"`
		Cargo     *string `db:"Cargo"`
		Cuenta    *string `db:"Cuenta"`
		Usuario   *string `db:"Usuario"`
	}
	filas, err := db.Select[fila](ctx, `select a.*, e.Nombres, e.Apellidos, e.Cargo, c.Nombre as Cuenta, u.Nombre as Usuario
		from AdelantosEmpleado a
		left join Empleados e on e.Id = a.EmpleadoId
		left join CuentasFinancieras c on c.Id = a.CuentaFinancieraId
		left join Usuarios u on u.Id = a.UsuarioId
		where a.Id = ?`, id)
	if err != nil {
		return AdelantoRespuesta{}, err
	}
	if len(filas) == 0 {
		return AdelantoRespuesta{}, errores.NoEncontrado("No existe el adelanto %d", id)
	}
	a := filas[0]

	// Solo lo descontado en planillas pagadas: una anulada ya devolvió su parte.
	descuentos, err := db.Select[AdelantoDescuento](ctx, `select d.PlanillaSemanalId as PlanillaId, s.Desde, s.Hasta, p.Monto, s.FechaPago
		from PlanillaAdelantos p
		join PlanillaDetalles d on d.Id = p.PlanillaDetalleId
		join PlanillasSemanales s on s.Id = d.PlanillaSemanalId
		where p.AdelantoEmpleadoId = ? and s.Estado = ?
		order by s.Desde`, id, planillaPagada)
	if err != nil {
		return AdelantoRespuesta{}, err
	}
	if descuentos == nil {
		descuentos = []AdelantoDescuento{}
	}

	empleado := ""
	if a.Nombres != nil {
		empleado = strings.TrimSpace(*a.Nombres + " " + adelantoTexto(a.Apellidos))
	}
	saldo := a.Monto.Menos(a.MontoDescontado)
	if a.Estado == AdelantoAnulado {
		saldo = net.DeEntero(0)
	}
	return AdelantoRespuesta{ID: a.ID, EmpleadoID: a.EmpleadoId, Empleado: empleado, Fecha: a.Fecha, Monto: a.Monto,
		Descontado: a.MontoDescontado, Saldo: saldo, DescontarDesde: a.DescontarDesde, CuotaSemanal: a.CuotaSemanal,
		Estado: a.Estado, CuentaFinanciera: a.Cuenta, Cargo: a.Cargo, Observacion: a.Observacion, Usuario: a.Usuario,
		FechaCreacion: a.FechaCreacion, Descuentos: descuentos}, nil
}

// AdelantoEmpleados son los empleados activos con su sueldo y lo que todavía deben de adelantos anteriores.
func AdelantoEmpleados(ctx context.Context) ([]EmpleadoAdelanto, error) {
	type fila struct {
		ID             int64        `db:"Id"`
		NombreCompleto string       `db:"NombreCompleto"`
		Cargo          *string      `db:"Cargo"`
		SueldoSemanal  *net.Decimal `db:"SueldoSemanal"`
		Saldo          net.Decimal  `db:"Saldo"`
	}
	filas, err := db.Select[fila](ctx, `select e.Id, trim(concat(e.Nombres, ' ', e.Apellidos)) as NombreCompleto, e.Cargo,
			e.SueldoSemanal,
			coalesce((select sum(a.Monto - a.MontoDescontado) from AdelantosEmpleado a
				where a.EmpleadoId = e.Id and a.Estado = ?), 0.0) as Saldo
		from Empleados e
		where e.Activo = 1
		order by e.Nombres, e.Apellidos`, AdelantoPendiente)
	if err != nil {
		return nil, err
	}
	lista := make([]EmpleadoAdelanto, len(filas))
	for i, f := range filas {
		lista[i] = EmpleadoAdelanto{ID: f.ID, NombreCompleto: f.NombreCompleto, Cargo: f.Cargo,
			SueldoSemanal: f.SueldoSemanal, SaldoAdelantos: f.Saldo}
	}
	return lista, nil
}

func CrearAdelanto(ctx context.Context, d AdelantoDatos) (AdelantoRespuesta, error) {
	if err := errores.Validar(
		errores.Si(d.EmpleadoID <= 0, "Elige a quién se le da el adelanto"),
		errores.Si(d.Monto.Signo() <= 0, "El monto tiene que ser mayor a cero"),
		errores.Si(d.CuentaFinancieraID <= 0, "Elige de qué cuenta sale la plata"),
		errores.Si(d.CuotaSemanal != nil && d.CuotaSemanal.Signo() <= 0, "La cuota semanal tiene que ser mayor a cero"),
		catalogoMaximoNulo("Observacion", d.Observacion, 250),
	); err != nil {
		return AdelantoRespuesta{}, err
	}

	empleados, err := db.Select[models.Empleado](ctx, "select * from Empleados where Id = ?", d.EmpleadoID)
	if err != nil {
		return AdelantoRespuesta{}, err
	}
	if len(empleados) == 0 {
		return AdelantoRespuesta{}, errores.Invalido("No existe ese empleado")
	}
	empleado := empleados[0]
	nombre := strings.TrimSpace(empleado.Nombres + " " + empleado.Apellidos)
	if !empleado.Activo {
		return AdelantoRespuesta{}, errores.Invalido("'%s' está desactivado: no se le da un adelanto", nombre)
	}

	cuentas, err := db.Select[models.CuentaFinanciera](ctx, "select * from CuentasFinancieras where Id = ?", d.CuentaFinancieraID)
	if err != nil {
		return AdelantoRespuesta{}, err
	}
	if len(cuentas) == 0 {
		return AdelantoRespuesta{}, errores.Invalido("No existe esa cuenta")
	}
	cuenta := cuentas[0]
	if !cuenta.Activo {
		return AdelantoRespuesta{}, errores.Invalido("Esa cuenta está desactivada")
	}

	hoy := zona.Hoy()
	fecha := hoy
	if d.Fecha != nil {
		fecha = adelantoDia(d.Fecha.Time)
	}
	if fecha.After(hoy) {
		return AdelantoRespuesta{}, errores.Invalido("La fecha no puede ser futura: es el día en que se le dio la plata")
	}

	monto := d.Monto.Redondear(2)
	descontar := fecha
	if d.DescontarDesde != nil {
		descontar = d.DescontarDesde.Time
	}
	desde, err := adelantoSemanaAbierta(ctx, descontar, fecha)
	if err != nil {
		return AdelantoRespuesta{}, err
	}
	cuota := adelantoCuota(d.CuotaSemanal, monto)

	var observacion *string
	if d.Observacion != nil && strings.TrimSpace(*d.Observacion) != "" {
		limpia := strings.TrimSpace(*d.Observacion)
		observacion = &limpia
	}
	usuarioID := financiamientoUsuario(ctx)
	adelanto := models.AdelantoEmpleado{EmpleadoId: empleado.ID, Fecha: net.Fecha{Time: fecha}, Monto: monto,
		DescontarDesde: net.Fecha{Time: desde}, CuotaSemanal: cuota, MontoDescontado: net.DeEntero(0),
		Estado: AdelantoPendiente, CuentaFinancieraId: cuenta.ID, Observacion: observacion, UsuarioId: usuarioID,
		FechaCreacion: net.Ahora()}

	err = adelantoCambiar(ctx, func(ctx context.Context) error {
		if err := CuentaExigirSaldo(ctx, cuenta.ID, monto); err != nil {
			return err
		}
		if err := model.Create(ctx, &adelanto); err != nil {
			return err
		}
		// La plata sale ya: ahora, o al mediodía del día en que se dio si se registra después.
		var momento *net.Fecha
		if !fecha.Equal(hoy) {
			m := net.Fecha{Time: zona.AUtc(fecha.Add(12 * time.Hour))}
			momento = &m
		}
		origen := adelanto.ID
		texto := "Adelanto a " + nombre
		movimiento, err := CuentaPostear(ctx, CuentaAsiento{CuentaID: cuenta.ID, Tipo: CuentaEgreso, Monto: monto,
			DocumentoOrigen: CuentaOrigenAdelantoEmpleado, OrigenID: &origen, UsuarioID: usuarioID, Fecha: momento,
			Observacion: &texto})
		if err != nil {
			return err
		}
		adelanto.MovimientoCuentaId = &movimiento.ID
		if err := model.Save(ctx, &adelanto); err != nil {
			return err
		}
		return adelantoAvisar(ctx, "creado", adelanto.ID, &cuenta.ID)
	})
	if err != nil {
		return AdelantoRespuesta{}, err
	}
	return Adelanto(ctx, adelanto.ID)
}

// CambiarPlanAdelanto cambia cómo se descuenta lo que falta: desde qué semana y de a cuánto.
func CambiarPlanAdelanto(ctx context.Context, id int64, d PlanAdelantoDatos) (AdelantoRespuesta, error) {
	if err := errores.Validar(
		errores.Si(d.DescontarDesde.IsZero(), "Indica desde qué semana se descuenta"),
		errores.Si(d.CuotaSemanal != nil && d.CuotaSemanal.Signo() <= 0, "La cuota semanal tiene que ser mayor a cero"),
	); err != nil {
		return AdelantoRespuesta{}, err
	}

	err := adelantoCambiar(ctx, func(ctx context.Context) error {
		// Leído ya con las planillas bloqueadas: nadie lo está descontando mientras tanto.
		adelanto, err := adelantoBloqueado(ctx, id)
		if err != nil {
			return err
		}
		if adelanto.Estado != AdelantoPendiente {
			if adelanto.Estado == AdelantoAnulado {
				return errores.Invalido("Este adelanto está anulado")
			}
			return errores.Invalido("Este adelanto ya se descontó completo")
		}
		desde, err := adelantoSemanaAbierta(ctx, d.DescontarDesde.Time, adelanto.Fecha.Time)
		if err != nil {
			return err
		}
		adelanto.DescontarDesde = net.Fecha{Time: desde}
		adelanto.CuotaSemanal = adelantoCuota(d.CuotaSemanal, adelanto.Monto.Menos(adelanto.MontoDescontado))
		if err := model.Save(ctx, &adelanto); err != nil {
			return err
		}
		return adelantoAvisar(ctx, "actualizado", id, nil)
	})
	if err != nil {
		return AdelantoRespuesta{}, err
	}
	return Adelanto(ctx, id)
}

// AnularAdelanto devuelve la plata a la cuenta de donde salió. No si ya se descontó algo en planilla.
func AnularAdelanto(ctx context.Context, id int64) (AdelantoRespuesta, error) {
	err := adelantoCambiar(ctx, func(ctx context.Context) error {
		adelanto, err := adelantoBloqueado(ctx, id)
		if err != nil {
			return err
		}
		if adelanto.Estado == AdelantoAnulado {
			return errores.Invalido("Este adelanto ya está anulado")
		}
		// Lo descontado ya se le pagó de menos: anular aquí lo dejaría cobrado dos veces.
		if adelanto.MontoDescontado.Signo() > 0 {
			return errores.Invalido("Ya se le descontó S/ %s en planilla: anula primero esas planillas, "+
				"o cambia la cuota para no descontarle lo que falta", CuentaSoles(adelanto.MontoDescontado))
		}
		if adelanto.MovimientoCuentaId != nil {
			if _, err := CuentaReversar(ctx, *adelanto.MovimientoCuentaId, financiamientoUsuario(ctx)); err != nil {
				return err
			}
		}
		adelanto.Estado = AdelantoAnulado
		if err := model.Save(ctx, &adelanto); err != nil {
			return err
		}
		return adelantoAvisar(ctx, "anulado", id, &adelanto.CuentaFinancieraId)
	})
	if err != nil {
		return AdelantoRespuesta{}, err
	}
	return Adelanto(ctx, id)
}

// ------------------------------------------------------------------ Auxiliares

func adelantoCambiar(ctx context.Context, cambio func(ctx context.Context) error) error {
	if PlanillaCambiarAdelantos == nil {
		return errores.Invalido("La planilla todavía no está disponible")
	}
	return PlanillaCambiarAdelantos(ctx, cambio)
}

func adelantoBloqueado(ctx context.Context, id int64) (models.AdelantoEmpleado, error) {
	filas, err := db.Select[models.AdelantoEmpleado](ctx, "select * from AdelantosEmpleado where Id = ? for update", id)
	if err != nil {
		return models.AdelantoEmpleado{}, err
	}
	if len(filas) == 0 {
		return models.AdelantoEmpleado{}, errores.NoEncontrado("No existe el adelanto %d", id)
	}
	return filas[0], nil
}

// adelantoDia es el día de una fecha, a medianoche.
func adelantoDia(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
}

func adelantoLunes(t time.Time) time.Time {
	dia := adelantoDia(t)
	return dia.AddDate(0, 0, -((int(dia.Weekday()) + 6) % 7))
}

// adelantoSemanaAbierta es el lunes de la semana desde la que se descuenta. No antes de la semana en que se le
// dio la plata, ni una semana cuya planilla ya está pagada (ahí ya no se le puede descontar nada).
func adelantoSemanaAbierta(ctx context.Context, descontarDesde, fecha time.Time) (time.Time, error) {
	desde := adelantoLunes(descontarDesde)
	if desde.Before(adelantoLunes(fecha)) {
		return desde, errores.Invalido("No se puede descontar antes de la semana en que se le dio la plata")
	}
	pagadas, err := db.SelectOne[int64](ctx,
		"select count(*) from PlanillasSemanales where Desde = ? and Estado = ?", desde, planillaPagada)
	if err != nil {
		return desde, err
	}
	if pagadas > 0 {
		return desde, errores.Invalido("La planilla de la semana del %s ya está pagada: descuéntalo desde la semana siguiente",
			desde.Format("02/01"))
	}
	return desde, nil
}

// adelantoCuota es la cuota por semana. Si alcanza para todo lo que falta, es "todo de una vez" (nil).
func adelantoCuota(cuota *net.Decimal, saldo net.Decimal) *net.Decimal {
	if cuota == nil {
		return nil
	}
	c := cuota.Redondear(2)
	if c.Cmp(saldo.Decimal) < 0 {
		return &c
	}
	return nil
}

func adelantoAvisar(ctx context.Context, accion string, id int64, cuentaID *int64) error {
	return db.AfterCommit(ctx, func(context.Context) error {
		tiemporeal.Avisar("adelantos", accion, struct {
			ID int64 `json:"id"`
		}{id})
		if cuentaID != nil {
			tiemporeal.Avisar("cuentasfinancieras", "movimiento", struct {
				ID int64 `json:"id"`
			}{*cuentaID})
		}
		return nil
	})
}

func adelantoTexto(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}
