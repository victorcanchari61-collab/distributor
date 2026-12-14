package servicios

// El motor del inventario (la parte "Auxiliares" de InventarioService en .NET). Lo usan los documentos de
// Inventario (ajustes, transferencias, préstamos, recepciones) y los de Ventas y Compras.
//
// Reglas que sostienen todo:
//
//   - El stock NO se escribe: se calcula desde las capas. No existe un campo "stock" que alguien actualice.
//   - Toda cantidad se guarda en unidad base; la presentación se conserva aparte para que el papel siga
//     diciendo "2 sacos".
//   - Las entradas declaran su costo y crean una capa (CapasCosto). Las salidas NO lo declaran: lo heredan de
//     las capas que consumen, de la más antigua a la más nueva (FIFO), y cada consumo queda en ConsumosCapa.
//     Es lo que permite que una anulación devuelva la mercadería al costo con que salió.
//   - Un documento confirmado no se edita: se anula con otro documento.
//   - Todo ocurre dentro de una transacción con las capas bloqueadas (FOR UPDATE).
//
// API exportada del motor. Todas reciben un ctx que puede estar dentro de un db.Transaction (las que abren
// la suya crean un savepoint si ya hay una), y escriben con model.Create/Save para que quede la auditoría:
//
//   InventarioSiguienteNumero(ctx, tipo)            → "AJ-0007": el correlativo del tipo de documento.
//   InventarioCrearDocumento(ctx, *DocumentoInventario) → lo inserta; si Numero viene vacío, lo numera, y
//                                                   rellena Estado (CONFIRMADO), FechaCreacion.
//   InventarioCrearMovimiento(ctx, *MovimientoInventario) → lo inserta (costo en 0 si es salida: lo pone
//                                                   InventarioConsumir).
//   InventarioEntrada(ctx, *MovimientoInventario, EntradaCapa) → crea la capa de una entrada (el movimiento
//                                                   ya insertado, con su costo); EntradaCapa lleva origen,
//                                                   lote y vencimiento.
//   InventarioConsumir(ctx, *MovimientoInventario, ProductoInventario, almacenID, cantidad)
//                                                 → descuenta FIFO de las capas bloqueadas, registra los
//                                                   consumos y deja el costo en el movimiento. Error 400 con el
//                                                   mensaje de .NET si no alcanza.
//   InventarioConsumirPrefiriendo(..., primero map[int64]bool) → igual, pero consume antes las capas creadas
//                                                   por esos movimientos (devolver lo que entró por una compra).
//   InventarioCapasParaConsumir(ctx, productoID, almacenID) → las capas con saldo, FOR UPDATE, FIFO.
//   InventarioConsumos(ctx, movimientoID)          → los consumos de una salida (para revertirla).
//   InventarioCapa(ctx, id)                        → una capa (nil si no existe).
//   InventarioGuardarCapa(ctx, *CapaCosto)          → model.Save de una capa (auditada).
//   InventarioProducto(ctx, id)                    → nombre, código y unidad base de un producto (o 400 "No
//                                                   existe el producto N", como al registrar un documento).
//   InventarioResolverFactor(ctx, presentacionID, ProductoInventario) → factor y presentación (o 400).
//   InventarioAlmacen(ctx, id) / InventarioMotivo(ctx, id) → el registro o 404 "No existe el almacén N".
//   InventarioDocumento(ctx, id)                   → GET de un documento con su detalle (DocumentoInventarioRespuesta).
//   InventarioAvisarStock(ctx, almacenIDs...)      → los avisos "stock"/"kardex" de .NET, después del commit.
//
// Documentos completos que ya existían en .NET y aquí quedan listos para Ventas y Compras:
//
//   InventarioSalidaVenta(ctx, NotaVenta, []NotaVentaDetalle, usuarioID)        (CrearSalidaVentaAsync)
//   InventarioDevolucionCliente(ctx, Devolucion, []LineaDevolucionCliente, usuarioID) (CrearDevolucionClienteAsync)
//   InventarioRecojo(ctx, RecojoVenta, numeroNota, usuarioID)                   (CrearRecojoAsync)
//   InventarioDevolucionProveedor(ctx, numero, Compra, almacenID, []LineaDevolucionProveedor, fecha, usuarioID)
//                                                                               (CrearDevolucionProveedorAsync)

import (
	"context"
	"fmt"
	"math/big"
	"strconv"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/models"
	"app/support/errores"
	"app/support/net"
	"app/tiemporeal"
)

// Tipos de movimiento, estados y tipos de documento (Models/Inventario.cs).
const (
	InvEntrada = "ENTRADA"
	InvSalida  = "SALIDA"
	// InvReserva es la fila del kardex que aparta un pedido: no mueve stock.
	InvReserva = "RESERVA"

	InvDocConfirmado = "CONFIRMADO"
	InvDocAnulado    = "ANULADO"

	InvAjuste              = "AJUSTE"
	InvAnulacion           = "ANULACION"
	InvTransferencia       = "TRANSFERENCIA"
	InvPrestamo            = "PRESTAMO"
	InvDevolucionPrestamo  = "DEVOLUCION_PRESTAMO"
	InvRecepcion           = "RECEPCION"
	InvNotaVenta           = "NOTA_VENTA"
	InvDevolucionCliente   = "DEVOLUCION_CLIENTE"
	InvRecojo              = "RECOJO"
	InvDevolucionProveedor = "DEVOLUCION_PROVEEDOR"

	InvOrigenCargaInicial  = "CARGA_INICIAL"
	InvOrigenCompra        = "COMPRA"
	InvOrigenAjuste        = "AJUSTE"
	InvOrigenDevolucion    = "DEVOLUCION"
	InvOrigenTransferencia = "TRANSFERENCIA"
	InvOrigenPrestamo      = "PRESTAMO"
)

// Los motivos del sistema: sus Ids están fijos en la base (Motivos en .NET).
const (
	InvMotivoCargaInicial               int64 = 1
	InvMotivoCompra                     int64 = 2
	InvMotivoVenta                      int64 = 3
	InvMotivoVentaAnulada               int64 = 4
	InvMotivoCompraAnulada              int64 = 5
	InvMotivoDevolucionProveedor        int64 = 6
	InvMotivoTransferenciaSalida        int64 = 7
	InvMotivoTransferenciaIngreso       int64 = 8
	InvMotivoSobranteConteo             int64 = 9
	InvMotivoFaltanteConteo             int64 = 10
	InvMotivoMerma                      int64 = 11
	InvMotivoRotura                     int64 = 12
	InvMotivoVencimiento                int64 = 13
	InvMotivoPrestamoDado               int64 = 14
	InvMotivoDevolucionPrestamoDado     int64 = 15
	InvMotivoPrestamoRecibido           int64 = 16
	InvMotivoDevolucionPrestamoRecibido int64 = 17
	InvMotivoDevolucionCliente          int64 = 18
)

// ProductoInventario es lo que el motor necesita de un producto: para el mensaje de "no alcanza".
type ProductoInventario struct {
	ID         int64   `db:"Id"`
	Codigo     string  `db:"Codigo"`
	Nombre     string  `db:"Nombre"`
	UnidadBase *string `db:"UnidadBase"`
}

// EntradaCapa son los datos de la capa que crea una entrada.
type EntradaCapa struct {
	Origen           string
	Lote             *string
	FechaVencimiento *net.Fecha
}

func InventarioSiguienteNumero(ctx context.Context, tipo string) (string, error) {
	prefijos := map[string]string{
		InvAnulacion: "AN", InvTransferencia: "TR", InvPrestamo: "PR", InvDevolucionPrestamo: "DP",
		InvRecepcion: "RC", InvNotaVenta: "SV", InvDevolucionCliente: "DC", InvRecojo: "RJ",
		// "DP" ya es la devolución de un préstamo: esta es la salida al proveedor.
		InvDevolucionProveedor: "SP",
	}
	prefijo, ok := prefijos[tipo]
	if !ok {
		prefijo = "AJ"
	}
	ultimos, err := db.Select[string](ctx,
		"select Numero from DocumentosInventario where Tipo = ? order by Id desc limit 1", tipo)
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
	return fmt.Sprintf("%s-%04d", prefijo, correlativo), nil
}

func InventarioCrearDocumento(ctx context.Context, d *models.DocumentoInventario) error {
	if d.Numero == "" {
		numero, err := InventarioSiguienteNumero(ctx, d.Tipo)
		if err != nil {
			return err
		}
		d.Numero = numero
	}
	if d.Estado == "" {
		d.Estado = InvDocConfirmado
	}
	if d.FechaCreacion.IsZero() {
		d.FechaCreacion = net.Ahora()
	}
	return model.Create(ctx, d)
}

func InventarioCrearMovimiento(ctx context.Context, m *models.MovimientoInventario) error {
	return model.Create(ctx, m)
}

// InventarioEntrada crea la capa de un movimiento de entrada ya insertado, a su costo unitario.
func InventarioEntrada(ctx context.Context, m *models.MovimientoInventario, capa EntradaCapa) (*models.CapaCosto, error) {
	c := &models.CapaCosto{
		ProductoId: m.ProductoId, AlmacenId: m.AlmacenId, MovimientoId: m.ID,
		CantidadInicial: m.Cantidad, CantidadDisponible: m.Cantidad, CostoUnitario: m.CostoUnitario,
		Origen: capa.Origen, Fecha: m.Fecha, Lote: capa.Lote, FechaVencimiento: capa.FechaVencimiento,
	}
	return c, model.Create(ctx, c)
}

// InventarioCapasParaConsumir son las capas con saldo, la más antigua primero, bloqueadas: mientras esta
// transacción decide de qué capas descuenta, ninguna otra puede tocarlas.
func InventarioCapasParaConsumir(ctx context.Context, productoID, almacenID int64) ([]models.CapaCosto, error) {
	return db.Select[models.CapaCosto](ctx, `select * from CapasCosto
		where ProductoId = ? and AlmacenId = ? and CantidadDisponible > 0
		order by Fecha, Id for update`, productoID, almacenID)
}

func InventarioConsumir(ctx context.Context, m *models.MovimientoInventario, p ProductoInventario,
	almacenID int64, cantidad net.Decimal) error {
	capas, err := InventarioCapasParaConsumir(ctx, p.ID, almacenID)
	if err != nil {
		return err
	}
	disponible := inventarioSumaDisponible(capas)
	// La verificación va DENTRO de la transacción y con las capas bloqueadas: comprobar antes dejaría pasar
	// dos salidas simultáneas.
	if disponible.Cmp(cantidad.Decimal) < 0 {
		unidad := "unidades"
		if p.UnidadBase != nil {
			unidad = *p.UnidadBase
		}
		return errores.Invalido("'%s': se pidieron %s %s y quedan %s.", p.Nombre, cantidad, unidad, disponible)
	}
	return inventarioTomar(ctx, m, capas, cantidad)
}

// InventarioConsumirPrefiriendo consume primero las capas que crearon los movimientos de primero y luego,
// como siempre, las más antiguas del almacén. noAlcanza arma el mensaje cuando no hay suficiente.
func InventarioConsumirPrefiriendo(ctx context.Context, m *models.MovimientoInventario, productoID, almacenID int64,
	cantidad net.Decimal, primero map[int64]bool, noAlcanza func(disponible net.Decimal) error) error {
	capas, err := InventarioCapasParaConsumir(ctx, productoID, almacenID)
	if err != nil {
		return err
	}
	ordenadas := make([]models.CapaCosto, 0, len(capas))
	for _, c := range capas {
		if primero[c.MovimientoId] {
			ordenadas = append(ordenadas, c)
		}
	}
	for _, c := range capas {
		if !primero[c.MovimientoId] {
			ordenadas = append(ordenadas, c)
		}
	}
	if disponible := inventarioSumaDisponible(ordenadas); disponible.Cmp(cantidad.Decimal) < 0 {
		return noAlcanza(disponible)
	}
	return inventarioTomar(ctx, m, ordenadas, cantidad)
}

// inventarioTomar descuenta de las capas en orden hasta cubrir la cantidad, deja registrado cuánto se tomó de
// cada una y pone en el movimiento el costo que heredó.
func inventarioTomar(ctx context.Context, m *models.MovimientoInventario, capas []models.CapaCosto, cantidad net.Decimal) error {
	restante := cantidad
	costoTotal := net.DeEntero(0)
	for i := range capas {
		if restante.Signo() <= 0 {
			break
		}
		capa := &capas[i]
		tomado := inventarioMin(capa.CantidadDisponible, restante)
		restante = restante.Menos(tomado)
		capa.CantidadDisponible = capa.CantidadDisponible.Menos(tomado)
		costoTotal = costoTotal.Mas(tomado.Por(capa.CostoUnitario))
		if err := model.Save(ctx, capa); err != nil {
			return err
		}
		consumo := models.ConsumoCapa{MovimientoId: m.ID, CapaId: capa.ID, Cantidad: tomado, CostoUnitario: capa.CostoUnitario}
		if err := model.Create(ctx, &consumo); err != nil {
			return err
		}
	}
	m.CostoTotal = InventarioRedondear(costoTotal, 4)
	m.CostoUnitario = net.DeEntero(0)
	if !cantidad.IsZero() {
		m.CostoUnitario = InventarioRedondear(InventarioDividir(costoTotal, cantidad), 4)
	}
	return model.Save(ctx, m)
}

func InventarioConsumos(ctx context.Context, movimientoID int64) ([]models.ConsumoCapa, error) {
	return db.Select[models.ConsumoCapa](ctx, "select * from ConsumosCapa where MovimientoId = ?", movimientoID)
}

func InventarioCapa(ctx context.Context, id int64) (*models.CapaCosto, error) {
	capas, err := db.Select[models.CapaCosto](ctx, "select * from CapasCosto where Id = ?", id)
	if err != nil || len(capas) == 0 {
		return nil, err
	}
	return &capas[0], nil
}

func InventarioGuardarCapa(ctx context.Context, c *models.CapaCosto) error { return model.Save(ctx, c) }

// InventarioProducto: un producto que no existe al registrar un documento es un 400, no un 404.
func InventarioProducto(ctx context.Context, id int64) (ProductoInventario, error) {
	lista, err := db.Select[ProductoInventario](ctx, `select p.Id, p.Codigo, p.Nombre, u.Codigo as UnidadBase
		from Productos p left join UnidadesMedida u on u.Id = p.UnidadBaseId where p.Id = ?`, id)
	if err != nil {
		return ProductoInventario{}, err
	}
	if len(lista) == 0 {
		return ProductoInventario{}, errores.Invalido("No existe el producto %d", id)
	}
	return lista[0], nil
}

// InventarioResolverFactor: sin presentación, la cantidad ya está en unidad base (factor 1).
func InventarioResolverFactor(ctx context.Context, presentacionID *int64, p ProductoInventario) (net.Decimal, *models.ProductoPresentacion, error) {
	if presentacionID == nil {
		return net.DeEntero(1), nil, nil
	}
	lista, err := db.Select[models.ProductoPresentacion](ctx, "select * from ProductoPresentaciones where Id = ?", *presentacionID)
	if err != nil {
		return net.Decimal{}, nil, err
	}
	if len(lista) == 0 {
		return net.Decimal{}, nil, errores.Invalido("La presentación indicada no existe")
	}
	pr := lista[0]
	if pr.ProductoId != p.ID {
		return net.Decimal{}, nil, errores.Invalido("La presentación '%s' no es de '%s'.", pr.Nombre, p.Nombre)
	}
	return pr.Factor, &pr, nil
}

func InventarioAlmacen(ctx context.Context, id int64) (models.Almacen, error) {
	lista, err := db.Select[models.Almacen](ctx, "select * from Almacenes where Id = ?", id)
	if err != nil {
		return models.Almacen{}, err
	}
	if len(lista) == 0 {
		return models.Almacen{}, errores.NoEncontrado("No existe el almacén %d", id)
	}
	return lista[0], nil
}

func InventarioMotivo(ctx context.Context, id int64) (models.MotivoMovimiento, error) {
	lista, err := db.Select[models.MotivoMovimiento](ctx, "select * from MotivosMovimiento where Id = ?", id)
	if err != nil {
		return models.MotivoMovimiento{}, err
	}
	if len(lista) == 0 {
		return models.MotivoMovimiento{}, errores.NoEncontrado("No existe el motivo %d", id)
	}
	return lista[0], nil
}

// InventarioAvisarStock manda los avisos de stock y kardex de cada almacén tocado, una vez confirmada la
// transacción (si no hay transacción, en el acto).
func InventarioAvisarStock(ctx context.Context, almacenIDs ...int64) error {
	return db.AfterCommit(ctx, func(context.Context) error {
		for _, id := range almacenIDs {
			tiemporeal.Avisar("stock", "cambio", inventarioAvisoAlmacen{id})
			tiemporeal.Avisar("kardex", "cambio", inventarioAvisoAlmacen{id})
		}
		return nil
	})
}

type inventarioAvisoAlmacen struct {
	AlmacenID int64 `json:"almacenId"`
}

type inventarioAvisoID struct {
	ID int64 `json:"id"`
}

func inventarioSumaDisponible(capas []models.CapaCosto) net.Decimal {
	total := net.DeEntero(0)
	for _, c := range capas {
		total = total.Mas(c.CantidadDisponible)
	}
	return total
}

func inventarioMin(a, b net.Decimal) net.Decimal {
	if a.Cmp(b.Decimal) <= 0 {
		return a
	}
	return b
}

// InventarioDividir es la división de decimal de .NET: guarda tantos decimales como caben en 28-29 dígitos
// significativos (hasta 28), así un Math.Floor o un Math.Round posterior da lo mismo que daba allá.
func InventarioDividir(a, b net.Decimal) net.Decimal {
	if b.IsZero() {
		return net.DeEntero(0)
	}
	exacto := a.Div(b.Decimal, 40)
	entero := strings.SplitN(exacto.Abs().String(), ".", 2)[0]
	digitos := max(1, len(strings.TrimLeft(entero, "0")))
	lugares := min(28, 29-digitos)
	for lugares > 0 {
		r := exacto.Round(lugares)
		mantisa, _ := new(big.Int).SetString(strings.Replace(strings.TrimPrefix(r.Abs().String(), "-"), ".", "", 1), 10)
		if mantisa != nil && mantisa.Cmp(inventarioMantisaMax) <= 0 {
			break
		}
		lugares--
	}
	return net.Decimal{Decimal: exacto.Round(max(lugares, 0))}
}

var inventarioMantisaMax, _ = new(big.Int).SetString("79228162514264337593543950335", 10)

// InventarioRedondear es net.Decimal.Redondear (Math.Round de .NET); queda por quienes ya la llaman.
func InventarioRedondear(d net.Decimal, lugares int) net.Decimal { return d.Redondear(lugares) }

// inventarioPiso es Math.Floor de un decimal: hacia abajo, también con negativos.
func inventarioPiso(d net.Decimal) int64 {
	truncado := d.Decimal.Round(0)
	if truncado.Cmp(d.Decimal) > 0 {
		truncado = truncado.Sub(numeric.FromInt(1))
	}
	n, _ := strconv.ParseInt(truncado.String(), 10, 64)
	return n
}
