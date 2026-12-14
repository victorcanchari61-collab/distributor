// Package cierrescaja es CierreCajaController: la gestión de los cierres de caja de todos los trabajadores y
// el cuadre de sus cobros digitales. El cierre propio se hace en Mi Caja.
package cierrescaja

import (
	"strconv"

	"go.laravel.com/web"

	"app/handlers/gastosoperativos"
	"app/models"
	"app/permisos"
	"app/servicios"
)

func Index(r *web.Request) *web.Response {
	desde, res := gastosoperativos.Fecha(r, "desde")
	if res != nil {
		return res
	}
	hasta, res := gastosoperativos.Fecha(r, "hasta")
	if res != nil {
		return res
	}
	soloDe, err := soloDe(r)
	if err != nil {
		return web.Fail(err)
	}
	return responder(servicios.CierresCaja(r, desde, hasta, soloDe))
}

// Detalle es todo lo del cierre para revisar si cuadra: efectivo, digital y billetes.
func Detalle(r *web.Request) *web.Response {
	soloDe, err := soloDe(r)
	if err != nil {
		return web.Fail(err)
	}
	return responder(servicios.CierreDetalleDe(r, entero(r, "id"), soloDe))
}

func Anular(r *web.Request) *web.Response {
	soloDe, err := soloDe(r)
	if err != nil {
		return web.Fail(err)
	}
	return responder(servicios.AnularCierre(r, entero(r, "id"), gastosoperativos.UsuarioID(r), soloDe))
}

// CobrosDigitales: los Yape, Plin o transferencias no se cuentan en el cierre (esa plata no pasa por la caja),
// así que se cuadran aquí, buscándolos en el banco por su número de operación.
func CobrosDigitales(r *web.Request) *web.Response {
	desde, res := gastosoperativos.Fecha(r, "desde")
	if res != nil {
		return res
	}
	hasta, res := gastosoperativos.Fecha(r, "hasta")
	if res != nil {
		return res
	}
	soloDe, err := soloDe(r)
	if err != nil {
		return web.Fail(err)
	}
	return responder(servicios.CobrosDigitales(r, desde, hasta, soloDe))
}

func Verificar(r *web.Request) *web.Response {
	soloDe, err := soloDe(r)
	if err != nil {
		return web.Fail(err)
	}
	return responder(servicios.VerificarCobro(r, entero(r, "pagoId"), gastosoperativos.UsuarioID(r), soloDe))
}

func QuitarVerificacion(r *web.Request) *web.Response {
	soloDe, err := soloDe(r)
	if err != nil {
		return web.Fail(err)
	}
	return responder(servicios.QuitarVerificacionCobro(r, entero(r, "pagoId"), soloDe))
}

func Rechazar(r *web.Request) *web.Response {
	var d servicios.RechazoCobroDatos
	if err := r.BindInto(&d); err != nil {
		return web.Fail(err)
	}
	soloDe, err := soloDe(r)
	if err != nil {
		return web.Fail(err)
	}
	return responder(servicios.RechazarCobro(r, entero(r, "pagoId"), d, gastosoperativos.UsuarioID(r), soloDe))
}

// soloDe es de quién son los cierres y cobros que puede ver y tocar: nil si los de todos; su propio id si su
// alcance (Accesos → Alcance) lo limita a lo suyo.
func soloDe(r *web.Request) (*int64, error) {
	u := models.UsuarioActual(r)
	if u == nil {
		return nil, nil
	}
	alcance, err := permisos.Alcance(r, u.ID, "finanzas.cierres")
	if err != nil || alcance == permisos.AlcanceTodos {
		return nil, err
	}
	id := u.ID
	return &id, nil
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
