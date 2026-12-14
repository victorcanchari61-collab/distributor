// Package flota es TipoVehiculoController, VehiculoController y ConductorController: la flota de reparto.
package flota

import (
	"encoding/json"
	"io"
	"net/http"
	"strconv"

	"go.laravel.com/web"

	"app/servicios"
	"app/support/errores"
)

func TiposIndex(r *web.Request) *web.Response { return responder(servicios.TiposVehiculo(r)) }

func TiposShow(r *web.Request) *web.Response { return responder(servicios.TipoVehiculo(r, id(r))) }

func TiposStore(r *web.Request) *web.Response {
	var d servicios.TipoVehiculoDatos
	if err := r.BindInto(&d); err != nil {
		return web.Fail(err)
	}
	tipo, err := servicios.CrearTipoVehiculo(r, d)
	return creado(r, tipo, tipo.ID, "/api/tipovehiculo/", err)
}

func TiposUpdate(r *web.Request) *web.Response {
	var d servicios.TipoVehiculoDatos
	if err := r.BindInto(&d); err != nil {
		return web.Fail(err)
	}
	return responder(servicios.EditarTipoVehiculo(r, id(r), d))
}

func VehiculosIndex(r *web.Request) *web.Response { return responder(servicios.Vehiculos(r)) }

func VehiculosResumen(r *web.Request) *web.Response { return responder(servicios.ResumenFlota(r)) }

func VehiculosShow(r *web.Request) *web.Response { return responder(servicios.Vehiculo(r, id(r))) }

func VehiculosStore(r *web.Request) *web.Response {
	var d servicios.VehiculoDatos
	if err := r.BindInto(&d); err != nil {
		return web.Fail(err)
	}
	v, err := servicios.CrearVehiculo(r, d)
	return creado(r, v, v.ID, "/api/vehiculo/", err)
}

func VehiculosUpdate(r *web.Request) *web.Response {
	var d servicios.VehiculoDatos
	if err := r.BindInto(&d); err != nil {
		return web.Fail(err)
	}
	return responder(servicios.EditarVehiculo(r, id(r), d))
}

func Recorrido(r *web.Request) *web.Response {
	return responder(servicios.RecorridoVehiculo(r, id(r)))
}

// GuardarRecorrido lee el cuerpo a mano: los días son un objeto cuyas llaves importan en orden, y el binder
// de formularios no lo conserva.
func GuardarRecorrido(r *web.Request) *web.Response {
	cuerpo, err := io.ReadAll(r.Body)
	if err != nil {
		return web.Fail(err)
	}
	var d servicios.RecorridoDatos
	if err := json.Unmarshal(cuerpo, &d); err != nil {
		return web.Fail(errores.Invalido("El cuerpo de la petición no es válido"))
	}
	return responder(servicios.GuardarRecorridoVehiculo(r, id(r), d))
}

func ConductoresIndex(r *web.Request) *web.Response { return responder(servicios.Conductores(r)) }

func ConductoresResumen(r *web.Request) *web.Response {
	return responder(servicios.ResumenConductores(r))
}

func ConductoresShow(r *web.Request) *web.Response { return responder(servicios.Conductor(r, id(r))) }

func ConductoresStore(r *web.Request) *web.Response {
	var d servicios.ConductorDatos
	if err := r.BindInto(&d); err != nil {
		return web.Fail(err)
	}
	c, err := servicios.CrearConductor(r, d)
	return creado(r, c, c.ID, "/api/conductor/", err)
}

func ConductoresUpdate(r *web.Request) *web.Response {
	var d servicios.ConductorDatos
	if err := r.BindInto(&d); err != nil {
		return web.Fail(err)
	}
	return responder(servicios.EditarConductor(r, id(r), d))
}

// creado es CreatedAtAction de .NET: 201 con la dirección completa del recurso nuevo en Location.
func creado(r *web.Request, valor any, nuevo int64, ruta string, err error) *web.Response {
	if err != nil {
		return web.Fail(err)
	}
	esquema := "http"
	if r.TLS != nil {
		esquema = "https"
	}
	return web.JSON(valor).WithStatus(http.StatusCreated).
		WithHeader("Location", esquema+"://"+r.Host+ruta+strconv.FormatInt(nuevo, 10))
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
