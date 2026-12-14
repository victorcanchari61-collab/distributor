package servicios

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strconv"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/support/errores"
	"app/support/net"
	"app/tiemporeal"
)

// Lo que el cliente hace con su sesión del portal (CotizacionService en .NET): el catálogo con sus precios, sus
// favoritos y sus cotizaciones.

const (
	// Tope sano de una cotización: es un pedido de precios, no el inventario entero.
	portalMaximoLineas = 80
	// Cuántas puede tener en espera a la vez: que no llene la bandeja del vendedor.
	portalMaximoEnEspera = 10
)

type PortalCotizacionNueva struct {
	Nota    *string                 `json:"nota"`
	Detalle []PortalCotizacionLinea `json:"detalle"`
}

type PortalCotizacionLinea struct {
	PresentacionID int64       `json:"presentacionId"`
	Cantidad       net.Decimal `json:"cantidad"`
}

// PortalCatalogo es el catálogo con la lista del cliente. Las demás listas no son asunto suyo.
func PortalCatalogo(ctx context.Context) (*CatalogoCliente, error) {
	a, err := portalAccesoActual(ctx)
	if err != nil {
		return nil, err
	}
	catalogo, err := portalCatalogoDe(ctx, a.cliente.ListaPrecioId)
	if err != nil {
		return nil, err
	}
	catalogo.Listas = []CatalogoLista{}
	return catalogo, nil
}

func PortalMisCotizaciones(ctx context.Context) ([]CotizacionRespuesta, error) {
	a, err := portalAccesoActual(ctx)
	if err != nil {
		return nil, err
	}
	filas, err := db.Select[cotizacionFila](ctx, cotizacionSelect+
		" where c.ClienteId = ? order by c.Fecha desc, c.Id desc limit 100", a.ClienteId)
	if err != nil {
		return nil, err
	}
	return cotizacionMapear(ctx, filas)
}

func PortalFavoritos(ctx context.Context) ([]int64, error) {
	a, err := portalAccesoActual(ctx)
	if err != nil {
		return nil, err
	}
	return portalFavoritosDe(ctx, a.ClienteId)
}

// PortalMarcarFavorito marca o desmarca una presentación. Solo se marca lo que el cliente puede ver; desmarcar no
// lo exige: una que dejó de venderse también se tiene que poder quitar.
func PortalMarcarFavorito(ctx context.Context, presentacionID int64, favorito bool) ([]int64, error) {
	a, err := portalAccesoActual(ctx)
	if err != nil {
		return nil, err
	}
	catalogo, err := portalCatalogoDe(ctx, a.cliente.ListaPrecioId)
	if err != nil {
		return nil, err
	}
	var productoID int64
	for _, p := range catalogo.Productos {
		for _, pr := range p.Presentaciones {
			if pr.ID == presentacionID && productoID == 0 {
				productoID = p.ID
			}
		}
	}
	if productoID == 0 && favorito {
		return nil, errores.NoEncontrado("Esa presentación no está en el catálogo.")
	}

	existentes, err := db.Select[models.ClienteFavorito](ctx,
		"select * from ClienteFavoritos where ClienteId = ? and PresentacionId = ? limit 1", a.ClienteId, presentacionID)
	if err != nil {
		return nil, err
	}
	switch {
	case favorito && len(existentes) == 0:
		f := models.ClienteFavorito{ClienteId: a.ClienteId, ProductoId: productoID, PresentacionId: presentacionID,
			Fecha: net.Ahora()}
		// Dos toques seguidos al corazón: si el otro ya lo marcó, el resultado es el que se quería.
		if err := model.Create(ctx, &f); err != nil && !portalEsDuplicado(err) {
			return nil, err
		}
	case !favorito && len(existentes) > 0:
		if err := model.Delete(ctx, &existentes[0]); err != nil {
			return nil, err
		}
	}
	return portalFavoritosDe(ctx, a.ClienteId)
}

// PortalCrearCotizacion guarda lo que el cliente pide, con los precios de su lista, y avisa a quien atiende su
// ruta.
func PortalCrearCotizacion(ctx context.Context, d PortalCotizacionNueva) (CotizacionRespuesta, error) {
	a, err := portalAccesoActual(ctx)
	if err != nil {
		return CotizacionRespuesta{}, err
	}
	cliente := a.cliente

	// Varias líneas de la misma presentación se juntan: el carrito puede mandar el mismo saco dos veces.
	type pedida struct {
		presentacionID int64
		cantidad       net.Decimal
	}
	var pedidas []pedida
	posicion := map[int64]int{}
	for _, l := range d.Detalle {
		if l.Cantidad.Signo() <= 0 {
			continue
		}
		if i, ok := posicion[l.PresentacionID]; ok {
			pedidas[i].cantidad = pedidas[i].cantidad.Mas(l.Cantidad)
			continue
		}
		posicion[l.PresentacionID] = len(pedidas)
		pedidas = append(pedidas, pedida{l.PresentacionID, l.Cantidad})
	}
	if len(pedidas) == 0 {
		return CotizacionRespuesta{}, errores.Invalido("Agrega al menos un producto a tu cotización.")
	}
	if len(pedidas) > portalMaximoLineas {
		return CotizacionRespuesta{}, errores.Invalido("Una cotización puede tener hasta %d productos distintos.", portalMaximoLineas)
	}
	tope := net.DeEntero(100_000).Decimal
	for _, p := range pedidas {
		if p.cantidad.Cmp(tope) > 0 {
			return CotizacionRespuesta{}, errores.Invalido("Revisa las cantidades: hay una demasiado grande.")
		}
	}

	var nota *string
	if d.Nota != nil && strings.TrimSpace(*d.Nota) != "" {
		n := strings.TrimSpace(*d.Nota)
		nota = &n
	}
	if nota != nil && largoNet(*nota) > 300 {
		return CotizacionRespuesta{}, errores.Invalido("La nota puede tener hasta 300 caracteres.")
	}

	enEspera, err := db.Select[int64](ctx, "select count(*) from Cotizaciones where ClienteId = ? and Estado = ?",
		cliente.ID, CotizacionEnEspera)
	if err != nil {
		return CotizacionRespuesta{}, err
	}
	if enEspera[0] >= portalMaximoEnEspera {
		return CotizacionRespuesta{}, errores.Invalido(
			"Ya tienes %d cotizaciones en espera. Espera a que tu vendedor las atienda o cancela alguna.", portalMaximoEnEspera)
	}

	// Los precios los pone el catálogo con la lista del cliente, igual que lo que ve en pantalla.
	catalogo, err := portalCatalogoDe(ctx, cliente.ListaPrecioId)
	if err != nil {
		return CotizacionRespuesta{}, err
	}
	type item struct {
		productoID   int64
		presentacion CatalogoClientePresentacion
	}
	porPresentacion := map[int64]item{}
	for _, p := range catalogo.Productos {
		for _, pr := range p.Presentaciones {
			porPresentacion[pr.ID] = item{p.ID, pr}
		}
	}

	detalle := make([]models.CotizacionDetalle, 0, len(pedidas))
	total := net.DeEntero(0)
	for _, p := range pedidas {
		it, ok := porPresentacion[p.presentacionID]
		if !ok {
			return CotizacionRespuesta{}, errores.Invalido(
				"Un producto de tu cotización ya no está disponible. Actualiza el catálogo e inténtalo de nuevo.")
		}
		precio := portalPrecioPorCantidad(it.presentacion, p.cantidad)
		subtotal := p.cantidad.Por(precio).Redondear(2)
		total = total.Mas(subtotal)
		detalle = append(detalle, models.CotizacionDetalle{ProductoId: it.productoID, PresentacionId: p.presentacionID,
			Cantidad: p.cantidad, PrecioPresentacion: precio, Subtotal: subtotal})
	}

	// A quien atiende la ruta del cliente (el cliente ya no guarda vendedor propio).
	vendedores, err := portalVendedoresDeRuta(ctx, cliente.RutaId)
	if err != nil {
		return CotizacionRespuesta{}, err
	}

	fecha := net.Ahora()
	cotizacion := models.Cotizacion{ClienteId: cliente.ID, ListaPrecioId: catalogo.ListaID, Fecha: fecha,
		Estado: CotizacionEnEspera, Nota: nota, Total: total}
	if len(vendedores) > 0 {
		cotizacion.VendedorId = &vendedores[0].ID
	}
	err = db.Transaction(ctx, func(ctx context.Context) error {
		numero, err := portalSiguienteNumero(ctx)
		if err != nil {
			return err
		}
		cotizacion.Numero = numero
		if err := model.Create(ctx, &cotizacion); err != nil {
			return err
		}
		for i := range detalle {
			detalle[i].CotizacionId = cotizacion.ID
			if err := model.Create(ctx, &detalle[i]); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return CotizacionRespuesta{}, err
	}

	creada, err := portalCotizacion(ctx, cotizacion.ID)
	if err != nil {
		return creada, err
	}
	// .NET responde con la entidad que tiene en memoria: la fecha recién puesta lleva su "Z".
	creada.Fecha = fecha
	tiemporeal.Avisar("cotizaciones", "creada", creada)
	portalAvisarVendedores(ctx, vendedores, creada)
	return creada, nil
}

// PortalCancelarCotizacion retira una cotización que sigue en espera. La de otro cliente es como si no existiera.
func PortalCancelarCotizacion(ctx context.Context, id int64) (CotizacionRespuesta, error) {
	a, err := portalAccesoActual(ctx)
	if err != nil {
		return CotizacionRespuesta{}, err
	}
	filas, err := db.Select[models.Cotizacion](ctx, "select * from Cotizaciones where Id = ?", id)
	if err != nil {
		return CotizacionRespuesta{}, err
	}
	if len(filas) == 0 || filas[0].ClienteId != a.ClienteId {
		return CotizacionRespuesta{}, errores.NoEncontrado("No encontramos esa cotización.")
	}
	cotizacion := filas[0]
	if cotizacion.Estado != CotizacionEnEspera {
		return CotizacionRespuesta{}, errores.Invalido("Solo se puede cancelar una cotización que sigue en espera.")
	}

	cierre := net.Ahora()
	cotizacion.Estado = CotizacionCancelada
	cotizacion.FechaCierre = &cierre
	if err := model.Save(ctx, &cotizacion); err != nil {
		return CotizacionRespuesta{}, err
	}

	cancelada, err := portalCotizacion(ctx, id)
	if err != nil {
		return cancelada, err
	}
	cancelada.FechaCierre = &cierre
	tiemporeal.Avisar("cotizaciones", "cancelada", cancelada)
	return cancelada, nil
}

// ================================================================ Apoyo

// portalCatalogoDe es el catálogo con la lista del cliente; si su lista ya no está activa, con la predeterminada.
func portalCatalogoDe(ctx context.Context, listaID *int64) (*CatalogoCliente, error) {
	catalogo, err := CatalogoDeLista(ctx, listaID)
	var app *errores.App
	if listaID != nil && errors.As(err, &app) && app.Status == 404 {
		return CatalogoDeLista(ctx, nil)
	}
	return catalogo, err
}

// portalPrecioPorCantidad es el precio del escalón más alto que alcanza esa cantidad, o el normal.
func portalPrecioPorCantidad(p CatalogoClientePresentacion, cantidad net.Decimal) net.Decimal {
	var elegido *CatalogoPublicoEscalon
	for i, e := range p.Escalones {
		if e.CantidadMinima.Cmp(cantidad.Decimal) <= 0 && (elegido == nil || e.CantidadMinima.Cmp(elegido.CantidadMinima.Decimal) > 0) {
			elegido = &p.Escalones[i]
		}
	}
	if elegido != nil {
		return elegido.Precio
	}
	return p.Precio
}

func portalFavoritosDe(ctx context.Context, clienteID int64) ([]int64, error) {
	ids, err := db.Select[int64](ctx,
		"select PresentacionId from ClienteFavoritos where ClienteId = ? order by Fecha, Id", clienteID)
	if ids == nil {
		ids = []int64{}
	}
	return ids, err
}

// portalSiguienteNumero sigue al correlativo de la última cotización: CT-0001, CT-0002…
func portalSiguienteNumero(ctx context.Context) (string, error) {
	ultimo, err := db.Select[string](ctx, "select Numero from Cotizaciones order by Id desc limit 1")
	if err != nil {
		return "", err
	}
	correlativo := 1
	if len(ultimo) > 0 {
		partes := strings.Split(ultimo[0], "-")
		if n, err := strconv.Atoi(partes[len(partes)-1]); err == nil {
			correlativo = n + 1
		}
	}
	return fmt.Sprintf("CT-%04d", correlativo), nil
}

func portalCotizacion(ctx context.Context, id int64) (CotizacionRespuesta, error) {
	filas, err := db.Select[cotizacionFila](ctx, cotizacionSelect+" where c.Id = ?", id)
	if err != nil {
		return CotizacionRespuesta{}, err
	}
	lista, err := cotizacionMapear(ctx, filas)
	if err != nil || len(lista) == 0 {
		return CotizacionRespuesta{}, err
	}
	return lista[0], nil
}

// portalAvisarVendedores manda un WhatsApp a cada vendedor de la ruta con teléfono. Si no sale, no importa: la
// cotización ya está guardada y aparece en su bandeja y en el aviso en tiempo real.
func portalAvisarVendedores(ctx context.Context, vendedores []models.Usuario, c CotizacionRespuesta) {
	if len(vendedores) == 0 || WhatsAppEnviarTexto == nil {
		return
	}
	productos := strconv.Itoa(len(c.Detalle)) + " productos"
	if len(c.Detalle) == 1 {
		productos = "1 producto"
	}
	mensaje := "Nueva cotización " + c.Numero + " de " + c.Cliente + ": " + productos + ", S/ " + ventaN2(c.Total) + "."
	if c.Nota != nil {
		mensaje += "\nNota: " + *c.Nota
	}
	mensaje += "\n\nPara atenderla: Pedidos › Nuevo pedido › Jalar cotización."

	for _, v := range vendedores {
		telefono := ""
		if v.Telefono != nil {
			telefono = clienteNoDigitos.ReplaceAllString(*v.Telefono, "")
		}
		if len(telefono) < 9 {
			continue
		}
		enviado, motivo, err := WhatsAppEnviarTexto(ctx, telefono, mensaje)
		if err != nil || !enviado {
			slog.WarnContext(ctx, "Cotización: no salió el aviso al vendedor", "numero", c.Numero, "vendedor", v.ID,
				"motivo", motivo, "error", err)
		}
	}
}

// portalEsDuplicado reconoce el choque con el índice único (ClienteId, PresentacionId): MySQL 1062.
func portalEsDuplicado(err error) bool {
	return strings.Contains(err.Error(), "Error 1062")
}
