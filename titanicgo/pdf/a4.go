package pdf

import (
	"strconv"
	"time"

	"app/support/zona"
)

const (
	anchoA4 = 595.28
	altoA4  = 841.89
)

/*
 * DocumentoA4 es el documento en hoja completa, para la impresora de oficina y para archivar.
 *
 * El membrete y los datos van como cabecera de página (se repiten si el documento sigue en otra hoja); la tabla
 * tiene un alto mínimo para que el importe en letras y el total caigan siempre a la misma altura, tenga el
 * documento tres líneas o treinta; y el pie va entero: si no cabe al final de la hoja, pasa a la siguiente.
 */
func DocumentoA4(d Documento) ([]byte, error) {
	// Dos pasadas: la primera cuenta las hojas para el "Página 1 de N" de la segunda.
	total := 0
	for pasada := 0; ; pasada++ {
		l := nuevoLienzo(anchoA4, altoA4)
		l.f.SetTitle(d.Titulo+" "+d.Numero, true)
		paginas := dibujarA4(l, d, total)
		if pasada == 1 {
			return l.bytes()
		}
		total = paginas
	}
}

func dibujarA4(l *lienzo, d Documento, totalPaginas int) int {
	const margen = 1.2 / 2.54 * 72
	t := trazo{l: l, e: 1, dibujar: true}
	ancho := anchoA4 - 2*margen
	altoPie := 4 + l.alto(serif, 6.5)
	emitido := zona.ALocal(time.Now().UTC()).Format("02/01/2006 15:04")

	pagina := 0
	pieDePagina := func() {
		y := altoA4 - margen - altoPie + 4
		l.texto(margen, y, ancho-110, "Emitido el "+emitido, serif, 6.5, izquierda)
		texto := "Página " + strconv.Itoa(pagina) + " de " + strconv.Itoa(max(totalPaginas, pagina))
		l.texto(anchoA4-margen-110, y, 110, texto, serif, 6.5, derecha)
	}
	nueva := func() (float64, float64) {
		if pagina > 0 {
			pieDePagina()
		}
		pagina++
		l.pagina(anchoA4, altoA4)
		arriba := margen + t.cabecera(margen, margen, ancho, d) + 6
		return arriba, altoA4 - margen - altoPie - 6
	}

	arriba, fondo := nueva()
	minimo := (170 - 10*float64(len(d.Avisos))) * mm
	y := t.tabla(margen, arriba, ancho, d, minimo, fondo, func() (float64, float64) {
		a, f := nueva()
		fondo = f
		return a, f
	})

	medir := trazo{l: l, e: 1}
	if y+medir.pie(margen, y, ancho, d) > fondo {
		y, fondo = nueva()
		y -= 6 // el pie arranca con su propio aire
	}
	t.pie(margen, y, ancho, d)
	pieDePagina()
	return pagina
}

/*
 * PedidosLote son muchos pedidos en un archivo, dos copias por hoja: cada pedido ocupa una A4 apaisada partida en
 * dos mitades iguales, el original a la izquierda y la copia a la derecha. De una impresión salen los dos papeles
 * —uno se queda el cliente y el otro vuelve firmado— y se corta la hoja por el medio.
 */
func PedidosLote(pedidos []Documento) ([]byte, error) {
	const margen = 8 * mm
	const escala = 0.8
	l := nuevoLienzo(altoA4, anchoA4)
	if len(pedidos) == 1 {
		l.f.SetTitle(pedidos[0].Titulo+" "+pedidos[0].Numero, true)
	}
	media := (altoA4 - 2*margen - 12) / 2
	for _, d := range pedidos {
		l.pagina(altoA4, anchoA4)
		for i, copia := range []bool{false, true} {
			x := margen + float64(i)*(media+12)
			dibujarMedia(trazo{l: l, e: escala, dibujar: true}, x, margen, media, d, copia)
		}
	}
	return l.bytes()
}

// dibujarMedia es el comprobante entero en una mitad, con "COPIA" arriba y fuera del recuadro para distinguir
// los dos papeles de un vistazo.
func dibujarMedia(t trazo, x, y, w float64, d Documento, copia bool) {
	e := t.e
	if copia {
		t.texto(x, y, w, "COPIA", 7, izquierda)
	}
	y += 10 * e
	y += t.cabecera(x, y, w, d)
	y += 6 * e
	y = t.tabla(x, y, w, d, 125*mm, anchoA4, nil)
	t.pie(x, y, w, d)
}
