package servicios

import (
	"context"
	"encoding/json"
	"strconv"
	"strings"
	"time"

	"app/pdf"
	"app/support/errores"
	"app/support/net"
	"app/support/zona"
)

// PdfNovedades es el reporte de novedades de entrega con los mismos filtros y el mismo orden de la pantalla. Los
// filtros llegan como el JSON de la consulta de la tabla en un solo parámetro.
func PdfNovedades(ctx context.Context, consultaJSON string) (ArchivoPdf, error) {
	c := NuevaConsultaTabla()
	if strings.TrimSpace(consultaJSON) != "" {
		var leida *ConsultaTabla
		if err := json.Unmarshal([]byte(consultaJSON), &leida); err != nil {
			return ArchivoPdf{}, errores.Invalido("Los filtros del reporte no se entienden.")
		}
		if leida != nil {
			c = *leida
		}
	}
	// Sin tope de página: el papel es todo lo que ve el filtro, no un trozo.
	filas, total, err := ExportarNovedades(ctx, c)
	if err != nil {
		return ArchivoPdf{}, err
	}
	empresa, err := pdfEmpresa(ctx)
	if err != nil {
		return ArchivoPdf{}, err
	}

	importe := net.DeEntero(0)
	cuenta := map[string]int{}
	escritas := make([]pdf.FilaNovedad, len(filas))
	for i, f := range filas {
		importe = importe.Mas(f.Importe)
		cuenta[f.Estado]++
		despacho := "—"
		if f.Despacho != nil {
			despacho = *f.Despacho
		}
		escritas[i] = pdf.FilaNovedad{
			Fecha:    zona.ALocal(f.Fecha.Time).Format("02/01/06"),
			Producto: f.Producto, Codigo: f.Codigo,
			NoEntregado: novedadCantidad(f, f.CantidadNoEntregada),
			Importe:     pdf.Monto(f.Importe),
			Motivo:      f.Motivo, Observacion: pdfTexto(f.Observacion),
			Pedido: f.Pedido, Cliente: f.Cliente,
			Despacho: despacho,
			Estado:   novedadTextoEstado(f.Estado), Revision: novedadRevision(f),
			Anulada: f.Estado == NovedadAnulada,
		}
	}
	contar := func(estado string) string { return strconv.Itoa(cuenta[estado]) }
	contenido, err := pdf.GenerarNovedades(pdf.Novedades{
		Empresa: empresa, Filas: escritas, Total: total, Filtros: novedadDescribirFiltros(c),
		Resumen: []pdf.Dato{
			{Etiqueta: "NOVEDADES", Valor: strconv.Itoa(len(filas))},
			{Etiqueta: "NO ENTREGADO", Valor: pdf.Monto(importe)},
			{Etiqueta: "POR REVISAR", Valor: contar(NovedadPendiente)},
			{Etiqueta: "RECIBIDAS", Valor: contar(NovedadRecibida)},
			{Etiqueta: "FALTANTES", Valor: contar(NovedadFaltante)},
			{Etiqueta: "SIN RETORNO", Valor: contar(NovedadSinRetorno)},
		},
		Importe: pdf.Monto(importe),
		Emitido: zona.ALocal(time.Now()),
	})
	if err != nil {
		return ArchivoPdf{}, err
	}
	return ArchivoPdf{Contenido: contenido, Nombre: "novedades-" + zona.Hoy().Format("2006-01-02") + ".pdf"}, nil
}

// novedadCantidad es lo no entregado dicho como se cuenta en el almacén: "9 Caja 12UND + 5 UND".
func novedadCantidad(f NovedadRespuesta, base net.Decimal) string {
	if f.Factor.Cmp(net.DeEntero(1).Decimal) <= 0 || f.Presentacion == nil || *f.Presentacion == "" {
		return pdf.Cantidad(base) + " " + f.UnidadBase
	}
	cociente := base.Div(f.Factor.Decimal, 28).Add(net.D("0.000001").Decimal)
	cajas := cociente.Round(0)
	if cajas.Cmp(cociente) > 0 {
		cajas = cajas.Sub(net.DeEntero(1).Decimal)
	}
	sueltas := net.Decimal{Decimal: base.Sub(cajas.Mul(f.Factor.Decimal))}.Redondear(4)
	var partes []string
	if cajas.Sign() > 0 {
		partes = append(partes, pdf.Cantidad(net.Decimal{Decimal: cajas})+" "+*f.Presentacion)
	}
	if sueltas.Signo() > 0 {
		partes = append(partes, pdf.Cantidad(sueltas)+" "+f.UnidadBase)
	}
	if len(partes) == 0 {
		return "0 " + f.UnidadBase
	}
	return strings.Join(partes, " + ")
}

// novedadRevision es lo que el encargado encontró al contar, si ya lo contó.
func novedadRevision(f NovedadRespuesta) string {
	if f.VerificadoEn == nil {
		return ""
	}
	volvio := net.DeEntero(0)
	if f.CantidadRegresada != nil {
		volvio = *f.CantidadRegresada
	}
	texto := "Volvió " + novedadCantidad(f, volvio)
	if f.Estado != NovedadFaltante {
		return texto
	}
	falto := f.CantidadNoEntregada.Menos(volvio)
	if falto.Signo() < 0 {
		falto = net.DeEntero(0)
	}
	return texto + "; faltó " + novedadCantidad(f, falto)
}

func novedadTextoEstado(estado string) string {
	switch estado {
	case NovedadPendiente:
		return "Por revisar"
	case NovedadRecibida:
		return "Recibida"
	case NovedadFaltante:
		return "Faltante"
	case NovedadSinRetorno:
		return "Sin retorno"
	case NovedadAnulada:
		return "Anulada"
	}
	return estado
}

// novedadDescribirFiltros es lo que se filtró, dicho con palabras: la hoja tiene que decir de qué es un recorte.
func novedadDescribirFiltros(c ConsultaTabla) string {
	var partes []string
	if b := c.TextoBuscado(); b != "" {
		partes = append(partes, "búsqueda «"+b+"»")
	}
	for _, f := range c.Filtros {
		valor, hasta := pdfTexto(f.Valor), pdfTexto(f.ValorHasta)
		if strings.TrimSpace(valor) == "" && strings.TrimSpace(hasta) == "" {
			continue
		}
		if f.Columna == "fecha" {
			switch {
			case strings.TrimSpace(hasta) == "":
				partes = append(partes, "desde el "+novedadDia(valor))
			case strings.TrimSpace(valor) == "":
				partes = append(partes, "hasta el "+novedadDia(hasta))
			default:
				partes = append(partes, "del "+novedadDia(valor)+" al "+novedadDia(hasta))
			}
			continue
		}
		etiqueta := map[string]string{"producto": "Producto", "pedido": "Pedido", "cliente": "Cliente",
			"despacho": "Despacho", "motivo": "Motivo", "tipo": "Qué pasó", "estado": "Estado"}[f.Columna]
		if etiqueta == "" {
			etiqueta = f.Columna
		}
		switch {
		case f.Columna == "tipo" && valor == NovedadTipoLinea:
			valor = "Entregado en menos"
		case f.Columna == "tipo" && valor == NovedadTipoPedido:
			valor = "Pedido sin entregar"
		case f.Columna == "estado":
			valor = novedadTextoEstado(valor)
		}
		partes = append(partes, etiqueta+" "+valor)
	}
	return strings.Join(partes, "   ·   ")
}

// novedadDia es un día como lo manda el panel (yyyy-MM-dd), escrito dd/MM/yyyy.
func novedadDia(valor string) string {
	for _, formato := range []string{"2006-01-02", "2006-01-02T15:04:05.9999999", "2006-01-02T15:04", time.RFC3339Nano} {
		if t, err := time.Parse(formato, strings.TrimSpace(valor)); err == nil {
			return t.Format("02/01/2006")
		}
	}
	return valor
}
