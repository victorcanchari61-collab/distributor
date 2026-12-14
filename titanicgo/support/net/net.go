// Package net da a los valores de la base el mismo formato JSON que les daba el backend .NET, para que el
// panel y la app móvil reciban exactamente lo mismo venga la respuesta de Go o de .NET.
package net

import (
	"bytes"
	"database/sql/driver"
	"fmt"
	"strings"
	"time"

	"go.laravel.com/numeric"
)

// Decimal es un decimal exacto que viaja como número JSON (10.5), no como texto ("10.5") como hace
// numeric.Decimal: el front suma estos valores y con texto concatenaría.
type Decimal struct{ numeric.Decimal }

func D(s string) Decimal { return Decimal{numeric.MustParse(s)} }

func DeEntero(n int64) Decimal { return Decimal{numeric.FromInt(n)} }

func (d Decimal) MarshalJSON() ([]byte, error) { return []byte(d.String()), nil }

func (d *Decimal) UnmarshalJSON(data []byte) error {
	if bytes.Equal(data, []byte("null")) {
		return nil
	}
	return d.Decimal.UnmarshalJSON(data)
}

func (d Decimal) Value() (driver.Value, error) { return d.Decimal.Value() }

func (d *Decimal) Scan(src any) error { return d.Decimal.Scan(src) }

func (d Decimal) Mas(o Decimal) Decimal   { return Decimal{d.Add(o.Decimal)} }
func (d Decimal) Menos(o Decimal) Decimal { return Decimal{d.Sub(o.Decimal)} }
func (d Decimal) Por(o Decimal) Decimal   { return Decimal{d.Mul(o.Decimal)} }

// Fecha es un DateTime de .NET: se guarda en UTC y viaja sin zona ("2026-12-13T15:04:05.1234567"), como
// lo serializaba System.Text.Json con las fechas que EF leía de MySQL.
type Fecha struct{ time.Time }

// recienHecha marca una fecha creada en memoria con Ahora: .NET la escribía con "Z" (DateTime.UtcNow) hasta
// que se volvía a leer de la base, donde ya llega sin zona.
var recienHecha = time.FixedZone("UTC", 0)

func Ahora() Fecha { return Fecha{time.Now().In(recienHecha)} }

func (f Fecha) MarshalJSON() ([]byte, error) {
	return []byte(`"` + f.Texto() + `"`), nil
}

// Texto es la fecha como la escribía .NET: hasta siete decimales de segundo y sin ceros sobrantes.
func (f Fecha) Texto() string {
	t := f.UTC()
	base := t.Format("2006-01-02T15:04:05")
	if ns := t.Nanosecond(); ns != 0 {
		base += strings.TrimRight(fmt.Sprintf(".%07d", ns/100), "0")
	}
	if f.Location() == recienHecha {
		base += "Z"
	}
	return base
}

// UnmarshalJSON acepta lo que mandan el panel y la app: con zona ("…Z", "…-05:00") se pasa a UTC; sin zona
// se toma tal cual, igual que hacía .NET.
func (f *Fecha) UnmarshalJSON(data []byte) error {
	return f.UnmarshalText([]byte(strings.Trim(string(data), `"`)))
}

// UnmarshalText es lo que usa el binder de las peticiones (r.BindInto): sin él, se usaría el de time.Time,
// que exige zona y rechaza "2027-01-31T00:00:00".
func (f *Fecha) UnmarshalText(data []byte) error {
	texto := string(data)
	if texto == "" || texto == "null" {
		return nil
	}
	for _, formato := range []string{time.RFC3339Nano, "2006-01-02T15:04:05.9999999", "2006-01-02T15:04", "2006-01-02"} {
		if t, err := time.Parse(formato, texto); err == nil {
			f.Time = t.UTC()
			return nil
		}
	}
	return fmt.Errorf("fecha inválida: %q", texto)
}

func (f Fecha) Value() (driver.Value, error) { return f.UTC(), nil }

func (f *Fecha) Scan(src any) error {
	switch v := src.(type) {
	case time.Time:
		f.Time = v.UTC()
		return nil
	case nil:
		f.Time = time.Time{}
		return nil
	}
	return fmt.Errorf("no se puede leer %T como fecha", src)
}

// Hora es un TimeSpan de .NET guardado en una columna time: viaja como "20:00:00".
type Hora struct{ time.Duration }

func (h Hora) Texto() string {
	d := h.Duration
	return fmt.Sprintf("%02d:%02d:%02d", int(d.Hours()), int(d.Minutes())%60, int(d.Seconds())%60)
}

func (h Hora) MarshalJSON() ([]byte, error) { return []byte(`"` + h.Texto() + `"`), nil }

func (h Hora) Value() (driver.Value, error) { return h.Texto(), nil }

func (h *Hora) Scan(src any) error {
	var texto string
	switch v := src.(type) {
	case []byte:
		texto = string(v)
	case string:
		texto = v
	default:
		return fmt.Errorf("no se puede leer %T como hora", src)
	}
	var hh, mm int
	var ss float64
	if _, err := fmt.Sscanf(texto, "%d:%d:%f", &hh, &mm, &ss); err != nil {
		return fmt.Errorf("hora inválida %q: %w", texto, err)
	}
	h.Duration = time.Duration(hh)*time.Hour + time.Duration(mm)*time.Minute + time.Duration(ss*float64(time.Second))
	return nil
}

// Redondear es Math.Round de .NET con decimales: al par más cercano en el empate (16898.325 → .32,
// 1.135 → 1.14). numeric.Decimal.Round redondea alejándose del cero y daría un centavo distinto en esos casos.
func (d Decimal) Redondear(lugares int) Decimal {
	// Con menos decimales de los pedidos, Math.Round lo devuelve tal cual: no rellena con ceros (2.5 sigue 2.5).
	if d.Scale() <= lugares {
		return d
	}
	alejado := d.Round(lugares)
	paso := numeric.New(1, int32(lugares))
	if alejado.Sub(d.Decimal).Abs().Cmp(paso.Div(numeric.FromInt(2), lugares+1)) != 0 {
		return Decimal{alejado}
	}
	// Empate exacto: si el último dígito quedó par, ya está; si no, se va al par de al lado (hacia el cero).
	pasos := alejado.Div(paso, 0)
	dos := numeric.FromInt(2)
	if pasos.Div(dos, 0).Mul(dos).Equal(pasos) {
		return Decimal{alejado}
	}
	if d.Sign() > 0 {
		return Decimal{alejado.Sub(paso)}
	}
	return Decimal{alejado.Add(paso)}
}

func (d Decimal) Signo() int { return d.Sign() }
