// Package crm es CrmController: Gestión y seguimiento de clientes y los reportes de quién compra menos (clientes
// con caída y vendedores con caída). El alcance de quien pregunta se aplica dentro de los servicios.
package crm

import (
	"strconv"
	"strings"
	"time"

	"go.laravel.com/web"

	"app/handlers/novedades"
	"app/handlers/problema"
	"app/servicios"
	"app/support/net"
)

// ------------------------------------------------------------------ Gestión y seguimiento

func Catalogo(r *web.Request) *web.Response { return web.JSON(servicios.SeguimientoCatalogo()) }

// Buscar son los clientes que coinciden con lo escrito (nombre, documento o código).
func Buscar(r *web.Request) *web.Response {
	clientes, err := servicios.SeguimientoBuscar(r, r.URL.Query().Get("buscar"))
	return responder(clientes, err)
}

// Agenda son los contactos programados (vencidos, de hoy y de los próximos días).
func Agenda(r *web.Request) *web.Response {
	q := r.URL.Query()
	todos := false
	if q.Has("todos") {
		switch strings.ToLower(strings.TrimSpace(q.Get("todos"))) {
		case "true":
			todos = true
		case "false":
		case "":
			return problema.ValorVacio("todos")
		default:
			return problema.ValorInvalido("todos", q.Get("todos"))
		}
	}
	dias := 14
	if q.Has("dias") {
		if q.Get("dias") == "" {
			return problema.ValorVacio("dias")
		}
		n, err := strconv.ParseInt(strings.TrimSpace(q.Get("dias")), 10, 32)
		if err != nil {
			return problema.ValorInvalido("dias", q.Get("dias"))
		}
		dias = int(n)
	}
	agenda, err := servicios.SeguimientoAgenda(r, !todos, dias)
	return responder(agenda, err)
}

func Ficha(r *web.Request) *web.Response {
	desde, hasta, malo := rango(r)
	if malo != nil {
		return malo
	}
	ficha, err := servicios.SeguimientoFicha(r, id(r), desde, hasta)
	return responder(ficha, err)
}

func Gestiones(r *web.Request) *web.Response {
	gestiones, err := servicios.SeguimientoGestiones(r, id(r))
	return responder(gestiones, err)
}

func Registrar(r *web.Request) *web.Response {
	d, malo := gestion(r)
	if malo != nil {
		return malo
	}
	g, err := servicios.RegistrarGestion(r, id(r), d)
	return responder(g, err)
}

func Actualizar(r *web.Request) *web.Response {
	d, malo := gestion(r)
	if malo != nil {
		return malo
	}
	g, err := servicios.ActualizarGestion(r, id(r), d)
	return responder(g, err)
}

// Reprogramar cambia el día y la hora de un contacto que sigue programado.
func Reprogramar(r *web.Request) *web.Response {
	var d struct {
		ProximoSeguimiento *net.Fecha `json:"proximoSeguimiento"`
	}
	if err := r.BindInto(&d); err != nil {
		return web.Fail(err)
	}
	// Sin fecha, .NET deja el DateTime en su valor por defecto (año 1), que cae antes de hoy.
	proximo := net.Fecha{}
	if d.ProximoSeguimiento != nil {
		proximo = *d.ProximoSeguimiento
	}
	g, err := servicios.ReprogramarGestion(r, id(r), proximo)
	return responder(g, err)
}

func Compras(r *web.Request) *web.Response {
	desde, hasta, malo := rango(r)
	if malo != nil {
		return malo
	}
	compras, err := servicios.SeguimientoCompras(r, id(r), desde, hasta)
	return responder(compras, err)
}

func Documentos(r *web.Request) *web.Response {
	documentos, err := servicios.SeguimientoDocumentos(r, id(r))
	return responder(documentos, err)
}

// ------------------------------------------------------------------ Reportes

// ClientesConCaida: lo comprado en el tramo contra el mismo tramo del mes (o año) anterior, por estado.
func ClientesConCaida(r *web.Request) *web.Response {
	desde, hasta, malo := rango(r)
	if malo != nil {
		return malo
	}
	ids := make([]*int64, 3)
	for i, campo := range []string{"mercadoId", "rutaId", "vendedorId"} {
		n, ok := problema.Entero(r, campo)
		if !ok {
			return problema.ValorInvalido(campo, r.URL.Query().Get(campo))
		}
		ids[i] = n
	}
	q := r.URL.Query()
	reporte, err := servicios.CaidaDeClientes(r, servicios.CaidaConsulta{
		Desde: desde, Hasta: hasta, MercadoID: ids[0], RutaID: ids[1], VendedorID: ids[2],
		Estado: q.Get("estado"), Buscar: q.Get("buscar"), Comparar: q.Get("comparar"),
	})
	return responder(reporte, err)
}

// QueDejoDeComprar: de un cliente, qué productos dejó de comprar frente al tramo anterior.
func QueDejoDeComprar(r *web.Request) *web.Response {
	desde, hasta, malo := rango(r)
	if malo != nil {
		return malo
	}
	clienteID, _ := strconv.ParseInt(r.PathValue("clienteId"), 10, 64)
	reporte, err := servicios.CaidaQueDejoDeComprarDe(r, clienteID, desde, hasta, r.URL.Query().Get("comparar"))
	return responder(reporte, err)
}

func VendedoresConCaida(r *web.Request) *web.Response {
	desde, hasta, malo := rango(r)
	if malo != nil {
		return malo
	}
	reporte, err := servicios.CaidaDeVendedores(r, desde, hasta, r.URL.Query().Get("comparar"))
	return responder(reporte, err)
}

// ------------------------------------------------------------------ Ayudas

func gestion(r *web.Request) (servicios.GuardarGestionDatos, *web.Response) {
	for _, campo := range []string{"TipoContacto", "Resultado"} {
		if novedades.NuloEn(r, campo) {
			return servicios.GuardarGestionDatos{}, novedades.Requerido(campo)
		}
	}
	var d servicios.GuardarGestionDatos
	if err := r.BindInto(&d); err != nil {
		return d, web.Fail(err)
	}
	return d, nil
}

func rango(r *web.Request) (*time.Time, *time.Time, *web.Response) {
	desde, ok := fecha(r, "desde")
	if !ok {
		return nil, nil, problema.ValorInvalido("desde", r.URL.Query().Get("desde"))
	}
	hasta, ok := fecha(r, "hasta")
	if !ok {
		return nil, nil, problema.ValorInvalido("hasta", r.URL.Query().Get("hasta"))
	}
	return desde, hasta, nil
}

// fecha lee ?campo como el DateTime? de ASP.NET: vacío es nil; con zona queda el instante en UTC.
func fecha(r *web.Request, campo string) (*time.Time, bool) {
	texto := r.URL.Query().Get(campo)
	if texto == "" {
		return nil, true
	}
	if t, err := time.Parse(time.RFC3339Nano, texto); err == nil {
		utc := t.In(net.Ahora().Location())
		return &utc, true
	}
	var f net.Fecha
	if err := f.UnmarshalText([]byte(texto)); err != nil {
		return nil, false
	}
	return &f.Time, true
}

func responder(valor any, err error) *web.Response {
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(valor)
}

func id(r *web.Request) int64 {
	n, _ := strconv.ParseInt(r.PathValue("id"), 10, 64)
	return n
}
