package servicios

import (
	"context"
	"sort"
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

// PdfEmpleados es el padrón: los activos y, aparte, los cesados e inactivos, cada bloque por apellidos.
func PdfEmpleados(ctx context.Context) (ArchivoPdf, error) {
	lista, err := Empleados(ctx)
	if err != nil {
		return ArchivoPdf{}, err
	}
	empresa, err := pdfEmpresa(ctx)
	if err != nil {
		return ArchivoPdf{}, err
	}
	var activos, fuera []EmpleadoRespuesta
	planilla := net.DeEntero(0)
	conUsuario := 0
	for _, e := range lista {
		if e.UsuarioID != nil {
			conUsuario++
		}
		if e.Activo {
			activos = append(activos, e)
			if e.SueldoSemanal != nil {
				planilla = planilla.Mas(*e.SueldoSemanal)
			}
		} else {
			fuera = append(fuera, e)
		}
	}
	contenido, err := pdf.GenerarEmpleados(pdf.Empleados{
		Empresa: empresa,
		Activos: pdfFilasEmpleado(activos, false),
		Fuera:   pdfFilasEmpleado(fuera, true),
		Resumen: []pdf.Dato{
			{Etiqueta: "ACTIVOS", Valor: strconv.Itoa(len(activos))},
			{Etiqueta: "CESADOS E INACTIVOS", Valor: strconv.Itoa(len(fuera))},
			{Etiqueta: "CON USUARIO", Valor: strconv.Itoa(conUsuario)},
			{Etiqueta: "PLANILLA SEM.", Valor: pdf.Monto(planilla)},
		},
		Emitido: zona.ALocal(time.Now()),
	})
	if err != nil {
		return ArchivoPdf{}, err
	}
	return ArchivoPdf{Contenido: contenido, Nombre: "empleados-" + zona.Hoy().Format("2006-01-02") + ".pdf"}, nil
}

func pdfFilasEmpleado(lista []EmpleadoRespuesta, cesados bool) []pdf.FilaEmpleado {
	cultura := collate.New(language.Spanish, collate.IgnoreCase)
	sort.SliceStable(lista, func(i, j int) bool {
		if c := cultura.CompareString(lista[i].Apellidos, lista[j].Apellidos); c != 0 {
			return c < 0
		}
		return cultura.CompareString(lista[i].Nombres, lista[j].Nombres) < 0
	})
	filas := make([]pdf.FilaEmpleado, len(lista))
	for i, e := range lista {
		cuarta := pdfTextoORaya(e.Telefono)
		if cesados {
			cuarta = "Desactivado"
			if e.FechaCese != nil {
				cuarta = e.FechaCese.Format("02/01/2006")
			}
		}
		sueldo := "—"
		if e.SueldoSemanal != nil {
			sueldo = pdf.Numero(*e.SueldoSemanal)
		}
		filas[i] = pdf.FilaEmpleado{
			Documento: e.Documento, TipoDoc: e.TipoDoc,
			Nombre: e.Apellidos + ", " + e.Nombres, Puesto: pdf.Juntar(" · ", pdfTexto(e.Cargo), pdfTexto(e.Area)),
			Ingreso: pdfFechaORaya(e.FechaIngreso), TelefonoOCese: cuarta, Sueldo: sueldo,
			Usuario: pdfTextoORaya(e.Usuario),
		}
	}
	return filas
}

var asistenciaMeses = []string{"ENERO", "FEBRERO", "MARZO", "ABRIL", "MAYO", "JUNIO", "JULIO", "AGOSTO",
	"SEPTIEMBRE", "OCTUBRE", "NOVIEMBRE", "DICIEMBRE"}

var asistenciaAbrevia = map[string]string{AsistenciaPresente: "P", AsistenciaTardanza: "T", AsistenciaFalta: "F",
	AsistenciaPermiso: "PM"}

var asistenciaNombreEstado = map[string]string{AsistenciaPresente: "Presente", AsistenciaTardanza: "Tardanza",
	AsistenciaFalta: "Falta", AsistenciaPermiso: "Permiso"}

// PdfAsistencia es el cuadro del mes. Entra quien trabajaba algún día de esas fechas o tiene una marca en ellas;
// con empleadoID, solo esa persona.
func PdfAsistencia(ctx context.Context, desde, hasta time.Time, empleadoID *int64) (ArchivoPdf, error) {
	desde, hasta = AsistenciaDia(desde), AsistenciaDia(hasta)
	if hasta.Before(desde) {
		return ArchivoPdf{}, errores.Invalido("La fecha final es anterior a la inicial")
	}
	if hasta.Sub(desde) > 31*24*time.Hour {
		return ArchivoPdf{}, errores.Invalido("El reporte de asistencia es de un mes como máximo")
	}
	todas, err := Asistencias(ctx, desde, hasta, empleadoID)
	if err != nil {
		return ArchivoPdf{}, err
	}
	var marcas []AsistenciaRespuesta
	conMarca := map[int64]bool{}
	for _, m := range todas {
		if !m.Anulado {
			marcas = append(marcas, m)
			conMarca[m.EmpleadoID] = true
		}
	}
	empleados, err := AsistenciaEmpleados(ctx)
	if err != nil {
		return ArchivoPdf{}, err
	}
	var gente []EmpleadoAsistencia
	for _, e := range empleados {
		if empleadoID != nil && e.ID != *empleadoID {
			continue
		}
		enFechas := (e.Activo || e.FechaCese != nil) &&
			(e.FechaIngreso == nil || !AsistenciaDia(e.FechaIngreso.Time).After(hasta)) &&
			(e.FechaCese == nil || !AsistenciaDia(e.FechaCese.Time).Before(desde))
		if conMarca[e.ID] || enFechas {
			gente = append(gente, e)
		}
	}
	cultura := collate.New(language.Spanish, collate.IgnoreCase)
	sort.SliceStable(gente, func(i, j int) bool {
		return cultura.CompareString(gente[i].NombreCompleto, gente[j].NombreCompleto) < 0
	})

	todos, err := Feriados(ctx)
	if err != nil {
		return ArchivoPdf{}, err
	}
	feriados := map[time.Time]bool{}
	var nombresFeriados []string
	for _, f := range todos {
		dia := AsistenciaDia(f.Fecha.Time)
		if !dia.Before(desde) && !dia.After(hasta) {
			feriados[dia] = true
			nombresFeriados = append(nombresFeriados, dia.Format("02/01")+" "+f.Nombre)
		}
	}
	solo := ""
	if empleadoID != nil && len(gente) > 0 {
		solo = gente[0].NombreCompleto
	}
	empresa, err := pdfEmpresa(ctx)
	if err != nil {
		return ArchivoPdf{}, err
	}

	hoy := zona.Hoy()
	var dias []time.Time
	for d := desde; !d.After(hasta); d = d.AddDate(0, 0, 1) {
		dias = append(dias, d)
	}
	seEspera := func(d time.Time) bool { return d.Weekday() != time.Sunday && !feriados[d] }
	iniciales := []string{"D", "L", "M", "M", "J", "V", "S"}
	columnas := make([]pdf.DiaAsistencia, len(dias))
	for i, d := range dias {
		columnas[i] = pdf.DiaAsistencia{Numero: strconv.Itoa(d.Day()), Inicial: iniciales[d.Weekday()], Sombra: !seEspera(d)}
	}
	marcaDe := map[int64]map[time.Time]AsistenciaRespuesta{}
	cuenta := map[int64]map[string]int{}
	totales := map[string]int{}
	for _, m := range marcas {
		dia := AsistenciaDia(m.Fecha.Time)
		if marcaDe[m.EmpleadoID] == nil {
			marcaDe[m.EmpleadoID] = map[time.Time]AsistenciaRespuesta{}
			cuenta[m.EmpleadoID] = map[string]int{}
		}
		if _, ya := marcaDe[m.EmpleadoID][dia]; !ya {
			marcaDe[m.EmpleadoID][dia] = m
		}
		cuenta[m.EmpleadoID][m.Estado]++
		totales[m.Estado]++
	}

	filas := make([]pdf.FilaAsistenciaMes, len(gente))
	for i, e := range gente {
		trabajaba := func(d time.Time) bool {
			return (e.Activo || e.FechaCese != nil) &&
				(e.FechaIngreso == nil || !AsistenciaDia(e.FechaIngreso.Time).After(d)) &&
				(e.FechaCese == nil || !AsistenciaDia(e.FechaCese.Time).Before(d))
		}
		celdas := make([]string, len(dias))
		sinMarcar := 0
		for j, d := range dias {
			m, hay := marcaDe[e.ID][d]
			switch {
			case hay:
				celdas[j] = asistenciaAbrevia[m.Estado]
				if celdas[j] == "" {
					celdas[j] = "?"
				}
			case trabajaba(d):
				celdas[j] = ""
			default:
				celdas[j] = "—"
			}
			if !d.After(hoy) && seEspera(d) && trabajaba(d) && !hay {
				sinMarcar++
			}
		}
		c := cuenta[e.ID]
		filas[i] = pdf.FilaAsistenciaMes{Nombre: e.NombreCompleto, Cargo: pdfTexto(e.Cargo), Marcas: celdas,
			Totales: []string{strconv.Itoa(c[AsistenciaPresente]), strconv.Itoa(c[AsistenciaTardanza]),
				strconv.Itoa(c[AsistenciaFalta]), strconv.Itoa(c[AsistenciaPermiso]), strconv.Itoa(sinMarcar)}}
	}

	var conNota []AsistenciaRespuesta
	for _, m := range marcas {
		if m.Observacion != nil && strings.TrimSpace(*m.Observacion) != "" {
			conNota = append(conNota, m)
		}
	}
	cultura = collate.New(language.Spanish)
	sort.SliceStable(conNota, func(i, j int) bool {
		if !conNota[i].Fecha.Equal(conNota[j].Fecha.Time) {
			return conNota[i].Fecha.Before(conNota[j].Fecha.Time)
		}
		return cultura.CompareString(conNota[i].Empleado, conNota[j].Empleado) < 0
	})
	observaciones := make([]pdf.ObservacionAsistencia, len(conNota))
	for i, m := range conNota {
		estado, ok := asistenciaNombreEstado[m.Estado]
		if !ok {
			estado = m.Estado
		}
		observaciones[i] = pdf.ObservacionAsistencia{Fecha: m.Fecha.Format("02/01/2006"), Empleado: m.Empleado,
			Estado: estado, Observacion: *m.Observacion}
	}

	nota := ""
	if solo != "" {
		nota = "SOLO: " + solo
	}
	if len(nombresFeriados) > 0 {
		nota = pdf.Juntar(" · ", nota, "FERIADOS: "+strings.Join(nombresFeriados, ", "))
	}
	contenido, err := pdf.GenerarAsistenciaMes(pdf.AsistenciaMes{
		Empresa: empresa,
		Mes:     asistenciaMeses[desde.Month()-1] + " " + strconv.Itoa(desde.Year()),
		Resumen: []pdf.Dato{
			{Etiqueta: "EMPLEADOS", Valor: strconv.Itoa(len(gente))},
			{Etiqueta: "PRESENTES", Valor: strconv.Itoa(totales[AsistenciaPresente])},
			{Etiqueta: "TARDANZAS", Valor: strconv.Itoa(totales[AsistenciaTardanza])},
			{Etiqueta: "FALTAS", Valor: strconv.Itoa(totales[AsistenciaFalta])},
			{Etiqueta: "PERMISOS", Valor: strconv.Itoa(totales[AsistenciaPermiso])},
		},
		Nota: nota, Dias: columnas, Filas: filas, Observaciones: observaciones,
		Emitido: zona.ALocal(time.Now()),
	})
	if err != nil {
		return ArchivoPdf{}, err
	}
	nombre := "asistencia-" + desde.Format("2006-01")
	if solo != "" {
		nombre += "-" + pdfNombreArchivo(solo)
	}
	return ArchivoPdf{Contenido: contenido, Nombre: nombre + ".pdf"}, nil
}

// pdfNombreArchivo deja un nombre listo para el archivo: minúsculas, guiones en vez de lo que no es letra ni
// número y sin tildes.
func pdfNombreArchivo(texto string) string {
	var b strings.Builder
	for _, c := range strings.ToLower(strings.TrimSpace(texto)) {
		if unicode.IsLetter(c) || unicode.IsDigit(c) {
			b.WriteRune(c)
		} else {
			b.WriteRune('-')
		}
	}
	var sin strings.Builder
	for _, c := range norm.NFD.String(b.String()) {
		if !unicode.Is(unicode.Mn, c) {
			sin.WriteRune(c)
		}
	}
	return sin.String()
}

func pdfTextoORaya(s *string) string {
	if s == nil {
		return "—"
	}
	return *s
}

func pdfFechaORaya(f *net.Fecha) string {
	if f == nil {
		return "—"
	}
	return f.Format("02/01/2006")
}
