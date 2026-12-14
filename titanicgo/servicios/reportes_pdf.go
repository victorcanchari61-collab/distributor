package servicios

import (
	"context"
	"time"

	"app/pdf"
	"app/support/zona"
)

// PdfReporteTablero es el reporte de un tablero en papel, con los mismos filtros y vista de la pantalla.
func PdfReporteTablero(ctx context.Context, tablero string, d ReporteDatos) (ArchivoPdf, error) {
	r, err := GenerarReporte(ctx, tablero, d)
	if err != nil {
		return ArchivoPdf{}, err
	}
	empresa, err := pdfEmpresa(ctx)
	if err != nil {
		return ArchivoPdf{}, err
	}

	papel := pdf.ReporteTablero{Empresa: empresa, Titulo: r.Titulo, Vista: r.Vista, ConFechas: r.ConFechas,
		Emitido: zona.ALocal(time.Now()), Totales: r.Totales.Valores()}
	for _, v := range r.Vistas {
		if v.ID == r.Vista {
			papel.Vista = v.Texto
		}
	}
	if r.ConFechas {
		papel.Desde, papel.Hasta = r.Desde.Time, r.Hasta.Time
	}
	for _, c := range r.Columnas {
		columna := pdf.ColumnaTablero{Clave: c.Clave, Titulo: c.Titulo, Tipo: c.Tipo, Destacada: c.Destacada, Ancho: c.Ancho}
		if c.Apoyo != nil {
			columna.Apoyo = *c.Apoyo
		}
		papel.Columnas = append(papel.Columnas, columna)
	}
	for _, f := range r.Filas {
		papel.Filas = append(papel.Filas, f.Valores())
	}
	for _, s := range r.Resumen {
		papel.Resumen = append(papel.Resumen, pdf.ResumenTablero{Titulo: s.Titulo, Valor: s.Valor, Tipo: s.Tipo})
	}
	for _, s := range []struct {
		origen  *string
		destino *string
	}{{r.Filtrado, &papel.Filtrado}, {r.Aviso, &papel.Aviso}, {r.Nota, &papel.Nota}} {
		if s.origen != nil {
			*s.destino = *s.origen
		}
	}

	contenido, err := pdf.GenerarReporteTablero(papel)
	if err != nil {
		return ArchivoPdf{}, err
	}
	cuando := zona.Hoy().Format("2006-01-02")
	if r.ConFechas {
		cuando = r.Desde.Format("2006-01-02") + "-al-" + r.Hasta.Format("2006-01-02")
	}
	return ArchivoPdf{Contenido: contenido, Nombre: tablero + "-" + r.Vista + "-" + cuando + ".pdf"}, nil
}
