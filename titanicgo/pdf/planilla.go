package pdf

import (
	"strconv"
	"strings"
	"time"
)

/*
 * Los papeles de la planilla semanal (BoletasPlanillaA4 y PlanillaA4 en .NET). Los montos llegan ya escritos tal
 * como los ve la pantalla: estos papeles no suman nada por su cuenta.
 */

// BoletasPlanilla son las boletas de pago de una planilla, dos por hoja con una línea para cortar: es un papel
// corto que se le da a cada uno para que firme que recibió, y una hoja por persona sería medio papel en blanco.
type BoletasPlanilla struct {
	Empresa  Empresa
	Recuadro []string // "BOLETA DE PAGO", "SEMANAL", la semana
	Franja   string   // en rojo si la planilla no está pagada: un borrador impreso no puede pasar por un pago
	Boletas  []Boleta
}

// Boleta es lo que cobró un trabajador y por qué.
type Boleta struct {
	Datos      []Dato
	Conceptos  []ConceptoBoleta
	Ingresos   string
	Descuentos string
	Neto       string
	Son        string
	Ojo        string // los días sin marcar que se pagan como trabajados, solo en borrador
	Empleado   string
	Documento  string // "DNI 12345678"; vacío si no tiene
}

// ConceptoBoleta es una fila: lo que suma va en ingresos, lo que resta en descuentos (la otra casilla vacía).
type ConceptoBoleta struct {
	Concepto, Detalle  string
	Ingreso, Descuento string
}

// altoBoleta es media hoja A4 menos los márgenes y el corte.
const altoBoleta = 372.0

// GenerarBoletasPlanilla es la hoja A4 con las boletas.
func GenerarBoletasPlanilla(b BoletasPlanilla) ([]byte, error) {
	const margen = 1 / 2.54 * 72
	l := nuevoLienzo(anchoA4, altoA4)
	t := trazo{l: l, e: 1, dibujar: true}
	ancho := anchoA4 - 2*margen
	y := 0.0
	for i, boleta := range b.Boletas {
		if i%2 == 0 {
			l.pagina(anchoA4, altoA4)
			y = margen
		}
		t.boleta(margen, y, ancho, b, boleta)
		y += altoBoleta
		if i%2 == 0 && i < len(b.Boletas)-1 {
			// Por donde se corta: la de arriba y la de abajo son de dos personas.
			y += 9
			alto := l.alto(serif, 6.5)
			texto := "cortar aquí"
			w := l.anchoTexto(texto, serif, 6.5) + 12
			medio := y + alto/2
			l.f.SetDashPattern([]float64{4, 3}, 0)
			l.linea(margen, medio, margen+(ancho-w)/2, medio, 0.5, negro)
			l.linea(margen+(ancho+w)/2, medio, margen+ancho, medio, 0.5, negro)
			l.f.SetDashPattern([]float64{}, 0)
			l.texto(margen+(ancho-w)/2+6, y, w-12, texto, serif, 6.5, centro)
			y += alto + 9
		}
	}
	return l.bytes()
}

func (t trazo) boleta(x, y, w float64, b BoletasPlanilla, d Boleta) {
	l := t.l
	chico := trazo{l: l, e: 0.8, dibujar: true}
	cy := y + chico.membrete(x, y, w, b.Empresa, b.Recuadro)
	if b.Franja != "" {
		cy += 5
		cy += t.anulado(x, cy, w, b.Franja)
	}
	cy += 6
	grande := trazo{l: l, e: 1.1, dibujar: true}
	cy += grande.datos(x, cy, w, d.Datos, 3, "")
	cy += 6
	cy += t.conceptosBoleta(x, cy, w, d)
	cy += 4
	cy += t.texto(x, cy, w, "SON: "+d.Son, 7.5, izquierda)
	if d.Ojo != "" {
		cy += 2
		t.texto(x, cy, w, d.Ojo, 7, izquierda)
	}

	// Las firmas al pie de la boleta, se acabe donde se acabe la tabla.
	mitad := w / 2
	ruc := "RUC " + b.Empresa.Ruc
	medir := trazo{l: l, e: 1}
	alto := max(medir.firmaBoleta(0, 0, mitad-30, "RECIBÍ CONFORME", d.Empleado, d.Documento),
		medir.firmaBoleta(0, 0, mitad-30, "EL EMPLEADOR", b.Empresa.RazonSocial, ruc))
	fy := y + altoBoleta - alto
	t.firmaBoleta(x, fy, mitad-30, "RECIBÍ CONFORME", d.Empleado, d.Documento)
	t.firmaBoleta(x+mitad+30, fy, mitad-30, "EL EMPLEADOR", b.Empresa.RazonSocial, ruc)
}

// firmaBoleta dibuja (o solo mide) el espacio para firmar, la línea y quién firma; devuelve el alto.
func (t trazo) firmaBoleta(x, y, w float64, titulo, nombre, documento string) float64 {
	inicio := y
	y += 28
	t.linea(x, y, x+w, y, 0.75, negro)
	y += 0.75 + 2
	y += t.texto(x, y, w, titulo, 7, centro)
	y += t.texto(x, y, w, nombre, 7, centro)
	if documento != "" {
		y += t.texto(x, y, w, documento, 6.5, centro)
	}
	return y - inicio
}

// conceptosBoleta es lo que suma y lo que resta, en dos columnas, y abajo lo que recibe, a todo el ancho y en
// grande: es lo que se viene a mirar.
func (t trazo) conceptosBoleta(x, y, w float64, d Boleta) float64 {
	l := t.l
	anchos := []float64{w - 170, 85, 85}
	cy := y

	alto := 3 + l.alto(serif, 7) + 3
	cx := x
	for i, titulo := range []string{"CONCEPTO", "INGRESOS", "DESCUENTOS"} {
		t.texto(cx+2, cy+3, anchos[i]-4, titulo, 7, centro)
		cx += anchos[i]
	}
	t.linea(x, cy+alto, x+w, cy+alto, lineaFina, bordeTabla)
	cy += alto

	for _, c := range d.Conceptos {
		alto := 2.5 + l.medir(anchos[0]-10, c.Concepto, serif, 8)
		if strings.TrimSpace(c.Detalle) != "" {
			alto += l.medir(anchos[0]-10, c.Detalle, serif, 6.5)
		}
		alto = max(alto, 2.5+l.alto(serif, 8)) + 2.5
		ty := cy + 2.5
		ty += t.texto(x+5, ty, anchos[0]-10, c.Concepto, 8, izquierda)
		if strings.TrimSpace(c.Detalle) != "" {
			t.texto(x+5, ty, anchos[0]-10, c.Detalle, 6.5, izquierda)
		}
		t.texto(x+anchos[0]+5, cy+2.5, anchos[1]-10, c.Ingreso, 8, derecha)
		t.texto(x+anchos[0]+anchos[1]+5, cy+2.5, anchos[2]-10, c.Descuento, 8, derecha)
		cy += alto
	}

	alto = 3 + l.alto(serif, 8) + 3
	t.linea(x, cy, x+w, cy, lineaFina, bordeTabla)
	t.texto(x+5, cy+3, anchos[0]-10, "TOTALES", 8, izquierda)
	t.texto(x+anchos[0]+5, cy+3, anchos[1]-10, d.Ingresos, 8, derecha)
	t.texto(x+anchos[0]+anchos[1]+5, cy+3, anchos[2]-10, d.Descuentos, 8, derecha)
	cy += alto

	alto = 4 + l.alto(serif, 10) + 4
	t.caja(x, cy, w, alto, 0, "", cabeceraGris)
	t.linea(x, cy, x+w, cy, 1.2, bordeTabla)
	t.texto(x+5, cy+4, anchos[0]+anchos[1]-10, "NETO A PAGAR", 10, izquierda)
	t.texto(x+anchos[0]+anchos[1]+5, cy+4, anchos[2]-10, d.Neto, 10, derecha)
	cy += alto

	t.caja(x, y, w, cy-y, lineaFina, bordeTabla, "")
	return cy - y
}

// HojaPlanilla es la planilla de una semana en una hoja apaisada: una fila por trabajador con cada concepto, lo
// que se le paga y una casilla para que firme al recibirlo. Es el papel del pago: las boletas son de cada
// trabajador, esta es la del negocio.
type HojaPlanilla struct {
	Empresa     Empresa
	Semana      string // "01/12 al 07/12/2026"
	Estado      string
	Anulada     bool
	Resumen     []Dato
	Nota        string
	Filas       []FilaPlanilla
	Totales     []string // sueldo, faltas, feriados, bonos, otros, faltantes, adelantos, neto
	Ajustes     []string
	RazonSocial string
	Emitido     time.Time
}

// FilaPlanilla es una fila ya escrita.
type FilaPlanilla struct {
	Empleado, Cargo    string
	Documento          string
	Sueldo             string
	Faltas, FaltasDias string
	Feriados, Bonos    string
	Otros, Faltantes   string
	Adelantos, Neto    string
}

// GenerarHojaPlanilla es la hoja A4 apaisada de la planilla.
func GenerarHojaPlanilla(h HojaPlanilla) ([]byte, error) {
	total := 0
	for pasada := 0; ; pasada++ {
		l := nuevoLienzo(anchoApaisada, altoApaisada)
		paginas := dibujarHojaPlanilla(l, h, total)
		if pasada == 1 {
			return l.bytes()
		}
		total = paginas
	}
}

func dibujarHojaPlanilla(l *lienzo, h HojaPlanilla, totalPaginas int) int {
	const margen = 1.2 / 2.54 * 72
	t := trazo{l: l, e: 1, dibujar: true}
	ancho := anchoApaisada - 2*margen
	altoPie := l.alto(serif, 7.5)
	emitido := h.Emitido.Format("02/01/2006 15:04")

	pagina := 0
	pieDePagina := func() {
		texto := "Planilla del " + h.Semana + " · emitido " + emitido + " · Página " + strconv.Itoa(pagina) + " de " +
			strconv.Itoa(max(totalPaginas, pagina))
		l.texto(margen, altoApaisada-margen-altoPie, ancho, texto, serif, 7.5, centro)
	}
	nueva := func() (float64, float64) {
		if pagina > 0 {
			pieDePagina()
		}
		pagina++
		l.pagina(anchoApaisada, altoApaisada)
		y := margen + t.membrete(margen, margen, ancho, h.Empresa, []string{"PLANILLA SEMANAL", h.Semana, h.Estado})
		if h.Anulada {
			y += 6
			y += t.anulado(margen, y, ancho, "PLANILLA ANULADA: no tiene validez.")
		}
		y += 8
		y += t.datos(margen, y, ancho, h.Resumen, 4, h.Nota)
		return y + 8, altoApaisada - margen - altoPie - 8
	}

	y, fondo := nueva()
	if len(h.Filas) == 0 {
		texto := "Esta planilla no tiene a nadie."
		alto := 20 + l.medir(ancho-40, texto, serif, 8) + 20
		t.caja(margen, y, ancho, alto, lineaFina, negro, "")
		t.texto(margen+20, y+20, ancho-40, texto, 8, centro)
		pieDePagina()
		return pagina
	}

	y = t.tablaPlanilla(margen, y, ancho, h, fondo, func() (float64, float64) {
		a, f := nueva()
		fondo = f
		return a, f
	})

	siHace := func(alto float64) {
		if y+alto > fondo {
			y, fondo = nueva()
		}
	}
	if len(h.Ajustes) > 0 {
		siHace(10 + l.alto(serif, 9) + 3)
		y += 10
		y += t.texto(margen, y, ancho, "AJUSTES A MANO", 9, izquierda) + 3
		for _, a := range h.Ajustes {
			siHace(l.medir(ancho, a, serif, 7.5))
			y += t.texto(margen, y, ancho, a, 7.5, izquierda)
		}
	}

	altoFirmas := 28 + 34 + 0.75 + 2 + 2*l.alto(serif, 7)
	siHace(altoFirmas)
	y += 28
	tercio := ancho / 3
	t.firmaHoja(margen, y, tercio-40, "ELABORADO POR", "")
	t.firmaHoja(margen+tercio+20, y, tercio-40, "REVISADO POR", "")
	t.firmaHoja(margen+2*tercio+40, y, tercio-40, "APROBADO POR", h.RazonSocial)
	pieDePagina()
	return pagina
}

func (t trazo) firmaHoja(x, y, w float64, titulo, nombre string) {
	y += 34
	t.linea(x, y, x+w, y, 0.75, negro)
	y += 0.75 + 2
	y += t.texto(x, y, w, titulo, 7, centro)
	if nombre != "" {
		t.texto(x, y, w, nombre, 7, centro)
	}
}

// celdaPlanilla es una casilla con su dato y, debajo, una línea de apoyo más chica.
type celdaPlanilla struct {
	texto, apoyo string
	alin         alineacion
	fuerte       bool
}

func (t trazo) altoCeldaPlanilla(c celdaPlanilla, w float64) float64 {
	tam := 8.0
	if c.fuerte {
		tam = 9
	}
	relleno := 4.0
	if c.alin == centro {
		relleno = 1
	}
	alto := 2.5 + t.l.medir(w-2*relleno, c.texto, serif, tam)
	if strings.TrimSpace(c.apoyo) != "" {
		alto += t.l.medir(w-2*relleno, c.apoyo, serif, 6.5)
	}
	return alto + 2.5
}

func (t trazo) celdaPlanilla(x, y, w float64, c celdaPlanilla) {
	tam := 8.0
	if c.fuerte {
		tam = 9
	}
	relleno := 4.0
	if c.alin == centro {
		relleno = 1
	}
	disponible := w - 2*relleno
	hayApoyo := strings.TrimSpace(c.apoyo) != ""
	// El dato y su apoyo van como un bloque: el bloque se alinea en la casilla y sus renglones empiezan juntos.
	bloque := t.l.anchoTexto(c.texto, serif, tam)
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
	cy := y + 2.5 + t.l.parrafo(bx, y+2.5, bloque+0.02, []tramo{{c.texto, tam, serif}}, izquierda, true)
	if hayApoyo {
		t.l.parrafo(bx, cy, bloque+0.02, []tramo{{c.apoyo, 6.5, serif}}, izquierda, true)
	}
}

// tablaPlanilla dibuja la tabla con su marco, el encabezado repetido en cada hoja y la fila de totales.
func (t trazo) tablaPlanilla(x, y, w float64, h HojaPlanilla, fondo float64, nueva func() (float64, float64)) float64 {
	fijos := []float64{18, 0, 54, 54, 62, 50, 50, 52, 52, 54, 60, 92}
	suma := 0.0
	for _, a := range fijos {
		suma += a
	}
	anchos := append([]float64(nil), fijos...)
	anchos[1] = w - suma
	titulos := []string{"N°", "EMPLEADO", "DNI", "SUELDO", "FALTAS Y PERM.", "FERIADOS", "BONOS", "OTROS DESC.",
		"FALTANTES", "ADELANTOS", "NETO", "FIRMA"}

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
		if cy+alto > fondo {
			marco(inicio, cy)
			inicio, fondo = nueva()
			cy = inicio + encabezado(inicio)
		}
	}
	for n, f := range h.Filas {
		celdas := []celdaPlanilla{
			{texto: strconv.Itoa(n + 1), alin: centro},
			{texto: f.Empleado, apoyo: f.Cargo},
			{texto: f.Documento, alin: centro},
			{texto: f.Sueldo, alin: derecha},
			{texto: f.Faltas, apoyo: f.FaltasDias, alin: derecha},
			{texto: f.Feriados, alin: derecha},
			{texto: f.Bonos, alin: derecha},
			{texto: f.Otros, alin: derecha},
			{texto: f.Faltantes, alin: derecha},
			{texto: f.Adelantos, alin: derecha},
			{texto: f.Neto, alin: derecha, fuerte: true},
		}
		// Alta a propósito: la última casilla es donde firma el trabajador al recibir su pago.
		alto := 26.0
		for i, c := range celdas {
			alto = max(alto, t.altoCeldaPlanilla(c, anchos[i]))
		}
		saltar(alto)
		cx := x
		for i, c := range celdas {
			t.celdaPlanilla(cx, cy, anchos[i], c)
			cx += anchos[i]
		}
		verticales(cy, cy+alto, 1)
		t.linea(x, cy+alto, x+w, cy+alto, 0.5, bordeTabla)
		cy += alto
	}

	alto := 4 + t.l.alto(serif, 8) + 4
	saltar(alto)
	t.linea(x, cy, x+w, cy, lineaFina, bordeTabla)
	rotulo := anchos[0] + anchos[1] + anchos[2]
	t.texto(x+4, cy+4, rotulo-8, "TOTALES", 8, derecha)
	cx := x + rotulo
	for i, total := range h.Totales {
		a := anchos[3+i]
		t.linea(cx, cy, cx, cy+alto, lineaFina, bordeTabla)
		t.texto(cx+4, cy+4, a-8, total, 8, derecha)
		cx += a
	}
	t.linea(cx, cy, cx, cy+alto, lineaFina, bordeTabla)
	cy += alto
	marco(inicio, cy)
	return cy
}
