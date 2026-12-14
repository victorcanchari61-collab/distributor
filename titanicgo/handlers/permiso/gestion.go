package permiso

import (
	"encoding/json"
	"io"
	"strconv"
	"strings"

	"go.laravel.com/web"

	"app/models"
	"app/servicios"
	"app/support/errores"
)

// La pantalla de Accesos: alcances y horarios de los roles, excepciones por persona y solicitudes.

func AlcancesDeRol(r *web.Request) *web.Response {
	return responder(servicios.AlcancesDeRol(r, numero(r, "rolId")))
}

func GuardarAlcancesRol(r *web.Request) *web.Response {
	var a servicios.Alcances
	if err := leer(r, &a); err != nil {
		return web.Fail(err)
	}
	return sinContenido(servicios.GuardarAlcancesRol(r, numero(r, "rolId"), a))
}

func AlcancesDeUsuario(r *web.Request) *web.Response {
	return responder(servicios.AlcancesDeUsuario(r, numero(r, "usuarioId")))
}

func GuardarAlcancesUsuario(r *web.Request) *web.Response {
	var a servicios.Alcances
	if err := leer(r, &a); err != nil {
		return web.Fail(err)
	}
	quien := models.UsuarioActual(r).ID
	return sinContenido(servicios.GuardarAlcancesUsuario(r, numero(r, "usuarioId"), a, &quien))
}

func HorariosDeRol(r *web.Request) *web.Response {
	return responder(servicios.HorariosDeRol(r, numero(r, "rolId")))
}

func GuardarHorariosRol(r *web.Request) *web.Response {
	var horarios []servicios.HorarioPermiso
	if err := leer(r, &horarios); err != nil {
		return web.Fail(err)
	}
	return sinContenido(servicios.GuardarHorariosRol(r, numero(r, "rolId"), horarios))
}

// DeUsuario son las excepciones de una persona, vigentes y pasadas.
func DeUsuario(r *web.Request) *web.Response {
	return responder(servicios.Excepciones(r, numero(r, "usuarioId")))
}

// Conceder exige "editar accesos": conceder permisos es configurar accesos, y separarlo dejaría que alguien
// se autoconcediera lo que quisiera.
func Conceder(r *web.Request) *web.Response {
	var d servicios.ConcederPermiso
	if err := leer(r, &d); err != nil {
		return web.Fail(err)
	}
	quien := models.UsuarioActual(r).ID
	return responder(servicios.Conceder(r, d, &quien))
}

func Revocar(r *web.Request) *web.Response {
	return sinContenido(servicios.Revocar(r, numero(r, "id")))
}

// Solicitar no exige permiso: pedir tiene que poder hacerlo cualquiera con sesión, justo quien está bloqueado.
func Solicitar(r *web.Request) *web.Response {
	var d servicios.SolicitarPermiso
	if err := leer(r, &d); err != nil {
		return web.Fail(err)
	}
	return responder(servicios.Solicitar(r, models.UsuarioActual(r).ID, d))
}

func MisSolicitudes(r *web.Request) *web.Response {
	return responder(servicios.MisSolicitudes(r, models.UsuarioActual(r).ID))
}

func Solicitudes(r *web.Request) *web.Response {
	// Como bool.TryParse de .NET: solo "true" o "false", sin importar mayúsculas.
	solo := false
	if texto, hay := r.URL.Query()["soloPendientes"]; hay && len(texto) > 0 {
		switch strings.ToLower(strings.TrimSpace(texto[0])) {
		case "true":
			solo = true
		case "false":
		default:
			return web.Fail(errores.Invalido("The value '%s' is not valid.", texto[0]))
		}
	}
	return responder(servicios.Solicitudes(r, solo))
}

func Aprobar(r *web.Request) *web.Response {
	var d servicios.AprobarSolicitud
	if err := leer(r, &d); err != nil {
		return web.Fail(err)
	}
	return responder(servicios.Aprobar(r, numero(r, "id"), models.UsuarioActual(r).ID, d))
}

func Rechazar(r *web.Request) *web.Response {
	var d servicios.RechazarSolicitud
	if err := leer(r, &d); err != nil {
		return web.Fail(err)
	}
	return responder(servicios.Rechazar(r, numero(r, "id"), models.UsuarioActual(r).ID, d))
}

// leer decodifica el cuerpo JSON tal cual: objetos, listas o mapas, sin pasar por el binding del framework.
func leer(r *web.Request, destino any) error {
	cuerpo, err := io.ReadAll(r.Body)
	if err != nil {
		return err
	}
	if err := json.Unmarshal(cuerpo, destino); err != nil {
		if app, ok := err.(*errores.App); ok {
			return app
		}
		return errores.Invalido("El cuerpo de la petición no es válido")
	}
	return nil
}

func responder[T any](valor T, err error) *web.Response {
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(valor)
}

func sinContenido(err error) *web.Response {
	if err != nil {
		return web.Fail(err)
	}
	return web.NoContent()
}

func numero(r *web.Request, nombre string) int64 {
	n, _ := strconv.ParseInt(r.PathValue(nombre), 10, 64)
	return n
}
