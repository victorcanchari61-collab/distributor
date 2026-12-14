package servicios

// Cierres de caja (CierreCajaService en .NET): quien cobró en la calle cuenta lo que tiene, lo entrega a la
// Bóveda y la caja queda en cero; un faltante se le descuenta en planilla y un sobrante entra a su caja.
// Los cobros digitales, que no pasan por la caja, se cuadran aparte en cierres_caja_digitales.go.

import (
	"context"
	"slices"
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

// EstadoDescuentoFaltante de .NET.
const (
	DescuentoPendiente  = "PENDIENTE"
	DescuentoDescontado = "DESCONTADO"
	DescuentoAnulado    = "ANULADO"
)

// Los billetes y monedas que circulan en Perú (Denominacion en .NET). De S/ 10 para arriba es billete.
var (
	denominacionesBillete = []string{"200", "100", "50", "20", "10"}
	denominacionesMoneda  = []string{"5", "2", "1", "0.5", "0.2", "0.1"}
)

func esBillete(valor net.Decimal) bool { return valor.Cmp(net.DeEntero(10).Decimal) >= 0 }

func denominacionExiste(valor net.Decimal) bool {
	for _, v := range slices.Concat(denominacionesBillete, denominacionesMoneda) {
		if net.D(v).Cmp(valor.Decimal) == 0 {
			return true
		}
	}
	return false
}

// ------------------------------------------------------------------ Datos y respuestas

type CerrarCajaDatos struct {
	Billetes        net.Decimal         `json:"billetes"`
	Monedas         net.Decimal         `json:"monedas"`
	CuentaDestinoID int64               `json:"cuentaDestinoId"`
	Observacion     *string             `json:"observacion"`
	Denominaciones  []DenominacionDatos `json:"denominaciones"`
}

type DenominacionDatos struct {
	Valor    net.Decimal `json:"valor"`
	Cantidad int64       `json:"cantidad"`
}

type CuentaDestino struct {
	ID         int64  `json:"id" db:"Id"`
	Nombre     string `json:"nombre" db:"Nombre"`
	Naturaleza string `json:"naturaleza" db:"Naturaleza"`
	EsBoveda   bool   `json:"esBoveda" db:"EsBoveda"`
}

type DescuentoFaltanteRespuesta struct {
	ID            int64       `json:"id"`
	Monto         net.Decimal `json:"monto"`
	MontoAplicado net.Decimal `json:"montoAplicado"`
	Saldo         net.Decimal `json:"saldo"`
	Estado        string      `json:"estado"`
}

type CierreCajaRespuesta struct {
	ID                  int64                       `json:"id"`
	Fecha               net.Fecha                   `json:"fecha"`
	UsuarioID           int64                       `json:"usuarioId"`
	Usuario             string                      `json:"usuario"`
	Caja                string                      `json:"caja"`
	SaldoSistema        net.Decimal                 `json:"saldoSistema"`
	Billetes            net.Decimal                 `json:"billetes"`
	Monedas             net.Decimal                 `json:"monedas"`
	Contado             net.Decimal                 `json:"contado"`
	Diferencia          net.Decimal                 `json:"diferencia"`
	CuentaDestinoID     int64                       `json:"cuentaDestinoId"`
	CuentaDestino       string                      `json:"cuentaDestino"`
	Observacion         *string                     `json:"observacion"`
	Anulado             bool                        `json:"anulado"`
	Descuento           *DescuentoFaltanteRespuesta `json:"descuento"`
	SinEmpleado         bool                        `json:"sinEmpleado"`
	Digital             net.Decimal                 `json:"digital"`
	DigitalPorVerificar int                         `json:"digitalPorVerificar"`
	DigitalRechazados   int                         `json:"digitalRechazados"`
}

type CierreDetalle struct {
	Cierre         CierreCajaRespuesta     `json:"cierre"`
	Desde          *net.Fecha              `json:"desde"`
	SaldoAnterior  net.Decimal             `json:"saldoAnterior"`
	Denominaciones []DenominacionRespuesta `json:"denominaciones"`
	Efectivo       []MovimientoCierre      `json:"efectivo"`
	Digitales      []CobroDigital          `json:"digitales"`
}

type DenominacionRespuesta struct {
	Valor     net.Decimal `json:"valor"`
	Cantidad  int64       `json:"cantidad"`
	Total     net.Decimal `json:"total"`
	EsBillete bool        `json:"esBillete"`
}

type MovimientoCierre struct {
	ID              int64       `json:"id"`
	Fecha           net.Fecha   `json:"fecha"`
	Tipo            string      `json:"tipo"`
	Monto           net.Decimal `json:"monto"`
	DocumentoOrigen string      `json:"documentoOrigen"`
	Detalle         *string     `json:"detalle"`
	Anulado         bool        `json:"anulado"`
	EsReversa       bool        `json:"esReversa"`
}

// cierreFila es un cierre con los nombres de su gente y sus cuentas.
type cierreFila struct {
	models.CierreCaja
	Usuario       *string `db:"UsuarioNombre"`
	Caja          *string `db:"CajaNombre"`
	CuentaDestino *string `db:"DestinoNombre"`
}

const cierreSelect = `select c.*, u.Nombre as UsuarioNombre, cf.Nombre as CajaNombre, d.Nombre as DestinoNombre
	from CierresCaja c
	left join Usuarios u on u.Id = c.UsuarioId
	left join CuentasFinancieras cf on cf.Id = c.CuentaFinancieraId
	left join CuentasFinancieras d on d.Id = c.CuentaDestinoId`

// ------------------------------------------------------------------ Cerrar

// CierreDestinos son las cuentas a las que se puede entregar lo contado, la Bóveda primero.
func CierreDestinos(ctx context.Context, usuarioID int64) ([]CuentaDestino, error) {
	caja, err := CuentaExigirCajaUsuario(ctx, usuarioID)
	if err != nil {
		return nil, err
	}
	lista, err := db.Select[CuentaDestino](ctx, `select Id, Nombre, Naturaleza,
			(Naturaleza = ? and UsuarioResponsableId is null) as EsBoveda
		from CuentasFinancieras where Activo = 1 and Id <> ?
		order by case when Naturaleza = ? and UsuarioResponsableId is null then 0 else 1 end, Naturaleza, Nombre`,
		CuentaNaturalezaCaja, caja.ID, CuentaNaturalezaCaja)
	if lista == nil {
		lista = []CuentaDestino{}
	}
	return lista, err
}

// CerrarCaja cuenta lo que tiene la caja del usuario y lo entrega a la Bóveda. La cuenta que mande un APK
// viejo se ignora: antes la plata terminaba repartida en cajas de otras personas.
func CerrarCaja(ctx context.Context, usuarioID int64, d CerrarCajaDatos) (CierreCajaRespuesta, error) {
	if err := d.validar(); err != nil {
		return CierreCajaRespuesta{}, err
	}
	caja, err := CuentaExigirCajaUsuario(ctx, usuarioID)
	if err != nil {
		return CierreCajaRespuesta{}, err
	}
	destino, err := CuentaExigirBoveda(ctx)
	if err != nil {
		return CierreCajaRespuesta{}, err
	}

	// Con el desglose, los totales salen de él: así no pueden contradecirse.
	var contadas []models.CierreCajaDenominacion
	for _, den := range d.Denominaciones {
		if den.Cantidad <= 0 {
			continue
		}
		i := slices.IndexFunc(contadas, func(c models.CierreCajaDenominacion) bool { return c.Valor.Cmp(den.Valor.Decimal) == 0 })
		if i < 0 {
			contadas = append(contadas, models.CierreCajaDenominacion{Valor: den.Valor, Cantidad: den.Cantidad})
		} else {
			contadas[i].Cantidad += den.Cantidad
		}
	}
	slices.SortStableFunc(contadas, func(a, b models.CierreCajaDenominacion) int { return b.Valor.Cmp(a.Valor.Decimal) })
	billetes, monedas := d.Billetes, d.Monedas
	if len(d.Denominaciones) > 0 {
		billetes, monedas = net.DeEntero(0), net.DeEntero(0)
		for _, c := range contadas {
			total := c.Valor.Por(net.DeEntero(c.Cantidad))
			if esBillete(c.Valor) {
				billetes = billetes.Mas(total)
			} else {
				monedas = monedas.Mas(total)
			}
		}
	}

	usuario := usuarioID
	cierre := models.CierreCaja{CuentaFinancieraId: caja.ID, UsuarioId: usuarioID, Fecha: net.Ahora(),
		// Antes de mover nada: es lo que la caja decía tener, contra lo que se compara lo contado.
		SaldoSistema: caja.SaldoActual, Billetes: billetes.Redondear(2), Monedas: monedas.Redondear(2),
		CuentaDestinoId: destino.ID, Observacion: limpiar(d.Observacion)}

	var r CierreCajaRespuesta
	err = db.Transaction(ctx, func(ctx context.Context) error {
		if err := model.Create(ctx, &cierre); err != nil {
			return err
		}
		for i := range contadas {
			contadas[i].CierreCajaId = cierre.ID
			if err := model.Create(ctx, &contadas[i]); err != nil {
				return err
			}
		}
		origen, fecha := cierre.ID, cierre.Fecha
		contado := cierre.Billetes.Mas(cierre.Monedas)
		if contado.Signo() > 0 {
			observacion := "Cierre de " + caja.Nombre
			salida, err := CuentaPostear(ctx, CuentaAsiento{CuentaID: caja.ID, Tipo: CuentaEgreso, Monto: contado,
				DocumentoOrigen: CuentaOrigenCierreCaja, OrigenID: &origen, UsuarioID: &usuario, Fecha: &fecha, Observacion: &observacion})
			if err != nil {
				return err
			}
			entrada, err := CuentaPostear(ctx, CuentaAsiento{CuentaID: destino.ID, Tipo: CuentaIngreso, Monto: contado,
				DocumentoOrigen: CuentaOrigenCierreCaja, OrigenID: &origen, UsuarioID: &usuario, Fecha: &fecha, Observacion: &observacion})
			if err != nil {
				return err
			}
			cierre.MovimientoSalidaId, cierre.MovimientoEntradaId = &salida.ID, &entrada.ID
		}

		// La caja queda en cero: si la diferencia se quedara en ella, el siguiente cierre la volvería a cobrar
		// como faltante.
		diferencia := contado.Menos(cierre.SaldoSistema)
		switch diferencia.Signo() {
		case -1:
			faltante := net.DeEntero(0).Menos(diferencia)
			observacion := "Faltante del cierre: se descuenta en planilla"
			ajuste, err := CuentaPostear(ctx, CuentaAsiento{CuentaID: caja.ID, Tipo: CuentaEgreso, Monto: faltante,
				DocumentoOrigen: CuentaOrigenFaltanteCaja, OrigenID: &origen, UsuarioID: &usuario, Fecha: &fecha, Observacion: &observacion})
			if err != nil {
				return err
			}
			cierre.MovimientoAjusteId = &ajuste.ID
			descuento := models.DescuentoFaltante{CierreCajaId: &origen, UsuarioId: usuarioID, Monto: faltante,
				MontoAplicado: net.DeEntero(0), Estado: DescuentoPendiente}
			if err := model.Create(ctx, &descuento); err != nil {
				return err
			}
		case 1:
			observacion := "Sobrante del cierre"
			ajuste, err := CuentaPostear(ctx, CuentaAsiento{CuentaID: caja.ID, Tipo: CuentaIngreso, Monto: diferencia,
				DocumentoOrigen: CuentaOrigenSobranteCaja, OrigenID: &origen, UsuarioID: &usuario, Fecha: &fecha, Observacion: &observacion})
			if err != nil {
				return err
			}
			cierre.MovimientoAjusteId = &ajuste.ID
		}
		if err := model.Save(ctx, &cierre); err != nil {
			return err
		}
		if r, err = cierreRespuesta(ctx, cierre.ID); err != nil {
			return err
		}
		return db.AfterCommit(ctx, func(context.Context) error {
			tiemporeal.Avisar("cuentasfinancieras", "cierre", struct {
				CajaID    int64 `json:"cajaId"`
				DestinoID int64 `json:"destinoId"`
			}{caja.ID, destino.ID})
			tiemporeal.Avisar("cierrescaja", "creado", struct {
				ID int64 `json:"id"`
			}{cierre.ID})
			return nil
		})
	})
	return r, err
}

func (d CerrarCajaDatos) validar() error {
	problemas := []string{
		errores.Si(d.Billetes.Signo() < 0, "Los billetes no pueden ser negativos"),
		errores.Si(d.Monedas.Signo() < 0, "Las monedas no pueden ser negativas"),
		catalogoMaximoNulo("Observacion", d.Observacion, 250),
	}
	for _, den := range d.Denominaciones {
		problemas = append(problemas,
			errores.Si(!denominacionExiste(den.Valor), "No hay billete ni moneda de S/ "+den.Valor.Round(2).String()),
			errores.Si(den.Cantidad < 0, "La cantidad no puede ser negativa"))
	}
	return errores.Validar(problemas...)
}

// ------------------------------------------------------------------ Consultar

// CierresCaja son los del rango de días de Perú, del más nuevo al más viejo. soloDe acota a los de esa
// persona (su alcance en Accesos).
func CierresCaja(ctx context.Context, desde, hasta time.Time, soloDe *int64) ([]CierreCajaRespuesta, error) {
	inicio := zona.AUtc(time.Date(desde.Year(), desde.Month(), desde.Day(), 0, 0, 0, 0, time.UTC))
	fin := zona.AUtc(time.Date(hasta.Year(), hasta.Month(), hasta.Day(), 0, 0, 0, 0, time.UTC).AddDate(0, 0, 1))
	sql, args := cierreSelect+" where c.Fecha >= ? and c.Fecha < ?", []any{inicio, fin}
	if soloDe != nil {
		sql += " and c.UsuarioId = ?"
		args = append(args, *soloDe)
	}
	filas, err := db.Select[cierreFila](ctx, sql+" order by c.Fecha desc, c.Id desc", args...)
	if err != nil {
		return nil, err
	}
	return cierresMapear(ctx, filas)
}

// CierreDetalleDe es todo lo del cierre para revisar si cuadra: efectivo, digital y billetes. Uno ajeno, para
// quien solo ve los suyos, responde "no existe": decir que existe ya es contar algo.
func CierreDetalleDe(ctx context.Context, id int64, soloDe *int64) (CierreDetalle, error) {
	fila, err := cierreFilaDe(ctx, id, soloDe)
	if err != nil {
		return CierreDetalle{}, err
	}
	inicios, err := cierresInicios(ctx, []cierreFila{fila})
	if err != nil {
		return CierreDetalle{}, err
	}
	desde := inicios[fila.ID]
	digitales, err := cobrosDigitalesFilas(ctx, cobroVigentes+` and p.UsuarioId = ? and p.Fecha <= ?`+
		cierreDesdeFiltro(desde), cierreArgs([]any{fila.UsuarioId, fila.Fecha}, desde)...)
	if err != nil {
		return CierreDetalle{}, err
	}
	efectivo, err := cierreEfectivo(ctx, fila.CierreCaja, desde)
	if err != nil {
		return CierreDetalle{}, err
	}
	mapeados, err := cierresMapear(ctx, []cierreFila{fila})
	if err != nil {
		return CierreDetalle{}, err
	}

	// Lo que ya había en la caja al empezar: lo que explica que el saldo del cierre no sea solo la suma de
	// este periodo.
	neto := net.DeEntero(0)
	for _, m := range efectivo {
		if m.Tipo == CuentaIngreso {
			neto = neto.Mas(m.Monto)
		} else {
			neto = neto.Menos(m.Monto)
		}
	}
	denominaciones, err := db.Select[models.CierreCajaDenominacion](ctx,
		"select * from CierreCajaDenominaciones where CierreCajaId = ? order by Valor desc, Id", id)
	if err != nil {
		return CierreDetalle{}, err
	}
	lista := make([]DenominacionRespuesta, len(denominaciones))
	for i, den := range denominaciones {
		lista[i] = DenominacionRespuesta{Valor: den.Valor, Cantidad: den.Cantidad,
			Total: den.Valor.Por(net.DeEntero(den.Cantidad)), EsBillete: esBillete(den.Valor)}
	}
	return CierreDetalle{Cierre: mapeados[0], Desde: desde, SaldoAnterior: fila.SaldoSistema.Menos(neto).Redondear(2),
		Denominaciones: lista, Efectivo: efectivo, Digitales: digitales}, nil
}

// AnularCierre devuelve la plata a la caja (reversa la entrega y el ajuste) y anula el faltante, si todavía
// no se descontó en una planilla pagada.
func AnularCierre(ctx context.Context, id int64, usuarioID *int64, soloDe *int64) (CierreCajaRespuesta, error) {
	var r CierreCajaRespuesta
	err := db.Transaction(ctx, func(ctx context.Context) error {
		sql, args := "select * from CierresCaja where Id = ?", []any{id}
		if soloDe != nil {
			sql += " and UsuarioId = ?"
			args = append(args, *soloDe)
		}
		lista, err := db.Select[models.CierreCaja](ctx, sql+" for update", args...)
		if err != nil {
			return err
		}
		if len(lista) == 0 {
			return errores.NoEncontrado("No existe el cierre %d", id)
		}
		cierre := lista[0]
		if cierre.Anulado {
			return errores.Invalido("Ese cierre ya está anulado")
		}
		descuentos, err := db.Select[models.DescuentoFaltante](ctx, "select * from DescuentosFaltante where CierreCajaId = ? limit 1", id)
		if err != nil {
			return err
		}
		if len(descuentos) > 0 && descuentos[0].MontoAplicado.Signo() > 0 {
			return errores.Invalido("Su faltante ya se descontó en una planilla pagada: anula primero esa planilla")
		}

		if cierre.MovimientoSalidaId != nil && cierre.MovimientoEntradaId != nil {
			if _, err := CuentaReversar(ctx, *cierre.MovimientoSalidaId, usuarioID); err != nil {
				return err
			}
			if _, err := CuentaReversar(ctx, *cierre.MovimientoEntradaId, usuarioID); err != nil {
				return err
			}
		}
		if cierre.MovimientoAjusteId != nil {
			if _, err := CuentaReversar(ctx, *cierre.MovimientoAjusteId, usuarioID); err != nil {
				return err
			}
		}
		if len(descuentos) > 0 {
			descuentos[0].Estado = DescuentoAnulado
			if err := model.Save(ctx, &descuentos[0]); err != nil {
				return err
			}
		}
		cierre.Anulado = true
		if err := model.Save(ctx, &cierre); err != nil {
			return err
		}
		if r, err = cierreRespuesta(ctx, id); err != nil {
			return err
		}
		return db.AfterCommit(ctx, func(context.Context) error {
			aviso := struct {
				ID int64 `json:"id"`
			}{id}
			tiemporeal.Avisar("cuentasfinancieras", "cierreAnulado", aviso)
			tiemporeal.Avisar("cierrescaja", "anulado", aviso)
			return nil
		})
	})
	return r, err
}

// ------------------------------------------------------------------ Auxiliares

func cierreFilaDe(ctx context.Context, id int64, soloDe *int64) (cierreFila, error) {
	sql, args := cierreSelect+" where c.Id = ?", []any{id}
	if soloDe != nil {
		sql += " and c.UsuarioId = ?"
		args = append(args, *soloDe)
	}
	filas, err := db.Select[cierreFila](ctx, sql, args...)
	if err != nil {
		return cierreFila{}, err
	}
	if len(filas) == 0 {
		return cierreFila{}, errores.NoEncontrado("No existe el cierre %d", id)
	}
	return filas[0], nil
}

func cierreRespuesta(ctx context.Context, id int64) (CierreCajaRespuesta, error) {
	fila, err := cierreFilaDe(ctx, id, nil)
	if err != nil {
		return CierreCajaRespuesta{}, err
	}
	lista, err := cierresMapear(ctx, []cierreFila{fila})
	if err != nil {
		return CierreCajaRespuesta{}, err
	}
	return lista[0], nil
}

// cierresInicios es desde cuándo cuenta cada cierre: la fecha del cierre vigente anterior de su caja, o nil si
// es el primero. Uno anulado no corta: lo suyo volvió a la caja y entra en el siguiente.
func cierresInicios(ctx context.Context, cierres []cierreFila) (map[int64]*net.Fecha, error) {
	inicios := map[int64]*net.Fecha{}
	if len(cierres) == 0 {
		return inicios, nil
	}
	var cajas []int64
	hasta := cierres[0].Fecha
	for _, c := range cierres {
		if !slices.Contains(cajas, c.CuentaFinancieraId) {
			cajas = append(cajas, c.CuentaFinancieraId)
		}
		if c.Fecha.After(hasta.Time) {
			hasta = c.Fecha
		}
	}
	type frontera struct {
		ID     int64     `db:"Id"`
		CajaID int64     `db:"CuentaFinancieraId"`
		Fecha  net.Fecha `db:"Fecha"`
	}
	fronteras, err := db.Select[frontera](ctx, `select Id, CuentaFinancieraId, Fecha from CierresCaja
		where CuentaFinancieraId in (?) and Anulado = 0 and Fecha <= ?`, db.In(cajas), hasta)
	if err != nil {
		return nil, err
	}
	for _, c := range cierres {
		var previo *net.Fecha
		for _, f := range fronteras {
			if f.CajaID == c.CuentaFinancieraId && f.ID != c.ID && f.Fecha.Before(c.Fecha.Time) &&
				(previo == nil || f.Fecha.After(previo.Time)) {
				fecha := f.Fecha
				previo = &fecha
			}
		}
		inicios[c.ID] = previo
	}
	return inicios, nil
}

// cierresMapear arma las respuestas con lo que falta para revisarlas de un vistazo: si su trabajador tiene
// empleado y cuánto cobró digital en su periodo.
func cierresMapear(ctx context.Context, cierres []cierreFila) ([]CierreCajaRespuesta, error) {
	lista := []CierreCajaRespuesta{}
	if len(cierres) == 0 {
		return lista, nil
	}
	inicios, err := cierresInicios(ctx, cierres)
	if err != nil {
		return nil, err
	}
	var usuarios, ids []int64
	hasta := cierres[0].Fecha
	var desde *net.Fecha
	sinInicio := false
	for _, c := range cierres {
		ids = append(ids, c.ID)
		if !slices.Contains(usuarios, c.UsuarioId) {
			usuarios = append(usuarios, c.UsuarioId)
		}
		if c.Fecha.After(hasta.Time) {
			hasta = c.Fecha
		}
		if inicio := inicios[c.ID]; inicio == nil {
			sinInicio = true
		} else if desde == nil || inicio.Before(desde.Time) {
			desde = inicio
		}
	}
	if sinInicio {
		desde = nil
	}
	conEmpleado, err := usuariosConEmpleado(ctx, usuarios)
	if err != nil {
		return nil, err
	}
	descuentos, err := db.Select[models.DescuentoFaltante](ctx,
		"select * from DescuentosFaltante where CierreCajaId in (?) order by Id", db.In(ids))
	if err != nil {
		return nil, err
	}

	// Una sola consulta para todos: los cobros digitales de esas personas entre el periodo más viejo y el
	// cierre más nuevo, repartidos después.
	type digital struct {
		UsuarioID int64       `db:"UsuarioId"`
		Fecha     net.Fecha   `db:"Fecha"`
		Monto     net.Decimal `db:"Monto"`
		Estado    string      `db:"EstadoVerificacion"`
	}
	digitales, err := db.Select[digital](ctx, `select p.UsuarioId, p.Fecha, p.Monto, p.EstadoVerificacion
		from PagoVenta p join NotasVenta n on n.Id = p.NotaVentaId
		where p.EstadoVerificacion is not null and p.Anulado = 0 and n.Estado <> ? and p.UsuarioId in (?)
		and p.Fecha <= ?`+cierreDesdeFiltro(desde), cierreArgs([]any{models.NotaVentaAnulada, db.In(usuarios), hasta}, desde)...)
	if err != nil {
		return nil, err
	}

	for _, c := range cierres {
		inicio := inicios[c.ID]
		r := cierreMapa(c, slices.Contains(conEmpleado, c.UsuarioId), descuentos)
		r.Digital = net.DeEntero(0)
		for _, d := range digitales {
			if d.UsuarioID != c.UsuarioId || d.Fecha.After(c.Fecha.Time) || (inicio != nil && !d.Fecha.After(inicio.Time)) {
				continue
			}
			if d.Estado != CobroVerificacionRechazado {
				r.Digital = r.Digital.Mas(d.Monto)
			}
			switch d.Estado {
			case CobroVerificacionPendiente:
				r.DigitalPorVerificar++
			case CobroVerificacionRechazado:
				r.DigitalRechazados++
			}
		}
		lista = append(lista, r)
	}
	return lista, nil
}

func cierreMapa(c cierreFila, tieneEmpleado bool, descuentos []models.DescuentoFaltante) CierreCajaRespuesta {
	texto := func(s *string) string {
		if s == nil {
			return ""
		}
		return *s
	}
	contado := c.Billetes.Mas(c.Monedas)
	r := CierreCajaRespuesta{ID: c.ID, Fecha: c.Fecha, UsuarioID: c.UsuarioId, Usuario: texto(c.Usuario), Caja: texto(c.Caja),
		SaldoSistema: c.SaldoSistema, Billetes: c.Billetes, Monedas: c.Monedas, Contado: contado,
		Diferencia: contado.Menos(c.SaldoSistema), CuentaDestinoID: c.CuentaDestinoId, CuentaDestino: texto(c.CuentaDestino),
		Observacion: c.Observacion, Anulado: c.Anulado}
	for _, d := range descuentos {
		if d.CierreCajaId != nil && *d.CierreCajaId == c.ID {
			r.Descuento = descuentoRespuesta(d)
			r.SinEmpleado = !tieneEmpleado
			break
		}
	}
	return r
}

func descuentoRespuesta(d models.DescuentoFaltante) *DescuentoFaltanteRespuesta {
	return &DescuentoFaltanteRespuesta{ID: d.ID, Monto: d.Monto, MontoAplicado: d.MontoAplicado,
		Saldo: d.Monto.Menos(d.MontoAplicado), Estado: d.Estado}
}

func usuariosConEmpleado(ctx context.Context, ids []int64) ([]int64, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	return db.Select[int64](ctx, "select Id from Usuarios where Id in (?) and EmpleadoId is not null", db.In(ids))
}

// cierreDesdeFiltro y cierreArgs agregan "después de desde" solo si hay desde (el primer cierre cuenta todo).
func cierreDesdeFiltro(desde *net.Fecha) string {
	if desde == nil {
		return ""
	}
	return " and p.Fecha > ?"
}

func cierreArgs(args []any, desde *net.Fecha) []any {
	if desde != nil {
		args = append(args, *desde)
	}
	return args
}

// cierreEfectivo es lo que pasó por la caja en el periodo, sin la entrega ni el ajuste del propio cierre: eso
// es el cierre, no lo que se cuadra.
func cierreEfectivo(ctx context.Context, cierre models.CierreCaja, desde *net.Fecha) ([]MovimientoCierre, error) {
	type fila struct {
		ID              int64       `db:"Id"`
		Fecha           net.Fecha   `db:"Fecha"`
		Tipo            string      `db:"Tipo"`
		Monto           net.Decimal `db:"Monto"`
		DocumentoOrigen string      `db:"DocumentoOrigen"`
		OrigenID        *int64      `db:"OrigenId"`
		Observacion     *string     `db:"Observacion"`
		Anulado         bool        `db:"Anulado"`
	}
	sql := `select m.Id, m.Fecha, m.Tipo, m.Monto, m.DocumentoOrigen, m.OrigenId, m.Observacion,
			exists(select 1 from MovimientosCuenta r where r.DocumentoOrigen = ? and r.MovimientoOrigenId = m.Id) as Anulado
		from MovimientosCuenta m
		where m.CuentaFinancieraId = ? and m.Fecha <= ?
		and not (coalesce(m.OrigenId, 0) = ? and m.DocumentoOrigen in (?, ?, ?))`
	args := []any{CuentaOrigenReversion, cierre.CuentaFinancieraId, cierre.Fecha, cierre.ID,
		CuentaOrigenCierreCaja, CuentaOrigenFaltanteCaja, CuentaOrigenSobranteCaja}
	if desde != nil {
		sql += " and m.Fecha > ?"
		args = append(args, *desde)
	}
	movimientos, err := db.Select[fila](ctx, sql+" order by m.Fecha, m.Id", args...)
	if err != nil {
		return nil, err
	}

	// El detalle de cada uno: la venta y su cliente, la compra y su proveedor, o la categoría del gasto.
	origenes := func(documento string) []int64 {
		ids := []int64{0}
		for _, m := range movimientos {
			if m.DocumentoOrigen == documento && m.OrigenID != nil {
				ids = append(ids, *m.OrigenID)
			}
		}
		return ids
	}
	type texto struct {
		ID    int64   `db:"Id"`
		Texto *string `db:"Texto"`
	}
	ventas, err := db.Select[texto](ctx, `select p.Id, concat(coalesce(n.Numero, ''), coalesce(concat(' · ', c.Nombre), '')) as Texto
		from PagoVenta p join NotasVenta n on n.Id = p.NotaVentaId left join Clientes c on c.Id = n.ClienteId
		where p.Id in (?)`, db.In(origenes(CuentaOrigenPagoVenta)))
	if err != nil {
		return nil, err
	}
	compras, err := db.Select[texto](ctx, `select p.Id, concat(coalesce(c.Numero, ''), coalesce(concat(' · ', pr.Nombre), '')) as Texto
		from CompraPago p join Compras c on c.Id = p.CompraId left join Proveedores pr on pr.Id = c.ProveedorId
		where p.Id in (?)`, db.In(origenes(CuentaOrigenPagoCompra)))
	if err != nil {
		return nil, err
	}
	categorias, err := db.Select[texto](ctx, `select o.Id, m.Nombre as Texto
		from MovimientosOperativos o left join MotivosGasto m on m.Id = o.MotivoGastoId
		where o.Id in (?)`, db.In(origenes(CuentaOrigenMovimientoOperativo)))
	if err != nil {
		return nil, err
	}
	buscar := func(lista []texto, id int64) *string {
		for _, t := range lista {
			if t.ID == id {
				return t.Texto
			}
		}
		return nil
	}
	detalle := func(documento string, origenID *int64, observacion *string) *string {
		var id int64
		if origenID != nil {
			id = *origenID
		}
		var t *string
		switch documento {
		case CuentaOrigenPagoVenta:
			t = buscar(ventas, id)
		case CuentaOrigenPagoCompra:
			t = buscar(compras, id)
		case CuentaOrigenMovimientoOperativo:
			t = buscar(categorias, id)
		}
		// En un cobro o un pago la observación repite el documento ("Pago de la compra CP-0003"): basta con el
		// documento y su cliente o proveedor.
		if t != nil && documento != CuentaOrigenMovimientoOperativo {
			return t
		}
		var partes []string
		for _, p := range []*string{t, observacion} {
			if p != nil && strings.TrimSpace(*p) != "" {
				partes = append(partes, *p)
			}
		}
		if len(partes) == 0 {
			return nil
		}
		unido := strings.Join(partes, " · ")
		return &unido
	}

	lista := make([]MovimientoCierre, len(movimientos))
	for i, m := range movimientos {
		lista[i] = MovimientoCierre{ID: m.ID, Fecha: m.Fecha, Tipo: m.Tipo, Monto: m.Monto, DocumentoOrigen: m.DocumentoOrigen,
			Detalle: detalle(m.DocumentoOrigen, m.OrigenID, m.Observacion), Anulado: m.Anulado,
			EsReversa: m.DocumentoOrigen == CuentaOrigenReversion}
	}
	return lista, nil
}
