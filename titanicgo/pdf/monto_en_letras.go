package pdf

import (
	"fmt"
	"strconv"
	"strings"

	"go.laravel.com/numeric"

	"app/support/net"
)

var (
	unidades = []string{
		"", "UNO", "DOS", "TRES", "CUATRO", "CINCO", "SEIS", "SIETE", "OCHO", "NUEVE",
		"DIEZ", "ONCE", "DOCE", "TRECE", "CATORCE", "QUINCE", "DIECISÉIS", "DIECISIETE",
		"DIECIOCHO", "DIECINUEVE", "VEINTE",
	}
	decenas  = []string{"", "", "VEINTE", "TREINTA", "CUARENTA", "CINCUENTA", "SESENTA", "SETENTA", "OCHENTA", "NOVENTA"}
	centenas = []string{
		"", "CIENTO", "DOSCIENTOS", "TRESCIENTOS", "CUATROCIENTOS", "QUINIENTOS",
		"SEISCIENTOS", "SETECIENTOS", "OCHOCIENTOS", "NOVECIENTOS",
	}
)

// MontoEnLetras es el importe con palabras, "CUARENTA Y SIETE CON 60/100 SOLES": un número se altera con un
// trazo y la letra no.
func MontoEnLetras(monto net.Decimal) string {
	abs := monto.Abs()
	entero := enteroDe(abs)
	// Se redondea antes de sacar los céntimos (Math.Round de .NET): 47.599 da 60 céntimos, como el total.
	redondo := net.Decimal{Decimal: abs}.Redondear(2)
	centimos := enteroDe(redondo.Sub(numeric.FromInt(entero)).Mul(numeric.FromInt(100)))

	letras := "CERO"
	if entero != 0 {
		letras = escribir(entero)
	}
	return fmt.Sprintf("%s CON %02d/100 SOLES", letras, centimos)
}

// enteroDe trunca hacia el cero, como decimal.Truncate.
func enteroDe(d numeric.Decimal) int64 {
	texto, _, _ := strings.Cut(d.String(), ".")
	n, _ := strconv.ParseInt(texto, 10, 64)
	return n
}

func escribir(n int64) string {
	switch {
	case n == 0:
		return ""
	case n < 1_000:
		return hasta999(int(n))
	case n < 1_000_000:
		miles, resto := n/1000, n%1000
		texto := hasta999(int(miles)) + " MIL"
		if miles == 1 {
			texto = "MIL"
		}
		if resto == 0 {
			return texto
		}
		return texto + " " + hasta999(int(resto))
	}
	millones, resto := n/1_000_000, n%1_000_000
	texto := escribir(millones) + " MILLONES"
	if millones == 1 {
		texto = "UN MILLÓN"
	}
	if resto == 0 {
		return texto
	}
	return texto + " " + escribir(resto)
}

func hasta999(n int) string {
	if n == 100 {
		return "CIEN"
	}
	var partes []string
	if c := n / 100; c > 0 {
		partes = append(partes, centenas[c])
	}
	if r := n % 100; r > 0 {
		partes = append(partes, hasta99(r))
	}
	return strings.Join(partes, " ")
}

func hasta99(n int) string {
	if n <= 20 {
		return unidades[n]
	}
	decena, unidad := n/10, n%10
	if unidad == 0 {
		return decenas[decena]
	}
	if decena == 2 {
		return "VEINTI" + unidades[unidad]
	}
	return decenas[decena] + " Y " + unidades[unidad]
}
