package pdf

import (
	"bytes"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/go-pdf/fpdf"
)

// Las tres letras registradas. Los A4 van todo en DejaVu Serif negrita; el ticket en Lato seminegrita y negrita.
const (
	serif       = "serif"
	lato        = "lato"
	latoNegrita = "latob"
)

// Las métricas verticales (hhea) de cada letra, en fracción del tamaño: con ellas QuestPDF decide el alto de un
// renglón y dónde cae la línea base. Copiarlas es lo que hace que los textos caigan en el mismo sitio.
var metricas = map[string]struct{ ascenso, descenso float64 }{
	serif:       {1923.0 / 2048, 483.0 / 2048},
	lato:        {1974.0 / 2000, 426.0 / 2000},
	latoNegrita: {1974.0 / 2000, 426.0 / 2000},
}

// Los colores del papel (Colores en .NET): negro puro en todo el texto, porque un gris se pierde en la térmica y
// en la fotocopia. Lo único en color es lo que le quita validez al papel.
const (
	negro        = "#000000"
	cabeceraGris = "#E5E7EB"
	anuladoRojo  = "#B91C1C"
	anuladoFondo = "#FEF2F2"
	bordeTabla   = "#363636"
	bordeRuc     = "#1E1E1E"
	blanco       = "#FFFFFF"
)

// Puntos por milímetro: todo se mide en puntos, como en QuestPDF.
const mm = 72 / 25.4

type alineacion int

const (
	izquierda alineacion = iota
	centro
	derecha
)

// tramo es un pedazo de texto con su propio tamaño (y letra), para los párrafos con rótulo y valor.
type tramo struct {
	texto string
	tam   float64
	letra string
}

// lienzo envuelve fpdf con lo que necesitan las maquetas: párrafos que se parten solos, cajas y medidas.
type lienzo struct {
	f     *fpdf.Fpdf
	letra string
	tam   float64
	color string
}

func nuevoLienzo(ancho, alto float64) *lienzo {
	f := fpdf.NewCustom(&fpdf.InitType{UnitStr: "pt", Size: fpdf.SizeType{Wd: ancho, Ht: alto}})
	f.SetMargins(0, 0, 0)
	f.SetAutoPageBreak(false, 0)
	f.SetCellMargin(0)
	f.AddUTF8FontFromBytes(serif, "", serifNegrita)
	f.AddUTF8FontFromBytes(lato, "", latoSemi)
	f.AddUTF8FontFromBytes(latoNegrita, "", latoNegritaTTF)
	f.SetCreator("Titanic D", true)
	f.SetCreationDate(time.Now())
	l := &lienzo{f: f, letra: serif, tam: 9, color: negro}
	l.fuente(serif, 9)
	return l
}

func (l *lienzo) pagina(ancho, alto float64) {
	l.f.AddPageFormat("P", fpdf.SizeType{Wd: ancho, Ht: alto})
}

func (l *lienzo) fuente(letra string, tam float64) {
	l.letra, l.tam = letra, tam
	l.f.SetFont(letra, "", tam)
}

func (l *lienzo) alto(letra string, tam float64) float64 {
	m := metricas[letra]
	return (m.ascenso + m.descenso) * tam
}

func (l *lienzo) ancho(letra string, tam float64, s string) float64 {
	l.fuente(letra, tam)
	return l.f.GetStringWidth(s)
}

func rgb(hex string) (int, int, int) {
	v, _ := strconv.ParseUint(strings.TrimPrefix(hex, "#"), 16, 32)
	return int(v >> 16 & 0xFF), int(v >> 8 & 0xFF), int(v & 0xFF)
}

// caja dibuja un rectángulo: fondo si lo hay y borde si grosor > 0.
func (l *lienzo) caja(x, y, w, h, grosor float64, borde, fondo string) {
	estilo := ""
	if fondo != "" {
		l.f.SetFillColor(rgb(fondo))
		estilo += "F"
	}
	if grosor > 0 {
		l.f.SetLineWidth(grosor)
		l.f.SetDrawColor(rgb(borde))
		estilo += "D"
	}
	if estilo != "" {
		l.f.Rect(x, y, w, h, estilo)
	}
}

func (l *lienzo) linea(x1, y1, x2, y2, grosor float64, color string) {
	l.f.SetLineWidth(grosor)
	l.f.SetDrawColor(rgb(color))
	l.f.Line(x1, y1, x2, y2)
}

// texto escribe un párrafo de una sola letra y tamaño, partido al ancho; devuelve el alto que ocupó.
func (l *lienzo) texto(x, y, w float64, s string, letra string, tam float64, alin alineacion) float64 {
	return l.parrafo(x, y, w, []tramo{{s, tam, letra}}, alin, true)
}

// medir es el alto que ocuparía ese texto, sin dibujarlo.
func (l *lienzo) medir(w float64, s string, letra string, tam float64) float64 {
	return l.parrafo(0, 0, w, []tramo{{s, tam, letra}}, izquierda, false)
}

// anchoTexto es lo que mide el renglón más largo del texto (para alinear cajas que se ajustan a su contenido).
func (l *lienzo) anchoTexto(s string, letra string, tam float64) float64 {
	mayor := 0.0
	for _, r := range strings.Split(s, "\n") {
		mayor = max(mayor, l.ancho(letra, tam, r))
	}
	return mayor
}

type palabra struct {
	texto   string
	tam     float64
	letra   string
	espacio bool // va precedida de un espacio
	salto   bool // empieza renglón nuevo
}

// parrafo parte los tramos en renglones que quepan en w, como hace QuestPDF: por los espacios, y una palabra
// más larga que el renglón se corta donde haga falta. Devuelve el alto total.
func (l *lienzo) parrafo(x, y, w float64, tramos []tramo, alin alineacion, dibujar bool) float64 {
	var palabras []palabra
	espacio := false
	for _, t := range tramos {
		var b strings.Builder
		soltar := func() {
			if b.Len() > 0 {
				palabras = append(palabras, palabra{texto: b.String(), tam: t.tam, letra: t.letra, espacio: espacio})
				b.Reset()
				espacio = false
			}
		}
		for _, c := range t.texto {
			switch c {
			case ' ':
				soltar()
				espacio = true
			case '\n':
				soltar()
				palabras = append(palabras, palabra{tam: t.tam, letra: t.letra, salto: true})
				espacio = false
			default:
				b.WriteRune(c)
			}
		}
		soltar()
	}

	type pieza struct {
		texto string
		tam   float64
		letra string
		x     float64
	}
	var renglones [][]pieza
	var actual []pieza
	usado := 0.0
	cerrar := func() {
		renglones = append(renglones, actual)
		actual, usado = nil, 0
	}
	for _, p := range palabras {
		if p.salto {
			cerrar()
			continue
		}
		ancho := l.ancho(p.letra, p.tam, p.texto)
		hueco := 0.0
		if p.espacio && len(actual) > 0 {
			hueco = l.ancho(p.letra, p.tam, " ")
		}
		if len(actual) > 0 && usado+hueco+ancho > w+0.01 {
			cerrar()
			hueco = 0
		}
		// Una palabra que sola no cabe se corta por letras.
		for ancho > w+0.01 && utf8.RuneCountInString(p.texto) > 1 {
			corte := cortar(l, p, w-usado)
			if corte == 0 {
				if len(actual) == 0 {
					corte = 1
				} else {
					cerrar()
					continue
				}
			}
			r := []rune(p.texto)
			actual = append(actual, pieza{string(r[:corte]), p.tam, p.letra, usado})
			cerrar()
			p.texto = string(r[corte:])
			ancho = l.ancho(p.letra, p.tam, p.texto)
		}
		actual = append(actual, pieza{p.texto, p.tam, p.letra, usado + hueco})
		usado += hueco + ancho
	}
	if len(actual) > 0 || len(renglones) == 0 {
		cerrar()
	}

	total := 0.0
	for _, r := range renglones {
		asc, alto := 0.0, 0.0
		fin := 0.0
		for _, p := range r {
			m := metricas[p.letra]
			asc = max(asc, m.ascenso*p.tam)
			alto = max(alto, l.alto(p.letra, p.tam))
			fin = p.x + l.ancho(p.letra, p.tam, p.texto)
		}
		if len(r) == 0 {
			alto = l.alto(tramos[0].letra, tramos[0].tam)
		}
		if dibujar {
			desplazar := 0.0
			switch alin {
			case centro:
				desplazar = (w - fin) / 2
			case derecha:
				desplazar = w - fin
			}
			l.f.SetTextColor(rgb(l.color))
			for _, p := range r {
				if p.texto == "" {
					continue
				}
				l.fuente(p.letra, p.tam)
				l.f.Text(x+desplazar+p.x, y+total+asc, p.texto)
			}
		}
		total += alto
	}
	return total
}

// cortar es cuántas letras de la palabra caben en el ancho que queda.
func cortar(l *lienzo, p palabra, disponible float64) int {
	r := []rune(p.texto)
	n := 0
	for i := 1; i <= len(r); i++ {
		if l.ancho(p.letra, p.tam, string(r[:i])) > disponible {
			break
		}
		n = i
	}
	return n
}

func (l *lienzo) imagen(nombre string, datos []byte, x, y, w, h float64) {
	opciones := fpdf.ImageOptions{ImageType: "PNG"}
	if l.f.GetImageInfo(nombre) == nil {
		l.f.RegisterImageOptionsReader(nombre, opciones, bytes.NewReader(datos))
	}
	l.f.ImageOptions(nombre, x, y, w, h, false, opciones, 0, "")
}

func (l *lienzo) bytes() ([]byte, error) {
	var b bytes.Buffer
	if err := l.f.Output(&b); err != nil {
		return nil, err
	}
	return b.Bytes(), nil
}
