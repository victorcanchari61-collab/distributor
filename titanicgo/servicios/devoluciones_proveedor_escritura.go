package servicios

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/support/errores"
	"app/support/net"
	"app/tiemporeal"
)

// LineaDevolucionProveedorDatos es una línea de lo que se devuelve. Cantidad va en unidad base.
type LineaDevolucionProveedorDatos struct {
	CompraDetalleID int64       `json:"compraDetalleId"`
	Cantidad        net.Decimal `json:"cantidad"`
	Origen          string      `json:"origen"`
	Resolucion      string      `json:"resolucion"`
}

// DevolucionProveedorDatos es lo que se le devuelve al proveedor de una compra.
type DevolucionProveedorDatos struct {
	CompraID          int64                           `json:"compraId"`
	Motivo            string                          `json:"motivo"`
	Observacion       *string                         `json:"observacion"`
	AlmacenID         *int64                          `json:"almacenId"`
	FechaReposicion   *net.Fecha                      `json:"fechaReposicion"`
	SerieNotaCredito  *string                         `json:"serieNotaCredito"`
	NumeroNotaCredito *string                         `json:"numeroNotaCredito"`
	Detalle           []LineaDevolucionProveedorDatos `json:"detalle"`
}

func (d DevolucionProveedorDatos) validar() error {
	problemas := []string{
		errores.Si(d.CompraID <= 0, "Elige la compra"),
		errores.Si(strings.TrimSpace(d.Motivo) == "", "Indica por qué se devuelve"),
		catalogoMaximo("Motivo", d.Motivo, 150),
		catalogoMaximoNulo("Observacion", d.Observacion, 250),
		catalogoMaximoNulo("Serie Nota Credito", d.SerieNotaCredito, 10),
		catalogoMaximoNulo("Numero Nota Credito", d.NumeroNotaCredito, 20),
		errores.Si(len(d.Detalle) == 0, "Indica qué productos se devuelven"),
	}
	algunoRecibido := false
	for _, l := range d.Detalle {
		problemas = append(problemas,
			errores.Si(l.CompraDetalleID <= 0, "Elige el producto de la compra"),
			errores.Si(l.Cantidad.Signo() <= 0, "La cantidad a devolver debe ser mayor que cero"),
			errores.Si(l.Origen != DevolucionOrigenRecibido && l.Origen != DevolucionOrigenPendiente,
				"Indica si lo devuelto ya había llegado o no llegó"),
			errores.Si(l.Resolucion != DevolucionReposicion && l.Resolucion != DevolucionDescuento,
				"Indica si el proveedor lo repone o lo descuenta"))
		algunoRecibido = algunoRecibido || l.Origen == DevolucionOrigenRecibido
	}
	problemas = append(problemas,
		errores.Si(algunoRecibido && d.AlmacenID == nil, "Elige de qué almacén sale lo que ya había llegado"))
	return errores.Validar(problemas...)
}

// compraDeDevolucion es la compra con sus líneas (y el nombre y unidad de cada producto) y sus pagos.
type compraDeDevolucion struct {
	compra models.Compra
	lineas []*devolucionLineaCompra
	pagos  []models.CompraPago
}

type devolucionLineaCompra struct {
	models.CompraDetalle
	Producto *string `db:"ProductoNombre"`
	Unidad   *string `db:"UnidadCodigo"`
}

func (c compraDeDevolucion) linea(id int64) *devolucionLineaCompra {
	for _, l := range c.lineas {
		if l.ID == id {
			return l
		}
	}
	return nil
}

func (c compraDeDevolucion) detalles() []models.CompraDetalle {
	lista := make([]models.CompraDetalle, len(c.lineas))
	for i, l := range c.lineas {
		lista[i] = l.CompraDetalle
	}
	return lista
}

// total y pagado de la compra, los dos a centavos.
func (c compraDeDevolucion) totales() (net.Decimal, net.Decimal) {
	total, pagado := net.DeEntero(0), net.DeEntero(0)
	for _, l := range c.lineas {
		total = total.Mas(l.Cantidad.Por(l.CostoUnitario))
	}
	for _, p := range c.pagos {
		if !p.Anulado {
			pagado = pagado.Mas(p.Monto)
		}
	}
	return total.Redondear(2), pagado.Redondear(2)
}

func devolucionCompra(ctx context.Context, id int64) (compraDeDevolucion, error) {
	compra, err := compraOError(ctx, id)
	if err != nil {
		return compraDeDevolucion{}, err
	}
	lineas, err := db.Select[devolucionLineaCompra](ctx, `select cd.*, p.Nombre as ProductoNombre, um.Codigo as UnidadCodigo
		from CompraDetalle cd
		left join Productos p on p.Id = cd.ProductoId
		left join UnidadesMedida um on um.Id = p.UnidadBaseId
		where cd.CompraId = ? order by cd.Id`, id)
	if err != nil {
		return compraDeDevolucion{}, err
	}
	pagos, err := db.Select[models.CompraPago](ctx, "select * from CompraPago where CompraId = ? order by Id", id)
	if err != nil {
		return compraDeDevolucion{}, err
	}
	c := compraDeDevolucion{compra: compra, pagos: pagos}
	for i := range lineas {
		c.lineas = append(c.lineas, &lineas[i])
	}
	return c, nil
}

// CrearDevolucionProveedor registra la devolución: saca del stock lo que había llegado, ajusta las líneas de la
// compra y, si lo descontado ya estaba pagado, deja el saldo a favor. Todo o nada.
func CrearDevolucionProveedor(ctx context.Context, d DevolucionProveedorDatos) (DevolucionProveedorRespuesta, error) {
	if err := d.validar(); err != nil {
		return DevolucionProveedorRespuesta{}, err
	}
	var (
		id         int64
		compra     compraDeDevolucion
		fresca     net.Fecha
		saldo      net.Decimal
		descuento  net.Decimal
		cantidades = map[int64]net.Decimal{}
	)
	err := db.Transaction(ctx, func(ctx context.Context) error {
		var err error
		compra, err = devolucionCompra(ctx, d.CompraID)
		if err != nil {
			return err
		}
		if compra.compra.Estado == EstadoCompraAnulada {
			return errores.Invalido("Esta compra está anulada: no hay nada que devolver.")
		}

		// Una línea de la compra puede venir dos veces (una de lo recibido y otra de lo que no llegó), pero no dos
		// veces del mismo origen: sumarlas en silencio escondería un error de quien la arma.
		vistas := map[string]bool{}
		for _, l := range d.Detalle {
			clave := strconv.FormatInt(l.CompraDetalleID, 10) + "|" + l.Origen
			if vistas[clave] {
				return errores.Invalido("Hay un producto repetido: indica su cantidad una sola vez.")
			}
			vistas[clave] = true
		}

		// Todo se valida antes de mover nada.
		type par struct {
			detalle *devolucionLineaCompra
			linea   LineaDevolucionProveedorDatos
		}
		var lineas []par
		for _, l := range d.Detalle {
			detalle := compra.linea(l.CompraDetalleID)
			if detalle == nil {
				return errores.Invalido("La línea %d no es de esta compra.", l.CompraDetalleID)
			}
			unidad, nombre := devolucionTexto(detalle.Unidad), "El producto"
			if detalle.Producto != nil {
				nombre = *detalle.Producto
			}
			if l.Origen == DevolucionOrigenRecibido && l.Cantidad.Cmp(detalle.CantidadRecibida.Decimal) > 0 {
				return errores.Invalido("'%s': llegaron %s %s, no se puede devolver más que eso.",
					nombre, productoFactorTexto(detalle.CantidadRecibida), unidad)
			}
			pendiente := detalle.Cantidad.Menos(detalle.CantidadRecibida)
			if l.Origen == DevolucionOrigenPendiente && l.Cantidad.Cmp(pendiente.Decimal) > 0 {
				return errores.Invalido("'%s': faltan llegar %s %s, no se puede devolver más que eso.",
					nombre, productoFactorTexto(devolucionMax(net.DeEntero(0), pendiente)), unidad)
			}
			lineas = append(lineas, par{detalle, l})
		}

		var recibidas []LineaDevolucionProveedor
		hayReposicion := false
		descuento = net.DeEntero(0)
		for _, p := range lineas {
			if p.linea.Origen == DevolucionOrigenRecibido {
				recibidas = append(recibidas, LineaDevolucionProveedor{Detalle: p.detalle.CompraDetalle, Cantidad: p.linea.Cantidad})
			}
			hayReposicion = hayReposicion || p.linea.Resolucion == DevolucionReposicion
			if p.linea.Resolucion == DevolucionDescuento {
				descuento = descuento.Mas(p.linea.Cantidad.Por(p.detalle.CostoUnitario))
			}
		}
		descuento = descuento.Redondear(2)

		// Lo descontado baja primero lo que se debe; lo que pase de eso ya estaba pagado y queda a favor.
		total, pagado := compra.totales()
		deuda := devolucionMax(net.DeEntero(0), total.Menos(pagado))
		saldo = devolucionMax(net.DeEntero(0), descuento.Menos(deuda).Redondear(2))

		numero, err := devolucionSiguienteNumero(ctx)
		if err != nil {
			return err
		}
		fresca = net.Ahora()
		actor := compraActor(ctx)

		var documento *models.DocumentoInventario
		if len(recibidas) > 0 {
			doc, err := InventarioDevolucionProveedor(ctx, numero, compra.compra, *d.AlmacenID, recibidas, fresca, actor)
			if err != nil {
				return err
			}
			documento = &doc
		}

		devolucion := models.DevolucionProveedor{Numero: numero, CompraId: compra.compra.ID,
			ProveedorId: compra.compra.ProveedorId, Fecha: fresca, Estado: DevolucionProveedorConfirmada,
			Motivo: strings.TrimSpace(d.Motivo), Observacion: limpiar(d.Observacion),
			SerieNotaCredito: limpiar(d.SerieNotaCredito), NumeroNotaCredito: limpiar(d.NumeroNotaCredito),
			MontoDescuento: descuento, SaldoFavorGenerado: saldo, UsuarioId: actor, FechaCreacion: net.Ahora()}
		if len(recibidas) > 0 {
			devolucion.AlmacenId = d.AlmacenID
		}
		if documento != nil {
			devolucion.DocumentoInventarioId = &documento.ID
		}
		if hayReposicion {
			devolucion.FechaReposicion = d.FechaReposicion
		}
		if err := model.Create(ctx, &devolucion); err != nil {
			return err
		}
		id = devolucion.ID

		tocadas := map[int64]bool{}
		for _, p := range lineas {
			detalle, linea := p.detalle, p.linea
			presentacionDescontada := net.DeEntero(0)

			// Lo que había llegado y se devuelve deja de contar como recibido: si se repone, vuelve a quedar por
			// recibir; si se descuenta, la línea también baja y no queda nada pendiente por eso.
			if linea.Origen == DevolucionOrigenRecibido {
				detalle.CantidadRecibida = detalle.CantidadRecibida.Menos(linea.Cantidad)
			}
			if linea.Resolucion == DevolucionDescuento {
				// La presentación baja en la misma proporción: "10 Saco" con 2 descontados pasa a "8 Saco".
				factor := net.DeEntero(1)
				if detalle.CantidadPresentacion.Signo() > 0 {
					factor = compraDividir(detalle.Cantidad, detalle.CantidadPresentacion)
				}
				if factor.Signo() > 0 {
					presentacionDescontada = devolucionMin(detalle.CantidadPresentacion,
						compraDividir(linea.Cantidad, factor).Redondear(4))
				}
				detalle.Cantidad = detalle.Cantidad.Menos(linea.Cantidad)
				detalle.CantidadPresentacion = detalle.CantidadPresentacion.Menos(presentacionDescontada)
			}
			tocadas[detalle.ID] = true

			fila := models.DevolucionProveedorDetalle{DevolucionProveedorId: id, CompraDetalleId: detalle.ID,
				ProductoId: detalle.ProductoId, Cantidad: linea.Cantidad, CostoUnitario: detalle.CostoUnitario,
				Origen: linea.Origen, Resolucion: linea.Resolucion, CantidadPresentacionDescontada: presentacionDescontada}
			if err := model.Create(ctx, &fila); err != nil {
				return err
			}
			cantidades[fila.ID] = linea.Cantidad
		}
		if err := devolucionGuardarCompra(ctx, &compra, tocadas); err != nil {
			return err
		}

		if saldo.Signo() > 0 {
			devolucionID := id
			movimiento := models.MovimientoSaldoProveedor{ProveedorId: compra.compra.ProveedorId,
				Tipo: SaldoProveedorGenerado, Monto: saldo, Fecha: fresca, DevolucionProveedorId: &devolucionID,
				UsuarioId: actor}
			if err := model.Create(ctx, &movimiento); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return DevolucionProveedorRespuesta{}, err
	}

	creada, err := DevolucionProveedor(ctx, id)
	if err != nil {
		return creada, err
	}
	// Recién guardada, .NET la responde con los valores en memoria: la fecha con "Z" y lo que se pidió.
	creada.Fecha, creada.MontoDescuento, creada.SaldoFavorGenerado = fresca, descuento, saldo
	for i := range creada.Detalle {
		if c, ok := cantidades[creada.Detalle[i].ID]; ok {
			creada.Detalle[i].Cantidad = c
		}
	}

	if saldo.Signo() > 0 {
		tiemporeal.Avisar("saldosproveedor", "cambio", devolucionAvisoProveedor{compra.compra.ProveedorId})
	}
	tiemporeal.Avisar("devolucionesproveedor", "creada", creada)
	tiemporeal.Avisar("compras", "actualizado", devolucionAvisoCompra{compra.compra.ID})
	return creada, nil
}

// AnularDevolucionProveedor la deshace entera: el stock vuelve a las capas de las que salió, las líneas de la
// compra vuelven a como estaban y el saldo a favor que dio se retira.
func AnularDevolucionProveedor(ctx context.Context, id int64) (DevolucionProveedorRespuesta, error) {
	var devolucion devolucionCargada
	err := db.Transaction(ctx, func(ctx context.Context) error {
		var err error
		devolucion, err = devolucionOError(ctx, id)
		if err != nil {
			return err
		}
		if devolucion.Estado == DevolucionProveedorAnulada {
			return errores.Invalido("Esta devolución ya está anulada.")
		}
		compra, err := devolucionCompra(ctx, devolucion.CompraId)
		if err != nil {
			return err
		}

		// El saldo a favor que dio tiene que seguir ahí entero: si ya se cobró o se usó, retirarlo dejaría el
		// saldo del proveedor en negativo.
		if devolucion.SaldoFavorGenerado.Signo() > 0 {
			saldo, err := SaldoFavorProveedor(ctx, devolucion.ProveedorId)
			if err != nil {
				return err
			}
			if saldo.Cmp(devolucion.SaldoFavorGenerado.Menos(net.D("0.005")).Decimal) < 0 {
				return errores.Invalido("Ya se cobró o se usó parte del saldo a favor que dio esta devolución: anula primero ese cobro o ese pago.")
			}
		}

		// Si lo repuesto ya llegó, volver a contar lo devuelto como recibido daría más de lo comprado.
		for _, l := range devolucion.lineas {
			if l.Origen != DevolucionOrigenRecibido || l.Resolucion != DevolucionReposicion {
				continue
			}
			detalle := compra.linea(l.CompraDetalleId)
			if detalle == nil {
				return errores.Invalido("La línea %d no es de esta compra.", l.CompraDetalleId)
			}
			if detalle.CantidadRecibida.Mas(l.Cantidad).Cmp(detalle.Cantidad.Mas(net.D("0.0001")).Decimal) > 0 {
				return errores.Invalido("Ya se recibió la reposición de '%s': no se puede anular la devolución.",
					devolucionTexto(l.Producto))
			}
		}

		// El stock vuelve a las mismas capas de las que salió.
		if devolucion.DocumentoInventarioId != nil {
			if _, err := InventarioAnularDocumento(ctx, *devolucion.DocumentoInventarioId, compraActor(ctx)); err != nil {
				return err
			}
		}

		tocadas := map[int64]bool{}
		for _, l := range devolucion.lineas {
			detalle := compra.linea(l.CompraDetalleId)
			if detalle == nil {
				continue
			}
			if l.Resolucion == DevolucionDescuento {
				detalle.Cantidad = detalle.Cantidad.Mas(l.Cantidad)
				detalle.CantidadPresentacion = detalle.CantidadPresentacion.Mas(l.CantidadPresentacionDescontada)
			}
			if l.Origen == DevolucionOrigenRecibido {
				detalle.CantidadRecibida = detalle.CantidadRecibida.Mas(l.Cantidad)
			}
			tocadas[detalle.ID] = true
		}
		if err := devolucionGuardarCompra(ctx, &compra, tocadas); err != nil {
			return err
		}

		fila := devolucion.DevolucionProveedor
		fila.Estado = DevolucionProveedorAnulada
		if err := model.Save(ctx, &fila); err != nil {
			return err
		}

		generados, err := db.Select[models.MovimientoSaldoProveedor](ctx, `select * from MovimientosSaldoProveedor
			where DevolucionProveedorId = ? and Tipo = ? and Anulado = 0 limit 1`, id, SaldoProveedorGenerado)
		if err != nil {
			return err
		}
		if len(generados) > 0 {
			generado := generados[0]
			generado.Anulado = true
			if err := model.Save(ctx, &generado); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return DevolucionProveedorRespuesta{}, err
	}

	anulada, err := DevolucionProveedor(ctx, id)
	if err != nil {
		return anulada, err
	}
	tiemporeal.Avisar("devolucionesproveedor", "anulada", anulada)
	tiemporeal.Avisar("compras", "actualizado", devolucionAvisoCompra{devolucion.CompraId})
	if devolucion.SaldoFavorGenerado.Signo() > 0 {
		tiemporeal.Avisar("saldosproveedor", "cambio", devolucionAvisoProveedor{devolucion.ProveedorId})
	}
	return anulada, nil
}

// devolucionGuardarCompra guarda las líneas tocadas y el estado de la compra según lo que queda recibido.
func devolucionGuardarCompra(ctx context.Context, compra *compraDeDevolucion, tocadas map[int64]bool) error {
	for _, l := range compra.lineas {
		if tocadas[l.ID] {
			if err := model.Save(ctx, &l.CompraDetalle); err != nil {
				return err
			}
		}
	}
	if estado := CompraSegunLoRecibido(compra.detalles()); estado != compra.compra.Estado {
		compra.compra.Estado = estado
		return model.Save(ctx, &compra.compra)
	}
	return nil
}

// devolucionSiguienteNumero es DVP-0001, DVP-0002…: el correlativo de la última, más uno.
func devolucionSiguienteNumero(ctx context.Context) (string, error) {
	ultimos, err := db.Select[string](ctx, "select Numero from DevolucionesProveedor order by Id desc limit 1")
	if err != nil {
		return "", err
	}
	correlativo := 1
	if len(ultimos) > 0 {
		partes := strings.Split(ultimos[0], "-")
		if n, err := strconv.Atoi(partes[len(partes)-1]); err == nil {
			correlativo = n + 1
		}
	}
	return fmt.Sprintf("DVP-%04d", correlativo), nil
}

type devolucionAvisoProveedor struct {
	ProveedorID int64 `json:"proveedorId"`
}

type devolucionAvisoCompra struct {
	CompraID int64 `json:"compraId"`
}
