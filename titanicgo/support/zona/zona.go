// Package zona es la hora de Perú (UTC-5, sin horario de verano): en la base todo va en UTC, pero "hoy" y
// "este mes" se cuentan como en la calle (Models/Zona.cs en .NET).
package zona

import "time"

const peru = -5 * time.Hour

// ALocal pasa un instante UTC a la hora de Perú.
func ALocal(utc time.Time) time.Time { return utc.UTC().Add(peru) }

// AUtc pasa una hora de Perú (escrita sin zona) al instante UTC.
func AUtc(local time.Time) time.Time {
	return time.Date(local.Year(), local.Month(), local.Day(), local.Hour(), local.Minute(), local.Second(),
		local.Nanosecond(), time.UTC).Add(-peru)
}

// Hoy es la fecha de hoy en Perú, a medianoche.
func Hoy() time.Time {
	l := ALocal(time.Now())
	return time.Date(l.Year(), l.Month(), l.Day(), 0, 0, 0, 0, time.UTC)
}

// InicioDelMes es el primer día de este mes en Perú, como instante UTC.
func InicioDelMes() time.Time {
	h := Hoy()
	return AUtc(time.Date(h.Year(), h.Month(), 1, 0, 0, 0, 0, time.UTC))
}
