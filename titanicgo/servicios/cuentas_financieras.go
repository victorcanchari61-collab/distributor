package servicios

// Cuentas financieras (CuentaFinancieraService en .NET): la Bóveda, las cajas de vendedores y repartidores, y las
// cuentas bancarias, todas en una misma tabla. El libro (postear, reversar, exigir caja/bóveda/saldo) vive en
// cuentas_motor.go; aquí está lo que piden las pantallas: alta y edición, la Bóveda, transferir entre cuentas
// propias, el historial de una cuenta y lo digital de una persona.
//
// API exportada para otros módulos:
//
//	CuentaTransferir(ctx, CuentaTraspaso) (salida, entrada models.MovimientoCuenta, error) // TransferirAsync
//	CuentaReversarTransferencia(ctx, salidaID, entradaID, usuarioID) error                // ReversarTransferenciaAsync
//	CuentaSaldoAFecha(ctx, cuentaID, fecha) (net.Decimal, error)                           // SaldoAFechaAsync
//	CuentaMovimientosDigitales(ctx, usuarioID, desde, hasta) ([]MovimientoDigitalRespuesta, error) // Mi Caja

import (
	"context"
	"fmt"
	"strings"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/support/errores"
	"app/support/net"
	"app/tiemporeal"
)

const CuentaNaturalezaPasarela = "PASARELA"

type CuentaFinancieraDatos struct {
	Nombre               string      `json:"nombre"`
	Naturaleza           string      `json:"naturaleza"`
	BancoID              *int64      `json:"bancoId"`
	NumeroCuenta         *string     `json:"numeroCuenta"`
	Cci                  *string     `json:"cci"`
	Titular              *string     `json:"titular"`
	UsuarioResponsableID *int64      `json:"usuarioResponsableId"`
	MontoInicial         net.Decimal `json:"montoInicial"`
	Activo               *bool       `json:"activo"`
}

type CrearBovedaDatos struct {
	MontoInicial net.Decimal `json:"montoInicial"`
}

type TransferenciaCuentasDatos struct {
	CuentaOrigenID  int64       `json:"cuentaOrigenId"`
	CuentaDestinoID int64       `json:"cuentaDestinoId"`
	Monto           net.Decimal `json:"monto"`
	Observacion     *string     `json:"observacion"`
}

type CuentaFinancieraRespuesta struct {
	ID                   int64       `json:"id"`
	Nombre               string      `json:"nombre"`
	Naturaleza           string      `json:"naturaleza"`
	UsuarioResponsableID *int64      `json:"usuarioResponsableId"`
	UsuarioResponsable   *string     `json:"usuarioResponsable"`
	BancoID              *int64      `json:"bancoId"`
	Banco                *string     `json:"banco"`
	NumeroCuenta         *string     `json:"numeroCuenta"`
	Cci                  *string     `json:"cci"`
	Titular              *string     `json:"titular"`
	SaldoActual          net.Decimal `json:"saldoActual"`
	Activo               bool        `json:"activo"`
	FechaCreacion        net.Fecha   `json:"fechaCreacion"`
	EsBoveda             bool        `json:"esBoveda"`
}

type MovimientoCuentaRespuesta struct {
	ID                 int64       `json:"id" db:"Id"`
	CuentaFinancieraID int64       `json:"cuentaFinancieraId" db:"CuentaFinancieraId"`
	Tipo               string      `json:"tipo" db:"Tipo"`
	Monto              net.Decimal `json:"monto" db:"Monto"`
	SaldoResultante    net.Decimal `json:"saldoResultante" db:"SaldoResultante"`
	Fecha              net.Fecha   `json:"fecha" db:"Fecha"`
	DocumentoOrigen    string      `json:"documentoOrigen" db:"DocumentoOrigen"`
	OrigenID           *int64      `json:"origenId" db:"OrigenId"`
	MovimientoOrigenID *int64      `json:"movimientoOrigenId" db:"MovimientoOrigenId"`
	Usuario            *string     `json:"usuario" db:"Usuario"`
	Observacion        *string     `json:"observacion" db:"Observacion"`
	Anulado            bool        `json:"anulado" db:"Anulado"`
	EsReversa          bool        `json:"esReversa" db:"EsReversa"`
}

// MovimientoDigitalRespuesta es un cobro o pago por Yape, Plin o transferencia que hizo alguien: no pasa por su
// caja, pero es suyo.
type MovimientoDigitalRespuesta struct {
	ID                 int64       `json:"id" db:"Id"`
	Fecha              net.Fecha   `json:"fecha" db:"Fecha"`
	Tipo               string      `json:"tipo" db:"Tipo"`
	Documento          string      `json:"documento" db:"Documento"`
	Contraparte        *string     `json:"contraparte" db:"Contraparte"`
	MetodoPago         string      `json:"metodoPago" db:"MetodoPago"`
	MetodoTipo         string      `json:"metodoTipo" db:"MetodoTipo"`
	Monto              net.Decimal `json:"monto" db:"Monto"`
	Cuenta             *string     `json:"cuenta" db:"Cuenta"`
	Anulado            bool        `json:"anulado" db:"Anulado"`
	NumeroOperacion    *string     `json:"numeroOperacion" db:"NumeroOperacion"`
	EstadoVerificacion *string     `json:"estadoVerificacion" db:"EstadoVerificacion"`
}

// cuentaFila es la cuenta con los nombres de su responsable y su banco (los Include de .NET).
type cuentaFila struct {
	models.CuentaFinanciera
	UsuarioResponsable *string `db:"UsuarioResponsable"`
	Banco              *string `db:"Banco"`
}

const cuentaSelect = `select c.*, u.Nombre as UsuarioResponsable, b.Nombre as Banco from CuentasFinancieras c
	left join Usuarios u on u.Id = c.UsuarioResponsableId left join Bancos b on b.Id = c.BancoId`

func CuentasFinancieras(ctx context.Context) ([]CuentaFinancieraRespuesta, error) {
	filas, err := db.Select[cuentaFila](ctx, cuentaSelect+" order by c.Activo desc, c.Naturaleza, c.Nombre")
	if err != nil {
		return nil, err
	}
	lista := make([]CuentaFinancieraRespuesta, len(filas))
	for i, f := range filas {
		lista[i] = cuentaRespuesta(f.CuentaFinanciera, f.UsuarioResponsable, f.Banco)
	}
	return lista, nil
}

func CuentaFinancieraDetalle(ctx context.Context, id int64) (CuentaFinancieraRespuesta, error) {
	filas, err := db.Select[cuentaFila](ctx, cuentaSelect+" where c.Id = ?", id)
	if err != nil {
		return CuentaFinancieraRespuesta{}, err
	}
	if len(filas) == 0 {
		return CuentaFinancieraRespuesta{}, errores.NoEncontrado("No existe la cuenta financiera %d", id)
	}
	return cuentaRespuesta(filas[0].CuentaFinanciera, filas[0].UsuarioResponsable, filas[0].Banco), nil
}

func CrearCuentaFinanciera(ctx context.Context, d CuentaFinancieraDatos) (CuentaFinancieraRespuesta, error) {
	if err := d.validar(); err != nil {
		return CuentaFinancieraRespuesta{}, err
	}
	var respuesta CuentaFinancieraRespuesta
	err := db.Transaction(ctx, func(ctx context.Context) error {
		if err := cuentaNombreLibre(ctx, strings.TrimSpace(d.Nombre), 0); err != nil {
			return err
		}
		if d.Naturaleza == CuentaNaturalezaCaja {
			if err := cuentaValidarResponsable(ctx, *d.UsuarioResponsableID, 0); err != nil {
				return err
			}
		}
		banco, err := d.banco(ctx)
		if err != nil {
			return err
		}

		cuenta := models.CuentaFinanciera{Activo: true, FechaCreacion: net.Ahora()}
		d.aplicar(&cuenta)
		if err := model.Create(ctx, &cuenta); err != nil {
			return err
		}
		// Con lo que ya tenía antes de registrarla: un movimiento más, así el saldo siempre es la suma del libro.
		saldo := net.DeEntero(0)
		if d.MontoInicial.Signo() > 0 {
			observacion := "Saldo con el que se registró la cuenta"
			if _, err := CuentaPostear(ctx, CuentaAsiento{CuentaID: cuenta.ID, Tipo: CuentaIngreso,
				Monto: d.MontoInicial, DocumentoOrigen: CuentaOrigenSaldoInicial, UsuarioID: compraActor(ctx),
				Observacion: &observacion}); err != nil {
				return err
			}
			saldo = d.MontoInicial
		}
		// Como el Map de .NET sobre la entidad recién guardada: fecha en memoria y sin el nombre del responsable.
		cuenta.FechaCreacion = net.Ahora()
		cuenta.SaldoActual = saldo
		respuesta = cuentaRespuesta(cuenta, nil, banco)
		return nil
	})
	if err != nil {
		return CuentaFinancieraRespuesta{}, err
	}
	tiemporeal.Avisar("cuentasfinancieras", "creada", respuesta)
	return respuesta, nil
}

func EditarCuentaFinanciera(ctx context.Context, id int64, d CuentaFinancieraDatos) (CuentaFinancieraRespuesta, error) {
	if err := d.validar(); err != nil {
		return CuentaFinancieraRespuesta{}, err
	}
	var respuesta CuentaFinancieraRespuesta
	err := db.Transaction(ctx, func(ctx context.Context) error {
		cuenta, err := CuentaObtener(ctx, id)
		if err != nil {
			return err
		}
		if err := cuentaNombreLibre(ctx, strings.TrimSpace(d.Nombre), id); err != nil {
			return err
		}
		// Cambiarle la naturaleza a una cuenta con movimientos haría que su saldo signifique otra cosa.
		if cuenta.Naturaleza != d.Naturaleza {
			n, err := db.SelectOne[int](ctx, "select count(*) from MovimientosCuenta where CuentaFinancieraId = ?", id)
			if err != nil {
				return err
			}
			if n > 0 {
				return errores.Invalido("Esta cuenta ya tiene movimientos: no se le puede cambiar la naturaleza")
			}
		}
		if d.Naturaleza == CuentaNaturalezaCaja {
			if err := cuentaValidarResponsable(ctx, *d.UsuarioResponsableID, id); err != nil {
				return err
			}
		}
		banco, err := d.banco(ctx)
		if err != nil {
			return err
		}

		d.aplicar(&cuenta)
		cuenta.Activo = d.Activo == nil || *d.Activo
		if err := model.Save(ctx, &cuenta); err != nil {
			return err
		}
		respuesta = cuentaRespuesta(cuenta, nil, banco)
		return nil
	})
	if err != nil {
		return CuentaFinancieraRespuesta{}, err
	}
	tiemporeal.Avisar("cuentasfinancieras", "actualizada", respuesta)
	return respuesta, nil
}

// CrearBoveda abre la caja de la empresa: la única sin responsable, adonde va el efectivo de los cierres.
func CrearBoveda(ctx context.Context, d CrearBovedaDatos) (CuentaFinancieraRespuesta, error) {
	if d.MontoInicial.Signo() < 0 {
		return CuentaFinancieraRespuesta{}, errores.Invalido("El monto inicial no puede ser negativo")
	}
	var respuesta CuentaFinancieraRespuesta
	err := db.Transaction(ctx, func(ctx context.Context) error {
		n, err := db.SelectOne[int](ctx, `select count(*) from CuentasFinancieras
			where Naturaleza = ? and UsuarioResponsableId is null`, CuentaNaturalezaCaja)
		if err != nil {
			return err
		}
		if n > 0 {
			return errores.Conflicto("La Bóveda ya existe")
		}
		n, err = db.SelectOne[int](ctx, "select count(*) from CuentasFinancieras where Nombre = ?", CuentaNombreBoveda)
		if err != nil {
			return err
		}
		if n > 0 {
			return errores.Conflicto("Ya hay una cuenta llamada \"%s\": renómbrala antes de crear la Bóveda", CuentaNombreBoveda)
		}

		boveda := models.CuentaFinanciera{Nombre: CuentaNombreBoveda, Naturaleza: CuentaNaturalezaCaja, Activo: true,
			FechaCreacion: net.Ahora()}
		if err := model.Create(ctx, &boveda); err != nil {
			return err
		}
		saldo := net.DeEntero(0)
		if d.MontoInicial.Signo() > 0 {
			monto := d.MontoInicial.Redondear(2)
			observacion := "Efectivo con el que se abrió la Bóveda"
			if _, err := CuentaPostear(ctx, CuentaAsiento{CuentaID: boveda.ID, Tipo: CuentaIngreso, Monto: monto,
				DocumentoOrigen: CuentaOrigenSaldoInicial, UsuarioID: compraActor(ctx), Observacion: &observacion}); err != nil {
				return err
			}
			saldo = monto
		}
		boveda.FechaCreacion = net.Ahora()
		boveda.SaldoActual = saldo
		respuesta = cuentaRespuesta(boveda, nil, nil)
		return nil
	})
	if err != nil {
		return CuentaFinancieraRespuesta{}, err
	}
	tiemporeal.Avisar("cuentasfinancieras", "creada", respuesta)
	return respuesta, nil
}

// TransferirEntreCuentas mueve plata entre cuentas propias (un depósito, el sencillo de un repartidor, un retiro)
// y devuelve el Id de la salida: las dos mitades la apuntan, así con cualquiera se encuentra la otra.
func TransferirEntreCuentas(ctx context.Context, d TransferenciaCuentasDatos) (int64, error) {
	if err := d.validar(); err != nil {
		return 0, err
	}
	var salidaID int64
	err := db.Transaction(ctx, func(ctx context.Context) error {
		origen, err := cuentaBloqueada(ctx, d.CuentaOrigenID)
		if err != nil {
			return err
		}
		destino, err := CuentaObtener(ctx, d.CuentaDestinoID)
		if err != nil {
			return err
		}
		if !origen.Activo {
			return errores.Invalido("%s está desactivada", origen.Nombre)
		}
		if !destino.Activo {
			return errores.Invalido("%s está desactivada", destino.Nombre)
		}
		monto := d.Monto.Redondear(2)
		if origen.SaldoActual.Cmp(monto.Decimal) < 0 {
			return errores.Invalido("%s tiene S/ %s: no alcanza para mover S/ %s",
				origen.Nombre, CuentaSoles(origen.SaldoActual), CuentaSoles(monto))
		}

		detalle := fmt.Sprintf("De %s a %s", origen.Nombre, destino.Nombre)
		if d.Observacion != nil && strings.TrimSpace(*d.Observacion) != "" {
			detalle += " — " + strings.TrimSpace(*d.Observacion)
		}
		salida, entrada, err := CuentaTransferir(ctx, CuentaTraspaso{OrigenID: origen.ID, DestinoID: destino.ID,
			Monto: monto, DocumentoOrigen: CuentaOrigenTransferenciaInterna, UsuarioID: compraActor(ctx),
			Observacion: &detalle})
		if err != nil {
			return err
		}
		salidaID = salida.ID
		salida.OrigenId, entrada.OrigenId = &salidaID, &salidaID
		if err := model.Save(ctx, &salida); err != nil {
			return err
		}
		return model.Save(ctx, &entrada)
	})
	return salidaID, err
}

// AnularTransferencia devuelve una transferencia entre cuentas, dada cualquiera de sus dos mitades.
func AnularTransferencia(ctx context.Context, movimientoID int64) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		mitades, err := db.Select[models.MovimientoCuenta](ctx, "select * from MovimientosCuenta where Id = ?", movimientoID)
		if err != nil {
			return err
		}
		if len(mitades) == 0 {
			return errores.NoEncontrado("No existe el movimiento %d", movimientoID)
		}
		mitad := mitades[0]
		if mitad.DocumentoOrigen != CuentaOrigenTransferenciaInterna || mitad.OrigenId == nil {
			return errores.Invalido("Ese movimiento no es una transferencia entre cuentas")
		}

		ambas, err := db.Select[models.MovimientoCuenta](ctx, `select * from MovimientosCuenta
			where DocumentoOrigen = ? and OrigenId = ? order by Id`, CuentaOrigenTransferenciaInterna, *mitad.OrigenId)
		if err != nil {
			return err
		}
		var salida, entrada *models.MovimientoCuenta
		for i := range ambas {
			if ambas[i].Tipo == CuentaEgreso && salida == nil {
				salida = &ambas[i]
			}
			if ambas[i].Tipo == CuentaIngreso && entrada == nil {
				entrada = &ambas[i]
			}
		}
		if salida == nil || entrada == nil {
			return errores.Invalido("No se encontraron las dos mitades de esta transferencia")
		}

		n, err := db.SelectOne[int](ctx, "select count(*) from MovimientosCuenta where DocumentoOrigen = ? and MovimientoOrigenId = ?",
			CuentaOrigenReversion, salida.ID)
		if err != nil {
			return err
		}
		if n > 0 {
			return errores.Invalido("Esta transferencia ya está anulada")
		}

		// Devolverla no puede dejar sin saldo al destino: esa plata ya pudo moverse.
		destino, err := cuentaBloqueada(ctx, entrada.CuentaFinancieraId)
		if err != nil {
			return err
		}
		if destino.SaldoActual.Cmp(entrada.Monto.Decimal) < 0 {
			return errores.Invalido("%s ya no tiene los S/ %s para devolverlos", destino.Nombre, CuentaSoles(entrada.Monto))
		}
		return CuentaReversarTransferencia(ctx, salida.ID, entrada.ID, compraActor(ctx))
	})
}

// MovimientosDeCuenta es el libro de una cuenta: días de Perú, 30 por defecto y nunca más de un año.
func MovimientosDeCuenta(ctx context.Context, cuentaID int64, desde, hasta *time.Time) ([]MovimientoCuentaRespuesta, error) {
	inicio, fin := inventarioRangoUtc(desde, hasta)
	return db.Select[MovimientoCuentaRespuesta](ctx, `select m.Id, m.CuentaFinancieraId, m.Tipo, m.Monto,
			m.SaldoResultante, m.Fecha, m.DocumentoOrigen, m.OrigenId, m.MovimientoOrigenId, u.Nombre as Usuario,
			m.Observacion,
			exists(select 1 from MovimientosCuenta r where r.DocumentoOrigen = ? and r.MovimientoOrigenId = m.Id) as Anulado,
			m.DocumentoOrigen = ? as EsReversa
		from MovimientosCuenta m left join Usuarios u on u.Id = m.UsuarioId
		where m.CuentaFinancieraId = ? and m.Fecha >= ? and m.Fecha < ?
		order by m.Fecha desc, m.Id desc`, CuentaOrigenReversion, CuentaOrigenReversion, cuentaID, inicio, fin)
}

// CuentaMovimientosDigitales son los cobros y pagos que no fueron en efectivo de un usuario. La cuenta es la del
// movimiento que dejó en el libro; si ya se revirtió, la de su método de pago.
func CuentaMovimientosDigitales(ctx context.Context, usuarioID int64, desde, hasta *time.Time) ([]MovimientoDigitalRespuesta, error) {
	inicio, fin := inventarioRangoUtc(desde, hasta)
	// Anular la venta reversa sus cobros sin marcarlos: para quien cobró es lo mismo, ese cobro ya no vale.
	return db.Select[MovimientoDigitalRespuesta](ctx, `select * from (
		select p.Id, p.Fecha, 'COBRO' as Tipo, n.Numero as Documento, cl.Nombre as Contraparte, mp.Nombre as MetodoPago,
			mp.Tipo as MetodoTipo, p.Monto,
			coalesce((select cf.Nombre from MovimientosCuenta mc join CuentasFinancieras cf on cf.Id = mc.CuentaFinancieraId
				where mc.Id = p.MovimientoCuentaId limit 1), cm.Nombre) as Cuenta,
			(p.Anulado or n.Estado = ?) as Anulado, p.NumeroOperacion, p.EstadoVerificacion
		from PagoVenta p
			join MetodosPago mp on mp.Id = p.MetodoPagoId
			join NotasVenta n on n.Id = p.NotaVentaId
			left join Clientes cl on cl.Id = n.ClienteId
			left join CuentasFinancieras cm on cm.Id = mp.CuentaFinancieraId
		where p.UsuarioId = ? and p.Fecha >= ? and p.Fecha < ? and mp.Tipo <> ?
		union all
		select p.Id, p.Fecha, 'PAGO', c.Numero, pr.Nombre, mp.Nombre, mp.Tipo, p.Monto,
			coalesce((select cf.Nombre from MovimientosCuenta mc join CuentasFinancieras cf on cf.Id = mc.CuentaFinancieraId
				where mc.Id = p.MovimientoCuentaId limit 1), cm.Nombre),
			p.Anulado, null, null
		from CompraPago p
			join MetodosPago mp on mp.Id = p.MetodoPagoId
			join Compras c on c.Id = p.CompraId
			left join Proveedores pr on pr.Id = c.ProveedorId
			left join CuentasFinancieras cm on cm.Id = mp.CuentaFinancieraId
		where p.UsuarioId = ? and p.Fecha >= ? and p.Fecha < ? and mp.Tipo <> ?
	) t order by Fecha desc, Id desc`,
		models.NotaVentaAnulada, usuarioID, inicio, fin, MetodoEfectivo, usuarioID, inicio, fin, MetodoEfectivo)
}

// CuentaTraspaso son los parámetros de TransferirAsync: una salida de una cuenta y su entrada en otra.
type CuentaTraspaso struct {
	OrigenID        int64
	DestinoID       int64
	Monto           net.Decimal
	DocumentoOrigen string
	OrigenDocID     *int64
	UsuarioID       *int64
	Fecha           *net.Fecha
	Observacion     *string
}

// CuentaTransferir postea la salida y la entrada de un traspaso entre cuentas propias.
func CuentaTransferir(ctx context.Context, t CuentaTraspaso) (salida, entrada models.MovimientoCuenta, err error) {
	err = db.Transaction(ctx, func(ctx context.Context) error {
		salida, err = CuentaPostear(ctx, CuentaAsiento{CuentaID: t.OrigenID, Tipo: CuentaEgreso, Monto: t.Monto,
			DocumentoOrigen: t.DocumentoOrigen, OrigenID: t.OrigenDocID, UsuarioID: t.UsuarioID, Fecha: t.Fecha,
			Observacion: t.Observacion})
		if err != nil {
			return err
		}
		entrada, err = CuentaPostear(ctx, CuentaAsiento{CuentaID: t.DestinoID, Tipo: CuentaIngreso, Monto: t.Monto,
			DocumentoOrigen: t.DocumentoOrigen, OrigenID: t.OrigenDocID, UsuarioID: t.UsuarioID, Fecha: t.Fecha,
			Observacion: t.Observacion})
		return err
	})
	return salida, entrada, err
}

func CuentaReversarTransferencia(ctx context.Context, salidaID, entradaID int64, usuarioID *int64) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		if _, err := CuentaReversar(ctx, salidaID, usuarioID); err != nil {
			return err
		}
		_, err := CuentaReversar(ctx, entradaID, usuarioID)
		return err
	})
}

// CuentaSaldoAFecha es el saldo que dejó el último movimiento hasta el final de ese día (sin pasar a hora de Perú,
// como en .NET).
func CuentaSaldoAFecha(ctx context.Context, cuentaID int64, fecha time.Time) (net.Decimal, error) {
	limite := time.Date(fecha.Year(), fecha.Month(), fecha.Day(), 0, 0, 0, 0, time.UTC).AddDate(0, 0, 1).Add(-100 * time.Nanosecond)
	saldos, err := db.Select[net.Decimal](ctx, `select SaldoResultante from MovimientosCuenta
		where CuentaFinancieraId = ? and Fecha <= ? order by Fecha desc, Id desc limit 1`, cuentaID, limite)
	if err != nil {
		return net.Decimal{}, err
	}
	if len(saldos) == 0 {
		return net.DeEntero(0), nil
	}
	return saldos[0], nil
}

// ------------------------------------------------------------------ Auxiliares

func cuentaBloqueada(ctx context.Context, id int64) (models.CuentaFinanciera, error) {
	cuentas, err := db.Select[models.CuentaFinanciera](ctx, "select * from CuentasFinancieras where Id = ? for update", id)
	if err != nil {
		return models.CuentaFinanciera{}, err
	}
	if len(cuentas) == 0 {
		return models.CuentaFinanciera{}, errores.NoEncontrado("No existe la cuenta financiera %d", id)
	}
	return cuentas[0], nil
}

func cuentaNombreLibre(ctx context.Context, nombre string, excepto int64) error {
	n, err := db.SelectOne[int](ctx, "select count(*) from CuentasFinancieras where Nombre = ? and Id <> ?", nombre, excepto)
	if err != nil {
		return err
	}
	if n > 0 {
		return errores.Conflicto("Ya existe una cuenta financiera con ese nombre")
	}
	return nil
}

// cuentaValidarResponsable: que el usuario exista y que nadie más tenga ya una caja activa a su nombre.
func cuentaValidarResponsable(ctx context.Context, usuarioID, cajaID int64) error {
	n, err := db.SelectOne[int](ctx, "select count(*) from Usuarios where Id = ?", usuarioID)
	if err != nil {
		return err
	}
	if n == 0 {
		return errores.NoEncontrado("No existe el usuario %d", usuarioID)
	}
	n, err = db.SelectOne[int](ctx, `select count(*) from CuentasFinancieras
		where Naturaleza = ? and UsuarioResponsableId = ? and Activo = 1 and Id <> ?`, CuentaNaturalezaCaja, usuarioID, cajaID)
	if err != nil {
		return err
	}
	if n > 0 {
		return errores.Conflicto("Ese usuario ya tiene una caja asignada")
	}
	return nil
}

// banco es el nombre del banco de una cuenta bancaria (404 si no existe); nil para cajas y pasarelas.
func (d CuentaFinancieraDatos) banco(ctx context.Context) (*string, error) {
	if d.Naturaleza != CuentaNaturalezaBanco {
		return nil, nil
	}
	bancos, err := db.Select[models.Banco](ctx, "select * from Bancos where Id = ?", *d.BancoID)
	if err != nil {
		return nil, err
	}
	if len(bancos) == 0 {
		return nil, errores.NoEncontrado("No existe el banco %d", *d.BancoID)
	}
	return &bancos[0].Nombre, nil
}

// aplicar: una caja solo tiene responsable; un banco o pasarela, sus datos bancarios y ningún responsable.
func (d CuentaFinancieraDatos) aplicar(c *models.CuentaFinanciera) {
	c.Nombre = strings.TrimSpace(d.Nombre)
	c.Naturaleza = d.Naturaleza
	if d.Naturaleza == CuentaNaturalezaCaja {
		c.BancoId, c.NumeroCuenta, c.Cci, c.Titular = nil, nil, nil, nil
		c.UsuarioResponsableId = d.UsuarioResponsableID
		return
	}
	c.BancoId = nil
	if d.Naturaleza == CuentaNaturalezaBanco {
		c.BancoId = d.BancoID
	}
	c.NumeroCuenta, c.Cci, c.Titular = limpiar(d.NumeroCuenta), limpiar(d.Cci), limpiar(d.Titular)
	c.UsuarioResponsableId = nil
}

func (d CuentaFinancieraDatos) validar() error {
	naturalezaValida := d.Naturaleza == CuentaNaturalezaCaja || d.Naturaleza == CuentaNaturalezaBanco ||
		d.Naturaleza == CuentaNaturalezaPasarela
	bancaria := d.Naturaleza == CuentaNaturalezaBanco || d.Naturaleza == CuentaNaturalezaPasarela
	return errores.Validar(
		errores.Si(strings.TrimSpace(d.Nombre) == "", "Ponle un nombre a la cuenta"),
		catalogoMaximo("Nombre", d.Nombre, 100),
		errores.Si(!naturalezaValida, "La naturaleza debe ser CAJA, BANCO o PASARELA"),
		errores.Si(d.Naturaleza == CuentaNaturalezaCaja && d.UsuarioResponsableID == nil, "Elige a quién se le asigna esta caja"),
		errores.Si(d.Naturaleza == CuentaNaturalezaBanco && d.BancoID == nil, "Elige a qué banco pertenece"),
		errores.Si(bancaria && (d.NumeroCuenta == nil || strings.TrimSpace(*d.NumeroCuenta) == ""), "Indica el número de cuenta"),
		errores.Si(d.MontoInicial.Signo() < 0, "El monto inicial no puede ser negativo"),
		catalogoMaximoNulo("Numero Cuenta", d.NumeroCuenta, 30),
		catalogoMaximoNulo("Cci", d.Cci, 30),
		catalogoMaximoNulo("Titular", d.Titular, 120),
	)
}

func (d TransferenciaCuentasDatos) validar() error {
	return errores.Validar(
		errores.Si(d.CuentaOrigenID <= 0, "Elige de dónde sale la plata"),
		errores.Si(d.CuentaDestinoID <= 0, "Elige a dónde va la plata"),
		errores.Si(d.CuentaDestinoID == d.CuentaOrigenID, "El origen y el destino no pueden ser la misma cuenta"),
		errores.Si(d.Monto.Signo() <= 0, "El monto tiene que ser mayor a cero"),
		errores.Si(!cuentaPrecisionEscala(d.Monto, 18, 2), "El monto va con dos decimales como mucho"),
		catalogoMaximoNulo("Observacion", d.Observacion, 250),
	)
}

// cuentaPrecisionEscala es PrecisionScale(precision, escala, ignoreTrailingZeros: true) de FluentValidation.
func cuentaPrecisionEscala(d net.Decimal, precision, escala int) bool {
	texto := strings.TrimPrefix(d.String(), "-")
	enteros, decimales, _ := strings.Cut(texto, ".")
	decimales = strings.TrimRight(decimales, "0")
	enteros = strings.TrimLeft(enteros, "0")
	return len(decimales) <= escala && len(enteros) <= precision-escala
}

func cuentaRespuesta(c models.CuentaFinanciera, responsable, banco *string) CuentaFinancieraRespuesta {
	return CuentaFinancieraRespuesta{ID: c.ID, Nombre: c.Nombre, Naturaleza: c.Naturaleza,
		UsuarioResponsableID: c.UsuarioResponsableId, UsuarioResponsable: responsable, BancoID: c.BancoId, Banco: banco,
		NumeroCuenta: c.NumeroCuenta, Cci: c.Cci, Titular: c.Titular, SaldoActual: c.SaldoActual, Activo: c.Activo,
		FechaCreacion: c.FechaCreacion, EsBoveda: c.Naturaleza == CuentaNaturalezaCaja && c.UsuarioResponsableId == nil}
}
