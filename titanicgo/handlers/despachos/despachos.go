// Package despachos es DespachoController: el reparto del día, qué pedidos van en qué camión.
package despachos

import (
	"net/http"
	"strconv"
	"time"

	"go.laravel.com/web"

	"app/handlers/problema"
	"app/servicios"
)

func Index(r *web.Request) *web.Response {
	var estado *string
	if q := r.URL.Query(); q.Has("estado") && q.Get("estado") != "" {
		e := q.Get("estado")
		estado = &e
	}
	return responder(servicios.Despachos(r, estado))
}

// Lista es el listado de la web: filas livianas por fecha de reparto.
func Lista(r *web.Request) *web.Response {
	desde, ok := fecha(r, "desde")
	if !ok {
		return problema.ValorInvalido("desde", r.URL.Query().Get("desde"))
	}
	hasta, ok := fecha(r, "hasta")
	if !ok {
		return problema.ValorInvalido("hasta", r.URL.Query().Get("hasta"))
	}
	return responder(servicios.ListarDespachos(r, desde, hasta))
}

func Resumen(r *web.Request) *web.Response {
	return responder(servicios.ResumenDeDespachos(r))
}

func Show(r *web.Request) *web.Response {
	return responder(servicios.Despacho(r, entero(r, "id")))
}

// OpcionesCarga son los mercados y unidades que lleva el camión: las opciones del reporte de carga.
func OpcionesCarga(r *web.Request) *web.Response {
	return responder(servicios.OpcionesCargaDespacho(r, entero(r, "id")))
}

// Disponibles son los pedidos que se pueden cargar. rutaId es el parámetro de antes: una sola ruta.
func Disponibles(r *web.Request) *web.Response {
	q := r.URL.Query()
	rutas := []int64{}
	for _, texto := range q["rutaIds"] {
		n, err := strconv.ParseInt(texto, 10, 32)
		if err != nil {
			return problema.ValorInvalido("rutaIds", texto)
		}
		rutas = append(rutas, n)
	}
	rutaID, ok := problema.Entero(r, "rutaId")
	if !ok {
		return problema.ValorInvalido("rutaId", q.Get("rutaId"))
	}
	despachoID, ok := problema.Entero(r, "despachoId")
	if !ok {
		return problema.ValorInvalido("despachoId", q.Get("despachoId"))
	}
	if len(rutas) == 0 && rutaID != nil {
		rutas = []int64{*rutaID}
	}
	var dia *string
	if texto := q.Get("diaVisita"); texto != "" {
		dia = &texto
	}
	return responder(servicios.PedidosDisponiblesDespacho(r, rutas, despachoID, dia))
}

func Store(r *web.Request) *web.Response {
	var d servicios.DespachoDatos
	if err := r.BindInto(&d); err != nil {
		return web.Fail(err)
	}
	creado, err := servicios.CrearDespacho(r, d)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(creado).WithStatus(http.StatusCreated).WithHeader("Location", "/api/Despacho/"+strconv.FormatInt(creado.ID, 10))
}

func Update(r *web.Request) *web.Response {
	var d servicios.DespachoDatos
	if err := r.BindInto(&d); err != nil {
		return web.Fail(err)
	}
	return responder(servicios.EditarDespacho(r, entero(r, "id"), d))
}

func Anular(r *web.Request) *web.Response {
	return responder(servicios.AnularDespacho(r, entero(r, "id")))
}

func responder[T any](valor T, err error) *web.Response {
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(valor)
}

func entero(r *web.Request, campo string) int64 {
	n, _ := strconv.ParseInt(r.PathValue(campo), 10, 64)
	return n
}

func fecha(r *web.Request, campo string) (*time.Time, bool) {
	texto := r.URL.Query().Get(campo)
	if texto == "" {
		return nil, true
	}
	t, ok := servicios.InventarioFecha(texto)
	return &t, ok
}
