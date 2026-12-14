package servicios

// Núcleo de las cuentas financieras: el libro de caja y bancos (CuentaFinancieraService y
// FinanzasService.GetMetodoPagoAsync en .NET). Lo usan Compras ahora, y Ventas y Finanzas después.
//
// Todas reciben un ctx que puede venir ya dentro de un db.Transaction: así el pago de una compra y su egreso
// en el libro se guardan juntos o no se guarda nada. El aviso en tiempo real sale después del commit.
//
// API exportada:
//
//	CuentaObtener(ctx, id) (models.CuentaFinanciera, error)            // 404 "No existe la cuenta financiera {id}"
//	CuentaCajaDeUsuario(ctx, usuarioID) (*models.CuentaFinanciera, error) // ObtenerCajaUsuarioAsync: nil si no tiene
//	CuentaExigirCajaUsuario(ctx, usuarioID) (models.CuentaFinanciera, error)
//	CuentaExigirBoveda(ctx) (models.CuentaFinanciera, error)
//	CuentaExigirSaldo(ctx, cuentaID, monto) error                       // 400 si la cuenta no tiene ese monto
//	CuentaPostear(ctx, CuentaAsiento) (models.MovimientoCuenta, error)  // ingreso o egreso; mueve SaldoActual
//	CuentaReversar(ctx, movimientoID, usuarioID) (models.MovimientoCuenta, error)
//	FinanzasMetodoPago(ctx, id) (MetodoPagoRespuesta, error)            // GetMetodoPagoAsync, con etiqueta y usos
//
// Constantes: CuentaNaturaleza*, CuentaIngreso/CuentaEgreso, CuentaOrigen* (DocumentoOrigenMovimiento),
// MetodoEfectivo/MetodoBilletera/MetodoTransferencia y CuentaNombreBoveda.

import (
	"context"
	"fmt"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/support/errores"
	"app/support/net"
	"app/tiemporeal"
)

const (
	CuentaNaturalezaCaja  = "CAJA"
	CuentaNaturalezaBanco = "BANCO"

	CuentaIngreso = "INGRESO"
	CuentaEgreso  = "EGRESO"

	CuentaNombreBoveda = "Bóveda"

	MetodoEfectivo      = "EFECTIVO"
	MetodoBilletera     = "BILLETERA_DIGITAL"
	MetodoTransferencia = "TRANSFERENCIA"
)

// Lo que originó un movimiento del libro (DocumentoOrigenMovimiento).
const (
	CuentaOrigenCierreCaja           = "CIERRE_CAJA"
	CuentaOrigenFaltanteCaja         = "FALTANTE_CAJA"
	CuentaOrigenSobranteCaja         = "SOBRANTE_CAJA"
	CuentaOrigenRecuperoFaltante     = "RECUPERO_FALTANTE"
	CuentaOrigenAdelantoEmpleado     = "ADELANTO_EMPLEADO"
	CuentaOrigenRecuperoAdelanto     = "RECUPERO_ADELANTO"
	CuentaOrigenFinanciamiento       = "FINANCIAMIENTO"
	CuentaOrigenPagoFinanciamiento   = "PAGO_FINANCIAMIENTO"
	CuentaOrigenMovimientoOperativo  = "MOVIMIENTO_OPERATIVO"
	CuentaOrigenTransferenciaInterna = "TRANSFERENCIA_INTERNA"
	CuentaOrigenReversion            = "REVERSION"
	CuentaOrigenPagoVenta            = "PAGO_VENTA"
	CuentaOrigenPagoCompra           = "PAGO_COMPRA"
	CuentaOrigenSaldoInicial         = "SALDO_INICIAL"
	CuentaOrigenCobroProveedor       = "COBRO_PROVEEDOR"
	CuentaOrigenCobroDeudaAnterior   = "COBRO_DEUDA_ANTERIOR"
	CuentaOrigenPagoDeudaAnterior    = "PAGO_DEUDA_ANTERIOR"
)

// CuentaAsiento es un movimiento a postear (los parámetros de PostearAsync). Fecha nil es ahora.
type CuentaAsiento struct {
	CuentaID        int64
	Tipo            string
	Monto           net.Decimal
	DocumentoOrigen string
	OrigenID        *int64
	UsuarioID       *int64
	Fecha           *net.Fecha
	Observacion     *string
}

func CuentaObtener(ctx context.Context, id int64) (models.CuentaFinanciera, error) {
	cuentas, err := db.Select[models.CuentaFinanciera](ctx, "select * from CuentasFinancieras where Id = ?", id)
	if err != nil {
		return models.CuentaFinanciera{}, err
	}
	if len(cuentas) == 0 {
		return models.CuentaFinanciera{}, errores.NoEncontrado("No existe la cuenta financiera %d", id)
	}
	return cuentas[0], nil
}

// CuentaCajaDeUsuario es la caja activa de la que responde el usuario; nil si no tiene.
func CuentaCajaDeUsuario(ctx context.Context, usuarioID int64) (*models.CuentaFinanciera, error) {
	cajas, err := db.Select[models.CuentaFinanciera](ctx, `select * from CuentasFinancieras
		where Naturaleza = ? and UsuarioResponsableId = ? and Activo = 1 limit 1`, CuentaNaturalezaCaja, usuarioID)
	if err != nil || len(cajas) == 0 {
		return nil, err
	}
	return &cajas[0], nil
}

func CuentaExigirCajaUsuario(ctx context.Context, usuarioID int64) (models.CuentaFinanciera, error) {
	caja, err := CuentaCajaDeUsuario(ctx, usuarioID)
	if err != nil {
		return models.CuentaFinanciera{}, err
	}
	if caja == nil {
		return models.CuentaFinanciera{}, errores.Invalido(
			"Este usuario no tiene una caja asignada. Pídele a un administrador que se la cree en Finanzas > Cajas.")
	}
	return *caja, nil
}

// CuentaExigirBoveda es la caja de la empresa (sin responsable): la que se llama "Bóveda" y, si no, la primera.
func CuentaExigirBoveda(ctx context.Context) (models.CuentaFinanciera, error) {
	cajas, err := db.Select[models.CuentaFinanciera](ctx, `select * from CuentasFinancieras
		where Naturaleza = ? and UsuarioResponsableId is null and Activo = 1
		order by case when Nombre = ? then 0 else 1 end, Id limit 1`, CuentaNaturalezaCaja, CuentaNombreBoveda)
	if err != nil {
		return models.CuentaFinanciera{}, err
	}
	if len(cajas) == 0 {
		return models.CuentaFinanciera{}, errores.Invalido("No hay Bóveda: créala en Finanzas → Cajas")
	}
	return cajas[0], nil
}

// CuentaExigirSaldo: una caja no tiene efectivo de más y un banco no presta lo que no hay.
func CuentaExigirSaldo(ctx context.Context, cuentaID int64, monto net.Decimal) error {
	type fila struct {
		Nombre      string      `db:"Nombre"`
		SaldoActual net.Decimal `db:"SaldoActual"`
	}
	filas, err := db.Select[fila](ctx, "select Nombre, SaldoActual from CuentasFinancieras where Id = ?", cuentaID)
	if err != nil {
		return err
	}
	if len(filas) == 0 {
		return errores.NoEncontrado("No existe la cuenta %d", cuentaID)
	}
	monto = monto.Redondear(2)
	if filas[0].SaldoActual.Cmp(monto.Decimal) < 0 {
		return errores.Invalido("%s tiene S/ %s: no alcanza para pagar S/ %s",
			filas[0].Nombre, CuentaSoles(filas[0].SaldoActual), CuentaSoles(monto))
	}
	return nil
}

// CuentaPostear registra el movimiento y mueve el saldo de la cuenta: un ingreso suma, un egreso resta.
func CuentaPostear(ctx context.Context, a CuentaAsiento) (models.MovimientoCuenta, error) {
	if a.Monto.Signo() <= 0 {
		return models.MovimientoCuenta{}, errores.Invalido("El monto a postear tiene que ser mayor a cero")
	}
	var movimiento models.MovimientoCuenta
	err := db.Transaction(ctx, func(ctx context.Context) error {
		// Bloqueada mientras dura la transacción: dos pagos a la vez no leen el mismo saldo.
		cuentas, err := db.Select[models.CuentaFinanciera](ctx,
			"select * from CuentasFinancieras where Id = ? for update", a.CuentaID)
		if err != nil {
			return err
		}
		if len(cuentas) == 0 {
			return errores.NoEncontrado("No existe la cuenta financiera %d", a.CuentaID)
		}
		cuenta := cuentas[0]
		if a.Tipo == CuentaIngreso {
			cuenta.SaldoActual = cuenta.SaldoActual.Mas(a.Monto)
		} else {
			cuenta.SaldoActual = cuenta.SaldoActual.Menos(a.Monto)
		}
		if err := model.Save(ctx, &cuenta); err != nil {
			return err
		}

		fecha := net.Ahora()
		if a.Fecha != nil {
			fecha = *a.Fecha
		}
		movimiento = models.MovimientoCuenta{CuentaFinancieraId: cuenta.ID, Tipo: a.Tipo, Monto: a.Monto,
			SaldoResultante: cuenta.SaldoActual, Fecha: fecha, DocumentoOrigen: a.DocumentoOrigen,
			OrigenId: a.OrigenID, UsuarioId: a.UsuarioID, Observacion: a.Observacion}
		if err := model.Create(ctx, &movimiento); err != nil {
			return err
		}

		aviso := struct {
			ID          int64       `json:"id"`
			SaldoActual net.Decimal `json:"saldoActual"`
		}{cuenta.ID, cuenta.SaldoActual}
		return db.AfterCommit(ctx, func(context.Context) error {
			tiemporeal.Avisar("cuentasfinancieras", "movimiento", aviso)
			return nil
		})
	})
	return movimiento, err
}

// CuentaReversar devuelve un movimiento con su espejo (un egreso vuelve como ingreso) que lo apunta.
func CuentaReversar(ctx context.Context, movimientoID int64, usuarioID *int64) (models.MovimientoCuenta, error) {
	var reversa models.MovimientoCuenta
	err := db.Transaction(ctx, func(ctx context.Context) error {
		originales, err := db.Select[models.MovimientoCuenta](ctx, "select * from MovimientosCuenta where Id = ?", movimientoID)
		if err != nil {
			return err
		}
		if len(originales) == 0 {
			return errores.NoEncontrado("No existe el movimiento %d", movimientoID)
		}
		original := originales[0]
		espejo := CuentaIngreso
		if original.Tipo == CuentaIngreso {
			espejo = CuentaEgreso
		}
		observacion := fmt.Sprintf("Reversa el movimiento #%d", original.ID)
		origen := original.ID
		reversa, err = CuentaPostear(ctx, CuentaAsiento{CuentaID: original.CuentaFinancieraId, Tipo: espejo,
			Monto: original.Monto, DocumentoOrigen: CuentaOrigenReversion, OrigenID: &origen, UsuarioID: usuarioID,
			Observacion: &observacion})
		if err != nil {
			return err
		}
		// Como en .NET: primero se postea y después se enlaza al original (queda auditado en dos pasos).
		reversa.MovimientoOrigenId = &origen
		return model.Save(ctx, &reversa)
	})
	return reversa, err
}

// CuentaSoles escribe un monto con dos decimales y punto, como el "0.00" invariante de .NET.
func CuentaSoles(monto net.Decimal) string { return monto.Redondear(2).Round(2).String() }

// MetodoPagoRespuesta es MetodoPagoResponse.
type MetodoPagoRespuesta struct {
	ID                 int64   `json:"id"`
	Nombre             string  `json:"nombre"`
	Etiqueta           string  `json:"etiqueta"`
	Tipo               string  `json:"tipo"`
	Numero             *string `json:"numero"`
	CuentaFinancieraID *int64  `json:"cuentaFinancieraId"`
	CuentaFinanciera   *string `json:"cuentaFinanciera"`
	Activo             bool    `json:"activo"`
	Usos               int     `json:"usos"`
}

// FinanzasMetodoPago es el método con la etiqueta de a dónde va la plata y cuántos pagos de compra lo usan.
func FinanzasMetodoPago(ctx context.Context, id int64) (MetodoPagoRespuesta, error) {
	type fila struct {
		models.MetodoPago
		Cuenta       *string `db:"CuentaNombre"`
		NumeroCuenta *string `db:"CuentaNumero"`
		Titular      *string `db:"CuentaTitular"`
		Banco        *string `db:"BancoNombre"`
	}
	filas, err := db.Select[fila](ctx, `select m.*, c.Nombre as CuentaNombre, c.NumeroCuenta as CuentaNumero,
			c.Titular as CuentaTitular, b.Nombre as BancoNombre
		from MetodosPago m
		left join CuentasFinancieras c on c.Id = m.CuentaFinancieraId
		left join Bancos b on b.Id = c.BancoId
		where m.Id = ?`, id)
	if err != nil {
		return MetodoPagoRespuesta{}, err
	}
	if len(filas) == 0 {
		return MetodoPagoRespuesta{}, errores.NoEncontrado("No existe el método de pago %d", id)
	}
	m := filas[0]
	usos, err := db.SelectOne[int](ctx, "select count(*) from CompraPago where MetodoPagoId = ?", id)
	if err != nil {
		return MetodoPagoRespuesta{}, err
	}

	var partes []*string
	switch {
	case m.Tipo == MetodoBilletera:
		partes = []*string{&m.Nombre, m.Titular, m.Numero}
	case m.Tipo == MetodoTransferencia && m.CuentaFinancieraId != nil && m.Cuenta != nil:
		partes = []*string{m.Banco, m.Cuenta, m.NumeroCuenta, m.Titular}
	default:
		partes = []*string{&m.Nombre}
	}
	// Sin vacíos ni repetidos: una cuenta que se llama igual que su banco no se dice dos veces.
	var limpias []string
	for _, p := range partes {
		if p == nil || strings.TrimSpace(*p) == "" {
			continue
		}
		texto := strings.TrimSpace(*p)
		repetida := false
		for _, ya := range limpias {
			if strings.EqualFold(ya, texto) {
				repetida = true
				break
			}
		}
		if !repetida {
			limpias = append(limpias, texto)
		}
	}
	etiqueta := m.Nombre
	if len(limpias) > 0 {
		etiqueta = strings.Join(limpias, " · ")
	}

	return MetodoPagoRespuesta{ID: m.ID, Nombre: m.Nombre, Etiqueta: etiqueta, Tipo: m.Tipo, Numero: m.Numero,
		CuentaFinancieraID: m.CuentaFinancieraId, CuentaFinanciera: m.Cuenta, Activo: m.Activo, Usos: usos}, nil
}
