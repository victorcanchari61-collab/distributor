package servicios

// Si el negocio gana: un reporte de gestión, no tributario (EstadoResultadosService en .NET).
//
// Las ventas y su costo salen de la misma base que Mis ganancias. Los demás ingresos y gastos salen del
// kardex del dinero, con la clasificación de su categoría: operativo suma a la utilidad, no operativo
// (préstamos, aportes, retiros) va aparte, solo para mirar. Del kardex NO entran los cobros de venta ni los
// pagos de compra (ya están en ventas y costo), lo interno (cierres, transferencias, saldo inicial) ni lo
// anulado y sus reversas.

import (
	"context"
	"slices"
	"time"

	"go.laravel.com/db"

	"app/support/net"
	"app/support/zona"
)

const (
	estadoOperativo   = "OPERATIVO"
	estadoNoOperativo = "NO_OPERATIVO"
)

// Las categorías del sistema que clasifican lo que se registra solo en cada módulo (CategoriaSistema).
var estadoCategoriaDeDocumento = map[string]int64{
	CuentaOrigenSobranteCaja:       17,
	CuentaOrigenRecuperoFaltante:   18,
	CuentaOrigenFinanciamiento:     19,
	CuentaOrigenFaltanteCaja:       21,
	CuentaOrigenPagoFinanciamiento: 22,
}

type EstadoResultados struct {
	Desde                     net.Fecha              `json:"desde"`
	Hasta                     net.Fecha              `json:"hasta"`
	VentasBrutas              net.Decimal            `json:"ventasBrutas"`
	Igv                       net.Decimal            `json:"igv"`
	VentasNetas               net.Decimal            `json:"ventasNetas"`
	CostoVentas               net.Decimal            `json:"costoVentas"`
	UtilidadBruta             net.Decimal            `json:"utilidadBruta"`
	MargenBruto               *net.Decimal           `json:"margenBruto"`
	OtrosIngresos             []EstadoResultadosFila `json:"otrosIngresos"`
	TotalOtrosIngresos        net.Decimal            `json:"totalOtrosIngresos"`
	GastosOperativos          []EstadoResultadosFila `json:"gastosOperativos"`
	TotalGastosOperativos     net.Decimal            `json:"totalGastosOperativos"`
	UtilidadOperativa         net.Decimal            `json:"utilidadOperativa"`
	MargenOperativo           *net.Decimal           `json:"margenOperativo"`
	IngresosNoOperativos      []EstadoResultadosFila `json:"ingresosNoOperativos"`
	TotalIngresosNoOperativos net.Decimal            `json:"totalIngresosNoOperativos"`
	EgresosNoOperativos       []EstadoResultadosFila `json:"egresosNoOperativos"`
	TotalEgresosNoOperativos  net.Decimal            `json:"totalEgresosNoOperativos"`
	Ventas                    int                    `json:"ventas"`
	LineasSinCosto            int                    `json:"lineasSinCosto"`
}

// EstadoResultadosFila es un renglón del estado: una categoría con lo que sumó.
type EstadoResultadosFila struct {
	Concepto    string      `json:"concepto"`
	Monto       net.Decimal `json:"monto"`
	Movimientos int         `json:"movimientos"`
}

// CalcularEstadoResultados: sin fechas, lo que va del mes (en hora de Perú).
func CalcularEstadoResultados(ctx context.Context, desde, hasta *time.Time) (EstadoResultados, error) {
	ultimo := zona.Hoy()
	if hasta != nil {
		ultimo = time.Date(hasta.Year(), hasta.Month(), hasta.Day(), 0, 0, 0, 0, time.UTC)
	}
	primero := time.Date(ultimo.Year(), ultimo.Month(), 1, 0, 0, 0, 0, time.UTC)
	if desde != nil {
		primero = time.Date(desde.Year(), desde.Month(), desde.Day(), 0, 0, 0, 0, time.UTC)
	}
	if err := gananciaRangoValido(primero, ultimo); err != nil {
		return EstadoResultados{}, err
	}
	inicio, fin := zona.AUtc(primero), zona.AUtc(ultimo.AddDate(0, 0, 1))

	ventas, err := GananciaTotalesDelRango(ctx, inicio, fin)
	if err != nil {
		return EstadoResultados{}, err
	}
	movimientos, err := estadoMovimientos(ctx, inicio, fin)
	if err != nil {
		return EstadoResultados{}, err
	}

	renglones := func(origen, tipo string) []EstadoResultadosFila {
		var filas []EstadoResultadosFila
		var sumas []net.Decimal
		for _, m := range movimientos {
			if m.origen != origen || m.Tipo != tipo {
				continue
			}
			clave := m.concepto
			if m.categoria != nil {
				clave = *m.categoria
			}
			i := slices.IndexFunc(filas, func(f EstadoResultadosFila) bool { return f.Concepto == clave })
			if i < 0 {
				filas = append(filas, EstadoResultadosFila{Concepto: clave})
				sumas = append(sumas, net.DeEntero(0))
				i = len(filas) - 1
			}
			sumas[i] = sumas[i].Mas(m.Monto)
			filas[i].Movimientos++
		}
		for i := range filas {
			filas[i].Monto = sumas[i].Redondear(2)
		}
		slices.SortStableFunc(filas, func(a, b EstadoResultadosFila) int { return b.Monto.Cmp(a.Monto.Decimal) })
		if filas == nil {
			filas = []EstadoResultadosFila{}
		}
		return filas
	}
	total := func(filas []EstadoResultadosFila) net.Decimal {
		suma := net.DeEntero(0)
		for _, f := range filas {
			suma = suma.Mas(f.Monto)
		}
		return suma
	}

	otrosIngresos := renglones(estadoOperativo, CuentaIngreso)
	gastos := renglones(estadoOperativo, CuentaEgreso)
	ingresosNoOp := renglones(estadoNoOperativo, CuentaIngreso)
	egresosNoOp := renglones(estadoNoOperativo, CuentaEgreso)

	ventasNetas := ventas.ValorVenta().Redondear(2)
	costo := ventas.Costo.Redondear(2)
	bruta := ventasNetas.Menos(costo)
	totalOtros, totalGastos := total(otrosIngresos), total(gastos)
	operativa := bruta.Mas(totalOtros).Menos(totalGastos)
	brutas := ventas.Importe.Redondear(2)

	return EstadoResultados{Desde: net.Fecha{Time: primero}, Hasta: net.Fecha{Time: ultimo}, VentasBrutas: brutas,
		Igv: brutas.Menos(ventasNetas), VentasNetas: ventasNetas, CostoVentas: costo, UtilidadBruta: bruta,
		MargenBruto: gananciaMargen(ventasNetas, bruta), OtrosIngresos: otrosIngresos, TotalOtrosIngresos: totalOtros,
		GastosOperativos: gastos, TotalGastosOperativos: totalGastos, UtilidadOperativa: operativa,
		MargenOperativo: gananciaMargen(ventasNetas, operativa), IngresosNoOperativos: ingresosNoOp,
		TotalIngresosNoOperativos: total(ingresosNoOp), EgresosNoOperativos: egresosNoOp,
		TotalEgresosNoOperativos: total(egresosNoOp), Ventas: ventas.Ventas, LineasSinCosto: ventas.LineasSinCosto}, nil
}

type estadoMovimiento struct {
	Tipo            string      `db:"Tipo"`
	Monto           net.Decimal `db:"Monto"`
	DocumentoOrigen string      `db:"DocumentoOrigen"`
	Acreedor        *string     `db:"Acreedor"`
	QuienCierra     *string     `db:"QuienCierra"`
	Empleado        *string     `db:"Empleado"`
	Manual          *int64      `db:"ManualId"`
	ManualTexto     *string     `db:"ManualTexto"`
	Motivo          *string     `db:"Motivo"`
	MotivoOrigen    *string     `db:"MotivoOrigen"`

	categoria *string
	concepto  string
	origen    string
}

// estadoMovimientos son los movimientos del kardex del dinero que cuentan para el estado, ya clasificados
// como los clasifica el kardex (MovimientoDineroService.Clasificar), en su mismo orden.
func estadoMovimientos(ctx context.Context, inicio, fin time.Time) ([]estadoMovimiento, error) {
	filas, err := db.Select[estadoMovimiento](ctx, `select m.Tipo, m.Monto, m.DocumentoOrigen,
		coalesce(f.Acreedor, fp.Acreedor) as Acreedor, cu.Nombre as QuienCierra,
		trim(concat(e.Nombres, ' ', e.Apellidos)) as Empleado,
		mo.Id as ManualId, mo.Descripcion as ManualTexto, mg.Nombre as Motivo, mg.Origen as MotivoOrigen
		from MovimientosCuenta m
		left join Financiamientos f on m.DocumentoOrigen = 'FINANCIAMIENTO' and f.Id = m.OrigenId
		left join PagosFinanciamiento pf on m.DocumentoOrigen = 'PAGO_FINANCIAMIENTO' and pf.Id = m.OrigenId
		left join Financiamientos fp on fp.Id = pf.FinanciamientoId
		left join CierresCaja cc on m.DocumentoOrigen in ('FALTANTE_CAJA', 'SOBRANTE_CAJA') and cc.Id = m.OrigenId
		left join Usuarios cu on cu.Id = cc.UsuarioId
		left join PlanillaDetalles pd on m.DocumentoOrigen = 'RECUPERO_FALTANTE' and pd.Id = m.OrigenId
		left join Empleados e on e.Id = pd.EmpleadoId
		left join MovimientosOperativos mo on m.DocumentoOrigen = 'MOVIMIENTO_OPERATIVO' and mo.Id = m.OrigenId
		left join MotivosGasto mg on mg.Id = mo.MotivoGastoId
		where m.Fecha >= ? and m.Fecha < ?
			and m.DocumentoOrigen not in ('REVERSION', 'PAGO_VENTA', 'PAGO_COMPRA')
			and not exists (select 1 from MovimientosCuenta rv
				where rv.DocumentoOrigen = 'REVERSION' and rv.MovimientoOrigenId = m.Id)
		order by m.Fecha desc, m.Id desc`, inicio, fin)
	if err != nil {
		return nil, err
	}
	type categoria struct {
		ID     int64  `db:"Id"`
		Nombre string `db:"Nombre"`
		Origen string `db:"Origen"`
	}
	sistema, err := db.Select[categoria](ctx, "select Id, Nombre, Origen from MotivosGasto where EsSistema = 1")
	if err != nil {
		return nil, err
	}

	var cuentan []estadoMovimiento
	for _, m := range filas {
		delSistema := func(concepto string) {
			m.concepto, m.origen = concepto, estadoOperativo
			id, ok := estadoCategoriaDeDocumento[m.DocumentoOrigen]
			if i := slices.IndexFunc(sistema, func(c categoria) bool { return c.ID == id }); ok && i >= 0 {
				m.categoria, m.origen = &sistema[i].Nombre, sistema[i].Origen
			}
		}
		delCierre := func(texto string) string {
			if m.QuienCierra != nil {
				return texto + " de " + *m.QuienCierra
			}
			return texto
		}
		fijo := func(concepto, categoria, origen string) {
			m.concepto, m.categoria, m.origen = concepto, &categoria, origen
		}

		switch m.DocumentoOrigen {
		case CuentaOrigenMovimientoOperativo:
			if m.Manual == nil || m.Motivo == nil {
				m.concepto, m.origen = "Ingreso o egreso", estadoOperativo
			} else {
				m.categoria, m.origen = m.Motivo, *m.MotivoOrigen
				m.concepto = *m.Motivo
			}
		case CuentaOrigenFinanciamiento:
			if m.Acreedor != nil {
				delSistema("Préstamo de " + *m.Acreedor)
			} else {
				delSistema("Préstamo recibido")
			}
		case CuentaOrigenPagoFinanciamiento:
			if m.Acreedor != nil {
				delSistema("Pago de préstamo a " + *m.Acreedor)
			} else {
				delSistema("Pago de préstamo")
			}
		case CuentaOrigenFaltanteCaja:
			delSistema(delCierre("Faltante en el cierre"))
		case CuentaOrigenSobranteCaja:
			delSistema(delCierre("Sobrante en el cierre"))
		case CuentaOrigenRecuperoFaltante:
			if m.Empleado != nil {
				delSistema("Faltante descontado a " + *m.Empleado + " en planilla")
			} else {
				delSistema("Recupero de faltante")
			}
		case CuentaOrigenAdelantoEmpleado:
			fijo("Adelanto a trabajador", "Adelanto a trabajador", estadoNoOperativo)
		case CuentaOrigenRecuperoAdelanto:
			fijo("Adelanto descontado en planilla", "Adelanto descontado", estadoNoOperativo)
		default:
			// Cierres, transferencias, saldo inicial y lo que no se reconoce: mover plata entre cuentas no es
			// ganar ni gastar.
			continue
		}
		if m.origen == estadoOperativo || m.origen == estadoNoOperativo {
			cuentan = append(cuentan, m)
		}
	}
	return cuentan, nil
}
