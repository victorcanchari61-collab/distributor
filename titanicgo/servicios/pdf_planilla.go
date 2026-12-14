package servicios

import (
	"context"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"

	"golang.org/x/text/collate"
	"golang.org/x/text/language"
	"golang.org/x/text/unicode/norm"

	"app/pdf"
	"app/support/errores"
	"app/support/net"
	"app/support/zona"
)

// PdfBoletasPlanilla son las boletas de pago de una planilla; con empleadoID, solo la de esa persona.
func PdfBoletasPlanilla(ctx context.Context, id int64, empleadoID *int64) (ArchivoPdf, error) {
	p, err := PlanillaObtener(ctx, id)
	if err != nil {
		return ArchivoPdf{}, err
	}
	var detalles []PlanillaDetalleRespuesta
	for _, d := range p.Detalle {
		if empleadoID == nil || d.EmpleadoID == *empleadoID {
			detalles = append(detalles, d)
		}
	}
	if len(detalles) == 0 {
		if empleadoID == nil {
			return ArchivoPdf{}, errores.Invalido("Esta planilla no tiene a nadie")
		}
		return ArchivoPdf{}, errores.Invalido("Ese empleado no está en esta planilla")
	}
	empresa, err := pdfEmpresa(ctx)
	if err != nil {
		return ArchivoPdf{}, err
	}

	papel := pdf.BoletasPlanilla{
		Empresa:  empresa,
		Recuadro: []string{"BOLETA DE PAGO", "SEMANAL", p.Desde.Format("02/01") + " al " + p.Hasta.Format("02/01/2006")},
	}
	switch p.Estado {
	case PlanillaBorrador:
		papel.Franja = "BORRADOR: esta planilla todavía no se pagó. Los montos pueden cambiar."
	case PlanillaAnulada:
		papel.Franja = "PLANILLA ANULADA: este pago se revirtió. Sin validez."
	}
	for _, d := range detalles {
		papel.Boletas = append(papel.Boletas, pdfBoleta(p, d))
	}
	contenido, err := pdf.GenerarBoletasPlanilla(papel)
	if err != nil {
		return ArchivoPdf{}, err
	}
	nombre := "boletas"
	if len(detalles) == 1 {
		nombre = "boleta-" + pdfArchivoNombre(detalles[0].Empleado)
	}
	return ArchivoPdf{Contenido: contenido, Nombre: nombre + "-" + p.Desde.Format("2006-01-02") + ".pdf"}, nil
}

func pdfBoleta(p PlanillaRespuesta, d PlanillaDetalleRespuesta) pdf.Boleta {
	documento, cargo := "—", "—"
	if d.Documento != nil {
		documento = *d.Documento
	}
	if d.Cargo != nil {
		cargo = *d.Cargo
	}
	datos := []pdf.Dato{
		{Etiqueta: "TRABAJADOR", Valor: d.Empleado},
		{Etiqueta: "DOCUMENTO", Valor: documento},
		{Etiqueta: "CARGO", Valor: cargo},
		{Etiqueta: "SEMANA", Valor: p.Desde.Format("02/01/2006") + " al " + p.Hasta.Format("02/01/2006")},
		{Etiqueta: "SUELDO SEMANAL", Valor: pdf.Monto(d.SueldoSemanal)},
	}
	if p.Estado == PlanillaPagada && p.FechaPago != nil {
		datos = append(datos, pdf.Dato{Etiqueta: "PAGADO EL", Valor: zona.ALocal(p.FechaPago.Time).Format("02/01/2006 15:04")})
	} else {
		estado := "BORRADOR"
		if p.Estado == PlanillaAnulada {
			estado = "ANULADA"
		}
		datos = append(datos, pdf.Dato{Etiqueta: "ESTADO", Valor: estado})
	}

	cero := net.DeEntero(0)
	type fila struct {
		concepto, detalle  string
		ingreso, descuento net.Decimal
	}
	nota := pdfTexto(d.NotaAjuste)
	filas := []fila{{"Sueldo semanal", "", d.SueldoSemanal, cero}}
	if d.DescuentoInasistencias.Signo() > 0 {
		filas = append(filas, fila{"Días no pagados", strconv.FormatInt(d.DiasNoPagados, 10) + " " +
			pdfDias(d.DiasNoPagados) + ": faltas, permisos o fuera de contrato", cero, d.DescuentoInasistencias})
	}
	if d.ExtraFeriados.Signo() > 0 {
		filas = append(filas, fila{"Feriados trabajados", "Se pagan doble", d.ExtraFeriados, cero})
	}
	if d.Bonos.Signo() > 0 {
		filas = append(filas, fila{"Bonos", nota, d.Bonos, cero})
	}
	if d.OtrosDescuentos.Signo() > 0 {
		filas = append(filas, fila{"Otros descuentos", nota, cero, d.OtrosDescuentos})
	}
	if d.DescuentoFaltantes.Signo() > 0 {
		filas = append(filas, fila{"Faltantes de caja", "Cierres de caja con faltante", cero, d.DescuentoFaltantes})
	}
	if d.DescuentoAdelantos.Signo() > 0 {
		detalle := ""
		if d.AdelantosSaldo.Cmp(d.DescuentoAdelantos.Decimal) > 0 {
			detalle = "Queda por descontar " + pdf.Monto(d.AdelantosSaldo.Menos(d.DescuentoAdelantos))
		}
		filas = append(filas, fila{"Adelantos", detalle, cero, d.DescuentoAdelantos})
	}

	b := pdf.Boleta{Datos: datos, Neto: pdf.Monto(d.Neto), Son: pdf.MontoEnLetras(d.Neto), Empleado: d.Empleado}
	ingresos, descuentos := net.DeEntero(0), net.DeEntero(0)
	for _, f := range filas {
		c := pdf.ConceptoBoleta{Concepto: f.concepto, Detalle: f.detalle}
		if f.ingreso.Signo() > 0 {
			c.Ingreso = pdf.Monto(f.ingreso)
		}
		if f.descuento.Signo() > 0 {
			c.Descuento = pdf.Monto(f.descuento)
		}
		b.Conceptos = append(b.Conceptos, c)
		ingresos, descuentos = ingresos.Mas(f.ingreso), descuentos.Mas(f.descuento)
	}
	b.Ingresos, b.Descuentos = pdf.Monto(ingresos), pdf.Monto(descuentos)
	if p.Estado == PlanillaBorrador && d.DiasSinMarcar > 0 {
		b.Ojo = "Ojo: " + strconv.FormatInt(d.DiasSinMarcar, 10) + " " + pdfDias(d.DiasSinMarcar) +
			" sin marcar en la asistencia se pagan como trabajados."
	}
	if d.Documento != nil {
		b.Documento = "DNI " + *d.Documento
	}
	return b
}

func pdfDias(n int64) string {
	if n == 1 {
		return "día"
	}
	return "días"
}

// PdfPlanilla es la planilla de la semana en una hoja, con la casilla de firma de cada trabajador.
func PdfPlanilla(ctx context.Context, id int64) (ArchivoPdf, error) {
	p, err := PlanillaObtener(ctx, id)
	if err != nil {
		return ArchivoPdf{}, err
	}
	empresa, err := pdfEmpresa(ctx)
	if err != nil {
		return ArchivoPdf{}, err
	}

	estado := p.Estado
	semana := p.Desde.Format("02/01") + " al " + p.Hasta.Format("02/01/2006")
	pagada, salio := "—", "—"
	if p.FechaPago != nil {
		pagada = zona.ALocal(p.FechaPago.Time).Format("02/01/2006 15:04")
	}
	if p.CuentaFinanciera != nil {
		salio = *p.CuentaFinanciera
	}
	hoja := pdf.HojaPlanilla{
		Empresa: empresa, Semana: semana, Estado: estado, Anulada: p.Estado == PlanillaAnulada,
		Resumen: []pdf.Dato{
			{Etiqueta: "EMPLEADOS", Valor: strconv.Itoa(len(p.Detalle))},
			{Etiqueta: "COSTO DE PLANILLA", Valor: pdf.Monto(p.TotalCostoLaboral)},
			{Etiqueta: "FALTANTES DESCONTADOS", Valor: pdf.Monto(p.TotalFaltantes)},
			{Etiqueta: "ADELANTOS DESCONTADOS", Valor: pdf.Monto(p.TotalAdelantos)},
			{Etiqueta: "NETO A PAGAR", Valor: pdf.Monto(p.TotalNeto)},
			{Etiqueta: "ESTADO", Valor: estado},
			{Etiqueta: "PAGADA EL", Valor: pagada},
			{Etiqueta: "SALIÓ DE", Valor: salio},
		},
		RazonSocial: empresa.RazonSocial,
		Emitido:     zona.ALocal(time.Now()),
	}
	if p.Estado == PlanillaBorrador {
		hoja.Nota = "BORRADOR: los montos pueden cambiar hasta que se pague."
	}

	filas := append([]PlanillaDetalleRespuesta(nil), p.Detalle...)
	orden := collate.New(language.Spanish, collate.IgnoreCase)
	slices.SortStableFunc(filas, func(a, b PlanillaDetalleRespuesta) int { return orden.CompareString(a.Empleado, b.Empleado) })
	sueldo, faltas, feriados, bonos, otros := net.DeEntero(0), net.DeEntero(0), net.DeEntero(0), net.DeEntero(0), net.DeEntero(0)
	for _, d := range filas {
		dias := ""
		if d.DiasNoPagados > 0 {
			dias = strconv.FormatInt(d.DiasNoPagados, 10) + " día"
			if d.DiasNoPagados != 1 {
				dias += "s"
			}
		}
		documento, cargo := "—", ""
		if d.Documento != nil {
			documento = *d.Documento
		}
		if d.Cargo != nil {
			cargo = *d.Cargo
		}
		hoja.Filas = append(hoja.Filas, pdf.FilaPlanilla{
			Empleado: d.Empleado, Cargo: cargo, Documento: documento, Sueldo: pdf.Numero(d.SueldoSemanal),
			Faltas: pdfRaya(d.DescuentoInasistencias), FaltasDias: dias, Feriados: pdfRaya(d.ExtraFeriados),
			Bonos: pdfRaya(d.Bonos), Otros: pdfRaya(d.OtrosDescuentos), Faltantes: pdfRaya(d.DescuentoFaltantes),
			Adelantos: pdfRaya(d.DescuentoAdelantos), Neto: pdf.Numero(d.Neto),
		})
		sueldo, faltas = sueldo.Mas(d.SueldoSemanal), faltas.Mas(d.DescuentoInasistencias)
		feriados, bonos, otros = feriados.Mas(d.ExtraFeriados), bonos.Mas(d.Bonos), otros.Mas(d.OtrosDescuentos)
	}
	hoja.Totales = []string{pdf.Numero(sueldo), pdfRaya(faltas), pdfRaya(feriados), pdfRaya(bonos), pdfRaya(otros),
		pdfRaya(p.TotalFaltantes), pdfRaya(p.TotalAdelantos), pdf.Numero(p.TotalNeto), ""}
	for _, d := range p.Detalle {
		if d.NotaAjuste != nil && strings.TrimSpace(*d.NotaAjuste) != "" {
			hoja.Ajustes = append(hoja.Ajustes, d.Empleado+": "+*d.NotaAjuste)
		}
	}

	contenido, err := pdf.GenerarHojaPlanilla(hoja)
	if err != nil {
		return ArchivoPdf{}, err
	}
	return ArchivoPdf{Contenido: contenido, Nombre: "planilla-" + p.Desde.Format("2006-01-02") + ".pdf"}, nil
}

// pdfRaya es un importe en su columna, o una raya si es cero: los ceros no se leen, se cuentan.
func pdfRaya(v net.Decimal) string {
	if v.IsZero() {
		return "—"
	}
	return pdf.Numero(v)
}

// pdfArchivoNombre deja un nombre apto para archivo: en minúsculas, sin tildes y con guiones en vez de lo que no
// sea letra o número.
func pdfArchivoNombre(texto string) string {
	var b strings.Builder
	for _, c := range strings.ToLower(strings.TrimSpace(texto)) {
		if unicode.IsLetter(c) || unicode.IsDigit(c) {
			b.WriteRune(c)
		} else {
			b.WriteRune('-')
		}
	}
	var limpio strings.Builder
	for _, c := range norm.NFD.String(b.String()) {
		if !unicode.Is(unicode.Mn, c) {
			limpio.WriteRune(c)
		}
	}
	return limpio.String()
}
