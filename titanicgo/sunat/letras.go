package sunat

import (
	"strconv"
	"strings"
)

// Monto en letras para la leyenda 1000, como NumeroALetras::toInvoice (luecano/numero-a-letras 4.0) que usaba
// api-factu: "CIENTO DIECIOCHO CON 00/100 SOLES".

var (
	unidadesLetras = []string{"", "UNO ", "DOS ", "TRES ", "CUATRO ", "CINCO ", "SEIS ", "SIETE ", "OCHO ", "NUEVE ",
		"DIEZ ", "ONCE ", "DOCE ", "TRECE ", "CATORCE ", "QUINCE ", "DIECISÉIS ", "DIECISIETE ", "DIECIOCHO ",
		"DIECINUEVE ", "VEINTE "}
	decenasLetras  = []string{"VEINTI", "TREINTA ", "CUARENTA ", "CINCUENTA ", "SESENTA ", "SETENTA ", "OCHENTA ", "NOVENTA ", "CIEN "}
	centenasLetras = []string{"CIENTO ", "DOSCIENTOS ", "TRESCIENTOS ", "CUATROCIENTOS ", "QUINIENTOS ", "SEISCIENTOS ",
		"SETECIENTOS ", "OCHOCIENTOS ", "NOVECIENTOS "}
	acentosLetras = map[string]string{"VEINTIDOS": "VEINTIDÓS ", "VEINTITRES": "VEINTITRÉS ", "VEINTISEIS": "VEINTISÉIS "}
)

func montoEnLetras(monto float64, moneda string) string {
	texto := "SOLES"
	if moneda == "USD" {
		texto = "DÓLARES"
	}
	partes := strings.SplitN(formatoNumero(monto, 2), ".", 2)
	entero := "CERO "
	if partes[0] != "0" {
		entero = convertirNumero(partes[0])
	}
	centimos := partes[1] + "/100 "
	if entero == "" {
		return centimos + texto
	}
	return entero + " CON " + centimos + texto
}

func convertirNumero(numero string) string {
	n, err := strconv.Atoi(numero)
	if err != nil || n < 0 || n > 999999999 {
		return numero
	}
	relleno := strconv.Itoa(n)
	relleno = strings.Repeat("0", 9-len(relleno)) + relleno
	millones, miles, cientos := relleno[:3], relleno[3:6], relleno[6:]
	var b strings.Builder
	if millones == "001" {
		b.WriteString("UN MILLÓN ")
	} else if millones != "000" {
		b.WriteString(convertirGrupo(millones) + "MILLONES ")
	}
	if miles == "001" {
		b.WriteString("MIL ")
	} else if miles != "000" {
		b.WriteString(convertirGrupo(miles) + "MIL ")
	}
	if cientos == "001" {
		b.WriteString("UNO ")
	} else if cientos != "000" {
		b.WriteString(convertirGrupo(cientos) + " ")
	}
	return strings.TrimSpace(b.String())
}

func convertirGrupo(grupo string) string {
	salida := ""
	if grupo == "100" {
		salida = "CIEN "
	} else if grupo[0] != '0' {
		salida = centenasLetras[grupo[0]-'1']
	}
	k, _ := strconv.Atoi(grupo[1:])
	var unidades string
	switch {
	case k <= 20:
		unidades = unidadesLetras[k]
	case k > 30 && grupo[2] != '0':
		unidades = decenasLetras[grupo[1]-'2'] + "Y " + unidadesLetras[grupo[2]-'0']
	default:
		unidades = decenasLetras[grupo[1]-'2'] + unidadesLetras[grupo[2]-'0']
	}
	if acento, ok := acentosLetras[strings.TrimSpace(unidades)]; ok {
		return salida + acento
	}
	return salida + unidades
}
