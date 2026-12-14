// Package micaja es MiCajaController: la caja de quien está logueado, su propio dinero en la ruta. Cualquier
// usuario ve la suya y la cierra sin un permiso de Finanzas (es "lo mío", como Mi Perfil); registrar un
// ingreso o un egreso sí pide su permiso (finanzas.caja: ingreso / egreso).
package micaja

import (
	"time"

	"go.laravel.com/web"

	"app/handlers/gastosoperativos"
	"app/handlers/problema"
	"app/models"
	"app/permisos"
	"app/servicios"
)

func Show(r *web.Request) *web.Response {
	caja, err := servicios.CuentaExigirCajaUsuario(r, usuario(r))
	if err != nil {
		return web.Fail(err)
	}
	return responder(servicios.CuentaFinancieraDetalle(r, caja.ID))
}

func Movimientos(r *web.Request) *web.Response {
	desde, hasta, res := rango(r)
	if res != nil {
		return res
	}
	caja, err := servicios.CuentaExigirCajaUsuario(r, usuario(r))
	if err != nil {
		return web.Fail(err)
	}
	return responder(servicios.MovimientosDeCuenta(r, caja.ID, desde, hasta))
}

// Digitales es lo que cobró o pagó por Yape, Plin o transferencia: no pasa por su caja, pero es suyo.
func Digitales(r *web.Request) *web.Response {
	desde, hasta, res := rango(r)
	if res != nil {
		return res
	}
	return responder(servicios.CuentaMovimientosDigitales(r, usuario(r), desde, hasta))
}

// Ingreso es uno libre a la propia caja: no hace falta que sea una venta.
func Ingreso(r *web.Request) *web.Response { return registrar(r, servicios.OperativoIngreso) }

// Egreso es uno libre de la propia caja: un pasaje, combustible, un gasto de ruta.
func Egreso(r *web.Request) *web.Response { return registrar(r, servicios.OperativoEgreso) }

// Movimiento es la ruta de antes, para el APK que ya está instalado: pide el mismo permiso que las nuevas,
// según el tipo, y responde el mismo 403.
func Movimiento(r *web.Request) *web.Response {
	var d servicios.MovimientoOperativoDatos
	if err := r.BindInto(&d); err != nil {
		return web.Fail(err)
	}
	tipo, accion := servicios.OperativoEgreso, permisos.Egreso
	if d.Tipo == servicios.OperativoIngreso {
		tipo, accion = servicios.OperativoIngreso, permisos.Ingreso
	}
	v, err := permisos.Resolver(r, usuario(r), "finanzas.caja", accion)
	if err != nil {
		return web.Fail(err)
	}
	if !v.Permitido {
		return gastosoperativos.Prohibido("finanzas.caja", accion)
	}
	return guardar(r, d, tipo)
}

// Destinos son las cuentas a las que puede entregar lo contado al cerrar.
func Destinos(r *web.Request) *web.Response {
	return responder(servicios.CierreDestinos(r, usuario(r)))
}

// Cerrar cuenta lo que tiene la caja y lo entrega a la Bóveda.
func Cerrar(r *web.Request) *web.Response {
	var d servicios.CerrarCajaDatos
	if err := r.BindInto(&d); err != nil {
		return web.Fail(err)
	}
	return responder(servicios.CerrarCaja(r, usuario(r), d))
}

func registrar(r *web.Request, tipo string) *web.Response {
	var d servicios.MovimientoOperativoDatos
	if err := r.BindInto(&d); err != nil {
		return web.Fail(err)
	}
	return guardar(r, d, tipo)
}

// guardar: la cuenta y el tipo los decide el servidor, nunca los que vengan en el cuerpo. Así nadie postea a
// la caja de otro, ni registra un egreso por la ruta del ingreso.
func guardar(r *web.Request, d servicios.MovimientoOperativoDatos, tipo string) *web.Response {
	uid := usuario(r)
	caja, err := servicios.CuentaExigirCajaUsuario(r, uid)
	if err != nil {
		return web.Fail(err)
	}
	d.CuentaFinancieraID, d.Tipo = caja.ID, tipo
	return responder(servicios.CrearMovimientoOperativo(r, d, &uid, false))
}

// rango lee ?desde y ?hasta como DateTime? de .NET: opcionales, y un 400 si no se pueden leer.
func rango(r *web.Request) (desde, hasta *time.Time, res *web.Response) {
	leer := func(campo string) (*time.Time, *web.Response) {
		texto := r.URL.Query().Get(campo)
		if texto == "" {
			return nil, nil
		}
		t, ok := servicios.InventarioFecha(texto)
		if !ok {
			return nil, problema.ValorInvalido(campo, texto)
		}
		return &t, nil
	}
	if desde, res = leer("desde"); res != nil {
		return nil, nil, res
	}
	hasta, res = leer("hasta")
	return desde, hasta, res
}

func usuario(r *web.Request) int64 {
	if u := models.UsuarioActual(r); u != nil {
		return u.ID
	}
	return 0
}

func responder[T any](valor T, err error) *web.Response {
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(valor)
}
