package pdf

import (
	"strconv"
	"strings"
	"time"

	"app/support/net"
)

/*
 * ReporteTablero es el reporte de cualquier dashboard, en papel (ReporteTableroA4 en .NET): dibuja las columnas,
 * filas y totales que trae el reporte, sin saber de qué dashboard es. Así un reporte nuevo sale impreso sin
 * escribir otro PDF.
 *
 * Sale de la misma consulta que la pantalla —fechas, vista, filtros y búsqueda— y lo filtrado va escrito en la
 * cabecera: un recorte que no lo dice pasa por el total de todo.
 */
type ReporteTablero struct {
	Empresa   Empresa
	Titulo    string
	Vista     string // el texto de la vista: "Por producto"
	ConFechas bool
	Desde     time.Time
	Hasta     time.Time
	Columnas  []ColumnaTablero
	// Filas y Totales tienen los valores por clave: string, int, net.Decimal, net.Fecha o nil.
	Filas    []map[string]any
	Totales  map[string]any
	Resumen  []ResumenTablero
	Filtrado string
	Aviso    string
	Nota     string
	Emitido  time.Time // en hora de Perú
}

type ColumnaTablero struct {
	Clave     string
	Titulo    string
	Tipo      string
	Apoyo     string
	Destacada bool
	Ancho     float64
}

type ResumenTablero struct {
	Titulo string
	Valor  net.Decimal
	Tipo   string
}

const (
	anchoApaisada = altoA4
	altoApaisada  = anchoA4
)

// GenerarReporteTablero es la hoja A4 apaisada del reporte.
func GenerarReporteTablero(r ReporteTablero) ([]byte, error) {
	total := 0
	for pasada := 0; ; pasada++ {
		l := nuevoLienzo(anchoApaisada, altoApaisada)
		paginas := dibujarReporteTablero(l, r, total)
		if pasada == 1 {
			return l.bytes()
		}
		total = paginas
	}
}

func (r ReporteTablero) area() string {
	t := r.Titulo
	if len(t) >= len("Reporte de ") && strings.EqualFold(t[:len("Reporte de ")], "Reporte de ") {
		t = t[len("Reporte de "):]
	}
	return strings.ToUpper(t)
}

func (r ReporteTablero) periodo() string {
	switch {
	case !r.ConFechas:
		return "AL " + r.Emitido.Format("02/01/2006")
	case r.Desde.Equal(r.Hasta):
		return r.Desde.Format("02/01/2006")
	}
	return r.Desde.Format("02/01/2006") + " al " + r.Hasta.Format("02/01/2006")
}

func dibujarReporteTablero(l *lienzo, r ReporteTablero, totalPaginas int) int {
	const margen = 1.2 / 2.54 * 72
	t := trazo{l: l, e: 1, dibujar: true}
	ancho := anchoApaisada - 2*margen
	altoPie := l.alto(serif, 7.5)
	pie := r.Titulo + " · " + strings.ToLower(r.Vista) + " · emitido " + r.Emitido.Format("02/01/2006 15:04") + " · Página "

	nota := "SIN FILTROS"
	if r.Filtrado != "" {
		nota = "FILTRADO: " + r.Filtrado
	}
	nota = Juntar(" · ", nota, r.Aviso)
	datos := make([]Dato, len(r.Resumen))
	for i, s := range r.Resumen {
		datos[i] = Dato{strings.ToUpper(s.Titulo), formatoTablero(s.Valor, s.Tipo, true)}
	}

	pagina := 0
	pieDePagina := func() {
		texto := pie + strconv.Itoa(pagina) + " de " + strconv.Itoa(max(totalPaginas, pagina))
		l.texto(margen, altoApaisada-margen-altoPie, ancho, texto, serif, 7.5, centro)
	}
	nueva := func() (float64, float64) {
		if pagina > 0 {
			pieDePagina()
		}
		pagina++
		l.pagina(anchoApaisada, altoApaisada)
		y := margen + t.membrete(margen, margen, ancho, r.Empresa,
			[]string{"REPORTE", r.area(), strings.ToUpper(r.Vista), r.periodo()})
		y += 8
		y += t.datos(margen, y, ancho, datos, max(1, len(datos)), nota)
		return y + 8, altoApaisada - margen - altoPie - 8
	}

	y, fondo := nueva()
	if len(r.Filas) == 0 {
		texto := "No hay datos con esos filtros."
		alto := 20 + l.medir(ancho-40, texto, serif, 8) + 20
		t.caja(margen, y, ancho, alto, lineaFina, negro, "")
		t.texto(margen+20, y+20, ancho-40, texto, 8, centro)
	} else {
		y = t.tablaReporte(margen, y, ancho, r, fondo, func() (float64, float64) {
			a, f := nueva()
			fondo = f
			return a, f
		})
		if strings.TrimSpace(r.Nota) != "" {
			alto := 4 + l.medir(ancho, r.Nota, serif, 6.5)
			if y+alto > fondo {
				y, fondo = nueva()
				y -= 4
			}
			t.texto(margen, y+4, ancho, r.Nota, 6.5, izquierda)
		}
	}
	pieDePagina()
	return pagina
}

// celdaTablero es lo que va en una casilla: el dato, su apoyo debajo y cómo se alinea.
type celdaTablero struct {
	texto, apoyo string
	alin         alineacion
	tam          float64
}

func (t trazo) altoCelda(c celdaTablero, w float64) float64 {
	relleno := 4.0
	if c.alin == centro {
		relleno = 1
	}
	alto := 2.5 + t.l.medir(w-2*relleno, c.texto, serif, c.tam)
	if strings.TrimSpace(c.apoyo) != "" {
		alto += t.l.medir(w-2*relleno, c.apoyo, serif, 6.5)
	}
	return alto + 2.5
}

// celda dibuja el dato y su apoyo como un bloque: el bloque se alinea en la casilla y sus renglones empiezan
// juntos, como la columna de QuestPDF.
func (t trazo) celda(x, y, w float64, c celdaTablero) {
	relleno := 4.0
	if c.alin == centro {
		relleno = 1
	}
	disponible := w - 2*relleno
	bloque := t.l.anchoTexto(c.texto, serif, c.tam)
	hayApoyo := strings.TrimSpace(c.apoyo) != ""
	if hayApoyo {
		bloque = max(bloque, t.l.anchoTexto(c.apoyo, serif, 6.5))
	}
	bloque = min(bloque, disponible)
	bx := x + relleno
	switch c.alin {
	case derecha:
		bx = x + w - relleno - bloque
	case centro:
		bx = x + (w-bloque)/2
	}
	cy := y + 2.5
	cy += t.texto(bx, cy, bloque+0.02, c.texto, c.tam, izquierda)
	if hayApoyo {
		t.texto(bx, cy, bloque+0.02, c.apoyo, 6.5, izquierda)
	}
}

// tablaReporte dibuja la tabla con su marco, el encabezado repetido en cada hoja y la fila de totales.
func (t trazo) tablaReporte(x, y, w float64, r ReporteTablero, fondo float64, nueva func() (float64, float64)) float64 {
	anchos := []float64{22}
	fijos, relativas := 22.0, 0
	for _, c := range r.Columnas {
		anchos = append(anchos, c.Ancho)
		if c.Ancho > 0 {
			fijos += c.Ancho
		} else {
			relativas++
		}
	}
	if relativas > 0 {
		resto := (w - fijos) / float64(relativas)
		for i := range anchos {
			if anchos[i] == 0 {
				anchos[i] = resto
			}
		}
	}
	titulos := []string{"N°"}
	for _, c := range r.Columnas {
		titulos = append(titulos, strings.ToUpper(c.Titulo))
	}

	verticales := func(arriba, abajo float64, desde int) {
		cx := x
		for i, a := range anchos {
			if i >= desde && i > 0 {
				t.linea(cx, arriba, cx, abajo, lineaFina, bordeTabla)
			}
			cx += a
		}
	}
	encabezado := func(y float64) float64 {
		alto := 0.0
		for i, titulo := range titulos {
			alto = max(alto, 3+t.l.medir(anchos[i]-4, titulo, serif, 7)+3)
		}
		cx := x
		for i, titulo := range titulos {
			t.texto(cx+2, y+3, anchos[i]-4, titulo, 7, centro)
			cx += anchos[i]
		}
		verticales(y, y+alto, 1)
		t.linea(x, y+alto, x+w, y+alto, lineaFina, bordeTabla)
		return alto
	}
	marco := func(arriba, abajo float64) { t.caja(x, arriba, w, abajo-arriba, lineaFina, bordeTabla, "") }

	inicio := y
	cy := y + encabezado(y)
	saltar := func(alto float64) {
		if cy+alto > fondo && nueva != nil {
			marco(inicio, cy)
			inicio, fondo = nueva()
			cy = inicio + encabezado(inicio)
		}
	}
	for n, fila := range r.Filas {
		celdas := []celdaTablero{{texto: strconv.Itoa(n + 1), alin: centro, tam: 8}}
		for _, c := range r.Columnas {
			celda := celdaTablero{texto: formatoTablero(fila[c.Clave], c.Tipo, false), alin: izquierda, tam: 8}
			if c.Apoyo != "" {
				if v := fila[c.Apoyo]; v != nil {
					celda.apoyo = textoDe(v)
				}
			}
			switch c.Tipo {
			case "texto":
			case "fecha":
				celda.alin = centro
			default:
				celda.alin = derecha
			}
			if c.Destacada {
				celda.tam = 9
			}
			celdas = append(celdas, celda)
		}
		alto := 0.0
		for i, c := range celdas {
			alto = max(alto, t.altoCelda(c, anchos[i]))
		}
		saltar(alto)
		cx := x
		for i, c := range celdas {
			t.celda(cx, cy, anchos[i], c)
			cx += anchos[i]
		}
		verticales(cy, cy+alto, 1)
		t.linea(x, cy+alto, x+w, cy+alto, 0.5, bordeTabla)
		cy += alto
	}

	// Lo que va antes de la primera columna con total se junta bajo el rótulo "TOTAL".
	primera := -1
	for i, c := range r.Columnas {
		if _, ok := r.Totales[c.Clave]; ok {
			primera = i
			break
		}
	}
	if primera >= 0 {
		alto := 4 + t.l.alto(serif, 8) + 4
		saltar(alto)
		t.linea(x, cy, x+w, cy, lineaFina, bordeTabla)
		rotulo := 0.0
		for _, a := range anchos[:1+primera] {
			rotulo += a
		}
		t.texto(x+4, cy+4, rotulo-8, "TOTAL", 8, derecha)
		cx := x + rotulo
		for i, c := range r.Columnas[primera:] {
			a := anchos[1+primera+i]
			t.linea(cx, cy, cx, cy+alto, lineaFina, bordeTabla)
			texto := ""
			if v, ok := r.Totales[c.Clave]; ok {
				texto = formatoTablero(v, c.Tipo, false)
			}
			t.texto(cx+4, cy+4, a-8, texto, 8, derecha)
			cx += a
		}
		cy += alto
	}
	marco(inicio, cy)
	return cy
}

func textoDe(v any) string {
	switch x := v.(type) {
	case string:
		return x
	case int:
		return strconv.Itoa(x)
	case net.Decimal:
		return x.String()
	case net.Fecha:
		return x.Format("2/01/2006 15:04:05")
	}
	return ""
}

func decimalDe(v any) net.Decimal {
	switch x := v.(type) {
	case int:
		return net.DeEntero(int64(x))
	case net.Decimal:
		return x
	}
	return net.DeEntero(0)
}

// formatoTablero es un valor como se escribe en el papel, según su tipo.
func formatoTablero(v any, tipo string, conSimbolo bool) string {
	if v == nil {
		return "—"
	}
	switch tipo {
	case "moneda":
		if conSimbolo {
			return Monto(decimalDe(v))
		}
		return Numero(decimalDe(v))
	case "entero":
		return conMiles(decimalDe(v).Decimal, 0)
	case "cantidad":
		return Cantidad(decimalDe(v))
	case "porcentaje":
		t := decimalDe(v).Round(1).String()
		if !strings.Contains(t, ".") {
			t += ".0"
		}
		return t + "%"
	case "fecha":
		if f, ok := v.(net.Fecha); ok {
			return f.Format("02/01/2006")
		}
	}
	if s := textoDe(v); s != "" {
		return s
	}
	return "—"
}
