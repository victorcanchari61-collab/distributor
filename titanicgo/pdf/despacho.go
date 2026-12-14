package pdf

import (
	"strconv"
	"strings"
)

/*
 * Los papeles del camión (DetalleClientesA4 y CargaDespachoA4 en .NET): el detalle por cliente con el que sale el
 * repartidor y cuadra la cobranza, y el reporte de carga con lo que hay que subir.
 *
 * Los dos son una A4 vertical con el membrete y los datos del despacho arriba (se repiten en cada hoja), una tabla
 * sin rejilla —solo el marco, las verticales y la raya bajo la cabecera, que es un papel de muchas hojas y la tinta
 * se nota— y al pie el número del despacho con la página.
 */

// DespachoPapel es lo que tienen en común los papeles del despacho.
type DespachoPapel struct {
	Empresa   Empresa
	Recuadro  []string // lo que va en el recuadro: "DETALLE POR CLIENTE", "CAMIÓN 1", "#: DP-0001"
	Numero    string
	Anulado   bool
	Datos     []Dato
	Filtrado  *string // la nota bajo los datos; nil, no va (vacía sí: se filtró por algo que no está)
	Bloques   []BloqueDespacho
	SinFilas  string // el aviso cuando no hay bloques
	Columnas  []ColumnaDespacho
	ConTitulo bool // cada bloque lleva su título ("MERCADO 7") encima
}

type ColumnaDespacho struct {
	Titulo string
	Ancho  float64 // 0 es el resto del ancho
	Alin   alineacion
}

// CeldaDespacho es el texto de una casilla; Fuerte lo escribe a 9 en vez de 8.
type CeldaDespacho struct {
	Texto  string
	Fuerte bool
}

// BloqueDespacho es una tabla: sus filas y, si hay, el total al pie (rótulo bajo las columnas de la izquierda y la
// cifra en la última).
type BloqueDespacho struct {
	Titulo      string
	Filas       [][]CeldaDespacho
	RotuloTotal string
	Total       string
}

// Alineaciones de las columnas, para quien arma el papel fuera del paquete.
const (
	AlinIzquierda = izquierda
	AlinCentro    = centro
	AlinDerecha   = derecha
)

// GenerarDespacho dibuja el papel; dos pasadas, como el resto, para el "Página 1 de N".
func GenerarDespacho(p DespachoPapel) ([]byte, error) {
	total := 0
	for pasada := 0; ; pasada++ {
		l := nuevoLienzo(anchoA4, altoA4)
		paginas := dibujarDespacho(l, p, total)
		if pasada == 1 {
			return l.bytes()
		}
		total = paginas
	}
}

func dibujarDespacho(l *lienzo, p DespachoPapel, totalPaginas int) int {
	const margen = 1.2 / 2.54 * 72
	t := trazo{l: l, e: 1, dibujar: true}
	ancho := anchoA4 - 2*margen
	altoPie := l.alto(serif, 7.5)

	pagina := 0
	pieDePagina := func() {
		texto := p.Numero + " · Página " + strconv.Itoa(pagina) + " de " + strconv.Itoa(max(totalPaginas, pagina))
		l.texto(margen, altoA4-margen-altoPie, ancho, texto, serif, 7.5, centro)
	}
	nueva := func() (float64, float64) {
		if pagina > 0 {
			pieDePagina()
		}
		pagina++
		l.pagina(anchoA4, altoA4)
		y := margen + t.membrete(margen, margen, ancho, p.Empresa, p.Recuadro)
		if p.Anulado {
			y += 6
			y += t.anulado(margen, y, ancho, "DESPACHO ANULADO — SIN VALIDEZ")
		}
		y += 8
		nota := ""
		if p.Filtrado != nil {
			nota = "FILTRADO: " + *p.Filtrado
		}
		y += t.datos(margen, y, ancho, p.Datos, 3, nota)
		return y + 8, altoA4 - margen - altoPie - 8
	}

	y, fondo := nueva()
	if len(p.Bloques) == 0 {
		alto := 20 + l.medir(ancho-40, p.SinFilas, serif, 8) + 20
		t.caja(margen, y, ancho, alto, lineaFina, negro, "")
		t.texto(margen+20, y+20, ancho-40, p.SinFilas, 8, centro)
	}
	for i, b := range p.Bloques {
		if p.ConTitulo {
			// El aire entre mercados va también arriba de la hoja cuando el mercado empieza en una nueva.
			aire := 0.0
			if i > 0 {
				aire = 10
			}
			alto := l.medir(ancho, b.Titulo, serif, 10) + 3
			if y+aire+alto > fondo {
				y, fondo = nueva()
			}
			y += aire
			y += t.texto(margen, y, ancho, b.Titulo, 10, izquierda) + 3
		}
		y = t.tablaDespacho(margen, y, ancho, p.Columnas, b, fondo, func() (float64, float64) {
			a, f := nueva()
			fondo = f
			return a, f
		})
	}
	pieDePagina()
	return pagina
}

// tablaDespacho dibuja una tabla con el marco, las verticales de cada casilla y la cabecera repetida en cada hoja.
func (t trazo) tablaDespacho(x, y, w float64, columnas []ColumnaDespacho, b BloqueDespacho, fondo float64,
	nueva func() (float64, float64)) float64 {
	anchos := make([]float64, len(columnas))
	fijos, relativas := 0.0, 0
	for i, c := range columnas {
		anchos[i] = c.Ancho
		if c.Ancho > 0 {
			fijos += c.Ancho
		} else {
			relativas++
		}
	}
	for i := range anchos {
		if anchos[i] == 0 && relativas > 0 {
			anchos[i] = (w - fijos) / float64(relativas)
		}
	}
	verticales := func(arriba, abajo float64) {
		cx := x
		for i, a := range anchos {
			if i > 0 {
				t.linea(cx, arriba, cx, abajo, lineaFina, bordeTabla)
			}
			cx += a
		}
	}
	encabezado := func(y float64) float64 {
		alto := 0.0
		for i, c := range columnas {
			alto = max(alto, 3+t.l.medir(anchos[i]-4, c.Titulo, serif, 7)+3)
		}
		cx := x
		for i, c := range columnas {
			t.texto(cx+2, y+3, anchos[i]-4, c.Titulo, 7, centro)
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
		if cy+alto > fondo && nueva != nil {
			marco(inicio, cy)
			inicio, fondo = nueva()
			cy = inicio + encabezado(inicio)
		}
	}
	for _, fila := range b.Filas {
		alto := 0.0
		for i, c := range fila {
			alto = max(alto, 2.5+t.l.medir(anchos[i]-8, c.Texto, serif, tamCelda(c))+2.5)
		}
		saltar(alto)
		cx := x
		for i, c := range fila {
			t.texto(cx+4, cy+2.5, anchos[i]-8, c.Texto, tamCelda(c), columnas[i].Alin)
			cx += anchos[i]
		}
		verticales(cy, cy+alto)
		cy += alto
	}
	if b.RotuloTotal != "" {
		rotulo := 0.0
		for _, a := range anchos[:len(anchos)-1] {
			rotulo += a
		}
		ultimo := anchos[len(anchos)-1]
		alto := max(4+t.l.medir(rotulo-8, b.RotuloTotal, serif, 8)+4, 4+t.l.medir(ultimo-8, b.Total, serif, 9)+4)
		saltar(alto)
		t.linea(x, cy, x+w, cy, lineaFina, bordeTabla)
		t.texto(x+4, cy+4, rotulo-8, b.RotuloTotal, 8, derecha)
		t.linea(x+rotulo, cy, x+rotulo, cy+alto, lineaFina, bordeTabla)
		t.texto(x+rotulo+4, cy+4, ultimo-8, b.Total, 9, derecha)
		cy += alto
	}
	marco(inicio, cy)
	return cy
}

func tamCelda(c CeldaDespacho) float64 {
	if c.Fuerte {
		return 9
	}
	return 8
}

// JuntarFiltros une lo filtrado como lo lee quien carga: "Mercado 1, 7   ·   Bolsas".
func JuntarFiltros(partes []string) string { return strings.Join(partes, Separador) }

// Separador es "   ·   " como en .NET. El párrafo junta los espacios seguidos en uno, así que los de adentro van
// sin quiebre: miden lo mismo y el renglón todavía puede partirse en los de afuera.
const Separador = " \u00a0\u00a0·\u00a0\u00a0 "
