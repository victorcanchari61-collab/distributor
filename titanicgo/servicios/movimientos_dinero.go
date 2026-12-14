package servicios

import (
	"context"
	"strings"
	"time"

	"go.laravel.com/db"

	"app/support/net"
)

// El kardex del dinero (MovimientoDineroService en .NET): todo lo que entra y sale de las cajas y los bancos,
// dicho en palabras y clasificado como operativo, no operativo o interno.

// Cómo cuenta un movimiento (OrigenMovimiento): operativo, no operativo, o interno si la plata solo se mueve
// entre cuentas propias.
const (
	dineroOperativo   = "OPERATIVO"
	dineroNoOperativo = "NO_OPERATIVO"
	dineroInterno     = "INTERNO"
)

type MovimientoDineroRespuesta struct {
	ID                    int64       `json:"id"`
	Fecha                 net.Fecha   `json:"fecha"`
	CuentaFinancieraID    int64       `json:"cuentaFinancieraId"`
	Cuenta                string      `json:"cuenta"`
	Naturaleza            string      `json:"naturaleza"`
	Tipo                  string      `json:"tipo"`
	Monto                 net.Decimal `json:"monto"`
	SaldoResultante       net.Decimal `json:"saldoResultante"`
	DocumentoOrigen       string      `json:"documentoOrigen"`
	Concepto              string      `json:"concepto"`
	Categoria             *string     `json:"categoria"`
	Origen                string      `json:"origen"`
	Observacion           *string     `json:"observacion"`
	Usuario               *string     `json:"usuario"`
	Anulado               bool        `json:"anulado"`
	EsReversa             bool        `json:"esReversa"`
	MovimientoOperativoID *int64      `json:"movimientoOperativoId"`
	Anulable              bool        `json:"anulable"`
}

type CuentaDestinoRespuesta struct {
	ID         int64  `json:"id" db:"Id"`
	Nombre     string `json:"nombre" db:"Nombre"`
	Naturaleza string `json:"naturaleza" db:"Naturaleza"`
	EsBoveda   bool   `json:"esBoveda" db:"EsBoveda"`
}

// La categoría del sistema que clasifica lo que se registra solo en cada módulo (CategoriaSistema).
var dineroCategoriaDeDocumento = map[string]int64{
	CuentaOrigenPagoVenta:          16,
	CuentaOrigenPagoCompra:         20,
	CuentaOrigenSobranteCaja:       17,
	CuentaOrigenFaltanteCaja:       21,
	CuentaOrigenRecuperoFaltante:   18,
	CuentaOrigenFinanciamiento:     19,
	CuentaOrigenPagoFinanciamiento: 22,
}

type dineroMovimiento struct {
	ID                 int64       `db:"Id"`
	CuentaFinancieraID int64       `db:"CuentaFinancieraId"`
	Tipo               string      `db:"Tipo"`
	Monto              net.Decimal `db:"Monto"`
	SaldoResultante    net.Decimal `db:"SaldoResultante"`
	Fecha              net.Fecha   `db:"Fecha"`
	DocumentoOrigen    string      `db:"DocumentoOrigen"`
	OrigenID           *int64      `db:"OrigenId"`
	MovimientoOrigenID *int64      `db:"MovimientoOrigenId"`
	Observacion        *string     `db:"Observacion"`
	Cuenta             *string     `db:"Cuenta"`
	Naturaleza         *string     `db:"Naturaleza"`
	Usuario            *string     `db:"Usuario"`
}

const dineroSelect = `select m.Id, m.CuentaFinancieraId, m.Tipo, m.Monto, m.SaldoResultante, m.Fecha, m.DocumentoOrigen,
		m.OrigenId, m.MovimientoOrigenId, m.Observacion, c.Nombre as Cuenta, c.Naturaleza, u.Nombre as Usuario
	from MovimientosCuenta m left join CuentasFinancieras c on c.Id = m.CuentaFinancieraId
		left join Usuarios u on u.Id = m.UsuarioId`

// MovimientosDinero es el kardex del dinero entre dos días de Perú (nunca más de un año), de todas las cuentas o
// de una.
func MovimientosDinero(ctx context.Context, desde, hasta time.Time, cuentaID *int64) ([]MovimientoDineroRespuesta, error) {
	inicio, fin := inventarioRangoUtc(&desde, &hasta)
	movimientos, err := db.Select[dineroMovimiento](ctx, dineroSelect+`
		where m.Fecha >= ? and m.Fecha < ? and (? is null or m.CuentaFinancieraId = ?)
		order by m.Fecha desc, m.Id desc`, inicio, fin, cuentaID, cuentaID)
	if err != nil {
		return nil, err
	}

	// Una anulación se explica con lo que anuló, aunque eso haya caído fuera del rango consultado.
	porID := map[int64]dineroMovimiento{}
	ids := []int64{}
	for _, m := range movimientos {
		porID[m.ID] = m
		ids = append(ids, m.ID)
	}
	fuera := []int64{}
	for _, m := range movimientos {
		if m.DocumentoOrigen == CuentaOrigenReversion && m.MovimientoOrigenID != nil {
			if _, ok := porID[*m.MovimientoOrigenID]; !ok && !contiene(fuera, *m.MovimientoOrigenID) {
				fuera = append(fuera, *m.MovimientoOrigenID)
			}
		}
	}
	todos := append([]dineroMovimiento{}, movimientos...)
	if len(fuera) > 0 {
		originales, err := db.Select[dineroMovimiento](ctx, dineroSelect+" where m.Id in (?)", db.In(fuera))
		if err != nil {
			return nil, err
		}
		for _, o := range originales {
			porID[o.ID] = o
		}
		todos = append(todos, originales...)
	}

	docs, err := dineroCargarDocumentos(ctx, todos)
	if err != nil {
		return nil, err
	}

	anulados := map[int64]bool{}
	if len(ids) > 0 {
		revertidos, err := db.Select[int64](ctx, `select MovimientoOrigenId from MovimientosCuenta
			where DocumentoOrigen = ? and MovimientoOrigenId in (?)`, CuentaOrigenReversion, db.In(ids))
		if err != nil {
			return nil, err
		}
		for _, id := range revertidos {
			anulados[id] = true
		}
	}

	lista := make([]MovimientoDineroRespuesta, len(movimientos))
	for i, m := range movimientos {
		esReversa := m.DocumentoOrigen == CuentaOrigenReversion
		explicado := m
		if esReversa && m.MovimientoOrigenID != nil {
			if o, ok := porID[*m.MovimientoOrigenID]; ok {
				explicado = o
			}
		}
		c := docs.clasificar(explicado)
		concepto := c.concepto
		if esReversa {
			concepto = "Anulación: " + concepto
		}
		var operativo *int64
		if !esReversa {
			operativo = c.operativoID
		}
		lista[i] = MovimientoDineroRespuesta{ID: m.ID, Fecha: m.Fecha, CuentaFinancieraID: m.CuentaFinancieraID,
			Cuenta: texto(m.Cuenta), Naturaleza: texto(m.Naturaleza), Tipo: m.Tipo, Monto: m.Monto,
			SaldoResultante: m.SaldoResultante, DocumentoOrigen: m.DocumentoOrigen, Concepto: concepto,
			Categoria: c.categoria, Origen: c.origen, Observacion: m.Observacion, Usuario: m.Usuario,
			Anulado: anulados[m.ID], EsReversa: esReversa, MovimientoOperativoID: operativo,
			Anulable: !esReversa && c.anulable}
	}
	return lista, nil
}

// CuentasDestino son las cuentas activas a las que se puede mover plata.
func CuentasDestino(ctx context.Context) ([]CuentaDestinoRespuesta, error) {
	return db.Select[CuentaDestinoRespuesta](ctx, `select Id, Nombre, Naturaleza,
			(Naturaleza = ? and UsuarioResponsableId is null) as EsBoveda
		from CuentasFinancieras where Activo = 1 order by Naturaleza, Nombre`, CuentaNaturalezaCaja)
}

// ------------------------------------------------------------------ Clasificación

type dineroClasificacion struct {
	concepto    string
	categoria   *string
	origen      string
	operativoID *int64
	anulable    bool
}

type dineroCategoria struct {
	ID        int64  `db:"Id"`
	Nombre    string `db:"Nombre"`
	Origen    string `db:"Origen"`
	EsSistema bool   `db:"EsSistema"`
}

type dineroManual struct {
	ID          int64   `db:"Id"`
	Descripcion *string `db:"Descripcion"`
	Anulado     bool    `db:"Anulado"`
	Categoria   *int64  `db:"MotivoGastoId"`
}

// dineroDocumentos son los documentos detrás de los movimientos, de a una consulta por tipo.
type dineroDocumentos struct {
	cobros        map[int64][2]*string // número de la nota y cliente
	pagosCompra   map[int64][2]*string // número de la compra y proveedor
	manuales      map[int64]dineroManual
	prestamos     map[int64]*string // acreedor
	pagosPrestamo map[int64]*string // acreedor del préstamo
	cierres       map[int64]*string // quién cerró
	planillas     map[int64]*string // empleado
	adelantos     map[int64]*string // empleado
	categorias    map[int64]dineroCategoria
}

func dineroCargarDocumentos(ctx context.Context, movimientos []dineroMovimiento) (dineroDocumentos, error) {
	de := func(documentos ...string) []int64 {
		ids := []int64{}
		for _, m := range movimientos {
			for _, d := range documentos {
				if m.DocumentoOrigen == d && m.OrigenID != nil && !contiene(ids, *m.OrigenID) {
					ids = append(ids, *m.OrigenID)
				}
			}
		}
		return ids
	}
	d := dineroDocumentos{manuales: map[int64]dineroManual{}, categorias: map[int64]dineroCategoria{}}
	var err error
	if d.cobros, err = dineroPares(ctx, `select p.Id, n.Numero as A, cl.Nombre as B from PagoVenta p
		join NotasVenta n on n.Id = p.NotaVentaId left join Clientes cl on cl.Id = n.ClienteId where p.Id in (?)`,
		de(CuentaOrigenPagoVenta)); err != nil {
		return d, err
	}
	if d.pagosCompra, err = dineroPares(ctx, `select p.Id, c.Numero as A, pr.Nombre as B from CompraPago p
		join Compras c on c.Id = p.CompraId left join Proveedores pr on pr.Id = c.ProveedorId where p.Id in (?)`,
		de(CuentaOrigenPagoCompra)); err != nil {
		return d, err
	}
	if ids := de(CuentaOrigenMovimientoOperativo); len(ids) > 0 {
		manuales, err := db.Select[dineroManual](ctx, `select Id, Descripcion, Anulado, MotivoGastoId
			from MovimientosOperativos where Id in (?)`, db.In(ids))
		if err != nil {
			return d, err
		}
		for _, m := range manuales {
			d.manuales[m.ID] = m
		}
	}
	if d.prestamos, err = dineroTextos(ctx, "select Id, Acreedor as A from Financiamientos where Id in (?)",
		de(CuentaOrigenFinanciamiento)); err != nil {
		return d, err
	}
	if d.pagosPrestamo, err = dineroTextos(ctx, `select p.Id, f.Acreedor as A from PagosFinanciamiento p
		join Financiamientos f on f.Id = p.FinanciamientoId where p.Id in (?)`, de(CuentaOrigenPagoFinanciamiento)); err != nil {
		return d, err
	}
	if d.cierres, err = dineroTextos(ctx, `select c.Id, u.Nombre as A from CierresCaja c
		left join Usuarios u on u.Id = c.UsuarioId where c.Id in (?)`,
		de(CuentaOrigenCierreCaja, CuentaOrigenFaltanteCaja, CuentaOrigenSobranteCaja)); err != nil {
		return d, err
	}
	empleado := "trim(concat(e.Nombres, ' ', e.Apellidos))"
	if d.planillas, err = dineroTextos(ctx, `select p.Id, `+empleado+` as A from PlanillaDetalles p
		join Empleados e on e.Id = p.EmpleadoId where p.Id in (?)`,
		de(CuentaOrigenRecuperoFaltante, CuentaOrigenRecuperoAdelanto)); err != nil {
		return d, err
	}
	if d.adelantos, err = dineroTextos(ctx, `select a.Id, `+empleado+` as A from AdelantosEmpleado a
		join Empleados e on e.Id = a.EmpleadoId where a.Id in (?)`, de(CuentaOrigenAdelantoEmpleado)); err != nil {
		return d, err
	}
	// Las categorías: las del sistema y, además, las de los movimientos registrados a mano.
	categorias, err := db.Select[dineroCategoria](ctx, "select Id, Nombre, Origen, EsSistema from MotivosGasto")
	if err != nil {
		return d, err
	}
	for _, c := range categorias {
		d.categorias[c.ID] = c
	}
	return d, nil
}

func (d dineroDocumentos) clasificar(m dineroMovimiento) dineroClasificacion {
	id := int64(-1)
	if m.OrigenID != nil {
		id = *m.OrigenID
	}
	// Lo que registra solo cada módulo: su categoría del sistema dice el origen.
	delSistema := func(concepto string) dineroClasificacion {
		c := dineroClasificacion{concepto: concepto, origen: dineroOperativo}
		if cid, ok := dineroCategoriaDeDocumento[m.DocumentoOrigen]; ok {
			if cat, ok := d.categorias[cid]; ok && cat.EsSistema {
				nombre := cat.Nombre
				c.categoria, c.origen = &nombre, cat.Origen
			}
		}
		return c
	}
	delCierre := func(texto string) string {
		if quien, ok := d.cierres[id]; ok && quien != nil {
			return texto + " de " + *quien
		}
		return texto
	}
	interno := func(concepto string) dineroClasificacion {
		return dineroClasificacion{concepto: concepto, origen: dineroInterno}
	}

	switch m.DocumentoOrigen {
	case CuentaOrigenPagoVenta:
		if nota, ok := d.cobros[id]; ok {
			return delSistema("Cobro " + texto(nota[0]) + " — " + texto(nota[1]))
		}
		return delSistema("Cobro de venta")
	case CuentaOrigenPagoCompra:
		if compra, ok := d.pagosCompra[id]; ok {
			return delSistema("Pago " + texto(compra[0]) + " — " + texto(compra[1]))
		}
		return delSistema("Pago a proveedor")
	case CuentaOrigenMovimientoOperativo:
		manual, ok := d.manuales[id]
		var cat dineroCategoria
		if ok && manual.Categoria != nil {
			cat, ok = d.categorias[*manual.Categoria]
		}
		if !ok {
			return dineroClasificacion{concepto: "Ingreso o egreso", origen: dineroOperativo}
		}
		concepto := cat.Nombre
		if manual.Descripcion != nil && strings.TrimSpace(*manual.Descripcion) != "" {
			concepto += " — " + *manual.Descripcion
		}
		nombre, operativo := cat.Nombre, manual.ID
		return dineroClasificacion{concepto: concepto, categoria: &nombre, origen: cat.Origen, operativoID: &operativo,
			anulable: !manual.Anulado && !cat.EsSistema}
	case CuentaOrigenFinanciamiento:
		if acreedor, ok := d.prestamos[id]; ok {
			return delSistema("Préstamo de " + texto(acreedor))
		}
		return delSistema("Préstamo recibido")
	case CuentaOrigenPagoFinanciamiento:
		if acreedor, ok := d.pagosPrestamo[id]; ok {
			return delSistema("Pago de préstamo a " + texto(acreedor))
		}
		return delSistema("Pago de préstamo")
	case CuentaOrigenFaltanteCaja:
		return delSistema(delCierre("Faltante en el cierre"))
	case CuentaOrigenSobranteCaja:
		return delSistema(delCierre("Sobrante en el cierre"))
	case CuentaOrigenRecuperoFaltante:
		if e, ok := d.planillas[id]; ok {
			return delSistema("Faltante descontado a " + texto(e) + " en planilla")
		}
		return delSistema("Recupero de faltante")
	case CuentaOrigenAdelantoEmpleado:
		// Plata a cuenta del sueldo: no es un gasto (el gasto es la planilla); sale al darla y vuelve al descontarla.
		categoria := "Adelanto a trabajador"
		concepto := "Adelanto a trabajador"
		if e, ok := d.adelantos[id]; ok {
			concepto = "Adelanto a " + texto(e)
		}
		return dineroClasificacion{concepto: concepto, categoria: &categoria, origen: dineroNoOperativo}
	case CuentaOrigenRecuperoAdelanto:
		categoria := "Adelanto descontado"
		concepto := "Adelanto descontado en planilla"
		if e, ok := d.planillas[id]; ok {
			concepto = "Adelanto descontado a " + texto(e) + " en planilla"
		}
		return dineroClasificacion{concepto: concepto, categoria: &categoria, origen: dineroNoOperativo}
	case CuentaOrigenCierreCaja:
		return interno(delCierre("Cierre de caja"))
	case CuentaOrigenTransferenciaInterna:
		// Las hechas a mano llevan enlazadas sus dos mitades: se anulan enteras.
		c := interno("Transferencia entre cuentas")
		c.anulable = m.OrigenID != nil
		return c
	case CuentaOrigenSaldoInicial:
		return interno("Saldo inicial")
	}
	return interno(m.DocumentoOrigen)
}

func dineroPares(ctx context.Context, consulta string, ids []int64) (map[int64][2]*string, error) {
	mapa := map[int64][2]*string{}
	if len(ids) == 0 {
		return mapa, nil
	}
	type fila struct {
		ID int64   `db:"Id"`
		A  *string `db:"A"`
		B  *string `db:"B"`
	}
	filas, err := db.Select[fila](ctx, consulta, db.In(ids))
	for _, f := range filas {
		mapa[f.ID] = [2]*string{f.A, f.B}
	}
	return mapa, err
}

func dineroTextos(ctx context.Context, consulta string, ids []int64) (map[int64]*string, error) {
	mapa := map[int64]*string{}
	if len(ids) == 0 {
		return mapa, nil
	}
	type fila struct {
		ID int64   `db:"Id"`
		A  *string `db:"A"`
	}
	filas, err := db.Select[fila](ctx, consulta, db.In(ids))
	for _, f := range filas {
		mapa[f.ID] = f.A
	}
	return mapa, err
}

func texto(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}
