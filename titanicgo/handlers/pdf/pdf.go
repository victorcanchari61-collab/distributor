// Package pdf es PdfController: los documentos en papel. Cada ruta queda donde se espera (/pedido/3/pdf) y
// pide la acción exportar de su submódulo; ?formato=ticket da el rollo de 80 mm y ?formato=copias (solo el
// pedido) la hoja de dos copias.
package pdf

import (
	"context"
	"net/http"
	"strconv"

	"go.laravel.com/web"

	papel "app/pdf"
	"app/servicios"
)

type generador func(ctx context.Context, id int64, f papel.Formato) (servicios.ArchivoPdf, error)

func documento(generar generador) web.Handler {
	return func(r *web.Request) *web.Response {
		id, _ := strconv.ParseInt(r.PathValue("id"), 10, 64)
		a, err := generar(r, id, papel.FormatoDe(r.URL.Query().Get("formato")))
		if err != nil {
			return web.Fail(err)
		}
		return Archivo(a)
	}
}

// Archivo responde el PDF como lo hacía File(bytes, "application/pdf", nombre) en .NET.
func Archivo(a servicios.ArchivoPdf) *web.Response {
	h := http.Header{}
	h.Set("Content-Type", "application/pdf")
	h.Set("Content-Disposition", "attachment; filename="+a.Nombre+"; filename*=UTF-8''"+a.Nombre)
	h.Set("Content-Length", strconv.Itoa(len(a.Contenido)))
	return &web.Response{Status: http.StatusOK, Header: h, Body: a.Contenido}
}

var (
	Pedido             = documento(servicios.PdfPedido)
	NotaVenta          = documento(servicios.PdfNotaVenta)
	OrdenCompra        = documento(servicios.PdfOrdenCompra)
	Compra             = documento(servicios.PdfCompra)
	Ajuste             = documento(servicios.PdfAjuste)
	Transferencia      = documento(servicios.PdfTransferencia)
	Recepcion          = documento(servicios.PdfRecepcion)
	Prestamo           = documento(servicios.PdfPrestamo)
	DevolucionPrestamo = documento(servicios.PdfDevolucionPrestamo)
)
