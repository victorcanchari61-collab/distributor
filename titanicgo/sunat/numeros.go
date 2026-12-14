package sunat

import (
	"math"
	"strconv"
	"strings"
)

// Los montos se calculan en float64, igual que en PHP, para que cada cifra del XML salga idéntica a la de Greenter.
// Son variables y no constantes para que las operaciones se hagan en float64 en tiempo de ejecución, como en PHP.
var (
	tasaIGV    = 0.18
	divisorIGV = 1.18
)

// numeroPHP es la conversión de un float a texto de PHP ((string)$f), que usa precision=14: 14 cifras
// significativas sin ceros a la derecha (11.8 / 1.18 → "10").
func numeroPHP(f float64) string {
	if f == 0 {
		return "0"
	}
	return strconv.FormatFloat(f, 'g', 14, 64)
}

// formatoNumero es number_format de PHP (punto decimal, sin separador de miles): redondeo "half up" sobre el valor ya redondeado a 15
// cifras significativas, que es lo que hace el pre-redondeo de PHP (1.005 → 1.01).
func formatoNumero(f float64, decimales int) string {
	if math.IsNaN(f) || math.IsInf(f, 0) {
		return strconv.FormatFloat(f, 'f', decimales, 64)
	}
	negativo := f < 0
	mantisa, exp := digitosSignificativos(math.Abs(f))
	// mantisa son 15 dígitos d1d2...d15 con valor 0.d1d2... × 10^exp
	entero, frac := "", ""
	if exp > 0 {
		if exp >= len(mantisa) {
			entero = mantisa + strings.Repeat("0", exp-len(mantisa))
		} else {
			entero, frac = mantisa[:exp], mantisa[exp:]
		}
	} else {
		frac = strings.Repeat("0", -exp) + mantisa
	}
	if entero == "" {
		entero = "0"
	}
	if len(frac) < decimales+1 {
		frac += strings.Repeat("0", decimales+1-len(frac))
	}
	digitos := []byte(entero + frac[:decimales])
	if frac[decimales] >= '5' {
		i := len(digitos) - 1
		for ; i >= 0; i-- {
			if digitos[i] == '9' {
				digitos[i] = '0'
				continue
			}
			digitos[i]++
			break
		}
		if i < 0 {
			digitos = append([]byte{'1'}, digitos...)
		}
	}
	s := string(digitos)
	ent, dec := s[:len(s)-decimales], s[len(s)-decimales:]
	ent = strings.TrimLeft(ent, "0")
	if ent == "" {
		ent = "0"
	}
	out := ent
	if decimales > 0 {
		out += "." + dec
	}
	if negativo && strings.Trim(out, "0.") != "" {
		out = "-" + out
	}
	return out
}

func digitosSignificativos(f float64) (string, int) {
	if f == 0 {
		return "0", 1
	}
	e := strconv.FormatFloat(f, 'e', 14, 64) // d.dddddddddddddde±XX
	partes := strings.SplitN(e, "e", 2)
	exp, _ := strconv.Atoi(partes[1])
	return strings.Replace(partes[0], ".", "", 1), exp + 1
}

// formatoLimite es el filtro n_format_limit de Greenter: deja el número como está salvo que tenga más decimales que
// el límite.
func formatoLimite(f float64, decimales int) string {
	s := numeroPHP(f)
	if i := strings.IndexByte(s, '.'); i >= 0 && len(s)-i-1 > decimales {
		return formatoNumero(f, decimales)
	}
	return s
}

func monto(f float64) string { return formatoNumero(f, 2) }
