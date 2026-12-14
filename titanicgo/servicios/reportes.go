package servicios

/*
 * Los reportes de los dashboards (ReportesService en .NET). Este archivo tiene lo común —fechas, vistas,
 * búsqueda, totales y lo filtrado en palabras—; cada dashboard arma el suyo en su propio archivo
 * (reportes_ventas.go, reportes_cobranza.go, ...).
 *
 * Los números salen de las mismas fuentes que los gráficos del dashboard: un reporte que no cuadra con su
 * gráfico es peor que no tener reporte.
 */

import (
	"bytes"
	"context"
	"encoding/json"
	"net/url"
	"slices"
	"strings"
	"time"

	"golang.org/x/text/collate"
	"golang.org/x/text/language"

	"app/support/errores"
	"app/support/net"
	"app/support/zona"
)

const reporteMaximoDias = 366

// Cómo se muestra un valor del reporte, en pantalla y en el PDF (TipoDato en .NET).
const (
	TipoTexto      = "texto"
	TipoEntero     = "entero"
	TipoCantidad   = "cantidad"
	TipoMoneda     = "moneda"
	TipoPorcentaje = "porcentaje"
	TipoFecha      = "fecha"
)

// ReporteDatos es lo que pide la pantalla: fechas, vista, búsqueda y los filtros "f.clave" (ReporteRequest).
type ReporteDatos struct {
	Desde   *time.Time
	Hasta   *time.Time
	Vista   *string
	Buscar  *string
	Filtros map[string]string
}

// ReporteDatosDe lee la consulta como ReporteRequest.DesdeQuery: una fecha que no se entiende es como no
// mandarla, y solo cuentan los filtros con valor.
func ReporteDatosDe(q url.Values) ReporteDatos {
	valor := func(clave string) string { return strings.Join(q[clave], ",") }
	texto := func(clave string) *string {
		if t := strings.TrimSpace(valor(clave)); t != "" {
			return &t
		}
		return nil
	}
	fecha := func(clave string) *time.Time {
		v := valor(clave)
		return gananciaDia(&v)
	}
	d := ReporteDatos{Desde: fecha("desde"), Hasta: fecha("hasta"), Vista: texto("vista"), Buscar: texto("buscar"),
		Filtros: map[string]string{}}
	for clave, valores := range q {
		if v := strings.Join(valores, ","); strings.HasPrefix(clave, "f.") && strings.TrimSpace(v) != "" {
			d.Filtros[clave[2:]] = v
		}
	}
	return d
}

// Filtro es el valor elegido en un filtro, o "" si no se eligió.
func (d ReporteDatos) Filtro(clave string) string { return strings.TrimSpace(d.Filtros[clave]) }

type ReporteColumna struct {
	Clave       string  `json:"clave"`
	Titulo      string  `json:"titulo"`
	Tipo        string  `json:"tipo"`
	Apoyo       *string `json:"apoyo"`
	Destacada   bool    `json:"destacada"`
	Suma        bool    `json:"suma"`
	Numerador   *string `json:"numerador"`
	Denominador *string `json:"denominador"`
	Ancho       float64 `json:"ancho"`
}

type ReporteVista struct {
	ID    string `json:"id"`
	Texto string `json:"texto"`
}

type ReporteOpcion struct {
	Valor string `json:"valor"`
	Texto string `json:"texto"`
}

type ReporteFiltro struct {
	Clave    string          `json:"clave"`
	Titulo   string          `json:"titulo"`
	Opciones []ReporteOpcion `json:"opciones"`
}

type ReporteResumen struct {
	Titulo string      `json:"titulo"`
	Valor  net.Decimal `json:"valor"`
	Tipo   string      `json:"tipo"`
	Nota   *string     `json:"nota"`
	Tono   string      `json:"tono"`
}

// Reporte es el reporte de un dashboard, ya armado: la pantalla y el PDF lo dibujan tal cual, sin saber de qué
// dashboard es.
type Reporte struct {
	Tablero   string           `json:"tablero"`
	Titulo    string           `json:"titulo"`
	Vista     string           `json:"vista"`
	Vistas    []ReporteVista   `json:"vistas"`
	ConFechas bool             `json:"conFechas"`
	Desde     *net.Fecha       `json:"desde"`
	Hasta     *net.Fecha       `json:"hasta"`
	Columnas  []ReporteColumna `json:"columnas"`
	Filas     []*ReporteFila   `json:"filas"`
	Totales   *ReporteFila     `json:"totales"`
	Filtros   []ReporteFiltro  `json:"filtros"`
	Resumen   []ReporteResumen `json:"resumen"`
	Aviso     *string          `json:"aviso"`
	Nota      *string          `json:"nota"`
	Filtrado  *string          `json:"filtrado"`
}

// ReporteFila son los valores de una fila por la clave de su columna, en el orden en que se pusieron (el
// Dictionary de .NET). Los valores son string, int, net.Decimal, net.Fecha o nil.
type ReporteFila struct {
	claves  []string
	valores map[string]any
}

func nuevaReporteFila() *ReporteFila { return &ReporteFila{valores: map[string]any{}} }

// reporteFila es Fila(clave, valores...): "clave" la identifica y va primero.
func reporteFila(clave string, pares ...any) *ReporteFila {
	f := nuevaReporteFila()
	f.Poner("clave", clave)
	for i := 0; i+1 < len(pares); i += 2 {
		f.Poner(pares[i].(string), pares[i+1])
	}
	return f
}

// Poner guarda un valor; si la clave ya estaba, conserva su lugar.
func (f *ReporteFila) Poner(clave string, valor any) {
	if _, ok := f.valores[clave]; !ok {
		f.claves = append(f.claves, clave)
	}
	f.valores[clave] = valor
}

func (f *ReporteFila) Valor(clave string) (any, bool) {
	v, ok := f.valores[clave]
	return v, ok
}

// Valores es la fila como mapa, para dibujarla.
func (f *ReporteFila) Valores() map[string]any { return f.valores }

func (f *ReporteFila) MarshalJSON() ([]byte, error) {
	var b bytes.Buffer
	b.WriteByte('{')
	for i, k := range f.claves {
		if i > 0 {
			b.WriteByte(',')
		}
		clave, _ := json.Marshal(k)
		valor, err := json.Marshal(f.valores[k])
		if err != nil {
			return nil, err
		}
		b.Write(clave)
		b.WriteByte(':')
		b.Write(valor)
	}
	b.WriteByte('}')
	return b.Bytes(), nil
}

// ------------------------------------------------------------- Lo común

// reporteRango: sin fechas, los últimos 30 días; como mucho, un año.
func reporteRango(d ReporteDatos) (time.Time, time.Time, error) {
	ultimo := zona.Hoy()
	if d.Hasta != nil {
		ultimo = *d.Hasta
	}
	primero := ultimo.AddDate(0, 0, -29)
	if d.Desde != nil {
		primero = *d.Desde
	}
	if primero.After(ultimo) {
		return time.Time{}, time.Time{}, errores.Invalido("El \"desde\" no puede ser después del \"hasta\".")
	}
	if ultimo.Sub(primero) >= reporteMaximoDias*24*time.Hour {
		return time.Time{}, time.Time{}, errores.Invalido("Elige un rango de hasta %d días.", reporteMaximoDias)
	}
	return primero, ultimo, nil
}

// reporteVistaDe es la vista pedida si existe; si no, la primera.
func reporteVistaDe(d ReporteDatos, vistas []ReporteVista) string {
	if d.Vista != nil {
		for _, v := range vistas {
			if v.ID == *d.Vista {
				return v.ID
			}
		}
	}
	return vistas[0].ID
}

func reporteV(id, texto string) ReporteVista { return ReporteVista{ID: id, Texto: texto} }

// reporteCol es Col(clave, titulo, tipo, suma, apoyo, destacada, ancho).
type reporteColOpc struct {
	tipo      string
	suma      bool
	apoyo     string
	destacada bool
	ancho     float64
}

func reporteCol(clave, titulo string, o reporteColOpc) ReporteColumna {
	c := ReporteColumna{Clave: clave, Titulo: titulo, Tipo: o.tipo, Suma: o.suma, Destacada: o.destacada, Ancho: o.ancho}
	if c.Tipo == "" {
		c.Tipo = TipoTexto
	}
	if o.apoyo != "" {
		apoyo := o.apoyo
		c.Apoyo = &apoyo
	}
	return c
}

// reporteColMargen: su total es ganancia sobre lo vendido sin IGV, no la suma de márgenes.
func reporteColMargen() ReporteColumna {
	num, den := "ganancia", "valorVenta"
	return ReporteColumna{Clave: "margen", Titulo: "Margen", Tipo: TipoPorcentaje, Numerador: &num, Denominador: &den, Ancho: 52}
}

var reporteOrden = collate.New(language.Spanish, collate.IgnoreCase)

// reporteFiltro es un filtro de lista con los valores que aparecen, ordenados y sin repetir.
func reporteFiltro(clave, titulo string, valores []string) ReporteFiltro {
	opciones := make([][2]string, 0, len(valores))
	for _, v := range valores {
		if strings.TrimSpace(v) != "" {
			opciones = append(opciones, [2]string{v, v})
		}
	}
	return reporteFiltroOpciones(clave, titulo, opciones)
}

// reporteFiltroOpciones es un filtro cuyo valor no es lo que se lee (un id, un código): [valor, texto].
func reporteFiltroOpciones(clave, titulo string, opciones [][2]string) ReporteFiltro {
	vistos := map[string]bool{}
	lista := []ReporteOpcion{}
	for _, o := range opciones {
		if !vistos[o[0]] {
			vistos[o[0]] = true
			lista = append(lista, ReporteOpcion{Valor: o[0], Texto: o[1]})
		}
	}
	slices.SortStableFunc(lista, func(a, b ReporteOpcion) int { return reporteOrden.CompareString(a.Texto, b.Texto) })
	return ReporteFiltro{Clave: clave, Titulo: titulo, Opciones: lista}
}

func reporteR2(v net.Decimal) net.Decimal { return v.Redondear(2) }

// reportePct es Math.Round(n / d * 100, 1); nil (sin valor) si d es cero.
func reportePct(n, d net.Decimal) any {
	if d.IsZero() {
		return nil
	}
	return compraDividir(n, d).Por(net.DeEntero(100)).Redondear(1)
}

func reporteResumen(titulo string, valor net.Decimal, tipo, tono string, nota *string) ReporteResumen {
	if tipo == "" {
		tipo = TipoMoneda
	}
	if tono == "" {
		tono = "neutral"
	}
	if tipo == TipoMoneda {
		valor = reporteR2(valor)
	}
	return ReporteResumen{Titulo: titulo, Valor: valor, Tipo: tipo, Tono: tono, Nota: nota}
}

func reporteTexto(s string) *string { return &s }

var reporteDias = [...]string{"Domingo", "Lunes", "Martes", "Miércoles", "Jueves", "Viernes", "Sábado"}

// reporteDiaSemana: "Lunes", del día de calle.
func reporteDiaSemana(dia time.Time) string { return reporteDias[dia.Weekday()] }

// reporteDia es la fecha de un día a medianoche, como la escribe .NET (sin zona).
func reporteDia(t time.Time) net.Fecha {
	return net.Fecha{Time: time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)}
}

// reporteDiaDe es el día (en Perú) de un instante UTC.
func reporteDiaDe(f net.Fecha) time.Time { return gananciaDiaDe(f).Time }

// reporteDiasEntre son los días enteros de a hasta b ((b - a).TotalDays truncado).
func reporteDiasEntre(a, b time.Time) int { return int(b.Sub(a).Hours() / 24) }

func reporteSuma[T any](items []T, valor func(T) net.Decimal) net.Decimal {
	total := net.DeEntero(0)
	for _, i := range items {
		total = total.Mas(valor(i))
	}
	return total
}

func reporteCuenta[T any](items []T, cumple func(T) bool) int {
	n := 0
	for _, i := range items {
		if cumple(i) {
			n++
		}
	}
	return n
}

// reporteDistintos cuenta los valores distintos.
func reporteDistintos[T any, K comparable](items []T, clave func(T) K) int {
	vistos := map[K]bool{}
	for _, i := range items {
		vistos[clave(i)] = true
	}
	return len(vistos)
}

func reporteDonde[T any](items []T, cumple func(T) bool) []T {
	lista := []T{}
	for _, i := range items {
		if cumple(i) {
			lista = append(lista, i)
		}
	}
	return lista
}

// reporteGrupo es un GroupBy de .NET: los grupos en el orden en que aparece su primer elemento.
type reporteGrupo[K comparable, T any] struct {
	Clave K
	Items []T
}

func reporteAgrupar[K comparable, T any](items []T, clave func(T) K) []reporteGrupo[K, T] {
	indice := map[K]int{}
	var grupos []reporteGrupo[K, T]
	for _, i := range items {
		k := clave(i)
		n, ok := indice[k]
		if !ok {
			n = len(grupos)
			indice[k] = n
			grupos = append(grupos, reporteGrupo[K, T]{Clave: k})
		}
		grupos[n].Items = append(grupos[n].Items, i)
	}
	return grupos
}

// reporteMayorPrimero ordena (estable) de mayor a menor por un monto.
func reporteMayorPrimero[T any](items []T, valor func(T) net.Decimal) {
	slices.SortStableFunc(items, func(a, b T) int { return valor(b).Cmp(valor(a).Decimal) })
}

func reporteTextoForma(forma string) string {
	switch forma {
	case "CONTADO":
		return "Contado"
	case "CREDITO":
		return "Crédito"
	}
	return forma
}

/*
 * reporteTerminar es lo que se hace igual en todos: la búsqueda (sobre las columnas de texto y su apoyo), los
 * totales de las columnas que suman y los cocientes, y lo filtrado dicho con palabras.
 */
func reporteTerminar(r *Reporte, d ReporteDatos) {
	if d.Buscar != nil {
		buscar := strings.ToUpper(*d.Buscar)
		var claves []string
		for _, c := range r.Columnas {
			if c.Tipo == TipoTexto {
				claves = append(claves, c.Clave)
				if c.Apoyo != nil {
					claves = append(claves, *c.Apoyo)
				}
			}
		}
		r.Filas = reporteDonde(r.Filas, func(f *ReporteFila) bool {
			for _, k := range claves {
				if s, ok := f.valores[k].(string); ok && strings.Contains(strings.ToUpper(s), buscar) {
					return true
				}
			}
			return false
		})
	}

	suma := func(clave string) net.Decimal {
		return reporteSuma(r.Filas, func(f *ReporteFila) net.Decimal {
			switch v := f.valores[clave].(type) {
			case int:
				return net.DeEntero(int64(v))
			case net.Decimal:
				return v
			}
			return net.DeEntero(0)
		})
	}
	totales := nuevaReporteFila()
	for _, c := range r.Columnas {
		if c.Suma {
			if c.Tipo == TipoEntero {
				totales.Poner(c.Clave, int(suma(c.Clave).Float64()))
			} else {
				totales.Poner(c.Clave, reporteR2(suma(c.Clave)))
			}
		}
	}
	for _, c := range r.Columnas {
		if c.Numerador != nil && c.Denominador != nil {
			totales.Poner(c.Clave, reportePct(suma(*c.Numerador), suma(*c.Denominador)))
		}
	}
	r.Totales = totales

	var partes []string
	for _, f := range r.Filtros {
		valor := d.Filtro(f.Clave)
		if valor == "" {
			continue
		}
		texto := valor
		for _, o := range f.Opciones {
			if o.Valor == valor {
				texto = o.Texto
				break
			}
		}
		partes = append(partes, strings.ToLower(f.Titulo)+" "+texto)
	}
	if d.Buscar != nil {
		partes = append(partes, "búsqueda «"+*d.Buscar+"»")
	}
	if len(partes) > 0 {
		r.Filtrado = reporteTexto(strings.Join(partes, " · "))
	}
}

// GenerarReporte es el reporte de un tablero con lo que pidió la pantalla.
func GenerarReporte(ctx context.Context, tablero string, d ReporteDatos) (Reporte, error) {
	var (
		r   Reporte
		err error
	)
	switch tablero {
	case "ventas":
		r, err = reporteLineasVendidas(ctx, d, false)
	case "rentabilidad":
		r, err = reporteLineasVendidas(ctx, d, true)
	case "cobranza":
		r, err = reporteCobranza(ctx, d)
	case "compras":
		r, err = reporteCompras(ctx, d)
	case "inventario":
		r, err = reporteInventario(ctx, d)
	case "reparto":
		r, err = reporteReparto(ctx, d)
	default:
		return Reporte{}, errores.NoEncontrado("No hay reporte de %s", tablero)
	}
	if err != nil {
		return Reporte{}, err
	}
	r.Tablero = tablero
	if r.Filas == nil {
		r.Filas = []*ReporteFila{}
	}
	reporteTerminar(&r, d)
	return r, nil
}

// reporteConFechas pone el rango en el reporte, como fechas sin zona.
func reporteConFechas(r *Reporte, primero, ultimo time.Time) {
	desde, hasta := reporteDia(primero), reporteDia(ultimo)
	r.ConFechas, r.Desde, r.Hasta = true, &desde, &hasta
}
