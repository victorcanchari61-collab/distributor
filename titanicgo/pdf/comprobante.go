package pdf

import (
	"strconv"
	"strings"
)

/*
 * El diseño de todos los papeles A4, dibujado en un solo sitio (Comprobante en .NET): el logo arriba a la
 * izquierda con el contacto debajo, el recuadro grueso a la derecha con lo que identifica el papel, los datos en
 * una caja, la tabla con sus verticales y, al pie, el importe en letras, las observaciones y el total. Todo en
 * negro, en negrita y con letra de serifa.
 *
 * La escala e multiplica los tamaños: la hoja completa va a 1 y cada mitad de la hoja de dos copias a 0.8.
 */

// lineaFina es el borde de las cajas, la tabla y los totales.
const lineaFina = 0.75

// trazo dibuja o solo mide: el mismo código sirve para saber cuánto ocupa un bloque antes de decidir si cabe.
type trazo struct {
	l       *lienzo
	e       float64
	dibujar bool
}

func (t trazo) texto(x, y, w float64, s string, tam float64, alin alineacion) float64 {
	return t.l.parrafo(x, y, w, []tramo{{s, tam * t.e, serif}}, alin, t.dibujar)
}

func (t trazo) tramos(x, y, w float64, alin alineacion, partes ...tramo) float64 {
	for i := range partes {
		partes[i].tam *= t.e
		partes[i].letra = serif
	}
	return t.l.parrafo(x, y, w, partes, alin, t.dibujar)
}

func (t trazo) caja(x, y, w, h, grosor float64, borde, fondo string) {
	if t.dibujar {
		t.l.caja(x, y, w, h, grosor, borde, fondo)
	}
}

func (t trazo) linea(x1, y1, x2, y2, grosor float64, color string) {
	if t.dibujar {
		t.l.linea(x1, y1, x2, y2, grosor, color)
	}
}

// membrete es el logo con el contacto a la izquierda y el recuadro con lo que identifica el papel a la derecha.
func (t trazo) membrete(x, y, w float64, emp Empresa, recuadro []string) float64 {
	e := t.e
	anchoCaja := 185 * e
	izq := w - anchoCaja - 10*e

	altoLogo := 62 * e
	anchoLogo := min(altoLogo*proporcionLogo, izq)
	if t.dibujar {
		t.l.imagen("logo", logo, x, y, anchoLogo, anchoLogo/proporcionLogo)
	}
	cy := y + altoLogo + 4*e
	if emp.Telefono != "" {
		cy += t.texto(x, cy, izq, "Central Telefónica: "+emp.Telefono, 9, izquierda)
	}
	correo, web := "", ""
	if emp.Email != "" {
		correo = "Email: " + strings.ToLower(emp.Email)
	}
	if emp.SitioWeb != "" {
		web = "Web: " + Web(emp.SitioWeb)
	}
	if c := Juntar(" | ", correo, web); c != "" {
		cy += t.texto(x, cy, izq, c, 9, izquierda)
	}
	if dir := Juntar(" — ", emp.Direccion, Zona(emp)); dir != "" {
		cy += t.tramos(x, cy, izq, izquierda, tramo{texto: "Dirección: ", tam: 9}, tramo{texto: dir, tam: 7.5})
	}

	// El recuadro: borde grueso, renglones centrados y separados, en el medio de sus 80 puntos.
	altoCaja := 80 * e
	cx := x + w - anchoCaja
	t.caja(cx, y, anchoCaja, altoCaja, 1.5, bordeRuc, "")
	interior := anchoCaja - 8*e
	contenido := 0.0
	for i, r := range recuadro {
		if i > 0 {
			contenido += 7 * e
		}
		contenido += t.l.medir(interior, r, serif, 11*e)
	}
	ry := y + (altoCaja-contenido)/2
	for i, r := range recuadro {
		if i > 0 {
			ry += 7 * e
		}
		ry += t.texto(cx+4*e, ry, interior, r, 11, centro)
	}

	return max(cy-y, altoCaja)
}

// anulado es la franja roja de un papel sin validez: lo único que va en color.
func (t trazo) anulado(x, y, w float64, texto string) float64 {
	alto := t.l.medir(w-8, texto, serif, 9*t.e) + 8
	t.caja(x, y, w, alto, 1, anuladoRojo, anuladoFondo)
	if t.dibujar {
		t.l.color = anuladoRojo
		t.texto(x+4, y+4, w-8, texto, 9, centro)
		t.l.color = negro
	}
	return alto
}

// datos es la caja con los datos en columnas; la nota, si hay, va debajo a todo el ancho.
func (t trazo) datos(x, y, w float64, datos []Dato, columnas int, nota string) float64 {
	e := t.e
	relleno := 3 * e
	anchoCol := (w - 2*relleno) / float64(columnas)
	cy := y + relleno
	for i := 0; i < len(datos); i += columnas {
		alto := 0.0
		for j := i; j < min(i+columnas, len(datos)); j++ {
			cx := x + relleno + float64(j-i)*anchoCol
			h := t.tramos(cx+2*e, cy+2*e, anchoCol-4*e, izquierda,
				tramo{texto: datos[j].Etiqueta + ": ", tam: 7}, tramo{texto: datos[j].Valor, tam: 7})
			alto = max(alto, h+4*e)
		}
		cy += alto
	}
	if nota != "" {
		cy += t.texto(x+relleno+2*e, cy+2*e, w-2*relleno-4*e, nota, 7, izquierda) + 4*e
	}
	cy += relleno
	t.caja(x, y, w, cy-y, lineaFina, negro, "")
	return cy - y
}

// cabecera es el membrete con RUC, tipo y número, las franjas de aviso y los datos de a quién va.
func (t trazo) cabecera(x, y, w float64, d Documento) float64 {
	e := t.e
	cy := y + t.membrete(x, y, w, d.Empresa, []string{"RUC: " + d.Empresa.Ruc, d.Titulo, "#: " + d.Numero})
	if d.Anulado {
		cy += 6 * e
		cy += t.anulado(x, cy, w, "DOCUMENTO ANULADO — SIN VALIDEZ")
	}
	for _, aviso := range d.Avisos {
		cy += 6 * e
		cy += t.anulado(x, cy, w, aviso)
	}
	// Tres columnas en la hoja entera; en la media hoja no caben.
	columnas := 2
	if e >= 1 {
		columnas = 3
	}
	cy += 8 * e
	cy += t.datos(x, cy, w, datosDe(d), columnas, "")
	return cy - y
}

func datosDe(d Documento) []Dato {
	var datos []Dato
	// Solo si hay documento: un ajuste no tiene RUC de nadie, y un "RUC/DNI: —" hace buscar lo que no existe.
	if strings.TrimSpace(d.ParteDocumento) != "" {
		datos = append(datos, Dato{"RUC/DNI", d.ParteDocumento})
	}
	datos = append(datos, Dato{strings.ToUpper(d.EtiquetaParte), d.ParteNombre})
	if strings.TrimSpace(d.ParteDireccion) != "" {
		datos = append(datos, Dato{"DIRECCIÓN", d.ParteDireccion})
	}
	if d.Usuario != "" {
		datos = append(datos, Dato{d.etiquetaUsuario(), d.Usuario})
		// Aparte del nombre: pegado a él, un nombre largo partía la línea en dos.
		if d.UsuarioTelefono != "" {
			datos = append(datos, Dato{"CEL. " + d.etiquetaUsuario(), d.UsuarioTelefono})
		}
	}
	datos = append(datos, Dato{"FECHA", d.FechaTexto()})
	// La moneda solo cuando hay importes: en una transferencia sin precios no dice nada.
	if d.Total.Signo() > 0 {
		datos = append(datos, Dato{"MONEDA", "SOLES"})
	}
	for _, dato := range d.Datos {
		datos = append(datos, Dato{strings.ToUpper(dato.Etiqueta), dato.Valor})
	}
	if strings.TrimSpace(d.ParteTelefono) != "" {
		datos = append(datos, Dato{"CELULAR", d.ParteTelefono})
	}
	return datos
}

// anchos de cada columna; 0 es la descripción, la única que crece.
func (t trazo) anchos(d Documento, w float64) []float64 {
	base := []float64{28, 55, 0, 52, 58, 66}
	if d.OcultarCodigo {
		base = []float64{28, 0, 52, 58, 66}
	}
	fijos := 0.0
	for i := range base {
		base[i] *= t.e
		fijos += base[i]
	}
	for i := range base {
		if base[i] == 0 {
			base[i] = w - fijos
		}
	}
	return base
}

// tabla dibuja las líneas del documento con el marco a todo el alto disponible. Cuando una fila no cabe antes de
// fondo, cierra el marco ahí y pide otra hoja a nueva, que devuelve dónde sigue; la cabecera de la tabla se
// repite en cada hoja. Devuelve dónde terminó el marco.
func (t trazo) tabla(x, y, w float64, d Documento, altoMinimo, fondo float64, nueva func() (float64, float64)) float64 {
	e := t.e
	anchos := t.anchos(d, w)
	titulos := []string{"ITEM"}
	if !d.OcultarCodigo {
		titulos = append(titulos, "CÓDIGO")
	}
	titulos = append(titulos, "DESCRIPCIÓN", "CANTIDAD", strings.ToUpper(d.EtiquetaImporte), "SUB TOTAL")

	encabezado := func(y float64) float64 {
		alto := 0.0
		cx := x
		for i, titulo := range titulos {
			alto = max(alto, t.texto(cx+2*e, y+3*e, anchos[i]-4*e, titulo, 7, centro)+6*e)
			cx += anchos[i]
		}
		t.linea(x, y+alto, x+w, y+alto, lineaFina, bordeTabla)
		return alto
	}
	marco := func(arriba, abajo float64) {
		t.caja(x, arriba, w, abajo-arriba, lineaFina, bordeTabla, "")
		cx := x
		for _, a := range anchos[:len(anchos)-1] {
			cx += a
			t.linea(cx, arriba, cx, abajo, lineaFina, bordeTabla)
		}
	}

	inicio := y
	primera := true
	cy := y + encabezado(y)
	for n, ln := range d.Lineas {
		celdas := []string{strconv.Itoa(n + 1)}
		if !d.OcultarCodigo {
			celdas = append(celdas, ln.Codigo)
		}
		// La presentación va entre paréntesis pegada al nombre: es parte de qué se vendió ("Atún (Caja x24)").
		descripcion := ln.Producto
		medida := ln.Presentacion
		if medida == "" {
			medida = ln.Unidad
		}
		if medida != "" {
			descripcion += " (" + medida + ")"
		}
		celdas = append(celdas, descripcion, Cantidad(ln.Cantidad), Numero(ln.PrecioUnitario), Numero(ln.Importe))
		alineaciones := make([]alineacion, len(celdas))
		for i := range alineaciones {
			alineaciones[i] = centro
		}
		alineaciones[len(celdas)-4] = izquierda

		alto := 0.0
		for i, c := range celdas {
			alto = max(alto, t.l.medir(anchos[i]-6*e, c, serif, 7.5*e)+4*e)
		}
		if cy+alto > fondo && nueva != nil {
			marco(inicio, fondo)
			primera = false
			inicio, fondo = nueva()
			cy = inicio + encabezado(inicio)
		}
		cx := x
		for i, c := range celdas {
			t.texto(cx+3*e, cy+2*e, anchos[i]-6*e, c, 7.5, alineaciones[i])
			cx += anchos[i]
		}
		cy += alto
	}
	fin := cy
	if primera {
		fin = max(cy, min(inicio+altoMinimo, fondo))
	}
	marco(inicio, fin)
	return fin
}

// pie es el importe en letras, las observaciones con el QR de un comprobante, y el recuadro de totales. Sin los
// pagos: el papel es el documento de lo vendido o comprado, no el estado de su cobro.
func (t trazo) pie(x, y, w float64, d Documento) float64 {
	e := t.e
	cy := y + 6*e
	son := t.l.medir(w-10*e, "SON: "+MontoEnLetras(d.Total), serif, 7.5*e) + 6*e
	t.caja(x, cy, w, son, lineaFina, negro, "")
	t.texto(x+5*e, cy+3*e, w-10*e, "SON: "+MontoEnLetras(d.Total), 7.5, izquierda)
	cy += son + 6*e

	anchoTotales := 185 * e
	izq := w - anchoTotales - 10*e
	altoIzq := 0.0
	if strings.TrimSpace(d.Observacion) != "" {
		altoIzq += t.tramos(x, cy, izq, izquierda, tramo{texto: "Observaciones: ", tam: 7.5}, tramo{texto: d.Observacion, tam: 7.5})
	}
	if d.QrTexto != "" {
		if altoIzq > 0 {
			altoIzq += 6 * e
		}
		lado := 70 * e
		qy := cy + altoIzq
		if t.dibujar {
			if png, err := CodigoQr(d.QrTexto); err == nil {
				t.l.imagen("qr", png, x, qy, lado, lado)
			}
		}
		tx, tw := x+lado+8*e, izq-lado-8*e
		alto := 0.0
		if d.Hash != "" {
			alto += t.l.medir(tw, "Hash: "+d.Hash, serif, 6.5*e)
		}
		if d.PieLegal != "" {
			alto += 3*e + t.l.medir(tw, d.PieLegal, serif, 6.5*e)
		}
		ty := qy + max(0, (lado-alto)/2)
		if d.Hash != "" {
			ty += t.texto(tx, ty, tw, "Hash: "+d.Hash, 6.5, izquierda)
		}
		if d.PieLegal != "" {
			t.texto(tx, ty+3*e, tw, d.PieLegal, 6.5, izquierda)
		}
		altoIzq += max(lado, alto)
	}

	// Los totales: solo la nota de venta y el comprobante traen el desglose; el total va sobre gris.
	tx := x + w - anchoTotales
	ty := cy
	fila := func(rotulo string, monto string, total bool) {
		tam := 9.0
		if total {
			tam = 10
		}
		alto := t.l.alto(serif, tam*e) + 6*e
		if total {
			t.caja(tx, ty, anchoTotales, alto, 0, "", cabeceraGris)
			t.linea(tx, ty, tx+anchoTotales, ty, lineaFina, bordeTabla)
		}
		t.texto(tx+6*e, ty+3*e, anchoTotales-80*e-12*e, rotulo, tam, derecha)
		t.linea(tx+anchoTotales-80*e, ty, tx+anchoTotales-80*e, ty+alto, lineaFina, bordeTabla)
		t.texto(tx+anchoTotales-80*e+6*e, ty+3*e, 80*e-12*e, monto, tam, derecha)
		ty += alto
	}
	if d.OpGravada.Signo() > 0 {
		fila("Op. Gravada:", Monto(d.OpGravada), false)
	}
	if d.Igv.Signo() > 0 {
		fila("IGV:", Monto(d.Igv), false)
	}
	if d.OpExonerada.Signo() > 0 {
		fila("Op. Exonerada:", Monto(d.OpExonerada), false)
	}
	fila("Total a Pagar:", Monto(d.Total), true)
	t.caja(tx, cy, anchoTotales, ty-cy, lineaFina, bordeTabla, "")

	return max(altoIzq, ty-cy) + cy - y
}

