package servicios

import (
	"context"
	"sort"
	"strconv"
	"time"

	"golang.org/x/text/collate"
	"golang.org/x/text/language"

	"app/pdf"
	"app/support/net"
	"app/support/zona"
)

// PdfAdelantos son los adelantos vigentes y descontados, con lo descontado en cada planilla. Los anulados no
// van: nunca salieron de verdad.
func PdfAdelantos(ctx context.Context) (ArchivoPdf, error) {
	filas, err := Adelantos(ctx)
	if err != nil {
		return ArchivoPdf{}, err
	}
	var lista []AdelantoRespuesta
	for _, f := range filas {
		if f.Estado == AdelantoAnulado {
			continue
		}
		a, err := Adelanto(ctx, f.ID)
		if err != nil {
			return ArchivoPdf{}, err
		}
		lista = append(lista, a)
	}
	empresa, err := pdfEmpresa(ctx)
	if err != nil {
		return ArchivoPdf{}, err
	}

	cero := net.DeEntero(0)
	monto, descontado, falta := cero, cero, cero
	deben := map[int64]bool{}
	pendientes := 0
	for _, a := range lista {
		monto, descontado, falta = monto.Mas(a.Monto), descontado.Mas(a.Descontado), falta.Mas(a.Saldo)
		if a.Estado == AdelantoPendiente {
			pendientes++
			deben[a.EmpleadoID] = true
		}
	}

	// Primero lo que todavía se debe; dentro, por trabajador y por fecha.
	orden := collate.New(language.Spanish, collate.IgnoreCase)
	sort.SliceStable(lista, func(i, j int) bool {
		pi, pj := lista[i].Estado == AdelantoPendiente, lista[j].Estado == AdelantoPendiente
		if pi != pj {
			return pi
		}
		if c := orden.CompareString(lista[i].Empleado, lista[j].Empleado); c != 0 {
			return c < 0
		}
		return lista[i].Fecha.Before(lista[j].Fecha.Time)
	})

	escritas := make([]pdf.FilaAdelanto, len(lista))
	for i, a := range lista {
		estado := "Descontado"
		if a.Estado == AdelantoPendiente {
			estado = "Por descontar"
		}
		escritas[i] = pdf.FilaAdelanto{
			Fecha:    a.Fecha.Format("02/01/2006"),
			Empleado: a.Empleado, Detalle: pdf.Juntar(" · ", pdfTexto(a.Cargo), pdfTexto(a.Observacion)),
			Monto:           pdf.Numero(a.Monto),
			ComoSeDescuenta: adelantoComoSeDescuenta(a), Descuentos: adelantoDescuentos(a),
			Cuenta:      adelantoORaya(a.CuentaFinanciera),
			Descontado:  adelantoMontoORaya(a.Descontado),
			Falta:       adelantoMontoORaya(a.Saldo),
			FaltaFuerte: a.Saldo.Signo() > 0,
			Estado:      estado,
		}
	}

	contenido, err := pdf.GenerarAdelantos(pdf.Adelantos{
		Empresa: empresa,
		Resumen: []pdf.Dato{
			{Etiqueta: "POR DESCONTAR", Valor: strconv.Itoa(pendientes)},
			{Etiqueta: "TRABAJADORES QUE DEBEN", Valor: strconv.Itoa(len(deben))},
			{Etiqueta: "ENTREGADO", Valor: pdf.Monto(monto)},
			{Etiqueta: "DESCONTADO", Valor: pdf.Monto(descontado)},
			{Etiqueta: "FALTA DESCONTAR", Valor: pdf.Monto(falta)},
		},
		Filas:   escritas,
		Totales: [3]string{pdf.Numero(monto), pdf.Numero(descontado), pdf.Numero(falta)},
		Emitido: zona.ALocal(time.Now()),
	})
	if err != nil {
		return ArchivoPdf{}, err
	}
	return ArchivoPdf{Contenido: contenido, Nombre: "adelantos-" + zona.Hoy().Format("2006-01-02") + ".pdf"}, nil
}

// adelantoComoSeDescuenta: "Todo de una vez, en la semana del 12/10" o "S/ 100.00 por semana, desde la del 12/10".
func adelantoComoSeDescuenta(a AdelantoRespuesta) string {
	semana := a.DescontarDesde.Format("02/01")
	if a.CuotaSemanal != nil && a.CuotaSemanal.Signo() > 0 {
		return pdf.Monto(*a.CuotaSemanal) + " por semana, desde la del " + semana
	}
	return "Todo de una vez, en la semana del " + semana
}

// adelantoDescuentos es lo descontado en cada planilla: "Descontado: semana del 12/10: S/ 60.00 · …".
func adelantoDescuentos(a AdelantoRespuesta) string {
	if len(a.Descuentos) == 0 {
		return ""
	}
	descuentos := append([]AdelantoDescuento(nil), a.Descuentos...)
	sort.SliceStable(descuentos, func(i, j int) bool { return descuentos[i].Desde.Before(descuentos[j].Desde.Time) })
	partes := make([]string, len(descuentos))
	for i, d := range descuentos {
		partes[i] = "semana del " + d.Desde.Format("02/01") + ": " + pdf.Monto(d.Monto)
	}
	texto := "Descontado: " + partes[0]
	for _, p := range partes[1:] {
		texto += " · " + p
	}
	return texto
}

// adelantoMontoORaya: los ceros no se leen, se cuentan.
func adelantoMontoORaya(v net.Decimal) string {
	if v.Signo() == 0 {
		return "—"
	}
	return pdf.Numero(v)
}

func adelantoORaya(s *string) string {
	if s == nil {
		return "—"
	}
	return *s
}
