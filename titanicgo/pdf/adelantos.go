package pdf

import (
	"strconv"
	"strings"
	"time"
)

/*
 * Adelantos es el reporte de adelantos y préstamos a los trabajadores (AdelantosA4 en .NET): cuánto se dio, cómo
 * se descuenta, cuánto ya se descontó en cada planilla y cuánto falta.
 *
 * Primero lo que todavía se debe —es lo que se viene a mirar— y después lo ya descontado. Los anulados no van:
 * nunca salieron de verdad. Apaisado, con la tabla de la familia de reportes de RR. HH.: el marco, una vertical
 * entre columnas y una línea fina entre filas.
 */
type Adelantos struct {
	Empresa Empresa
	Resumen []Dato
	Filas   []FilaAdelanto
	Totales [3]string // monto, descontado y falta, ya escritos
	Emitido time.Time
}

// FilaAdelanto es una fila ya escrita: cada casilla con su dato y, debajo, una línea de apoyo más chica.
type FilaAdelanto struct {
	Fecha                       string
	Empleado, Detalle           string
	Monto                       string
	ComoSeDescuenta, Descuentos string
	Cuenta                      string
	Descontado, Falta           string
	FaltaFuerte                 bool
	Estado                      string
}

// GenerarAdelantos es la hoja A4 apaisada del reporte.
func GenerarAdelantos(a Adelantos) ([]byte, error) {
	total := 0
	for pasada := 0; ; pasada++ {
		l := nuevoLienzo(anchoApaisada, altoApaisada)
		paginas := dibujarAdelantos(l, a, total)
		if pasada == 1 {
			return l.bytes()
		}
		total = paginas
	}
}

func dibujarAdelantos(l *lienzo, a Adelantos, totalPaginas int) int {
	const margen = 1.2 / 2.54 * 72
	t := trazo{l: l, e: 1, dibujar: true}
	ancho := anchoApaisada - 2*margen
	altoPie := l.alto(serif, 7.5)
	emitido := a.Emitido.Format("02/01/2006 15:04")

	pagina := 0
	pieDePagina := func() {
		texto := "Adelantos y préstamos · emitido " + emitido + " · Página " + strconv.Itoa(pagina) + " de " +
			strconv.Itoa(max(totalPaginas, pagina))
		l.texto(margen, altoApaisada-margen-altoPie, ancho, texto, serif, 7.5, centro)
	}
	nueva := func() (float64, float64) {
		if pagina > 0 {
			pieDePagina()
		}
		pagina++
		l.pagina(anchoApaisada, altoApaisada)
		y := margen + t.membrete(margen, margen, ancho, a.Empresa, []string{"ADELANTOS Y", "PRÉSTAMOS", emitido})
		y += 8
		y += t.datos(margen, y, ancho, a.Resumen, 5, "No incluye los adelantos anulados.")
		return y + 8, altoApaisada - margen - altoPie - 8
	}

	y, fondo := nueva()
	if len(a.Filas) == 0 {
		texto := "No hay adelantos registrados."
		alto := 20 + l.medir(ancho-40, texto, serif, 8) + 20
		t.caja(margen, y, ancho, alto, lineaFina, negro, "")
		t.texto(margen+20, y+20, ancho-40, texto, 8, centro)
	} else {
		t.tablaAdelantos(margen, y, ancho, a, fondo, nueva)
	}
	pieDePagina()
	return pagina
}

// celdaAdelanto es una casilla de los reportes de RR. HH. (ReporteA4.Celda): el dato a 8 puntos (9 si es fuerte)
// y su apoyo a 6.5 debajo.
type celdaAdelanto struct {
	texto, apoyo string
	alin         alineacion
	fuerte       bool
}

func (c celdaAdelanto) margen() float64 {
	if c.alin == centro {
		return 1
	}
	return 4
}

func (c celdaAdelanto) tam() float64 {
	if c.fuerte {
		return 9
	}
	return 8
}

func (t trazo) altoCeldaAdelanto(c celdaAdelanto, w float64) float64 {
	disponible := w - 2*c.margen()
	alto := 2.5 + t.l.medir(disponible, c.texto, serif, c.tam())
	if strings.TrimSpace(c.apoyo) != "" {
		alto += t.l.medir(disponible, c.apoyo, serif, 6.5)
	}
	return alto + 2.5
}

// celdaAdelanto dibuja el dato y su apoyo como un bloque que se alinea en la casilla: sus renglones empiezan
// juntos, como la columna de QuestPDF.
func (t trazo) celdaAdelanto(x, y, w float64, c celdaAdelanto) {
	disponible := w - 2*c.margen()
	hayApoyo := strings.TrimSpace(c.apoyo) != ""
	bloque := t.l.anchoTexto(c.texto, serif, c.tam())
	if hayApoyo {
		bloque = max(bloque, t.l.anchoTexto(c.apoyo, serif, 6.5))
	}
	bloque = min(bloque, disponible)
	bx := x + c.margen()
	switch c.alin {
	case derecha:
		bx = x + w - c.margen() - bloque
	case centro:
		bx = x + (w-bloque)/2
	}
	cy := y + 2.5 + t.l.parrafo(bx, y+2.5, bloque+0.02, []tramo{{c.texto, c.tam(), serif}}, izquierda, true)
	if hayApoyo {
		t.l.parrafo(bx, cy, bloque+0.02, []tramo{{c.apoyo, 6.5, serif}}, izquierda, true)
	}
}

// tablaAdelantos dibuja la tabla con su marco, el encabezado repetido en cada hoja y la fila de totales.
func (t trazo) tablaAdelantos(x, y, w float64, a Adelantos, fondo float64, nueva func() (float64, float64)) float64 {
	fijos := 54.0 + 62 + 64 + 64 + 78
	relativo := (w - fijos) / (1.2 + 1.5 + 0.8)
	anchos := []float64{54, 1.2 * relativo, 62, 1.5 * relativo, 0.8 * relativo, 64, 64, 78}
	titulos := []string{"FECHA", "EMPLEADO", "MONTO", "CÓMO SE DESCUENTA", "SALIÓ DE", "DESCONTADO", "FALTA", "ESTADO"}

	verticales := func(arriba, abajo float64) {
		cx := x
		for i, an := range anchos {
			if i > 0 {
				t.linea(cx, arriba, cx, abajo, lineaFina, bordeTabla)
			}
			cx += an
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
		verticales(y, y+alto)
		t.linea(x, y+alto, x+w, y+alto, lineaFina, bordeTabla)
		return alto
	}
	marco := func(arriba, abajo float64) { t.caja(x, arriba, w, abajo-arriba, lineaFina, bordeTabla, "") }

	inicio := y
	cy := y + encabezado(y)
	saltar := func(alto float64) {
		if cy+alto > fondo {
			marco(inicio, cy)
			inicio, fondo = nueva()
			cy = inicio + encabezado(inicio)
		}
	}
	for _, f := range a.Filas {
		celdas := []celdaAdelanto{
			{texto: f.Fecha, alin: centro},
			{texto: f.Empleado, apoyo: f.Detalle},
			{texto: f.Monto, alin: derecha},
			{texto: f.ComoSeDescuenta, apoyo: f.Descuentos},
			{texto: f.Cuenta},
			{texto: f.Descontado, alin: derecha},
			{texto: f.Falta, alin: derecha, fuerte: f.FaltaFuerte},
			{texto: f.Estado, alin: centro},
		}
		alto := 0.0
		for i, c := range celdas {
			alto = max(alto, t.altoCeldaAdelanto(c, anchos[i]))
		}
		saltar(alto)
		cx := x
		for i, c := range celdas {
			t.celdaAdelanto(cx, cy, anchos[i], c)
			cx += anchos[i]
		}
		verticales(cy, cy+alto)
		t.linea(x, cy+alto, x+w, cy+alto, 0.5, bordeTabla)
		cy += alto
	}

	// Los totales: TOTALES ocupa fecha y empleado; cómo y de dónde van juntos y vacíos.
	alto := 4 + t.l.alto(serif, 8) + 4
	saltar(alto)
	t.linea(x, cy, x+w, cy, lineaFina, bordeTabla)
	tramos := []struct {
		columnas int
		texto    string
	}{{2, "TOTALES"}, {1, a.Totales[0]}, {2, ""}, {1, a.Totales[1]}, {1, a.Totales[2]}, {1, ""}}
	cx, col := x, 0
	for i, tr := range tramos {
		an := 0.0
		for k := 0; k < tr.columnas; k++ {
			an += anchos[col+k]
		}
		if i > 0 {
			t.linea(cx, cy, cx, cy+alto, lineaFina, bordeTabla)
		}
		if tr.texto != "" {
			t.texto(cx+4, cy+4, an-8, tr.texto, 8, derecha)
		}
		cx += an
		col += tr.columnas
	}
	cy += alto
	marco(inicio, cy)
	return cy
}
