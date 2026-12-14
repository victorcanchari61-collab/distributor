// Package asistencia es AsistenciaController: la marca diaria de cada empleado.
package asistencia

import (
	"strconv"
	"strings"
	"time"

	"go.laravel.com/web"

	"app/handlers/pdf"
	"app/handlers/problema"
	"app/models"
	"app/permisos"
	"app/servicios"
	"app/support/net"
)

func Index(r *web.Request) *web.Response {
	desde, hasta, empleado, res := rango(r)
	if res != nil {
		return res
	}
	return responder(servicios.Asistencias(r, desde, hasta, empleado))
}

func Empleados(r *web.Request) *web.Response { return responder(servicios.AsistenciaEmpleados(r)) }

func Resumen(r *web.Request) *web.Response {
	desde, hasta, empleado, res := rango(r)
	if res != nil {
		return res
	}
	return responder(servicios.ResumenDeAsistencia(r, desde, hasta, empleado))
}

func Store(r *web.Request) *web.Response {
	var d servicios.AsistenciaDatos
	if err := r.BindInto(&d); err != nil {
		return web.Fail(err)
	}
	return responder(servicios.CrearAsistencia(r, d, usuarioID(r)))
}

// Dia es el pase de lista. Corregir una marca que ya existía pide además poder editar, y eso se decide aquí, con
// la lista ya leída, para no rechazar un pase que solo agrega.
func Dia(r *web.Request) *web.Response {
	var d servicios.PaseDeLista
	if err := r.BindInto(&d); err != nil {
		return web.Fail(err)
	}
	usuario := usuarioID(r)
	puedeCorregir := false
	if usuario != nil {
		var err error
		if puedeCorregir, err = permisos.Puede(r, *usuario, "rrhh.asistencia", permisos.Editar); err != nil {
			return web.Fail(err)
		}
	}
	return responder(servicios.MarcarDia(r, d, usuario, puedeCorregir))
}

func Update(r *web.Request) *web.Response {
	var d servicios.AsistenciaEdicion
	if err := r.BindInto(&d); err != nil {
		return web.Fail(err)
	}
	return responder(servicios.EditarAsistencia(r, id(r), d))
}

func Anular(r *web.Request) *web.Response { return responder(servicios.AnularAsistencia(r, id(r))) }

// Pdf es el cuadro del mes: un renglón por empleado y una columna por día.
func Pdf(r *web.Request) *web.Response {
	desde, hasta, empleado, res := rango(r)
	if res != nil {
		return res
	}
	a, err := servicios.PdfAsistencia(r, desde, hasta, empleado)
	if err != nil {
		return web.Fail(err)
	}
	return pdf.Archivo(a)
}

// rango lee ?desde, ?hasta y ?empleadoId. Las fechas no son opcionales: sin ellas valen el 01/01/0001.
func rango(r *web.Request) (desde, hasta time.Time, empleado *int64, res *web.Response) {
	q := r.URL.Query()
	var ok bool
	if desde, ok = fecha(q, "desde"); !ok {
		return desde, hasta, nil, invalido(q.Get("desde"), "desde")
	}
	if hasta, ok = fecha(q, "hasta"); !ok {
		return desde, hasta, nil, invalido(q.Get("hasta"), "hasta")
	}
	if empleado, ok = problema.Entero(r, "empleadoId"); !ok {
		return desde, hasta, nil, problema.ValorInvalido("empleadoId", q.Get("empleadoId"))
	}
	return desde, hasta, empleado, nil
}

func invalido(valor, campo string) *web.Response {
	if valor == "" {
		return problema.ValorVacio(campo)
	}
	return problema.ValorInvalido(campo, valor)
}

func fecha(q map[string][]string, campo string) (time.Time, bool) {
	valores, esta := q[campo]
	if !esta {
		return time.Time{}, true
	}
	texto := ""
	if len(valores) > 0 {
		texto = valores[0]
	}
	if strings.TrimSpace(texto) == "" {
		return time.Time{}, false
	}
	var n net.Fecha
	if err := n.UnmarshalText([]byte(texto)); err != nil {
		return time.Time{}, false
	}
	return n.Time, true
}

func usuarioID(r *web.Request) *int64 {
	if u := models.UsuarioActual(r); u != nil {
		id := u.ID
		return &id
	}
	return nil
}

func responder[T any](valor T, err error) *web.Response {
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(valor)
}

func id(r *web.Request) int64 {
	n, _ := strconv.ParseInt(r.PathValue("id"), 10, 64)
	return n
}
