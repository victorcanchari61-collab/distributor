package pdf

import (
	"strconv"
	"strings"
	"time"
)

/*
 * Empleados es el padrón de empleados: quién trabaja hoy en el negocio y, aparte, quién ya
 * se fue. Los cesados van en su propio bloque: el papel se usa para saber con quién se cuenta.
 */
type Empleados struct {
	Empresa Empresa
	Activos []FilaEmpleado
	Fuera   []FilaEmpleado // cesados e inactivos
	Resumen []Dato
	Emitido time.Time
}

// FilaEmpleado es una fila ya escrita.
type FilaEmpleado struct {
	Documento, TipoDoc string // el tipo solo se escribe si no es DNI
	Nombre, Puesto     string
	Ingreso            string
	TelefonoOCese      string
	Sueldo             string
	Usuario            string
}

// GenerarEmpleados es la hoja A4 vertical del padrón.
func GenerarEmpleados(e Empleados) ([]byte, error) {
	total := 0
	for pasada := 0; ; pasada++ {
		l := nuevoLienzo(anchoA4, altoA4)
		paginas := dibujarEmpleados(l, e, total)
		if pasada == 1 {
			return l.bytes()
		}
		total = paginas
	}
}

func dibujarEmpleados(l *lienzo, e Empleados, totalPaginas int) int {
	emitido := e.Emitido.Format("02/01/2006 15:04")
	h := personalHoja{l: l, t: trazo{l: l, e: 1, dibujar: true}, ancho: anchoA4, alto: altoA4,
		nombre: "Padrón de empleados", emitido: emitido, total: totalPaginas, relleno: 4}
	h.cabecera = func(y float64) float64 {
		y += h.t.membrete(h.margen(), y, h.util(), e.Empresa, []string{"PADRÓN DE", "EMPLEADOS", emitido})
		y += 8
		return y + h.t.datos(h.margen(), y, h.util(), e.Resumen, 4,
			"PLANILLA SEM.: la suma de los sueldos semanales de los activos, sin descuentos ni extras.")
	}
	h.nueva()
	if len(e.Activos)+len(e.Fuera) == 0 {
		h.cy += 6
		h.vacio("Todavía no hay empleados registrados.")
		return h.cerrar()
	}
	h.titulo("ACTIVOS (" + strconv.Itoa(len(e.Activos)) + ")")
	h.tablaEmpleados(e.Activos, false)
	if len(e.Fuera) > 0 {
		h.titulo("CESADOS E INACTIVOS (" + strconv.Itoa(len(e.Fuera)) + ")")
		h.tablaEmpleados(e.Fuera, true)
	}
	return h.cerrar()
}

func (h *personalHoja) tablaEmpleados(filas []FilaEmpleado, cesados bool) {
	if len(filas) == 0 {
		h.vacio("Nadie en este grupo.")
		return
	}
	w := h.util()
	relativo := (w - (20 + 62 + 54 + 62 + 62)) / 2.6
	anchos := []float64{20, 62, 1.6 * relativo, 54, 62, 62, relativo}
	cuarta := "TELÉFONO"
	if cesados {
		cuarta = "CESE"
	}
	tabla := personalTabla{h: h, anchos: anchos, encabezados: [][]personalEncabezado{{
		{texto: "N°"}, {texto: "DOCUMENTO"}, {texto: "APELLIDOS Y NOMBRES"}, {texto: "INGRESO"}, {texto: cuarta},
		{texto: "SUELDO SEM."}, {texto: "USUARIO"},
	}}}
	tabla.empezar()
	for i, f := range filas {
		tipo := f.TipoDoc
		if tipo == "DNI" {
			tipo = ""
		}
		tabla.fila([]personalCelda{
			{texto: strconv.Itoa(i + 1), alin: centro},
			{texto: f.Documento, apoyo: tipo},
			{texto: f.Nombre, apoyo: f.Puesto},
			{texto: f.Ingreso, alin: centro},
			{texto: f.TelefonoOCese, alin: centro},
			{texto: f.Sueldo, alin: derecha},
			{texto: f.Usuario},
		})
	}
	tabla.terminar()
}

// personalHoja es la hoja de los reportes de RR. HH. (ReporteA4.Hoja): margen de 1,2 cm, la cabecera repetida en
// cada página y el pie con "Página 1 de 3".
type personalHoja struct {
	l             *lienzo
	t             trazo
	ancho, alto   float64
	nombre        string
	emitido       string
	total, pagina int
	cabecera      func(y float64) float64
	relleno       float64 // entre la cabecera y el contenido
	cy, fondo     float64
}

func (h *personalHoja) margen() float64 { return 1.2 / 2.54 * 72 }

func (h *personalHoja) util() float64 { return h.ancho - 2*h.margen() }

func (h *personalHoja) pie() {
	texto := h.nombre + " · emitido " + h.emitido + " · Página " + strconv.Itoa(h.pagina) + " de " +
		strconv.Itoa(max(h.total, h.pagina))
	altoPie := h.l.alto(serif, 7.5)
	h.l.texto(h.margen(), h.alto-h.margen()-altoPie, h.util(), texto, serif, 7.5, centro)
}

func (h *personalHoja) nueva() {
	if h.pagina > 0 {
		h.pie()
	}
	h.pagina++
	h.l.pagina(h.ancho, h.alto)
	h.cy = h.cabecera(h.margen()) + h.relleno
	h.fondo = h.alto - h.margen() - h.l.alto(serif, 7.5) - h.relleno
}

func (h *personalHoja) cerrar() int {
	h.pie()
	return h.pagina
}

// titulo es el de un bloque ("ACTIVOS (3)"); si no cabe con al menos una fila debajo, pasa a la hoja siguiente.
func (h *personalHoja) titulo(texto string) {
	alto := 10 + h.l.medir(h.util(), texto, serif, 9) + 3
	if h.cy+alto+40 > h.fondo {
		h.nueva()
	}
	h.t.texto(h.margen(), h.cy+10, h.util(), texto, 9, izquierda)
	h.cy += alto
}

// vacio es el recuadro de un reporte sin filas, para que no salga una hoja en blanco.
func (h *personalHoja) vacio(texto string) {
	w := h.util()
	alto := 20 + h.l.medir(w-40, texto, serif, 8) + 20
	if h.cy+alto > h.fondo {
		h.nueva()
	}
	h.t.caja(h.margen(), h.cy, w, alto, lineaFina, negro, "")
	h.t.texto(h.margen()+20, h.cy+20, w-40, texto, 8, centro)
	h.cy += alto
}

// personalCelda es una casilla (ReporteA4.Celda): el dato a 8 puntos y su apoyo a 6.5 debajo.
type personalCelda struct {
	texto, apoyo string
	alin         alineacion
	tam          float64 // 0 es 8
	tamApoyo     float64 // 0 es 6.5
	fondo        string
}

func (c personalCelda) margen() float64 {
	if c.alin == centro {
		return 1
	}
	return 4
}

func (c personalCelda) tamanos() (float64, float64) {
	tam, apoyo := c.tam, c.tamApoyo
	if tam == 0 {
		tam = 8
	}
	if apoyo == 0 {
		apoyo = 6.5
	}
	return tam, apoyo
}

func (t trazo) altoCeldaPersonal(c personalCelda, w float64) float64 {
	tam, tamApoyo := c.tamanos()
	disponible := w - 2*c.margen()
	alto := 2.5 + t.l.medir(disponible, c.texto, serif, tam)
	if strings.TrimSpace(c.apoyo) != "" {
		alto += t.l.medir(disponible, c.apoyo, serif, tamApoyo)
	}
	return alto + 2.5
}

func (t trazo) celdaPersonal(x, y, w, alto float64, c personalCelda) {
	if c.fondo != "" {
		t.caja(x, y, w, alto, 0, "", c.fondo)
	}
	tam, tamApoyo := c.tamanos()
	disponible := w - 2*c.margen()
	hayApoyo := strings.TrimSpace(c.apoyo) != ""
	bloque := t.l.anchoTexto(c.texto, serif, tam)
	if hayApoyo {
		bloque = max(bloque, t.l.anchoTexto(c.apoyo, serif, tamApoyo))
	}
	bloque = min(bloque, disponible)
	bx := x + c.margen()
	switch c.alin {
	case derecha:
		bx = x + w - c.margen() - bloque
	case centro:
		bx = x + (w-bloque)/2
	}
	cy := y + 2.5
	if c.texto != "" {
		cy += t.l.parrafo(bx, cy, bloque+0.02, []tramo{{c.texto, tam, serif}}, izquierda, true)
	} else {
		cy += t.l.alto(serif, tam)
	}
	if hayApoyo {
		t.l.parrafo(bx, cy, bloque+0.02, []tramo{{c.apoyo, tamApoyo, serif}}, izquierda, true)
	}
}

// personalEncabezado es una casilla de título; abarca varias columnas o las dos filas del encabezado.
type personalEncabezado struct {
	texto    string
	columnas int // 0 es 1
	filas    int // 0 es 1
	fondo    string
}

// personalTabla es la tabla de los reportes de RR. HH.: el marco, una vertical entre columnas y una línea fina
// entre filas; el encabezado se repite en cada hoja.
type personalTabla struct {
	h           *personalHoja
	anchos      []float64
	encabezados [][]personalEncabezado
	inicio      float64
}

func (p *personalTabla) x() float64 { return p.h.margen() }

func (p *personalTabla) ancho() float64 {
	w := 0.0
	for _, a := range p.anchos {
		w += a
	}
	return w
}

// encabezado dibuja las filas de títulos. Cada fila de títulos mide lo que su título más alto; la casilla que
// abarca dos filas ocupa la suma.
func (p *personalTabla) encabezado() {
	t := p.h.t
	altos := make([]float64, len(p.encabezados))
	for f, fila := range p.encabezados {
		for _, e := range fila {
			if max(e.filas, 1) == 1 {
				altos[f] = max(altos[f], 3+t.l.medir(p.anchoDe(fila, e)-4, e.texto, serif, 7)+3)
			}
		}
	}
	ocupadas := make([][]bool, len(p.encabezados))
	for f := range ocupadas {
		ocupadas[f] = make([]bool, len(p.anchos))
	}
	y := p.h.cy
	for f, fila := range p.encabezados {
		col := 0
		for _, e := range fila {
			for col < len(p.anchos) && ocupadas[f][col] {
				col++
			}
			cols, filas := max(e.columnas, 1), max(e.filas, 1)
			cx := p.x()
			for i := 0; i < col; i++ {
				cx += p.anchos[i]
			}
			w := 0.0
			for i := col; i < col+cols; i++ {
				w += p.anchos[i]
				for g := f; g < f+filas; g++ {
					ocupadas[g][i] = true
				}
			}
			alto := 0.0
			for g := f; g < f+filas; g++ {
				alto += altos[g]
			}
			if e.fondo != "" {
				t.caja(cx, y, w, alto, 0, "", e.fondo)
			}
			// Centrado a lo ancho y arriba a lo alto, también cuando abarca dos filas.
			t.texto(cx+2, y+3, w-4, e.texto, 7, centro)
			if col > 0 {
				t.linea(cx, y, cx, y+alto, lineaFina, bordeTabla)
			}
			t.linea(cx, y+alto, cx+w, y+alto, lineaFina, bordeTabla)
			col += cols
		}
		y += altos[f]
	}
	p.h.cy = y
}

func (p *personalTabla) anchoDe(fila []personalEncabezado, e personalEncabezado) float64 {
	// Para medir basta con el ancho de una columna por cada una que abarca; las de un día son todas iguales.
	w := 0.0
	col := 0
	for _, x := range fila {
		if x == e {
			for i := col; i < col+max(e.columnas, 1) && i < len(p.anchos); i++ {
				w += p.anchos[i]
			}
			return w
		}
		col += max(x.columnas, 1)
	}
	return p.anchos[0]
}

func (p *personalTabla) empezar() {
	p.inicio = p.h.cy
	p.encabezado()
}

func (p *personalTabla) marco() {
	p.h.t.caja(p.x(), p.inicio, p.ancho(), p.h.cy-p.inicio, lineaFina, bordeTabla, "")
}

func (p *personalTabla) fila(celdas []personalCelda) {
	t := p.h.t
	alto := 0.0
	for i, c := range celdas {
		alto = max(alto, t.altoCeldaPersonal(c, p.anchos[i]))
	}
	if p.h.cy+alto > p.h.fondo {
		p.marco()
		p.h.nueva()
		p.empezar()
	}
	cx := p.x()
	for i, c := range celdas {
		t.celdaPersonal(cx, p.h.cy, p.anchos[i], alto, c)
		if i > 0 {
			t.linea(cx, p.h.cy, cx, p.h.cy+alto, lineaFina, bordeTabla)
		}
		cx += p.anchos[i]
	}
	t.linea(p.x(), p.h.cy+alto, p.x()+p.ancho(), p.h.cy+alto, 0.5, bordeTabla)
	p.h.cy += alto
}

func (p *personalTabla) terminar() { p.marco() }
