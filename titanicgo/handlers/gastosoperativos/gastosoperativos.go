// Package gastosoperativos es GastoOperativoController: categorías, plantillas de gastos recurrentes e
// ingresos y egresos que no son ventas ni compras.
package gastosoperativos

import (
	"net/http"
	"strconv"
	"time"

	"go.laravel.com/web"

	"app/handlers/problema"
	"app/models"
	"app/permisos"
	"app/servicios"
)

func Categorias(r *web.Request) *web.Response {
	return responder(servicios.CategoriasMovimiento(r))
}

// CategoriasOpciones va sin permiso de Finanzas: Mi Caja es de todos, y quien registra un gasto de su ruta
// necesita elegir la categoría aunque no vea el catálogo.
func CategoriasOpciones(r *web.Request) *web.Response {
	return responder(servicios.CategoriasMovimientoOpciones(r, r.URL.Query().Get("tipo")))
}

func CrearCategoria(r *web.Request) *web.Response {
	var d servicios.CategoriaMovimientoDatos
	if err := r.BindInto(&d); err != nil {
		return web.Fail(err)
	}
	return responder(servicios.CrearCategoriaMovimiento(r, d))
}

func EditarCategoria(r *web.Request) *web.Response {
	var d servicios.CategoriaMovimientoDatos
	if err := r.BindInto(&d); err != nil {
		return web.Fail(err)
	}
	return responder(servicios.EditarCategoriaMovimiento(r, id(r), d))
}

func EliminarCategoria(r *web.Request) *web.Response {
	if err := servicios.EliminarCategoriaMovimiento(r, id(r)); err != nil {
		return web.Fail(err)
	}
	return web.NoContent()
}

func Recurrentes(r *web.Request) *web.Response {
	return responder(servicios.GastosRecurrentes(r))
}

func CrearRecurrente(r *web.Request) *web.Response {
	var d servicios.GastoRecurrenteDatos
	if err := r.BindInto(&d); err != nil {
		return web.Fail(err)
	}
	return responder(servicios.CrearGastoRecurrente(r, d))
}

func EditarRecurrente(r *web.Request) *web.Response {
	var d servicios.GastoRecurrenteDatos
	if err := r.BindInto(&d); err != nil {
		return web.Fail(err)
	}
	return responder(servicios.EditarGastoRecurrente(r, id(r), d))
}

func EliminarRecurrente(r *web.Request) *web.Response {
	if err := servicios.EliminarGastoRecurrente(r, id(r)); err != nil {
		return web.Fail(err)
	}
	return web.NoContent()
}

func Pendientes(r *web.Request) *web.Response {
	return responder(servicios.GastosPendientes(r))
}

func Index(r *web.Request) *web.Response {
	desde, res := Fecha(r, "desde")
	if res != nil {
		return res
	}
	hasta, res := Fecha(r, "hasta")
	if res != nil {
		return res
	}
	return responder(servicios.MovimientosOperativos(r, desde, hasta))
}

// Store se registra desde Movimientos, que pide Ingreso o Egreso según el tipo, o desde Ingresos y egresos al
// pagar una plantilla pendiente, que pide Crear de ese submódulo. Sin ninguno, el 403 dice qué pedir: el de
// Movimientos para ese tipo.
func Store(r *web.Request) *web.Response {
	u := models.UsuarioActual(r)
	if u == nil {
		return web.Abort(http.StatusUnauthorized)
	}
	var d servicios.MovimientoOperativoDatos
	if err := r.BindInto(&d); err != nil {
		return web.Fail(err)
	}

	var unico int64
	puede, err := permisos.Puede(r, u.ID, "finanzas.operativos", permisos.Crear)
	if err != nil {
		return web.Fail(err)
	}
	if !puede {
		accion := permisos.Egreso
		if d.Tipo == servicios.OperativoIngreso {
			accion = permisos.Ingreso
		}
		v, err := permisos.Resolver(r, u.ID, "finanzas.movimientos", accion)
		if err != nil {
			return web.Fail(err)
		}
		if !v.Permitido {
			return Prohibido("finanzas.movimientos", accion)
		}
		unico = v.UnicoID
	}

	uid := u.ID
	creado, err := servicios.CrearMovimientoOperativo(r, d, &uid, false)
	if err != nil {
		return web.Fail(err)
	}
	// Un permiso de un solo uso se gasta recién cuando el movimiento quedó registrado.
	if unico != 0 {
		if err := permisos.Consumir(r, unico); err != nil {
			return web.Fail(err)
		}
	}
	return web.JSON(creado)
}

func Anular(r *web.Request) *web.Response {
	return responder(servicios.AnularMovimientoOperativo(r, id(r), UsuarioID(r), false))
}

// Prohibido es el 403 que el controlador arma a mano, con qué se pidió para que el panel lo pueda solicitar.
func Prohibido(submodulo, accion string) *web.Response {
	return web.JSON(struct {
		StatusCode int    `json:"statusCode"`
		Message    string `json:"message"`
		Submodulo  string `json:"submodulo"`
		Accion     string `json:"accion"`
	}{http.StatusForbidden, "No tienes permiso para esta acción.", submodulo, accion}).WithStatus(http.StatusForbidden)
}

// Fecha lee ?campo como un DateTime de .NET no anulable: si no viene es el mínimo (0001-01-01), y si no se
// puede leer responde el 400 del model binding.
func Fecha(r *web.Request, campo string) (time.Time, *web.Response) {
	texto := r.URL.Query().Get(campo)
	if texto == "" {
		return time.Time{}, nil
	}
	t, ok := servicios.InventarioFecha(texto)
	if !ok {
		return time.Time{}, problema.ValorInvalido(campo, texto)
	}
	return t, nil
}

// UsuarioID es el de la sesión, o nil si no hay.
func UsuarioID(r *web.Request) *int64 {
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
