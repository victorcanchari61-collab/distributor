package pdf

import (
	"strconv"
	"strings"
	"time"
)

/*
 * Novedades es el reporte de novedades de entrega (NovedadesA4 en .NET): lo que no llegó al cliente y por qué.
 *
 * Sale con los mismos filtros y el mismo orden que la pantalla, y lo que se filtró va escrito en la cabecera: un
 * papel recortado que no lo dice pasa por el total de todo. Apaisado porque cada fila lleva ocho datos y en
 * vertical se cortaría el motivo, que es justo lo que se viene a leer.
 */
type Novedades struct {
	Empresa Empresa
	Filas   []FilaNovedad
	Total   int    // cuántas había con esos filtros: si son más que las filas, el papel lo avisa
	Filtros string // lo filtrado dicho con palabras; vacío si no hubo filtro
	Resumen []Dato
	Importe string // la suma de lo no entregado, ya escrita
	Emitido time.Time
}

// FilaNovedad es una fila ya escrita: cada casilla con su dato y, debajo, una línea de apoyo más chica.
type FilaNovedad struct {
	Fecha               string
	Producto, Codigo    string
	NoEntregado         string
	Importe             string
	Motivo, Observacion string
	Pedido, Cliente     string
	Despacho            string
	Estado, Revision    string
	Anulada             bool
}

// GenerarNovedades es la hoja A4 apaisada del reporte.
func GenerarNovedades(n Novedades) ([]byte, error) {
	total := 0
	for pasada := 0; ; pasada++ {
		l := nuevoLienzo(anchoApaisada, altoApaisada)
		paginas := dibujarNovedades(l, n, total)
		if pasada == 1 {
			return l.bytes()
		}
		total = paginas
	}
}

func dibujarNovedades(l *lienzo, n Novedades, totalPaginas int) int {
	const margen = 1.2 / 2.54 * 72
	t := trazo{l: l, e: 1, dibujar: true}
	ancho := anchoApaisada - 2*margen
	altoPie := l.alto(serif, 7.5)
	emitido := n.Emitido.Format("02/01/2006 15:04")

	nota := "SIN FILTROS: todas las novedades vigentes."
	if n.Filtros != "" {
		nota = "FILTRADO: " + n.Filtros
	}

	pagina := 0
	pieDePagina := func() {
		texto := "Novedades de entrega · emitido " + emitido + " · Página " + strconv.Itoa(pagina) + " de " +
			strconv.Itoa(max(totalPaginas, pagina))
		l.texto(margen, altoApaisada-margen-altoPie, ancho, texto, serif, 7.5, centro)
	}
	nueva := func() (float64, float64) {
		if pagina > 0 {
			pieDePagina()
		}
		pagina++
		l.pagina(anchoApaisada, altoApaisada)
		y := margen + t.membrete(margen, margen, ancho, n.Empresa, []string{"REPORTE DE NOVEDADES", "DE ENTREGA", emitido})
		if n.Total > len(n.Filas) {
			y += 6
			y += t.anulado(margen, y, ancho, "Se muestran las primeras "+strconv.Itoa(len(n.Filas))+" de "+
				strconv.Itoa(n.Total)+". Acota con los filtros para ver el resto.")
		}
		y += 8
		y += t.datos(margen, y, ancho, n.Resumen, 6, nota)
		return y + 8, altoApaisada - margen - altoPie - 8
	}

	y, fondo := nueva()
	if len(n.Filas) == 0 {
		texto := "No hay novedades con esos filtros."
		alto := 20 + l.medir(ancho-40, texto, serif, 8) + 20
		t.caja(margen, y, ancho, alto, lineaFina, negro, "")
		t.texto(margen+20, y+20, ancho-40, texto, 8, centro)
	} else {
		t.tablaNovedades(margen, y, ancho, n, fondo, nueva)
	}
	pieDePagina()
	return pagina
}

// celdaNovedad es una casilla: el dato con su apoyo debajo, a 7.5 puntos.
type celdaNovedad struct {
	texto, apoyo string
	derecha      bool
	fuerte       bool
	anulada      bool
}

func (t trazo) altoCeldaNovedad(c celdaNovedad, w float64) float64 {
	tam := 8.0
	if c.fuerte {
		tam = 9
	}
	alto := 2.5 + t.l.medir(w-8, c.texto, serif, tam)
	if strings.TrimSpace(c.apoyo) != "" {
		alto += t.l.medir(w-8, c.apoyo, serif, 7.5)
	}
	return alto + 2.5
}

// celdaNovedad dibuja el dato y su apoyo como un bloque: el bloque se alinea en la casilla y sus renglones
// empiezan juntos, como la columna de QuestPDF.
func (t trazo) celdaNovedad(x, y, w float64, c celdaNovedad) {
	tam := 8.0
	if c.fuerte {
		tam = 9
	}
	disponible := w - 8
	hayApoyo := strings.TrimSpace(c.apoyo) != ""
	bloque := t.l.anchoTexto(c.texto, serif, tam)
	if hayApoyo {
		bloque = max(bloque, t.l.anchoTexto(c.apoyo, serif, 7.5))
	}
	bloque = min(bloque, disponible)
	bx := x + 4
	if c.derecha {
		bx = x + w - 4 - bloque
	}
	if c.anulada {
		t.l.color = anuladoRojo
	}
	cy := y + 2.5 + t.l.parrafo(bx, y+2.5, bloque+0.02, []tramo{{c.texto, tam, serif}}, izquierda, true)
	t.l.color = negro
	if hayApoyo {
		t.l.parrafo(bx, cy, bloque+0.02, []tramo{{c.apoyo, 7.5, serif}}, izquierda, true)
	}
}

// tablaNovedades dibuja la tabla con su marco, el encabezado repetido en cada hoja y el total del importe.
func (t trazo) tablaNovedades(x, y, w float64, n Novedades, fondo float64, nueva func() (float64, float64)) float64 {
	fijos := 48.0 + 105 + 62 + 62 + 78
	relativo := (w - fijos) / (1.6 + 1.5 + 1.4)
	anchos := []float64{48, 1.6 * relativo, 105, 62, 1.5 * relativo, 1.4 * relativo, 62, 78}
	titulos := []string{"FECHA", "PRODUCTO", "NO ENTREGADO", "IMPORTE", "MOTIVO", "PEDIDO / CLIENTE", "DESPACHO", "ESTADO"}

	verticales := func(arriba, abajo float64, columnas []int) {
		cx := x
		for i, a := range anchos {
			for _, c := range columnas {
				if c == i {
					t.linea(cx, arriba, cx, abajo, lineaFina, bordeTabla)
				}
			}
			cx += a
		}
	}
	todas := []int{1, 2, 3, 4, 5, 6, 7}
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
		verticales(y, y+alto, todas)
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
	for _, f := range n.Filas {
		celdas := []celdaNovedad{
			{texto: f.Fecha},
			{texto: f.Producto, apoyo: f.Codigo},
			{texto: f.NoEntregado, fuerte: true},
			{texto: f.Importe, derecha: true},
			{texto: f.Motivo, apoyo: f.Observacion},
			{texto: f.Pedido, apoyo: f.Cliente},
			{texto: f.Despacho},
			{texto: f.Estado, apoyo: f.Revision, anulada: f.Anulada},
		}
		alto := 0.0
		for i, c := range celdas {
			alto = max(alto, t.altoCeldaNovedad(c, anchos[i]))
		}
		saltar(alto)
		cx := x
		for i, c := range celdas {
			t.celdaNovedad(cx, cy, anchos[i], c)
			cx += anchos[i]
		}
		verticales(cy, cy+alto, todas)
		t.linea(x, cy+alto, x+w, cy+alto, 0.5, bordeTabla)
		cy += alto
	}

	// El total va en la propia tabla, en la misma columna que el importe.
	alto := 4 + t.l.alto(serif, 8) + 4
	saltar(alto)
	t.linea(x, cy, x+w, cy, lineaFina, bordeTabla)
	rotulo := anchos[0] + anchos[1] + anchos[2]
	t.texto(x+4, cy+4, rotulo-8, "TOTAL", 8, derecha)
	t.texto(x+rotulo+4, cy+4, anchos[3]-8, n.Importe, 8, derecha)
	t.linea(x+rotulo, cy, x+rotulo, cy+alto, lineaFina, bordeTabla)
	t.linea(x+rotulo+anchos[3], cy, x+rotulo+anchos[3], cy+alto, lineaFina, bordeTabla)
	cy += alto
	marco(inicio, cy)
	return cy
}
