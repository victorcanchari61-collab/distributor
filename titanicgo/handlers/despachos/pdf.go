package despachos

import (
	"strconv"
	"strings"

	"go.laravel.com/web"

	"app/handlers/pdf"
	"app/handlers/problema"
	"app/servicios"
)

// Pdf son los pedidos del despacho: los papeles que se lleva el repartidor. ?mercados=5,2,0 es el orden de las
// hojas por mercado; sin él, por ruta y mercado, como la hoja de ruta.
func Pdf(r *web.Request) *web.Response {
	var orden []int64
	for _, m := range strings.Split(r.URL.Query().Get("mercados"), ",") {
		if n, err := strconv.ParseInt(strings.TrimSpace(m), 10, 32); err == nil {
			orden = append(orden, n)
		}
	}
	return archivo(servicios.PdfDespacho(r, entero(r, "id"), orden))
}

// PdfClientes es el detalle por cliente del camión, en el orden de la ruta.
func PdfClientes(r *web.Request) *web.Response {
	return archivo(servicios.PdfDetalleClientesDespacho(r, entero(r, "id")))
}

// PdfCarga es qué productos hay que subir al camión, con los filtros del modal ("1,7,11").
func PdfCarga(r *web.Request) *web.Response {
	q := r.URL.Query()
	f := servicios.FiltroCarga{Mercados: ids(q, "mercados"), Categorias: ids(q, "categorias")}
	if q.Has("unidades") {
		f.Unidades = []string{}
		for _, u := range strings.Split(q.Get("unidades"), ",") {
			if u != "" {
				f.Unidades = append(f.Unidades, u)
			}
		}
	}
	if texto := q.Get("porMercado"); texto != "" {
		switch strings.ToLower(strings.TrimSpace(texto)) {
		case "true":
			f.PorMercado = true
		case "false":
		default:
			return problema.ValorInvalido("porMercado", texto)
		}
	}
	corte, ok := problema.Entero(r, "corte")
	if !ok {
		return problema.ValorInvalido("corte", q.Get("corte"))
	}
	if corte != nil {
		c := int(*corte)
		f.Corte = &c
	}
	return archivo(servicios.PdfCargaDespacho(r, entero(r, "id"), f))
}

// ids lee "1,7,11": lo que no es un número se descarta.
func ids(q map[string][]string, campo string) []int64 {
	valores, ok := q[campo]
	if !ok || len(valores) == 0 {
		return nil
	}
	lista := []int64{}
	for _, x := range strings.Split(valores[0], ",") {
		if x == "" {
			continue
		}
		if n, err := strconv.ParseInt(strings.TrimSpace(x), 10, 32); err == nil && n >= 0 {
			lista = append(lista, n)
		}
	}
	return lista
}

func archivo(a servicios.ArchivoPdf, err error) *web.Response {
	if err != nil {
		return web.Fail(err)
	}
	return pdf.Archivo(a)
}
