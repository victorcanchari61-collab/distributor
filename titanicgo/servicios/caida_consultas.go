package servicios

// Lo que los reportes de caída (y luego el resto del CRM) necesitan sin pasar por un servicio completo: el tramo
// que se compara, la escala de estados, qué clientes ve quien pregunta y cuánto compró cada uno (CrmConsultas,
// PeriodoComparado, EstadoCaida y CategorizacionConsultas en .NET).
//
// "Venta" es siempre lo que cuenta el reporte de Ventas: las líneas vigentes (con IGV) menos lo recogido.

import (
	"context"
	"fmt"
	"strings"
	"time"

	"go.laravel.com/db"
	"golang.org/x/text/collate"
	"golang.org/x/text/language"

	"app/models"
	"app/permisos"
	"app/support/errores"
	"app/support/net"
	"app/support/zona"
)

// CaidaSubmodulo es el submódulo con el que se pide el alcance de los clientes: el de todo el CRM.
const CaidaSubmodulo = "crm.seguimiento"

// Los estados de caída, de mayor a menor gravedad (el orden de las tarjetas).
const (
	CaidaCritico     = "CRITICO"
	CaidaRiesgo      = "RIESGO"
	CaidaSeguimiento = "SEGUIMIENTO"
	CaidaNormal      = "NORMAL"
	CaidaSinBase     = "SIN_BASE"
)

var CaidaEstados = []string{CaidaCritico, CaidaRiesgo, CaidaSeguimiento, CaidaNormal, CaidaSinBase}

func CaidaEtiqueta(estado string) string {
	switch estado {
	case CaidaCritico:
		return "Crítico"
	case CaidaRiesgo:
		return "En riesgo"
	case CaidaSeguimiento:
		return "En seguimiento"
	case CaidaNormal:
		return "Normal"
	}
	return "Sin comparación"
}

func caidaIndice(estado string) int {
	for i, e := range CaidaEstados {
		if e == estado {
			return i
		}
	}
	return -1
}

var (
	caidaCero = net.DeEntero(0)
	caidaCien = net.DeEntero(100)
)

// caidaPorcentaje es (anterior - actual) / anterior * 100 con la división de decimal de .NET.
func caidaPorcentaje(actual, anterior net.Decimal) net.Decimal {
	return caidaDividir(anterior.Menos(actual), anterior).Por(caidaCien)
}

// caidaDividir es la división de decimal de .NET con su escala: si el cociente es exacto, queda con los decimales
// justos (pero no menos que la resta de escalas: 224.00 / 224.00 es 1, 4.00 / 2 es 2.00); si no, los que caben.
func caidaDividir(a, b net.Decimal) net.Decimal {
	if b.IsZero() {
		return net.DeEntero(0)
	}
	exacto := a.Div(b.Decimal, 40)
	for lugares := max(0, a.Scale()-b.Scale()); lugares <= 28; lugares++ {
		r := exacto.Round(lugares)
		if r.Mul(b.Decimal).Cmp(a.Decimal) == 0 {
			return net.Decimal{Decimal: r}
		}
	}
	return InventarioDividir(a, b)
}

// CaidaClasificar es el estado por % de caída. Sin ventas en el tramo anterior no hay con qué comparar.
func CaidaClasificar(actual, anterior net.Decimal) string {
	if anterior.Signo() <= 0 {
		return CaidaSinBase
	}
	caida := caidaPorcentaje(actual, anterior)
	switch {
	case caida.Cmp(net.DeEntero(71).Decimal) >= 0:
		return CaidaCritico
	case caida.Cmp(net.DeEntero(26).Decimal) >= 0:
		return CaidaRiesgo
	case caida.Cmp(net.DeEntero(11).Decimal) >= 0:
		return CaidaSeguimiento
	}
	return CaidaNormal
}

// CaidaPct es la caída en %: positiva si compra menos que antes; nula si en el tramo anterior no compró.
func CaidaPct(actual, anterior net.Decimal) *net.Decimal {
	if anterior.Signo() <= 0 {
		return nil
	}
	pct := caidaPorcentaje(actual, anterior).Redondear(1)
	return &pct
}

// mayor es Math.Max de decimal: con empate devuelve el primero (y con él su escala).
func caidaMayor(a, b net.Decimal) net.Decimal {
	if a.Cmp(b.Decimal) >= 0 {
		return a
	}
	return b
}

// sumar es Enumerable.Sum de decimal: empieza en 0 (sin decimales) y suma tal cual.
func caidaSumar[T any](items []T, valor func(T) net.Decimal) net.Decimal {
	total := caidaCero
	for _, i := range items {
		total = total.Mas(valor(i))
	}
	return total
}

// caidaDiaDe es Zona.DiaDe: el día (en Perú) de un instante UTC, sin hora.
func caidaDiaDe(utc time.Time) time.Time {
	l := zona.ALocal(utc)
	return time.Date(l.Year(), l.Month(), l.Day(), 0, 0, 0, 0, time.UTC)
}

func caidaSoloDia(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
}

func caidaDiasEntre(desde, hasta time.Time) int {
	return int(caidaSoloDia(hasta).Sub(caidaSoloDia(desde)).Hours() / 24)
}

func caidaDiasDelMes(anio int, mes time.Month) int {
	return time.Date(anio, mes+1, 0, 0, 0, 0, 0, time.UTC).Day()
}

var caidaCultura = collate.New(language.Spanish)

// caidaCompararTexto es string.Compare con la caidaCultura, como ordena OrderBy de .NET.
func caidaCompararTexto(a, b string) int { return caidaCultura.CompareString(a, b) }

// CodigoCliente es CodigoEntidad.Cliente: "CLI00012".
func CodigoCliente(id int64) string { return fmt.Sprintf("CLI%05d", id) }

// ------------------------------------------------------------------ Periodo

// CaidaPeriodo son dos tramos del mismo largo: lo que se mide y contra qué (PeriodoComparado).
type CaidaPeriodo struct {
	Desde, Hasta, AnteriorDesde, AnteriorHasta time.Time
}

const caidaMaxDias = 800

// CaidaPeriodoDe es el tramo a medir y contra qué se compara: el mes anterior (lo normal) o el año anterior
// (comparar = "anio"). Sin fechas, del 1 del mes a hoy.
func CaidaPeriodoDe(desde, hasta *time.Time, comparar string) (CaidaPeriodo, error) {
	if comparar != "" && comparar != "mes" && comparar != "anio" {
		return CaidaPeriodo{}, errores.Invalido("Compara contra el mes anterior (mes) o el año anterior (anio).")
	}
	fin := zona.Hoy()
	if hasta != nil {
		fin = caidaSoloDia(*hasta)
	}
	ini := time.Date(fin.Year(), fin.Month(), 1, 0, 0, 0, 0, time.UTC)
	if desde != nil {
		ini = caidaSoloDia(*desde)
	}
	if ini.After(fin) {
		return CaidaPeriodo{}, errores.Invalido("El \"desde\" no puede ser después del \"hasta\".")
	}
	if fin.Sub(ini).Hours()/24 > caidaMaxDias {
		return CaidaPeriodo{}, errores.Invalido("Elige un rango de hasta %d días.", caidaMaxDias)
	}
	if comparar == "anio" {
		return CaidaPeriodo{ini, fin, caidaUnAnioAntes(ini), caidaUnAnioAntes(fin)}, nil
	}
	return CaidaPeriodo{ini, fin, caidaUnMesAntes(ini), caidaUnMesAntes(fin)}, nil
}

func caidaUnAnioAntes(d time.Time) time.Time {
	return time.Date(d.Year()-1, d.Month(), min(d.Day(), caidaDiasDelMes(d.Year()-1, d.Month())), 0, 0, 0, 0, time.UTC)
}

func caidaUnMesAntes(d time.Time) time.Time {
	a := time.Date(d.Year(), d.Month()-1, 1, 0, 0, 0, 0, time.UTC)
	return time.Date(a.Year(), a.Month(), min(d.Day(), caidaDiasDelMes(a.Year(), a.Month())), 0, 0, 0, 0, time.UTC)
}

func (p CaidaPeriodo) ActualIni() time.Time   { return zona.AUtc(p.Desde) }
func (p CaidaPeriodo) ActualFin() time.Time   { return zona.AUtc(p.Hasta.AddDate(0, 0, 1)) }
func (p CaidaPeriodo) AnteriorIni() time.Time { return zona.AUtc(p.AnteriorDesde) }
func (p CaidaPeriodo) AnteriorFin() time.Time { return zona.AUtc(p.AnteriorHasta.AddDate(0, 0, 1)) }

type CaidaRango struct {
	Desde net.Fecha `json:"desde"`
	Hasta net.Fecha `json:"hasta"`
}

type CaidaPeriodoRespuesta struct {
	Actual           CaidaRango `json:"actual"`
	Anterior         CaidaRango `json:"anterior"`
	Etiqueta         string     `json:"etiqueta"`
	EtiquetaAnterior string     `json:"etiquetaAnterior"`
}

// Describir es el periodo como lo muestran los reportes.
func (p CaidaPeriodo) Describir() CaidaPeriodoRespuesta {
	return CaidaPeriodoRespuesta{
		Actual:           CaidaRango{net.Fecha{Time: p.Desde}, net.Fecha{Time: p.Hasta}},
		Anterior:         CaidaRango{net.Fecha{Time: p.AnteriorDesde}, net.Fecha{Time: p.AnteriorHasta}},
		Etiqueta:         CaidaEtiquetaTramo(p.Desde, p.Hasta),
		EtiquetaAnterior: CaidaEtiquetaTramo(p.AnteriorDesde, p.AnteriorHasta),
	}
}

var caidaMeses = []string{"ene", "feb", "mar", "abr", "may", "jun", "jul", "ago", "set", "oct", "nov", "dic"}

// CaidaEtiquetaTramo es "1 ene - 27 oct 2026": un tramo escrito como lo lee el negocio.
func CaidaEtiquetaTramo(desde, hasta time.Time) string {
	dia := func(d time.Time) string { return fmt.Sprintf("%d %s", d.Day(), caidaMeses[d.Month()-1]) }
	return fmt.Sprintf("%s - %s %d", dia(desde), dia(hasta), hasta.Year())
}

// ------------------------------------------------------------------ Alcance

// CaidaVisibles es la condición SQL de los clientes (alias) que ve quien pregunta: sin restricción, todos; con
// ella, los que tiene como vendedor y los de sus rutas. soloPropios dice si está acotado.
func CaidaVisibles(ctx context.Context, alias string) (condicion string, args []any, soloPropios bool, err error) {
	return caidaClientesVisiblesEn(ctx, alias, CaidaSubmodulo)
}

func caidaClientesVisiblesEn(ctx context.Context, alias, submodulo string) (string, []any, bool, error) {
	u := models.UsuarioActual(ctx)
	if u == nil {
		return "1 = 1", nil, false, nil
	}
	alcance, err := permisos.Alcance(ctx, u.ID, submodulo)
	if err != nil || alcance == permisos.AlcanceTodos {
		return "1 = 1", nil, false, err
	}
	rutas, err := clienteRutasDe(ctx, u.ID)
	if err != nil {
		return "", nil, false, err
	}
	if len(rutas) == 0 {
		return alias + ".VendedorId = ?", []any{u.ID}, true, nil
	}
	return "(" + alias + ".VendedorId = ? or " + alias + ".RutaId in (?))", []any{u.ID, db.In(rutas)}, true, nil
}

// ------------------------------------------------------------------ Datos de clientes

// CaidaCliente son los datos del maestro de clientes que muestran los reportes (FilaCliente).
type CaidaCliente struct {
	ID         int64   `db:"Id"`
	Documento  string  `db:"Documento"`
	TipoDoc    string  `db:"TipoDoc"`
	Nombre     string  `db:"Nombre"`
	Telefono   *string `db:"Telefono"`
	Direccion  *string `db:"Direccion"`
	Activo     bool    `db:"Activo"`
	RutaID     *int64  `db:"RutaId"`
	Ruta       *string `db:"Ruta"`
	MercadoID  *int64  `db:"MercadoId"`
	Mercado    *string `db:"Mercado"`
	VendedorID *int64  `db:"VendedorId"`
	Vendedor   *string `db:"Vendedor"`
}

const caidaSelectCliente = `select c.Id, c.Documento, c.TipoDoc, c.Nombre, c.Telefono, c.Direccion, c.Activo,
	c.RutaId, r.Nombre as Ruta, c.MercadoId, m.Nombre as Mercado, c.VendedorId, v.Nombre as Vendedor
	from Clientes c left join Rutas r on r.Id = c.RutaId left join Mercados m on m.Id = c.MercadoId
	left join Usuarios v on v.Id = c.VendedorId`

// CaidaVenta es lo comprado en el tramo actual y en el anterior.
type CaidaVenta struct {
	Actual   net.Decimal
	Anterior net.Decimal
}

const caidaSumaLinea = "d.CantidadPresentacion * d.PrecioPresentacion"

// CaidaVentasPorCliente es lo vendido a cada cliente en los dos tramos (con clienteID, solo a ese).
func CaidaVentasPorCliente(ctx context.Context, p CaidaPeriodo, clienteID *int64) (map[int64]CaidaVenta, error) {
	ai, af, bi, bf := p.ActualIni(), p.ActualFin(), p.AnteriorIni(), p.AnteriorFin()
	type fila struct {
		ClienteID int64       `db:"ClienteId"`
		Actual    net.Decimal `db:"Actual"`
		Anterior  net.Decimal `db:"Anterior"`
	}
	filtro, args := "", []any{ai, af, bi, bf, ai, af, bi, bf}
	if clienteID != nil {
		filtro, args = " and n.ClienteId = ?", append(args, *clienteID)
	}
	vendido, err := db.Select[fila](ctx, `select n.ClienteId,
		coalesce(sum(case when n.Fecha >= ? and n.Fecha < ? then `+caidaSumaLinea+` else 0.0 end), 0.0) as Actual,
		coalesce(sum(case when n.Fecha >= ? and n.Fecha < ? then `+caidaSumaLinea+` else 0.0 end), 0.0) as Anterior
		from NotaVentaDetalle d join NotasVenta n on n.Id = d.NotaVentaId
		where d.Anulado = 0 and n.Estado <> 'ANULADA'
		and ((n.Fecha >= ? and n.Fecha < ?) or (n.Fecha >= ? and n.Fecha < ?))`+filtro+`
		group by n.ClienteId`, args...)
	if err != nil {
		return nil, err
	}
	recogido, err := db.Select[fila](ctx, `select n.ClienteId,
		coalesce(sum(case when n.Fecha >= ? and n.Fecha < ? then r.Importe else 0.0 end), 0.0) as Actual,
		coalesce(sum(case when n.Fecha >= ? and n.Fecha < ? then r.Importe else 0.0 end), 0.0) as Anterior
		from RecojosVenta r join NotasVenta n on n.Id = r.NotaVentaId
		where r.Estado <> 'ANULADO' and n.Estado <> 'ANULADA'
		and ((n.Fecha >= ? and n.Fecha < ?) or (n.Fecha >= ? and n.Fecha < ?))`+filtro+`
		group by n.ClienteId`, args...)
	if err != nil {
		return nil, err
	}
	resultado := make(map[int64]CaidaVenta, len(vendido))
	for _, v := range vendido {
		resultado[v.ClienteID] = CaidaVenta{v.Actual, v.Anterior}
	}
	for _, r := range recogido {
		base, ok := resultado[r.ClienteID]
		if !ok {
			base = CaidaVenta{caidaCero, caidaCero}
		}
		resultado[r.ClienteID] = CaidaVenta{caidaMayor(caidaCero, base.Actual.Menos(r.Actual)), caidaMayor(caidaCero, base.Anterior.Menos(r.Anterior))}
	}
	return resultado, nil
}

// CaidaVentasPorMes es lo vendido a esos clientes por mes (hora de Perú) en un año y en el anterior.
func CaidaVentasPorMes(ctx context.Context, clienteIDs []int64, anio int) (actual, anterior [12]net.Decimal, err error) {
	for i := range 12 {
		actual[i], anterior[i] = caidaCero, caidaCero
	}
	if len(clienteIDs) == 0 {
		return actual, anterior, nil
	}
	ini := zona.AUtc(time.Date(anio-1, 1, 1, 0, 0, 0, 0, time.UTC))
	fin := zona.AUtc(time.Date(anio+1, 1, 1, 0, 0, 0, 0, time.UTC))
	type fila struct {
		Anio  int         `db:"Anio"`
		Mes   int         `db:"Mes"`
		Total net.Decimal `db:"Total"`
	}
	vendido, err := db.Select[fila](ctx, `select year(date_add(n.Fecha, interval -5 hour)) as Anio,
		month(date_add(n.Fecha, interval -5 hour)) as Mes, coalesce(sum(`+caidaSumaLinea+`), 0.0) as Total
		from NotaVentaDetalle d join NotasVenta n on n.Id = d.NotaVentaId
		where d.Anulado = 0 and n.Estado <> 'ANULADA' and n.Fecha >= ? and n.Fecha < ? and n.ClienteId in (?)
		group by Anio, Mes`, ini, fin, db.In(clienteIDs))
	if err != nil {
		return actual, anterior, err
	}
	recogido, err := db.Select[fila](ctx, `select year(date_add(n.Fecha, interval -5 hour)) as Anio,
		month(date_add(n.Fecha, interval -5 hour)) as Mes, coalesce(sum(r.Importe), 0.0) as Total
		from RecojosVenta r join NotasVenta n on n.Id = r.NotaVentaId
		where r.Estado <> 'ANULADO' and n.Estado <> 'ANULADA' and n.Fecha >= ? and n.Fecha < ? and n.ClienteId in (?)
		group by Anio, Mes`, ini, fin, db.In(clienteIDs))
	if err != nil {
		return actual, anterior, err
	}
	for _, v := range vendido {
		if v.Anio == anio {
			actual[v.Mes-1] = actual[v.Mes-1].Mas(v.Total)
		} else {
			anterior[v.Mes-1] = anterior[v.Mes-1].Mas(v.Total)
		}
	}
	for _, r := range recogido {
		if r.Anio == anio {
			actual[r.Mes-1] = caidaMayor(caidaCero, actual[r.Mes-1].Menos(r.Total))
		} else {
			anterior[r.Mes-1] = caidaMayor(caidaCero, anterior[r.Mes-1].Menos(r.Total))
		}
	}
	for i := range 12 {
		actual[i], anterior[i] = actual[i].Redondear(2), anterior[i].Redondear(2)
	}
	return actual, anterior, nil
}

// CaidaUltimasCompras es el instante (UTC) de la última venta vigente de cada cliente.
func CaidaUltimasCompras(ctx context.Context, clienteID *int64) (map[int64]time.Time, error) {
	type fila struct {
		ClienteID int64     `db:"ClienteId"`
		Ultima    net.Fecha `db:"Ultima"`
	}
	filtro, args := "", []any{}
	if clienteID != nil {
		filtro, args = " and ClienteId = ?", []any{*clienteID}
	}
	filas, err := db.Select[fila](ctx, "select ClienteId, max(Fecha) as Ultima from NotasVenta where Estado <> 'ANULADA'"+
		filtro+" group by ClienteId", args...)
	if err != nil {
		return nil, err
	}
	ultimas := make(map[int64]time.Time, len(filas))
	for _, f := range filas {
		ultimas[f.ClienteID] = f.Ultima.Time
	}
	return ultimas, nil
}

// CaidaSaldosPorCobrar es lo que debe cada cliente hoy: ventas a crédito confirmadas cuyo total supera lo pagado.
func CaidaSaldosPorCobrar(ctx context.Context, clienteID *int64) (map[int64]net.Decimal, error) {
	type fila struct {
		ClienteID int64       `db:"ClienteId"`
		Total     net.Decimal `db:"Total"`
		Pagado    net.Decimal `db:"Pagado"`
	}
	filtro, args := "", []any{}
	if clienteID != nil {
		filtro, args = " and n.ClienteId = ?", []any{*clienteID}
	}
	filas, err := db.Select[fila](ctx, `select * from (select n.Id, n.ClienteId,
		coalesce((select sum(d.Cantidad * d.PrecioUnitario) from NotaVentaDetalle d where d.NotaVentaId = n.Id and d.Anulado = 0), 0.0) as Total,
		coalesce((select sum(p.Monto) from PagoVenta p where p.NotaVentaId = n.Id and p.Anulado = 0), 0.0) as Pagado
		from NotasVenta n where n.Estado = 'CONFIRMADA' and n.FormaPago = 'CREDITO'`+filtro+`) x
		where x.Total > x.Pagado order by x.Id`, args...)
	if err != nil {
		return nil, err
	}
	sumas := map[int64]net.Decimal{}
	for _, f := range filas {
		previo, ok := sumas[f.ClienteID]
		if !ok {
			previo = caidaCero
		}
		sumas[f.ClienteID] = previo.Mas(f.Total.Menos(f.Pagado))
	}
	for id, s := range sumas {
		sumas[id] = s.Redondear(2)
	}
	return sumas, nil
}

// CaidaGestion es lo que el seguimiento sabe de un cliente: su última gestión y su contacto programado más próximo.
type CaidaGestion struct {
	Resultado *string
	Fecha     *net.Fecha
	Proximo   *net.Fecha
	Accion    *string
}

// CaidaGestionesPorCliente es la última gestión de cada cliente y su contacto programado más próximo.
func CaidaGestionesPorCliente(ctx context.Context, clienteID *int64) (map[int64]CaidaGestion, error) {
	filtro, args := "", []any{}
	if clienteID != nil {
		filtro, args = " and ClienteId = ?", []any{*clienteID}
	}
	type ultima struct {
		ClienteID int64     `db:"ClienteId"`
		Fecha     net.Fecha `db:"Fecha"`
		Resultado string    `db:"Resultado"`
		ID        int64     `db:"Id"`
	}
	ultimas, err := db.Select[ultima](ctx, "select ClienteId, Fecha, Resultado, Id from GestionesCliente where 1 = 1"+filtro, args...)
	if err != nil {
		return nil, err
	}
	type programado struct {
		ClienteID int64     `db:"ClienteId"`
		Proximo   net.Fecha `db:"ProximoSeguimiento"`
		Accion    *string   `db:"ProximaAccion"`
	}
	programados, err := db.Select[programado](ctx, `select ClienteId, ProximoSeguimiento, ProximaAccion from GestionesCliente
		where SeguimientoEstado = 'PROGRAMADO' and ProximoSeguimiento is not null`+filtro, args...)
	if err != nil {
		return nil, err
	}
	mejor := map[int64]ultima{}
	for _, u := range ultimas {
		m, ok := mejor[u.ClienteID]
		if !ok || u.Fecha.After(m.Fecha.Time) || (u.Fecha.Equal(m.Fecha.Time) && u.ID > m.ID) {
			mejor[u.ClienteID] = u
		}
	}
	proximo := map[int64]programado{}
	for _, p := range programados {
		if m, ok := proximo[p.ClienteID]; !ok || p.Proximo.Before(m.Proximo.Time) {
			proximo[p.ClienteID] = p
		}
	}
	gestiones := make(map[int64]CaidaGestion, len(mejor))
	for id, u := range mejor {
		g := CaidaGestion{Resultado: &u.Resultado, Fecha: &u.Fecha}
		if p, ok := proximo[id]; ok {
			g.Proximo, g.Accion = &p.Proximo, p.Accion
		}
		gestiones[id] = g
	}
	return gestiones, nil
}

// CaidaCategoria es la categoría vigente de un cliente, con cómo se pinta.
type CaidaCategoria struct {
	Codigo, Nombre, Color string
}

// CaidaCategoriasPorCliente es la categoría vigente de cada cliente del cálculo que rige; vacío si nunca se calculó.
func CaidaCategoriasPorCliente(ctx context.Context) (map[int64]CaidaCategoria, error) {
	vigentes, err := db.Select[int64](ctx, `select Id from CalculosCategorizacion where VigenteDesde <= ?
		order by VigenteDesde desc, CalculadoEn desc limit 1`, zona.Hoy())
	if err != nil || len(vigentes) == 0 {
		return map[int64]CaidaCategoria{}, err
	}
	categorias, err := db.Select[models.CategoriaCliente](ctx, "select * from CategoriasCliente")
	if err != nil {
		return nil, err
	}
	porCodigo := map[string]CaidaCategoria{}
	for _, c := range categorias {
		porCodigo[c.Codigo] = CaidaCategoria{c.Codigo, c.Nombre, c.Color}
	}
	filas, err := db.Select[models.ClienteCategoria](ctx, "select * from ClientesCategoria where CalculoId = ?", vigentes[0])
	if err != nil {
		return nil, err
	}
	resultado := make(map[int64]CaidaCategoria, len(filas))
	for _, f := range filas {
		c, ok := porCodigo[f.Codigo]
		if !ok {
			c = CaidaCategoria{f.Codigo, f.Codigo, "slate"}
		}
		resultado[f.ClienteId] = c
	}
	return resultado, nil
}

// ------------------------------------------------------------------ Gestión

type caidaResultado struct{ Clave, Etiqueta, Tono string }

// CaidaResultados es el catálogo de resultados de una gestión, de lo mejor a lo perdido (ResultadoGestion).
var CaidaResultados = []caidaResultado{
	{"OPORTUNIDAD", "Oportunidad", "positivo"},
	{"SEGUIMIENTO", "Seguimiento", "espera"},
	{"CON_OBJECIONES", "Con objeciones", "objecion"},
	{"SIN_RESPUESTA", "Sin respuesta", "neutro"},
	{"NO_RECUPERABLE", "No recuperable", "perdido"},
}

// CaidaResultadoDe es la etiqueta y el tono de un resultado de gestión.
func CaidaResultadoDe(resultado string) (string, string) {
	for _, r := range CaidaResultados {
		if r.Clave == resultado {
			return r.Etiqueta, r.Tono
		}
	}
	return resultado, "neutro"
}

// CaidaTiposContacto son los tipos de contacto de una gestión (TipoContacto).
var CaidaTiposContacto = []string{"LLAMADA", "WHATSAPP", "VISITA", "CORREO"}

func CaidaTipoContactoEtiqueta(tipo string) string {
	switch tipo {
	case "LLAMADA":
		return "Llamada telefónica"
	case "WHATSAPP":
		return "WhatsApp"
	case "VISITA":
		return "Visita presencial"
	case "CORREO":
		return "Correo electrónico"
	}
	return tipo
}

func caidaTextoVacio(s *string) bool { return s == nil || strings.TrimSpace(*s) == "" }
