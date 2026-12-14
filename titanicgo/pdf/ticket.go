package pdf

import "strings"

/*
 * DocumentoTicket es el mismo documento en rollo térmico de 80 mm, el de la camioneta.
 *
 * No es el A4 estrechado: en 72 mm útiles no caben cinco columnas, así que cada línea ocupa dos renglones —qué es
 * arriba, la cuenta abajo—. El rollo no tiene páginas: el alto es el del contenido.
 */
func DocumentoTicket(d Documento) ([]byte, error) {
	const ancho = 80 * mm
	const margenV = 5 * mm
	// Primera pasada en un rollo larguísimo para saber dónde termina; la segunda, con ese alto.
	alto := 3000.0
	for pasada := 0; ; pasada++ {
		l := nuevoLienzo(ancho, alto)
		l.f.SetTitle(d.Titulo+" "+d.Numero, true)
		l.pagina(ancho, alto)
		fin := (&ticket{l: l, x: 4 * mm, w: ancho - 8*mm}).dibujar(d, margenV)
		if pasada == 1 {
			return l.bytes()
		}
		alto = fin + margenV
	}
}

type ticket struct {
	l    *lienzo
	x, w float64
	y    float64
}

func (k *ticket) texto(s string, letra string, tam float64, alin alineacion) {
	k.y += k.l.texto(k.x, k.y, k.w, s, letra, tam, alin)
}

// fila es un rótulo a la izquierda y un monto a la derecha en una columna de ancho fijo.
func (k *ticket) fila(izq string, letraIzq string, tamIzq float64, der string, letraDer string, tamDer, anchoDer float64) {
	a := k.l.texto(k.x, k.y, k.w-anchoDer, izq, letraIzq, tamIzq, izquierda)
	b := k.l.texto(k.x+k.w-anchoDer, k.y, anchoDer, der, letraDer, tamDer, derecha)
	k.y += max(a, b)
}

func (k *ticket) separador() {
	k.l.linea(k.x, k.y+0.3, k.x+k.w, k.y+0.3, 0.6, negro)
	k.y += 0.6
}

func (k *ticket) recuadro(s string, tam float64) {
	alto := k.l.medir(k.w-6, s, latoNegrita, tam) + 6
	k.l.caja(k.x, k.y, k.w, alto, 1, negro, "")
	k.l.texto(k.x+3, k.y+3, k.w-6, s, latoNegrita, tam, centro)
	k.y += alto
}

func (k *ticket) dibujar(d Documento, arriba float64) float64 {
	k.y = arriba

	// Cabecera: quién emite, qué papel es y cuándo.
	k.texto(d.Empresa.RazonSocial, latoNegrita, 10, centro)
	k.texto("RUC "+d.Empresa.Ruc, lato, 8, centro)
	if strings.TrimSpace(d.Empresa.Direccion) != "" {
		k.texto(d.Empresa.Direccion, lato, 7, centro)
	}
	if strings.TrimSpace(d.Empresa.Telefono) != "" {
		k.texto("Tel. "+d.Empresa.Telefono, lato, 7, centro)
	}
	k.y += 5
	k.texto(d.Titulo, latoNegrita, 9, centro)
	k.texto(d.Numero, latoNegrita, 11, centro)
	k.texto(d.FechaTexto(), lato, 7.5, centro)
	if d.Anulado {
		k.y += 4
		k.recuadro("ANULADO — SIN VALIDEZ", 9)
	}
	for _, aviso := range d.Avisos {
		k.y += 4
		k.recuadro(aviso, 7.5)
	}

	k.y += 4
	k.separador()
	k.y += 4

	// A quién va.
	k.texto(d.EtiquetaParte+": "+d.ParteNombre, lato, 8, izquierda)
	if strings.TrimSpace(d.ParteDocumento) != "" {
		k.texto("Doc. "+d.ParteDocumento, lato, 7.5, izquierda)
	}
	if strings.TrimSpace(d.ParteDireccion) != "" {
		k.texto(d.ParteDireccion, lato, 7.5, izquierda)
	}
	for _, dato := range d.Datos {
		k.texto(dato.Etiqueta+": "+dato.Valor, lato, 7.5, izquierda)
	}

	k.y += 4
	k.separador()
	k.y += 4

	// Cada línea en dos renglones: el nombre entero arriba y su cuenta abajo, sangrada.
	for _, ln := range d.Lineas {
		nombre := ln.Producto
		if strings.TrimSpace(ln.Presentacion) != "" {
			nombre += " (" + ln.Presentacion + ")"
		}
		k.texto(nombre, lato, 8, izquierda)
		cuenta := Juntar(" ", Cantidad(ln.Cantidad), ln.Unidad) + " x " + Monto(ln.PrecioUnitario)
		x := k.x
		k.x += 6
		k.w -= 6
		k.fila(cuenta, lato, 7.5, Monto(ln.Importe), lato, 8, 62)
		k.x = x
		k.w += 6
		k.y += 3
	}

	k.y += 3
	k.separador()
	k.y += 4

	// Totales: el desglose solo si hay IGV o exonerado; luego el total, los pagos y lo que falta.
	if d.Igv.Signo() > 0 || d.OpExonerada.Signo() > 0 {
		if d.OpGravada.Signo() > 0 {
			k.fila("OP. GRAVADA", lato, 7.5, Monto(d.OpGravada), lato, 7.5, 70)
			k.y++
		}
		if d.Igv.Signo() > 0 {
			k.fila("IGV (18%)", lato, 7.5, Monto(d.Igv), lato, 7.5, 70)
			k.y++
		}
		if d.OpExonerada.Signo() > 0 {
			k.fila("OP. EXONERADA", lato, 7.5, Monto(d.OpExonerada), lato, 7.5, 70)
			k.y++
		}
	}
	k.fila("TOTAL", latoNegrita, 11, Monto(d.Total), latoNegrita, 12, 80)
	if len(d.Pagos) > 0 {
		for _, p := range d.Pagos {
			k.y += 2
			k.fila(p.Metodo, lato, 7.5, Monto(p.Monto), lato, 7.5, 70)
		}
		if d.Saldo().Signo() > 0 {
			k.y += 3
			k.fila("SALDO PENDIENTE", latoNegrita, 9, Monto(d.Saldo()), latoNegrita, 9, 80)
		}
	}

	if strings.TrimSpace(d.Observacion) != "" {
		k.y += 5
		k.texto(d.Observacion, lato, 7, izquierda)
	}

	// Pie: el importe en letras, el QR de un comprobante y quién atendió.
	k.y += 6
	k.y += 4
	k.texto("SON: "+MontoEnLetras(d.Total), lato, 6.5, centro)
	if d.QrTexto != "" {
		k.y += 6
		lado := 34 * mm
		if png, err := CodigoQr(d.QrTexto); err == nil {
			k.l.imagen("qr", png, k.x+(k.w-lado)/2, k.y, lado, lado)
		}
		k.y += lado
		if d.Hash != "" {
			k.y += 3
			k.texto("Hash: "+d.Hash, lato, 6, centro)
		}
		if d.PieLegal != "" {
			k.y += 2
			k.texto(d.PieLegal, lato, 6, centro)
		}
	}
	if d.Usuario != "" {
		k.y += 3
		k.texto("Atendido por "+d.Usuario, lato, 6.5, centro)
		if d.UsuarioTelefono != "" {
			k.texto("Cel. "+d.UsuarioTelefono, lato, 6.5, centro)
		}
	}
	return k.y
}
