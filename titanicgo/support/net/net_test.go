package net

import (
	"testing"

	"go.laravel.com/numeric"
)

func TestRedondearComoDotNet(t *testing.T) {
	casos := map[string]string{
		"16898.325": "16898.32", "1.135": "1.14", "1.125": "1.12", "2.5": "2.5", "3": "3",
		"-1.125": "-1.12", "-1.135": "-1.14", "1.126": "1.13", "1.1": "1.1", "0.005": "0.00", "0.015": "0.02",
	}
	for entrada, quiere := range casos {
		if got := (Decimal{numeric.MustParse(entrada)}).Redondear(2).String(); got != quiere {
			t.Errorf("Redondear(%s) = %s, quiere %s", entrada, got, quiere)
		}
	}
}

func TestFechaAceptaConYSinZona(t *testing.T) {
	casos := map[string]string{
		"2027-01-31T00:00:00": "2027-01-31T00:00:00", "2027-01-31": "2027-01-31T00:00:00",
		"2027-01-31T05:00:00Z": "2027-01-31T05:00:00", "2027-01-31T00:00:00-05:00": "2027-01-31T05:00:00",
		"2027-01-31T10:20:30.1234567": "2027-01-31T10:20:30.1234567",
	}
	for entrada, quiere := range casos {
		var f Fecha
		if err := f.UnmarshalText([]byte(entrada)); err != nil || f.Texto() != quiere {
			t.Errorf("UnmarshalText(%s) = %s, %v; quiere %s", entrada, f.Texto(), err, quiere)
		}
	}
}
