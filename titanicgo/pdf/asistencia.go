package pdf

import (
	"time"
)

/*
 * AsistenciaMes es la asistencia de un mes en cuadro: una fila por empleado, una columna
 * por día y al final cuántas veces vino, llegó tarde, faltó o tuvo permiso. Va como el cuaderno de asistencia de
 * siempre, con los domingos y feriados sombreados; apaisado porque 31 días más los totales no entran de pie.
 */
type AsistenciaMes struct {
	Empresa       Empresa
	Mes           string // "DICIEMBRE 2026"
	Resumen       []Dato
	Nota          string
	Dias          []DiaAsistencia
	Filas         []FilaAsistenciaMes
	Observaciones []ObservacionAsistencia
	Emitido       time.Time
}

type DiaAsistencia struct {
	Numero, Inicial string
	Sombra          bool // domingo o feriado: no se espera marca
}

type FilaAsistenciaMes struct {
	Nombre, Cargo string
	Marcas        []string // una por día: la letra, vacío si no marcó o "—" si no trabajaba aquí
	Totales       []string // P, T, F, PM y S/M
}

type ObservacionAsistencia struct {
	Fecha, Empleado, Estado, Observacion string
}

// GenerarAsistenciaMes es la hoja A4 apaisada del cuadro.
func GenerarAsistenciaMes(a AsistenciaMes) ([]byte, error) {
	total := 0
	for pasada := 0; ; pasada++ {
		l := nuevoLienzo(anchoApaisada, altoApaisada)
		paginas := dibujarAsistenciaMes(l, a, total)
		if pasada == 1 {
			return l.bytes()
		}
		total = paginas
	}
}

func dibujarAsistenciaMes(l *lienzo, a AsistenciaMes, totalPaginas int) int {
	emitido := a.Emitido.Format("02/01/2006 15:04")
	h := personalHoja{l: l, t: trazo{l: l, e: 1, dibujar: true}, ancho: anchoApaisada, alto: altoApaisada,
		nombre: "Asistencia del mes", emitido: emitido, total: totalPaginas, relleno: 8}
	h.cabecera = func(y float64) float64 {
		y += h.t.membrete(h.margen(), y, h.util(), a.Empresa, []string{"ASISTENCIA DEL MES", a.Mes, emitido})
		y += 8
		return y + h.t.datos(h.margen(), y, h.util(), a.Resumen, 5, a.Nota)
	}
	h.nueva()
	if len(a.Filas) == 0 {
		h.vacio("Nadie trabajaba aquí en este mes.")
		return h.cerrar()
	}
	h.cuadroAsistencia(a)

	leyenda := "P presente · T tardanza · F falta · PM permiso · — no trabajaba aquí ese día · " +
		"S/M días sin marcar (lunes a sábado, sin contar feriados) · sombreados: domingos y feriados"
	alto := 4 + l.medir(h.util(), leyenda, serif, 6.5)
	if h.cy+alto > h.fondo {
		h.nueva()
	}
	h.t.texto(h.margen(), h.cy+4, h.util(), leyenda, 6.5, izquierda)
	h.cy += alto

	if len(a.Observaciones) > 0 {
		h.titulo("OBSERVACIONES")
		w := h.util()
		relativo := (w - 56 - 64) / 3.7
		tabla := personalTabla{h: &h, anchos: []float64{56, 1.2 * relativo, 64, 2.5 * relativo},
			encabezados: [][]personalEncabezado{{
				{texto: "FECHA"}, {texto: "EMPLEADO"}, {texto: "ESTADO"}, {texto: "OBSERVACIÓN"},
			}}}
		tabla.empezar()
		for _, o := range a.Observaciones {
			tabla.fila([]personalCelda{
				{texto: o.Fecha, alin: centro}, {texto: o.Empleado}, {texto: o.Estado}, {texto: o.Observacion},
			})
		}
		tabla.terminar()
	}
	return h.cerrar()
}

func (h *personalHoja) cuadroAsistencia(a AsistenciaMes) {
	totales := []string{"P", "T", "F", "PM", "S/M"}
	anchos := []float64{h.util() - 15.5*float64(len(a.Dias)) - 21*float64(len(totales))}
	arriba := []personalEncabezado{{texto: "EMPLEADO", filas: 2}}
	abajo := []personalEncabezado{}
	for _, d := range a.Dias {
		anchos = append(anchos, 15.5)
		fondo := ""
		if d.Sombra {
			fondo = cabeceraGris
		}
		arriba = append(arriba, personalEncabezado{texto: d.Numero, fondo: fondo})
		abajo = append(abajo, personalEncabezado{texto: d.Inicial, fondo: fondo})
	}
	for _, t := range totales {
		anchos = append(anchos, 21)
		arriba = append(arriba, personalEncabezado{texto: t, filas: 2})
	}
	tabla := personalTabla{h: h, anchos: anchos, encabezados: [][]personalEncabezado{arriba, abajo}}
	tabla.empezar()
	for _, f := range a.Filas {
		celdas := []personalCelda{{texto: f.Nombre, apoyo: f.Cargo, tam: 7.5}}
		for i, m := range f.Marcas {
			fondo := ""
			if a.Dias[i].Sombra {
				fondo = cabeceraGris
			}
			celdas = append(celdas, personalCelda{texto: m, alin: centro, tam: 7, fondo: fondo})
		}
		for _, t := range f.Totales {
			celdas = append(celdas, personalCelda{texto: t, alin: centro, tam: 7.5})
		}
		tabla.fila(celdas)
	}
	tabla.terminar()
}
