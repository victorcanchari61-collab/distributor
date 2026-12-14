// Package inventario es InventarioController: el stock, los lotes, los documentos y el kardex.
package inventario

import (
	"strconv"
	"time"

	"go.laravel.com/web"

	"app/handlers/problema"
	"app/servicios"
)

func Stock(r *web.Request) *web.Response {
	almacenID, ok := problema.Entero(r, "almacenId")
	if !ok {
		return invalido(r, "almacenId")
	}
	lista, err := servicios.Stock(r, almacenID)
	return responder(lista, err)
}

// Disponible es solo el número que puede prometer quien vende o compra, sin costos.
func Disponible(r *web.Request) *web.Response {
	almacenID, ok := problema.Entero(r, "almacenId")
	if !ok {
		return invalido(r, "almacenId")
	}
	lista, err := servicios.Disponible(r, almacenID)
	return responder(lista, err)
}

func StockProducto(r *web.Request) *web.Response {
	almacenID, ok := problema.Entero(r, "almacenId")
	if !ok {
		return invalido(r, "almacenId")
	}
	productoID, _ := strconv.ParseInt(r.PathValue("productoId"), 10, 64)
	stock, err := servicios.StockDeProducto(r, productoID, almacenID)
	return responder(stock, err)
}

func ListarStock(r *web.Request) *web.Response {
	almacenID, ok := problema.Entero(r, "almacenId")
	if !ok {
		return invalido(r, "almacenId")
	}
	c := servicios.NuevaConsultaTabla()
	if err := r.BindInto(&c); err != nil {
		return web.Fail(err)
	}
	pagina, err := servicios.ListarStock(r, c, almacenID)
	return responder(pagina, err)
}

func ResumenStock(r *web.Request) *web.Response {
	almacenID, ok := problema.Entero(r, "almacenId")
	if !ok {
		return invalido(r, "almacenId")
	}
	resumen, err := servicios.ResumenStock(r, almacenID)
	return responder(resumen, err)
}

func Lotes(r *web.Request) *web.Response {
	lista, err := servicios.Lotes(r)
	return responder(lista, err)
}

func ListarKardex(r *web.Request) *web.Response {
	almacenID, ok := problema.Entero(r, "almacenId")
	if !ok {
		return invalido(r, "almacenId")
	}
	c := servicios.NuevaConsultaTabla()
	if err := r.BindInto(&c); err != nil {
		return web.Fail(err)
	}
	pagina, err := servicios.ListarKardex(r, c, almacenID)
	return responder(pagina, err)
}

func ResumenKardex(r *web.Request) *web.Response {
	almacenID, ok := problema.Entero(r, "almacenId")
	if !ok {
		return invalido(r, "almacenId")
	}
	resumen, err := servicios.ResumenKardex(r, almacenID)
	return responder(resumen, err)
}

func Kardex(r *web.Request) *web.Response {
	productoID, ok := problema.Entero(r, "productoId")
	if !ok {
		return invalido(r, "productoId")
	}
	almacenID, ok := problema.Entero(r, "almacenId")
	if !ok {
		return invalido(r, "almacenId")
	}
	desde, ok := fecha(r, "desde")
	if !ok {
		return invalido(r, "desde")
	}
	hasta, ok := fecha(r, "hasta")
	if !ok {
		return invalido(r, "hasta")
	}
	lista, err := servicios.Kardex(r, productoID, almacenID, desde, hasta)
	return responder(lista, err)
}

func fecha(r *web.Request, campo string) (*time.Time, bool) {
	texto := r.URL.Query().Get(campo)
	if texto == "" {
		return nil, true
	}
	t, ok := servicios.InventarioFecha(texto)
	return &t, ok
}

func invalido(r *web.Request, campo string) *web.Response {
	return problema.ValorInvalido(campo, r.URL.Query().Get(campo))
}

func responder(valor any, err error) *web.Response {
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(valor)
}
