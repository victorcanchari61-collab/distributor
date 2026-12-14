package pdf

import (
	"strings"

	"go.laravel.com/numeric"

	"app/support/net"
)

// Monto es un importe con dos decimales y su símbolo: "S/ 1,250.00".
func Monto(v net.Decimal) string { return "S/ " + Numero(v) }

// Numero es un importe sin símbolo, para las columnas de la tabla: 1,250.00 (N2 en es-PE).
func Numero(v net.Decimal) string { return conMiles(v.Round(2), 2) }

// Cantidad no lleva decimales de adorno: 3 sacos son "3", pero medio kilo es "0.5".
func Cantidad(v net.Decimal) string {
	if v.Round(0).Equal(v.Decimal) {
		return conMiles(v.Decimal, 0)
	}
	texto := v.Round(3).String()
	if strings.Contains(texto, ".") {
		texto = strings.TrimRight(strings.TrimRight(texto, "0"), ".")
	}
	return texto
}

// conMiles escribe d con lugares decimales fijos y la coma de miles.
func conMiles(d numeric.Decimal, lugares int) string {
	texto := d.Round(lugares).String()
	signo := ""
	if strings.HasPrefix(texto, "-") {
		signo, texto = "-", texto[1:]
	}
	entero, fraccion, _ := strings.Cut(texto, ".")
	if lugares > 0 {
		fraccion = (fraccion + strings.Repeat("0", lugares))[:lugares]
	}
	var b strings.Builder
	for i, c := range entero {
		if i > 0 && (len(entero)-i)%3 == 0 {
			b.WriteByte(',')
		}
		b.WriteRune(c)
	}
	if lugares > 0 {
		return signo + b.String() + "." + fraccion
	}
	return signo + b.String()
}

// Web es la dirección como se escribe en un papel: sin "https://" ni barra final.
func Web(sitio string) string {
	limpio := strings.ToLower(strings.TrimSpace(sitio))
	for _, esquema := range []string{"https://", "http://"} {
		limpio = strings.TrimPrefix(limpio, esquema)
	}
	return strings.TrimRight(limpio, "/")
}

// Juntar une lo que tenga texto; "" si no quedó nada.
func Juntar(separador string, partes ...string) string {
	var vivas []string
	for _, p := range partes {
		if strings.TrimSpace(p) != "" {
			vivas = append(vivas, p)
		}
	}
	return strings.Join(vivas, separador)
}

// Zona es distrito, provincia y departamento sin repetir lo que se repite.
func Zona(e Empresa) string {
	var partes []string
	for _, p := range []string{e.Distrito, e.Provincia, e.Departamento} {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		repetida := false
		for _, otra := range partes {
			if strings.EqualFold(otra, p) {
				repetida = true
			}
		}
		if !repetida {
			partes = append(partes, p)
		}
	}
	return strings.Join(partes, ", ")
}

// Fijo es el importe con dos decimales y punto, sin miles: lo que lleva el QR de SUNAT.
func Fijo(v net.Decimal) string { return strings.ReplaceAll(Numero(v), ",", "") }
