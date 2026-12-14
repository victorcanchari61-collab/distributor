package servicios

// Préstamos que recibió el negocio (FinanciamientoService en .NET). La plata entra a una cuenta como
// movimiento no operativo y queda como deuda: el saldo baja con cada pago hasta cancelarse.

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

const (
	FinanciamientoVigente   = "VIGENTE"
	FinanciamientoCancelado = "CANCELADO"
	FinanciamientoAnulado   = "ANULADO"
)

type FinanciamientoDatos struct {
	Acreedor           string       `json:"acreedor"`
	Descripcion        *string      `json:"descripcion"`
	Fecha              *net.Fecha   `json:"fecha"`
	MontoRecibido      net.Decimal  `json:"montoRecibido"`
	TotalADevolver     *net.Decimal `json:"totalADevolver"`
	CuentaFinancieraID int64        `json:"cuentaFinancieraId"`
}

type PagoFinanciamientoDatos struct {
	Monto              net.Decimal `json:"monto"`
	Fecha              *net.Fecha  `json:"fecha"`
	CuentaFinancieraID int64       `json:"cuentaFinancieraId"`
	Observacion        *string     `json:"observacion"`
}

type FinanciamientoRespuesta struct {
	ID                 int64                         `json:"id"`
	Acreedor           string                        `json:"acreedor"`
	Descripcion        *string                       `json:"descripcion"`
	Fecha              net.Fecha                     `json:"fecha"`
	MontoRecibido      net.Decimal                   `json:"montoRecibido"`
	TotalADevolver     net.Decimal                   `json:"totalADevolver"`
	Pagado             net.Decimal                   `json:"pagado"`
	Saldo              net.Decimal                   `json:"saldo"`
	Estado             string                        `json:"estado"`
	CuentaFinancieraID int64                         `json:"cuentaFinancieraId"`
	CuentaFinanciera   string                        `json:"cuentaFinanciera"`
	Usuario            *string                       `json:"usuario"`
	Pagos              []PagoFinanciamientoRespuesta `json:"pagos"`
}

type PagoFinanciamientoRespuesta struct {
	ID                 int64       `json:"id"`
	Fecha              net.Fecha   `json:"fecha"`
	Monto              net.Decimal `json:"monto"`
	CuentaFinancieraID int64       `json:"cuentaFinancieraId"`
	CuentaFinanciera   string      `json:"cuentaFinanciera"`
	Anulado            bool        `json:"anulado"`
	Usuario            *string     `json:"usuario"`
	Observacion        *string     `json:"observacion"`
}

// FinanciamientoCuenta es una cuenta donde puede entrar o de donde puede salir la plata del préstamo.
type FinanciamientoCuenta struct {
	ID         int64  `json:"id"`
	Nombre     string `json:"nombre"`
	Naturaleza string `json:"naturaleza"`
	EsBoveda   bool   `json:"esBoveda"`
}

type financiamientoFila struct {
	models.Financiamiento
	Cuenta  *string `db:"Cuenta"`
	Usuario *string `db:"Usuario"`
}

type pagoFinanciamientoFila struct {
	models.PagoFinanciamiento
	Cuenta  *string `db:"Cuenta"`
	Usuario *string `db:"Usuario"`
}

func Financiamientos(ctx context.Context) ([]FinanciamientoRespuesta, error) {
	return financiamientosDonde(ctx, "")
}

func Financiamiento(ctx context.Context, id int64) (FinanciamientoRespuesta, error) {
	lista, err := financiamientosDonde(ctx, "where f.Id = ?", id)
	if err != nil {
		return FinanciamientoRespuesta{}, err
	}
	if len(lista) == 0 {
		return FinanciamientoRespuesta{}, errores.NoEncontrado("No existe el préstamo %d", id)
	}
	return lista[0], nil
}

func FinanciamientoCuentas(ctx context.Context) ([]FinanciamientoCuenta, error) {
	cuentas, err := db.Select[models.CuentaFinanciera](ctx,
		"select * from CuentasFinancieras where Activo = 1 order by Naturaleza, Nombre")
	if err != nil {
		return nil, err
	}
	lista := make([]FinanciamientoCuenta, len(cuentas))
	for i, c := range cuentas {
		lista[i] = FinanciamientoCuenta{ID: c.ID, Nombre: c.Nombre, Naturaleza: c.Naturaleza,
			EsBoveda: c.Naturaleza == CuentaNaturalezaCaja && c.UsuarioResponsableId == nil}
	}
	return lista, nil
}

func CrearFinanciamiento(ctx context.Context, d FinanciamientoDatos) (FinanciamientoRespuesta, error) {
	totalMenor := d.TotalADevolver != nil && d.TotalADevolver.Cmp(d.MontoRecibido.Decimal) < 0
	if err := errores.Validar(
		errores.Si(strings.TrimSpace(d.Acreedor) == "", "Indica quién te prestó"),
		catalogoMaximo("Acreedor", d.Acreedor, 120),
		catalogoMaximoNulo("Descripcion", d.Descripcion, 250),
		errores.Si(d.MontoRecibido.Signo() <= 0, "El monto recibido tiene que ser mayor a cero"),
		errores.Si(totalMenor, "Lo que se devuelve no puede ser menos de lo que se recibió"),
		errores.Si(d.CuentaFinancieraID <= 0, "Elige a qué cuenta entró la plata"),
	); err != nil {
		return FinanciamientoRespuesta{}, err
	}
	cuenta, err := financiamientoCuentaActiva(ctx, d.CuentaFinancieraID)
	if err != nil {
		return FinanciamientoRespuesta{}, err
	}

	recibido := d.MontoRecibido.Redondear(2)
	total := recibido
	if d.TotalADevolver != nil {
		total = d.TotalADevolver.Redondear(2)
	}
	fecha := net.Ahora()
	if d.Fecha != nil {
		fecha = *d.Fecha
	}
	usuarioID := financiamientoUsuario(ctx)
	f := models.Financiamiento{Acreedor: strings.TrimSpace(d.Acreedor), Descripcion: limpiar(d.Descripcion),
		Fecha: fecha, MontoRecibido: recibido, TotalADevolver: total, CuentaFinancieraId: cuenta.ID,
		Estado: FinanciamientoVigente, UsuarioId: usuarioID, FechaCreacion: net.Ahora()}

	err = db.Transaction(ctx, func(ctx context.Context) error {
		if err := model.Create(ctx, &f); err != nil {
			return err
		}
		observacion := "Préstamo de " + f.Acreedor
		origen := f.ID
		ingreso, err := CuentaPostear(ctx, CuentaAsiento{CuentaID: cuenta.ID, Tipo: CuentaIngreso, Monto: recibido,
			DocumentoOrigen: CuentaOrigenFinanciamiento, OrigenID: &origen, UsuarioID: usuarioID, Fecha: &f.Fecha,
			Observacion: &observacion})
		if err != nil {
			return err
		}
		f.MovimientoCuentaId = &ingreso.ID
		if err := model.Save(ctx, &f); err != nil {
			return err
		}
		return financiamientoAvisar(ctx, "creado", f.ID)
	})
	if err != nil {
		return FinanciamientoRespuesta{}, err
	}
	return Financiamiento(ctx, f.ID)
}

func RegistrarPagoFinanciamiento(ctx context.Context, id int64, d PagoFinanciamientoDatos) (FinanciamientoRespuesta, error) {
	if err := errores.Validar(
		errores.Si(d.Monto.Signo() <= 0, "El pago tiene que ser mayor a cero"),
		errores.Si(d.CuentaFinancieraID <= 0, "Elige de qué cuenta sale el pago"),
		catalogoMaximoNulo("Observacion", d.Observacion, 250),
	); err != nil {
		return FinanciamientoRespuesta{}, err
	}

	err := db.Transaction(ctx, func(ctx context.Context) error {
		// Bloqueado mientras se paga: dos pagos a la vez no leen el mismo saldo.
		f, pagos, err := financiamientoConPagos(ctx, id)
		if err != nil {
			return err
		}
		if f.Estado != FinanciamientoVigente {
			if f.Estado == FinanciamientoCancelado {
				return errores.Invalido("Este préstamo ya está pagado")
			}
			return errores.Invalido("Este préstamo está anulado")
		}
		monto := d.Monto.Redondear(2)
		saldo := f.TotalADevolver.Menos(financiamientoPagado(pagos))
		if monto.Cmp(saldo.Decimal) > 0 {
			return errores.Invalido("El pago (S/ %s) es más de lo que falta pagar (S/ %s)", ventaN2(monto), ventaN2(saldo))
		}
		cuenta, err := financiamientoCuentaActiva(ctx, d.CuentaFinancieraID)
		if err != nil {
			return err
		}
		if err := CuentaExigirSaldo(ctx, cuenta.ID, monto); err != nil {
			return err
		}

		fecha := net.Ahora()
		if d.Fecha != nil {
			fecha = *d.Fecha
		}
		usuarioID := financiamientoUsuario(ctx)
		pago := models.PagoFinanciamiento{FinanciamientoId: f.ID, Fecha: fecha, Monto: monto, CuentaFinancieraId: cuenta.ID,
			UsuarioId: usuarioID, Observacion: limpiar(d.Observacion)}
		if err := model.Create(ctx, &pago); err != nil {
			return err
		}
		observacion := "Pago de préstamo a " + f.Acreedor
		origen := pago.ID
		egreso, err := CuentaPostear(ctx, CuentaAsiento{CuentaID: cuenta.ID, Tipo: CuentaEgreso, Monto: monto,
			DocumentoOrigen: CuentaOrigenPagoFinanciamiento, OrigenID: &origen, UsuarioID: usuarioID, Fecha: &pago.Fecha,
			Observacion: &observacion})
		if err != nil {
			return err
		}
		pago.MovimientoCuentaId = &egreso.ID
		if err := model.Save(ctx, &pago); err != nil {
			return err
		}
		if saldo.Menos(monto).Signo() <= 0 {
			f.Estado = FinanciamientoCancelado
			if err := model.Save(ctx, &f); err != nil {
				return err
			}
		}
		return financiamientoAvisar(ctx, "pago", f.ID)
	})
	if err != nil {
		return FinanciamientoRespuesta{}, err
	}
	return Financiamiento(ctx, id)
}

func AnularPagoFinanciamiento(ctx context.Context, id, pagoID int64) (FinanciamientoRespuesta, error) {
	err := db.Transaction(ctx, func(ctx context.Context) error {
		f, pagos, err := financiamientoConPagos(ctx, id)
		if err != nil {
			return err
		}
		if f.Estado == FinanciamientoAnulado {
			return errores.Invalido("Este préstamo está anulado")
		}
		var pago *models.PagoFinanciamiento
		for i := range pagos {
			if pagos[i].ID == pagoID {
				pago = &pagos[i]
			}
		}
		if pago == nil {
			return errores.NoEncontrado("Este préstamo no tiene el pago %d", pagoID)
		}
		if pago.Anulado {
			return errores.Invalido("Ese pago ya está anulado")
		}
		if pago.MovimientoCuentaId != nil {
			if _, err := CuentaReversar(ctx, *pago.MovimientoCuentaId, financiamientoUsuario(ctx)); err != nil {
				return err
			}
		}
		pago.Anulado = true
		if err := model.Save(ctx, pago); err != nil {
			return err
		}
		if f.TotalADevolver.Menos(financiamientoPagado(pagos)).Signo() > 0 && f.Estado != FinanciamientoVigente {
			f.Estado = FinanciamientoVigente
			if err := model.Save(ctx, &f); err != nil {
				return err
			}
		}
		return financiamientoAvisar(ctx, "pagoAnulado", f.ID)
	})
	if err != nil {
		return FinanciamientoRespuesta{}, err
	}
	return Financiamiento(ctx, id)
}

func AnularFinanciamiento(ctx context.Context, id int64) (FinanciamientoRespuesta, error) {
	err := db.Transaction(ctx, func(ctx context.Context) error {
		f, pagos, err := financiamientoConPagos(ctx, id)
		if err != nil {
			return err
		}
		if f.Estado == FinanciamientoAnulado {
			return errores.Invalido("Este préstamo ya está anulado")
		}
		for _, p := range pagos {
			if !p.Anulado {
				return errores.Invalido("Tiene pagos registrados: anúlalos primero")
			}
		}
		if f.MovimientoCuentaId != nil {
			if _, err := CuentaReversar(ctx, *f.MovimientoCuentaId, financiamientoUsuario(ctx)); err != nil {
				return err
			}
		}
		f.Estado = FinanciamientoAnulado
		if err := model.Save(ctx, &f); err != nil {
			return err
		}
		return financiamientoAvisar(ctx, "anulado", f.ID)
	})
	if err != nil {
		return FinanciamientoRespuesta{}, err
	}
	return Financiamiento(ctx, id)
}

// ------------------------------------------------------------------ Auxiliares

func financiamientosDonde(ctx context.Context, donde string, args ...any) ([]FinanciamientoRespuesta, error) {
	filas, err := db.Select[financiamientoFila](ctx, `select f.*, c.Nombre as Cuenta, u.Nombre as Usuario
		from Financiamientos f
		left join CuentasFinancieras c on c.Id = f.CuentaFinancieraId
		left join Usuarios u on u.Id = f.UsuarioId `+donde+`
		order by f.Fecha desc, f.Id desc`, args...)
	if err != nil || len(filas) == 0 {
		return []FinanciamientoRespuesta{}, err
	}
	ids := make([]int64, len(filas))
	for i, f := range filas {
		ids[i] = f.ID
	}
	pagos, err := db.Select[pagoFinanciamientoFila](ctx, `select p.*, c.Nombre as Cuenta, u.Nombre as Usuario
		from PagosFinanciamiento p
		left join CuentasFinancieras c on c.Id = p.CuentaFinancieraId
		left join Usuarios u on u.Id = p.UsuarioId
		where p.FinanciamientoId in (?)
		order by p.Fecha desc, p.Id desc`, db.In(ids))
	if err != nil {
		return nil, err
	}

	lista := make([]FinanciamientoRespuesta, len(filas))
	for i, f := range filas {
		r := FinanciamientoRespuesta{ID: f.ID, Acreedor: f.Acreedor, Descripcion: f.Descripcion, Fecha: f.Fecha,
			MontoRecibido: f.MontoRecibido, TotalADevolver: f.TotalADevolver, Estado: f.Estado,
			CuentaFinancieraID: f.CuentaFinancieraId, CuentaFinanciera: financiamientoTexto(f.Cuenta), Usuario: f.Usuario,
			Pagos: []PagoFinanciamientoRespuesta{}}
		var suyos []models.PagoFinanciamiento
		for _, p := range pagos {
			if p.FinanciamientoId != f.ID {
				continue
			}
			suyos = append(suyos, p.PagoFinanciamiento)
			r.Pagos = append(r.Pagos, PagoFinanciamientoRespuesta{ID: p.ID, Fecha: p.Fecha, Monto: p.Monto,
				CuentaFinancieraID: p.CuentaFinancieraId, CuentaFinanciera: financiamientoTexto(p.Cuenta), Anulado: p.Anulado,
				Usuario: p.Usuario, Observacion: p.Observacion})
		}
		r.Pagado = financiamientoPagado(suyos)
		r.Saldo = f.TotalADevolver.Menos(r.Pagado)
		if f.Estado == FinanciamientoAnulado {
			r.Saldo = net.DeEntero(0)
		}
		lista[i] = r
	}
	return lista, nil
}

// financiamientoConPagos lee el préstamo bloqueado (va dentro de una transacción) con todos sus pagos.
func financiamientoConPagos(ctx context.Context, id int64) (models.Financiamiento, []models.PagoFinanciamiento, error) {
	filas, err := db.Select[models.Financiamiento](ctx, "select * from Financiamientos where Id = ? for update", id)
	if err != nil {
		return models.Financiamiento{}, nil, err
	}
	if len(filas) == 0 {
		return models.Financiamiento{}, nil, errores.NoEncontrado("No existe el préstamo %d", id)
	}
	pagos, err := db.Select[models.PagoFinanciamiento](ctx,
		"select * from PagosFinanciamiento where FinanciamientoId = ? order by Id", id)
	return filas[0], pagos, err
}

// financiamientoPagado es lo pagado sin contar lo anulado.
func financiamientoPagado(pagos []models.PagoFinanciamiento) net.Decimal {
	total := net.DeEntero(0)
	for _, p := range pagos {
		if !p.Anulado {
			total = total.Mas(p.Monto)
		}
	}
	return total
}

func financiamientoCuentaActiva(ctx context.Context, id int64) (models.CuentaFinanciera, error) {
	cuenta, err := CuentaObtener(ctx, id)
	if err != nil {
		return cuenta, err
	}
	if !cuenta.Activo {
		return cuenta, errores.Invalido("Esa cuenta está desactivada")
	}
	return cuenta, nil
}

func financiamientoUsuario(ctx context.Context) *int64 {
	if u := models.UsuarioActual(ctx); u != nil {
		id := u.ID
		return &id
	}
	return nil
}

func financiamientoAvisar(ctx context.Context, accion string, id int64) error {
	return db.AfterCommit(ctx, func(context.Context) error {
		tiemporeal.Avisar("financiamientos", accion, struct {
			ID int64 `json:"id"`
		}{id})
		tiemporeal.Avisar("cuentasfinancieras", "movimiento", struct {
			FinanciamientoID int64 `json:"financiamientoId"`
		}{id})
		return nil
	})
}

func financiamientoTexto(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}
