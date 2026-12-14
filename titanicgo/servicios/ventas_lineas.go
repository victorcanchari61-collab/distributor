package servicios

import (
	"context"
	"strings"

	"go.laravel.com/db"

	"app/models"
	"app/support/errores"
	"app/support/net"
)

// ventaProducto es el producto con su unidad base y sus presentaciones (GetConDetalleAsync).
type ventaProducto struct {
	models.Producto
	UnidadBase     *string
	Presentaciones []models.ProductoPresentacion
}

func ventaProductoDe(ctx context.Context, cache map[int64]*ventaProducto, id int64) (*ventaProducto, error) {
	if p, ok := cache[id]; ok {
		return p, nil
	}
	productos, err := db.Select[models.Producto](ctx, "select * from Productos where Id = ?", id)
	if err != nil {
		return nil, err
	}
	if len(productos) == 0 {
		cache[id] = nil
		return nil, nil
	}
	p := &ventaProducto{Producto: productos[0]}
	unidades, err := db.Select[string](ctx, "select Codigo from UnidadesMedida where Id = ?", p.UnidadBaseId)
	if err != nil {
		return nil, err
	}
	if len(unidades) > 0 {
		p.UnidadBase = &unidades[0]
	}
	if p.Presentaciones, err = db.Select[models.ProductoPresentacion](ctx,
		"select * from ProductoPresentaciones where ProductoId = ? order by Id", id); err != nil {
		return nil, err
	}
	cache[id] = p
	return p, nil
}

func (p *ventaProducto) presentacion(id int64) *models.ProductoPresentacion {
	for i := range p.Presentaciones {
		if p.Presentaciones[i].ID == id {
			return &p.Presentaciones[i]
		}
	}
	return nil
}

var ventaUno = net.DeEntero(1)

// seVende es DisponibilidadPresentacion.SeVende: la presentación tiene que estar activa y ser de venta; sin
// presentación manda la fila de factor 1, y si el producto no tiene ninguna no hay nada que la apague.
func (p *ventaProducto) seVende(presentacion *models.ProductoPresentacion) bool {
	if presentacion != nil {
		return presentacion.Activo && presentacion.EsVenta
	}
	bases, alguna := 0, false
	for _, pr := range p.Presentaciones {
		if pr.Factor.Equal(ventaUno.Decimal) && pr.Activo {
			bases++
			alguna = alguna || pr.EsVenta
		}
	}
	return bases == 0 || alguna
}

// ventaPresentacion es GetPresentacionAsync con sus dos reglas: que exista y que sea del producto.
func ventaPresentacion(ctx context.Context, p *ventaProducto, presentacionID int64) (*models.ProductoPresentacion, error) {
	lista, err := db.Select[models.ProductoPresentacion](ctx, "select * from ProductoPresentaciones where Id = ?", presentacionID)
	if err != nil {
		return nil, err
	}
	if len(lista) == 0 {
		return nil, errores.Invalido("La presentación indicada no existe")
	}
	if lista[0].ProductoId != p.ID {
		return nil, errores.Invalido("La presentación '%s' no es de '%s'.", lista[0].Nombre, p.Nombre)
	}
	return &lista[0], nil
}

// ventaResolverLineas es ResolverLineasAsync: producto y presentación de cada línea, la cantidad en unidad
// base y el precio por unidad derivado del de la presentación. Nada se vende por debajo del costo.
func ventaResolverLineas(ctx context.Context, cache map[int64]*ventaProducto, detalle []LineaVentaDatos, pedidoID int64) ([]models.PedidoDetalle, error) {
	var lineas []models.PedidoDetalle
	var bajoCosto []string
	for _, linea := range detalle {
		producto, err := ventaProductoDe(ctx, cache, linea.ProductoID)
		if err != nil {
			return nil, err
		}
		if producto == nil {
			return nil, errores.Invalido("No existe el producto %d", linea.ProductoID)
		}
		if !producto.ControlaStock {
			return nil, errores.Invalido("'%s' no controla stock: no se puede vender.", producto.Nombre)
		}
		factor := net.DeEntero(1)
		var presentacion *models.ProductoPresentacion
		if linea.PresentacionID != nil {
			if presentacion, err = ventaPresentacion(ctx, producto, *linea.PresentacionID); err != nil {
				return nil, err
			}
			factor = presentacion.Factor
		}
		if !linea.Anulado && !producto.seVende(presentacion) {
			nombre := "su unidad base"
			if presentacion != nil {
				nombre = presentacion.Nombre
			}
			return nil, errores.Invalido("'%s' no se vende en %s: elige otra presentación o quita la línea.", producto.Nombre, nombre)
		}
		cantidad := linea.Cantidad.Por(factor)
		if !linea.Anulado {
			if bajo := ventaBajoCosto(producto, presentacion, linea.PrecioUnitario, factor); bajo != "" {
				bajoCosto = append(bajoCosto, bajo)
			}
		}
		precioUnitario := ventaCero()
		if !cantidad.IsZero() {
			precioUnitario = compraDividir(linea.PrecioUnitario, factor).Redondear(4)
		}
		var id int64
		if linea.ID != nil {
			id = *linea.ID
		}
		var presentacionID *int64
		if presentacion != nil {
			presentacionID = &presentacion.ID
		}
		lineas = append(lineas, models.PedidoDetalle{ID: id, PedidoId: pedidoID, ProductoId: producto.ID,
			PresentacionId: presentacionID, CantidadPresentacion: linea.Cantidad, Cantidad: cantidad,
			PrecioPresentacion: linea.PrecioUnitario, PrecioUnitario: precioUnitario, AfectoIgv: producto.AfectoIgv,
			Anulado: linea.Anulado})
	}
	if err := ventaExigirSobreCosto(bajoCosto); err != nil {
		return nil, err
	}
	return lineas, nil
}

// ventaBajoCosto describe la línea si su precio queda por debajo del costo de referencia; "" si está bien o
// no hay costo con qué comparar.
func ventaBajoCosto(p *ventaProducto, presentacion *models.ProductoPresentacion, precio, factor net.Decimal) string {
	if p.CostoReferencia == nil || p.CostoReferencia.Signo() <= 0 || factor.Signo() <= 0 {
		return ""
	}
	costo := *p.CostoReferencia
	// Tolerancia de un décimo de centavo por unidad base: el precio por unidad sale de dividir.
	if InventarioDividir(precio, factor).Cmp(costo.Menos(net.D("0.0001")).Decimal) >= 0 {
		return ""
	}
	medida := "unidad"
	switch {
	case presentacion != nil:
		medida = presentacion.Nombre
	case p.UnidadBase != nil:
		medida = *p.UnidadBase
	}
	return p.Nombre + " (" + medida + "): precio S/ " + ventaTexto2(precio) + ", costo S/ " +
		ventaTexto2(costo.Por(factor).Redondear(2))
}

func ventaExigirSobreCosto(bajoCosto []string) error {
	if len(bajoCosto) == 0 {
		return nil
	}
	return errores.Invalido("%s", "No se puede vender por debajo del costo — "+strings.Join(bajoCosto, "; ")+
		". Sube el precio, o corrige el costo en Productos si está mal.")
}

// ventaExigirPreciosSobreCosto es la misma regla para líneas ya armadas (las de un pedido que se confirma).
func ventaExigirPreciosSobreCosto(ctx context.Context, cache map[int64]*ventaProducto, lineas []models.PedidoDetalle) error {
	var bajoCosto []string
	for _, l := range lineas {
		if l.Anulado {
			continue
		}
		producto, err := ventaProductoDe(ctx, cache, l.ProductoId)
		if err != nil {
			return err
		}
		if producto == nil {
			continue
		}
		var presentacion *models.ProductoPresentacion
		if l.PresentacionId != nil {
			presentacion = producto.presentacion(*l.PresentacionId)
		}
		factor := net.DeEntero(1)
		if l.CantidadPresentacion.Signo() > 0 {
			factor = compraDividir(l.Cantidad, l.CantidadPresentacion)
		}
		if bajo := ventaBajoCosto(producto, presentacion, l.PrecioPresentacion, factor); bajo != "" {
			bajoCosto = append(bajoCosto, bajo)
		}
	}
	return ventaExigirSobreCosto(bajoCosto)
}

// ventaResolverRecojos resuelve producto y presentación de cada recojo. A diferencia de una línea de venta no
// se exige que se venda en esa presentación: un recojo entra, no sale.
func ventaResolverRecojos(ctx context.Context, cache map[int64]*ventaProducto, recojos []RecojoDatos, usuarioID *int64) ([]models.RecojoVenta, error) {
	var lista []models.RecojoVenta
	for _, r := range recojos {
		if r.Cantidad.Signo() <= 0 {
			return nil, errores.Invalido("La cantidad a recoger tiene que ser mayor que cero.")
		}
		producto, err := ventaProductoDe(ctx, cache, r.ProductoID)
		if err != nil {
			return nil, err
		}
		if producto == nil {
			return nil, errores.Invalido("No existe el producto %d", r.ProductoID)
		}
		if !producto.ControlaStock {
			return nil, errores.Invalido("'%s' no controla stock: no se puede recoger.", producto.Nombre)
		}
		factor := net.DeEntero(1)
		var presentacionID *int64
		if r.PresentacionID != nil {
			presentacion, err := ventaPresentacion(ctx, producto, *r.PresentacionID)
			if err != nil {
				return nil, err
			}
			factor, presentacionID = presentacion.Factor, &presentacion.ID
		}
		lista = append(lista, models.RecojoVenta{ProductoId: producto.ID, PresentacionId: presentacionID,
			CantidadPresentacion: r.Cantidad, Cantidad: r.Cantidad.Por(factor), PrecioUnitario: r.PrecioUnitario,
			Importe: r.Cantidad.Por(r.PrecioUnitario).Redondear(2), MotivoId: r.MotivoID,
			Observacion: limpiar(r.Observacion), UsuarioId: usuarioID, Estado: models.RecojoPendiente})
	}
	return lista, nil
}

// ventaExigirMotivos es ExigirMotivosAsync: cada motivo tiene que existir y estar activo.
func ventaExigirMotivos(ctx context.Context, ids []int64) (map[int64]models.MotivoNovedad, error) {
	motivos := map[int64]models.MotivoNovedad{}
	if len(ids) == 0 {
		return motivos, nil
	}
	filas, err := db.Select[models.MotivoNovedad](ctx, "select * from MotivosNovedad where Id in (?)", db.In(ids))
	if err != nil {
		return nil, err
	}
	for _, m := range filas {
		motivos[m.ID] = m
	}
	vistos := map[int64]bool{}
	for _, id := range ids {
		if vistos[id] {
			continue
		}
		vistos[id] = true
		m, ok := motivos[id]
		if !ok {
			return nil, errores.Invalido("El motivo elegido ya no existe.")
		}
		if !m.Activo {
			return nil, errores.Invalido("El motivo \"%s\" está desactivado. Elige otro.", m.Nombre)
		}
	}
	return motivos, nil
}

// ventaAlmacenActivo: el almacén tiene que existir (404) y estar activo.
func ventaAlmacenActivo(ctx context.Context, id int64) error {
	almacen, err := InventarioAlmacen(ctx, id)
	if err != nil {
		return err
	}
	if !almacen.Activo {
		return errores.Invalido("El almacén está desactivado")
	}
	return nil
}
