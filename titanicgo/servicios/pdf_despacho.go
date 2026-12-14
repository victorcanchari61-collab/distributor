package servicios

import (
	"context"
	"slices"
	"strconv"
	"strings"
	"time"

	"app/pdf"
	"app/support/errores"
	"app/support/net"
)

// Los papeles del despacho: los pedidos con sus dos copias, el detalle por cliente y el reporte de carga.

// PdfDespacho son los pedidos del camión en un archivo, dos copias por hoja. Con mercados (los ids en el orden en
// que se quieren las hojas) se sigue ese orden; dentro de cada mercado el de siempre, y un mercado que no venga en
// la lista va al final.
func PdfDespacho(ctx context.Context, id int64, mercados []int64) (ArchivoPdf, error) {
	despacho, err := Despacho(ctx, id)
	if err != nil {
		return ArchivoPdf{}, err
	}
	posicion := map[int64]int{}
	for i, m := range mercados {
		if _, ok := posicion[m]; !ok {
			posicion[m] = i
		}
	}
	lugar := func(m int64) int {
		if i, ok := posicion[m]; ok {
			return i
		}
		return int(^uint32(0) >> 1)
	}
	pedidos := slices.Clone(despacho.Detalle)
	slices.SortStableFunc(pedidos, func(a, b DespachoPedidoRespuesta) int {
		return despachoSigno(lugar(a.MercadoID) - lugar(b.MercadoID))
	})

	docs := make([]pdf.Documento, 0, len(pedidos))
	for _, p := range pedidos {
		d, err := pdfDocumentoPedido(ctx, p.PedidoID)
		if err != nil {
			return ArchivoPdf{}, err
		}
		docs = append(docs, d)
	}
	if len(docs) == 0 {
		return ArchivoPdf{}, errores.Invalido("Este despacho no tiene pedidos")
	}
	contenido, err := pdf.PedidosLote(docs)
	if err != nil {
		return ArchivoPdf{}, err
	}
	return ArchivoPdf{contenido, pdf.Nombre("despacho", despacho.Numero, pdf.A4)}, nil
}

// PdfDetalleClientesDespacho es la hoja con la que sale el repartidor: una fila por pedido, en el orden en que el
// camión recorre los mercados, y el total que traería si todo se cobrara al contado.
func PdfDetalleClientesDespacho(ctx context.Context, id int64) (ArchivoPdf, error) {
	despacho, err := Despacho(ctx, id)
	if err != nil {
		return ArchivoPdf{}, err
	}
	if len(despacho.Detalle) == 0 {
		return ArchivoPdf{}, errores.Invalido("Este despacho no tiene pedidos")
	}
	empresa, err := pdfEmpresa(ctx)
	if err != nil {
		return ArchivoPdf{}, err
	}

	filas := slices.Clone(despacho.Detalle)
	slices.SortStableFunc(filas, func(a, b DespachoPedidoRespuesta) int {
		_, na := despachoNumero(a.Mercado)
		_, nb := despachoNumero(b.Mercado)
		if na != nb {
			if na {
				return -1
			}
			return 1
		}
		if c := despachoSigno(despachoClave(a.Mercado) - despachoClave(b.Mercado)); c != 0 {
			return c
		}
		if c := despachoSinCaso(despachoTexto(a.Mercado), despachoTexto(b.Mercado)); c != 0 {
			return c
		}
		return despachoSinCaso(a.Cliente, b.Cliente)
	})

	// Del primer al último pedido: lo que se carga un martes se tomó el lunes y el mismo martes.
	desde, hasta := filas[0].Fecha.Time, filas[0].Fecha.Time
	total := net.D("0")
	bloque := pdf.BloqueDespacho{}
	for i, p := range filas {
		if p.Fecha.Before(desde) {
			desde = p.Fecha.Time
		}
		if p.Fecha.After(hasta) {
			hasta = p.Fecha.Time
		}
		total = total.Mas(p.Total)
		documento := "—"
		if p.ClienteDocumento != nil {
			documento = *p.ClienteDocumento
		}
		mercado := "—"
		if p.Mercado != nil {
			mercado = *p.Mercado
		}
		bloque.Filas = append(bloque.Filas, []pdf.CeldaDespacho{{Texto: strconv.Itoa(i + 1)}, {Texto: documento},
			{Texto: p.Cliente}, {Texto: mercado}, {Texto: p.Numero}, {Texto: pdf.Numero(p.Total)}})
	}
	clientes := "CLIENTES"
	if len(filas) == 1 {
		clientes = "CLIENTE"
	}
	bloque.RotuloTotal = strconv.Itoa(len(filas)) + " " + clientes + pdf.Separador + "TOTAL"
	bloque.Total = pdf.Numero(total)

	papel := pdf.DespachoPapel{
		Empresa:  empresa,
		Recuadro: []string{"DETALLE POR CLIENTE", "CAMIÓN " + despacho.Ruta, "#: " + despacho.Numero},
		Numero:   despacho.Numero,
		Anulado:  despacho.Estado == DespachoAnulado,
		Datos: []pdf.Dato{
			{Etiqueta: "PEDIDOS", Valor: "DEL " + desde.Format("02/01/2006") + " AL " + hasta.Format("02/01/2006")},
			{Etiqueta: "VEHÍCULO", Valor: despacho.Vehiculo},
			{Etiqueta: "CONDUCTOR", Valor: despacho.Conductor},
		},
		Columnas: []pdf.ColumnaDespacho{
			{Titulo: "ITEM", Ancho: 28, Alin: pdf.AlinCentro},
			{Titulo: "DOC", Ancho: 62, Alin: pdf.AlinIzquierda},
			{Titulo: "CLIENTE", Alin: pdf.AlinIzquierda},
			{Titulo: "MERCADO", Ancho: 52, Alin: pdf.AlinCentro},
			{Titulo: "DOC. PEDIDO", Ancho: 62, Alin: pdf.AlinCentro},
			{Titulo: "TOTAL", Ancho: 66, Alin: pdf.AlinDerecha},
		},
		Bloques: []pdf.BloqueDespacho{bloque},
	}
	contenido, err := pdf.GenerarDespacho(papel)
	if err != nil {
		return ArchivoPdf{}, err
	}
	return ArchivoPdf{contenido, pdf.Nombre("detalle-clientes", despacho.Numero, pdf.A4)}, nil
}

// FiltroCarga es lo que se recorta del reporte de carga: nil en mercados, unidades o categorías es "todos".
type FiltroCarga struct {
	Mercados   []int64
	Unidades   []string
	Categorias []int64
	PorMercado bool
	Corte      *int
}

// PdfCargaDespacho es qué productos hay que subir al camión, sumados por producto y presentación, con lo mismo en
// la unidad base al lado. Lo que se filtró va escrito en la cabecera: un recorte que no lo dice pasa por el total.
func PdfCargaDespacho(ctx context.Context, id int64, f FiltroCarga) (ArchivoPdf, error) {
	despacho, err := Despacho(ctx, id)
	if err != nil {
		return ArchivoPdf{}, err
	}
	if len(despacho.Detalle) == 0 {
		return ArchivoPdf{}, errores.Invalido("Este despacho no tiene pedidos")
	}

	// Sin corte (o 0) sale todo el camión.
	conCorte := f.Corte != nil && CorteValido(*f.Corte)
	var todas []LineaCarga
	var diaCarga time.Time
	if conCorte {
		todas, diaCarga, err = LineasCargaCorteDespacho(ctx, id, *f.Corte)
	} else {
		todas, err = LineasCargaDespacho(ctx, id)
	}
	if err != nil {
		return ArchivoPdf{}, err
	}

	unidad := func(codigo string) bool {
		return slices.ContainsFunc(f.Unidades, func(u string) bool { return strings.EqualFold(u, codigo) })
	}
	lineas := []LineaCarga{}
	for _, l := range todas {
		if len(f.Mercados) > 0 && !slices.Contains(f.Mercados, l.MercadoID) {
			continue
		}
		if len(f.Unidades) > 0 && !unidad(l.UnidadCodigo) {
			continue
		}
		if len(f.Categorias) > 0 && !slices.Contains(f.Categorias, l.CategoriaID) {
			continue
		}
		lineas = append(lineas, l)
	}

	// Lo que se filtró, con los nombres y no con los ids. El corte primero, con su día de carga: un papel de
	// aumentos que no dice de qué día es no se puede comprobar.
	partes := []string{}
	if conCorte {
		partes = append(partes, CorteNombre(*f.Corte)+pdf.Separador+"día de carga "+diaCarga.Format("02/01/2006"))
	}
	distintos := func(incluir func(LineaCarga) bool, valor func(LineaCarga) string) string {
		vistos := []string{}
		for _, l := range todas {
			if incluir(l) && !slices.Contains(vistos, valor(l)) {
				vistos = append(vistos, valor(l))
			}
		}
		return strings.Join(vistos, ", ")
	}
	if len(f.Mercados) > 0 {
		partes = append(partes, "Mercado "+distintos(func(l LineaCarga) bool { return slices.Contains(f.Mercados, l.MercadoID) },
			func(l LineaCarga) string { return l.Mercado }))
	}
	if len(f.Categorias) > 0 {
		partes = append(partes, "Categoría "+distintos(func(l LineaCarga) bool { return slices.Contains(f.Categorias, l.CategoriaID) },
			func(l LineaCarga) string { return l.Categoria }))
	}
	if len(f.Unidades) > 0 {
		partes = append(partes, distintos(func(l LineaCarga) bool { return unidad(l.UnidadCodigo) },
			func(l LineaCarga) string { return l.UnidadNombre }))
	}

	aumentos := conCorte && CorteEsAumento(*f.Corte)
	bloques := []pdf.BloqueDespacho{}
	if len(lineas) > 0 {
		if !f.PorMercado {
			bloques = append(bloques, pdfBloqueCarga("", lineas, aumentos))
		} else {
			bloques = pdfBloquesPorMercado(lineas, aumentos)
		}
	}

	titulo := "CAMIÓN"
	if len(despacho.Rutas) > 1 {
		titulo = "RUTAS"
	}
	empresa, err := pdfEmpresa(ctx)
	if err != nil {
		return ArchivoPdf{}, err
	}
	papel := pdf.DespachoPapel{
		Empresa:  empresa,
		Recuadro: []string{"REPORTE DE CARGA", titulo + " " + despacho.Ruta, "#: " + despacho.Numero},
		Numero:   despacho.Numero,
		Anulado:  despacho.Estado == DespachoAnulado,
		Datos: []pdf.Dato{
			{Etiqueta: "REPARTO", Valor: despacho.Fecha.Format("02/01/2006")},
			{Etiqueta: "VEHÍCULO", Valor: despacho.Vehiculo},
			{Etiqueta: "CONDUCTOR", Valor: despacho.Conductor},
		},
		Columnas: []pdf.ColumnaDespacho{
			{Titulo: "ITEM", Ancho: 28, Alin: pdf.AlinCentro},
			{Titulo: "CÓDIGO", Ancho: 56, Alin: pdf.AlinIzquierda},
			{Titulo: "PRODUCTO", Alin: pdf.AlinIzquierda},
			{Titulo: "PRESENTACIÓN", Ancho: 90, Alin: pdf.AlinIzquierda},
			{Titulo: "CANTIDAD", Ancho: 56, Alin: pdf.AlinDerecha},
			{Titulo: "EQUIVALE", Ancho: 70, Alin: pdf.AlinDerecha},
		},
		Bloques:   bloques,
		SinFilas:  "No hay productos con esos filtros.",
		ConTitulo: f.PorMercado,
	}
	if len(partes) > 0 {
		filtrado := pdf.JuntarFiltros(partes)
		papel.Filtrado = &filtrado
	}
	contenido, err := pdf.GenerarDespacho(papel)
	if err != nil {
		return ArchivoPdf{}, err
	}
	numero := despacho.Numero
	if conCorte {
		numero += "-corte" + strconv.Itoa(*f.Corte)
	}
	return ArchivoPdf{contenido, pdf.Nombre("carga", numero, pdf.A4)}, nil
}

// pdfBloquesPorMercado es un bloque por mercado, en el orden de la ruta (como número cuando lo es).
func pdfBloquesPorMercado(lineas []LineaCarga, aumentos bool) []pdf.BloqueDespacho {
	type clave struct {
		id     int64
		nombre string
	}
	orden := []clave{}
	grupos := map[clave][]LineaCarga{}
	for _, l := range lineas {
		k := clave{l.MercadoID, l.Mercado}
		if _, ok := grupos[k]; !ok {
			orden = append(orden, k)
		}
		grupos[k] = append(grupos[k], l)
	}
	cultura := despachoCultura()
	slices.SortStableFunc(orden, func(a, b clave) int {
		_, na := despachoNumero(&a.nombre)
		_, nb := despachoNumero(&b.nombre)
		if na != nb {
			if na {
				return -1
			}
			return 1
		}
		if c := despachoSigno(despachoClave(&a.nombre) - despachoClave(&b.nombre)); c != 0 {
			return c
		}
		return cultura(a.nombre, b.nombre)
	})
	bloques := make([]pdf.BloqueDespacho, len(orden))
	for i, k := range orden {
		bloques[i] = pdfBloqueCarga("MERCADO "+k.nombre, grupos[k], aumentos)
	}
	return bloques
}

// pdfBloqueCarga suma por producto y presentación sin importar el mercado; por producto, y dentro de cada uno de
// la presentación más grande a la más chica: el saco primero, luego las bolsas, al final el suelto.
func pdfBloqueCarga(titulo string, filas []LineaCarga, aumentos bool) pdf.BloqueDespacho {
	type clave struct {
		producto, presentacion int64
		conPresentacion        bool
	}
	orden := []clave{}
	sumadas := map[clave]*LineaCarga{}
	for _, l := range filas {
		k := clave{producto: l.ProductoID}
		if l.PresentacionID != nil {
			k.presentacion, k.conPresentacion = *l.PresentacionID, true
		}
		if s, ok := sumadas[k]; ok {
			s.Cantidad = s.Cantidad.Mas(l.Cantidad)
			s.EnUnidadBase = s.EnUnidadBase.Mas(l.EnUnidadBase)
			continue
		}
		copia := l
		sumadas[k] = &copia
		orden = append(orden, k)
	}
	lista := make([]LineaCarga, len(orden))
	for i, k := range orden {
		lista[i] = *sumadas[k]
	}
	slices.SortStableFunc(lista, func(a, b LineaCarga) int {
		if c := despachoSinCaso(a.Producto, b.Producto); c != 0 {
			return c
		}
		return b.Factor.Cmp(a.Factor.Decimal)
	})

	// Agrupadas por producto (código, nombre y unidad base), en el orden en que aparece cada uno.
	type claveProducto struct{ codigo, producto, base string }
	ordenProductos := []claveProducto{}
	porProducto := map[claveProducto][]LineaCarga{}
	for _, l := range lista {
		k := claveProducto{l.Codigo, l.Producto, l.UnidadBase}
		if _, ok := porProducto[k]; !ok {
			ordenProductos = append(ordenProductos, k)
		}
		porProducto[k] = append(porProducto[k], l)
	}

	cifra := func(v net.Decimal) string {
		if aumentos && v.Signo() > 0 {
			return "+" + pdf.Cantidad(v)
		}
		return pdf.Cantidad(v)
	}
	b := pdf.BloqueDespacho{Titulo: titulo}
	item := 0
	for _, k := range ordenProductos {
		for _, l := range porProducto[k] {
			item++
			b.Filas = append(b.Filas, []pdf.CeldaDespacho{{Texto: strconv.Itoa(item)}, {Texto: l.Codigo}, {Texto: l.Producto},
				{Texto: l.Presentacion}, {Texto: cifra(l.Cantidad), Fuerte: true}, {Texto: cifra(l.EnUnidadBase) + " " + l.UnidadBase}})
		}
	}
	return b
}
