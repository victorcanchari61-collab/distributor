package servicios

// Compras: lo que se le pide a un proveedor (órdenes) y lo que de eso queda listo para recibir (compras), con
// sus pagos (ComprasService en .NET).
//
//   - Una orden Pendiente es solo una intención: se edita o se anula libre.
//   - Confirmarla es aceptar que el proveedor va a despachar: ya no se edita y ese paso crea la Compra.
//   - Una compra nace de confirmar (o convertir) una orden, o se registra directa. Las dos quedan listas para
//     que Recepciones las vaya descargando.
//   - Una compra con algo ya recibido no se anula entera: se anulan las recepciones.
//   - Cada pago al proveedor saca la plata de su cuenta en el momento (cuentas_motor.go); anularlo, o anular la
//     compra, la devuelve con una reversa.
//
// Para Devoluciones a proveedor: CompraDetallada(ctx, id) es GetCompraAsync.

import (
	"context"
	"strings"

	"go.laravel.com/db"

	"app/support/errores"
	"app/support/net"
)

const (
	EstadoOrdenPendiente  = "PENDIENTE"
	EstadoOrdenConfirmada = "CONFIRMADA"
	EstadoOrdenAnulada    = "ANULADA"

	ComprobanteFactura   = "FACTURA"
	ComprobanteBoleta    = "BOLETA"
	ComprobanteNotaVenta = "NOTA_VENTA"

	CompraContado = "CONTADO"
	CompraCredito = "CREDITO"

	estadoDevolucionProveedorAnulada = "ANULADA"
)

// ------------------------------------------------------------------ Respuestas

type LineaCompraRespuesta struct {
	ID                    int64       `json:"id"`
	ProductoID            int64       `json:"productoId"`
	Codigo                string      `json:"codigo"`
	Producto              string      `json:"producto"`
	UnidadBase            string      `json:"unidadBase"`
	PresentacionID        *int64      `json:"presentacionId"`
	Presentacion          *string     `json:"presentacion"`
	CantidadPresentacion  net.Decimal `json:"cantidadPresentacion"`
	PrecioPorPresentacion bool        `json:"precioPorPresentacion"`
	Cantidad              net.Decimal `json:"cantidad"`
	CostoUnitario         net.Decimal `json:"costoUnitario"`
	CostoTotal            net.Decimal `json:"costoTotal"`
}

type OrdenCompraRespuesta struct {
	ID                int64                  `json:"id"`
	Numero            string                 `json:"numero"`
	ProveedorID       int64                  `json:"proveedorId"`
	Proveedor         string                 `json:"proveedor"`
	Fecha             net.Fecha              `json:"fecha"`
	FechaEsperada     *net.Fecha             `json:"fechaEsperada"`
	Estado            string                 `json:"estado"`
	Observacion       *string                `json:"observacion"`
	Usuario           *string                `json:"usuario"`
	SolicitudCompraID *int64                 `json:"solicitudCompraId"`
	SolicitudNumero   *string                `json:"solicitudNumero"`
	Total             net.Decimal            `json:"total"`
	Detalle           []LineaCompraRespuesta `json:"detalle"`
}

type CompraDetalleRespuesta struct {
	ID                    int64       `json:"id"`
	ProductoID            int64       `json:"productoId"`
	Codigo                string      `json:"codigo"`
	Producto              string      `json:"producto"`
	UnidadBase            string      `json:"unidadBase"`
	PresentacionID        *int64      `json:"presentacionId"`
	Presentacion          *string     `json:"presentacion"`
	CantidadPresentacion  net.Decimal `json:"cantidadPresentacion"`
	PrecioPorPresentacion bool        `json:"precioPorPresentacion"`
	Cantidad              net.Decimal `json:"cantidad"`
	CostoUnitario         net.Decimal `json:"costoUnitario"`
	CostoTotal            net.Decimal `json:"costoTotal"`
	CantidadRecibida      net.Decimal `json:"cantidadRecibida"`
	CantidadPendiente     net.Decimal `json:"cantidadPendiente"`
}

type PagoCompraRespuesta struct {
	ID           int64       `json:"id"`
	MetodoPagoID *int64      `json:"metodoPagoId"`
	MetodoPago   string      `json:"metodoPago"`
	Monto        net.Decimal `json:"monto"`
	Fecha        net.Fecha   `json:"fecha"`
	Usuario      *string     `json:"usuario"`
	Anulado      bool        `json:"anulado"`
	SaldoFavor   bool        `json:"saldoFavor"`
	DesdeBoveda  bool        `json:"desdeBoveda"`
}

type CompraRespuesta struct {
	ID                 int64                    `json:"id"`
	Numero             string                   `json:"numero"`
	ProveedorID        int64                    `json:"proveedorId"`
	Proveedor          string                   `json:"proveedor"`
	OrdenCompraID      *int64                   `json:"ordenCompraId"`
	OrdenCompraNumero  *string                  `json:"ordenCompraNumero"`
	Fecha              net.Fecha                `json:"fecha"`
	Estado             string                   `json:"estado"`
	TipoComprobante    string                   `json:"tipoComprobante"`
	SerieComprobante   *string                  `json:"serieComprobante"`
	NumeroComprobante  *string                  `json:"numeroComprobante"`
	FormaPago          string                   `json:"formaPago"`
	Observacion        *string                  `json:"observacion"`
	Usuario            *string                  `json:"usuario"`
	Total              net.Decimal              `json:"total"`
	Detalle            []CompraDetalleRespuesta `json:"detalle"`
	Pagos              []PagoCompraRespuesta    `json:"pagos"`
	TotalPagado        net.Decimal              `json:"totalPagado"`
	AlmacenRecepcionID *int64                   `json:"almacenRecepcionId"`
}

type CompraFila struct {
	ID                int64       `json:"id" db:"Id"`
	Numero            string      `json:"numero" db:"Numero"`
	ProveedorID       int64       `json:"proveedorId" db:"ProveedorId"`
	Proveedor         string      `json:"proveedor" db:"Proveedor"`
	OrdenCompraNumero *string     `json:"ordenCompraNumero" db:"OrdenCompraNumero"`
	Fecha             net.Fecha   `json:"fecha" db:"Fecha"`
	Estado            string      `json:"estado" db:"Estado"`
	TipoComprobante   string      `json:"tipoComprobante" db:"TipoComprobante"`
	SerieComprobante  *string     `json:"serieComprobante" db:"SerieComprobante"`
	NumeroComprobante *string     `json:"numeroComprobante" db:"NumeroComprobante"`
	FormaPago         string      `json:"formaPago" db:"FormaPago"`
	Total             net.Decimal `json:"total" db:"Total"`
	TotalPagado       net.Decimal `json:"totalPagado" db:"TotalPagado"`
}

type OrdenCompraFila struct {
	ID            int64       `json:"id" db:"Id"`
	Numero        string      `json:"numero" db:"Numero"`
	ProveedorID   int64       `json:"proveedorId" db:"ProveedorId"`
	Proveedor     string      `json:"proveedor" db:"Proveedor"`
	Fecha         net.Fecha   `json:"fecha" db:"Fecha"`
	FechaEsperada *net.Fecha  `json:"fechaEsperada" db:"FechaEsperada"`
	Estado        string      `json:"estado" db:"Estado"`
	Usuario       *string     `json:"usuario" db:"Usuario"`
	Total         net.Decimal `json:"total" db:"Total"`
}

type ResumenOrdenesCompra struct {
	Total       int `json:"total"`
	Pendientes  int `json:"pendientes"`
	Confirmadas int `json:"confirmadas"`
}

type ResumenCompras struct {
	Total      int `json:"total"`
	PorRecibir int `json:"porRecibir"`
	Recibidas  int `json:"recibidas"`
}

type ResumenCuentas struct {
	Cuentas        int         `json:"cuentas"`
	TotalPendiente net.Decimal `json:"totalPendiente"`
	TotalFacturado net.Decimal `json:"totalFacturado"`
	TotalCubierto  net.Decimal `json:"totalCubierto"`
}

// --------------------------------------------------------------- Órdenes

func OrdenesCompra(ctx context.Context, estado string) ([]OrdenCompraRespuesta, error) {
	ids, err := db.Select[int64](ctx, `select Id from OrdenesCompra where (? = '' or Estado = ?)
		order by Fecha desc, Id desc limit 300`, estado, estado)
	if err != nil {
		return nil, err
	}
	return compraOrdenes(ctx, ids)
}

func OrdenCompra(ctx context.Context, id int64) (OrdenCompraRespuesta, error) {
	ordenes, err := compraOrdenes(ctx, []int64{id})
	if err != nil {
		return OrdenCompraRespuesta{}, err
	}
	if len(ordenes) == 0 {
		return OrdenCompraRespuesta{}, errores.NoEncontrado("No existe la orden de compra %d", id)
	}
	return ordenes[0], nil
}

// compraOrdenes arma las órdenes con su detalle, en el orden de ids.
func compraOrdenes(ctx context.Context, ids []int64) ([]OrdenCompraRespuesta, error) {
	if len(ids) == 0 {
		return []OrdenCompraRespuesta{}, nil
	}
	type fila struct {
		ID                int64      `db:"Id"`
		Numero            string     `db:"Numero"`
		ProveedorID       int64      `db:"ProveedorId"`
		Proveedor         *string    `db:"Proveedor"`
		Fecha             net.Fecha  `db:"Fecha"`
		FechaEsperada     *net.Fecha `db:"FechaEsperada"`
		Estado            string     `db:"Estado"`
		Observacion       *string    `db:"Observacion"`
		Usuario           *string    `db:"Usuario"`
		SolicitudCompraID *int64     `db:"SolicitudCompraId"`
		SolicitudNumero   *string    `db:"SolicitudNumero"`
	}
	filas, err := db.Select[fila](ctx, `select o.Id, o.Numero, o.ProveedorId, p.Nombre as Proveedor, o.Fecha,
			o.FechaEsperada, o.Estado, o.Observacion, u.Nombre as Usuario, o.SolicitudCompraId, s.Numero as SolicitudNumero
		from OrdenesCompra o
		left join Proveedores p on p.Id = o.ProveedorId
		left join Usuarios u on u.Id = o.UsuarioId
		left join SolicitudesCompra s on s.Id = o.SolicitudCompraId
		where o.Id in (?)`, db.In(ids))
	if err != nil {
		return nil, err
	}
	lineas, err := compraLineas(ctx, "OrdenCompraDetalle", "OrdenCompraId", ids)
	if err != nil {
		return nil, err
	}
	porID := map[int64]OrdenCompraRespuesta{}
	for _, f := range filas {
		o := OrdenCompraRespuesta{ID: f.ID, Numero: f.Numero, ProveedorID: f.ProveedorID, Proveedor: compraTexto(f.Proveedor),
			Fecha: f.Fecha, FechaEsperada: f.FechaEsperada, Estado: f.Estado, Observacion: f.Observacion,
			Usuario: f.Usuario, SolicitudCompraID: f.SolicitudCompraID, SolicitudNumero: f.SolicitudNumero,
			Detalle: []LineaCompraRespuesta{}}
		suma := net.DeEntero(0)
		for _, l := range lineas[f.ID] {
			o.Detalle = append(o.Detalle, l.linea())
			suma = suma.Mas(l.Cantidad.Por(l.CostoUnitario))
		}
		o.Total = suma.Redondear(2)
		porID[f.ID] = o
	}
	lista := make([]OrdenCompraRespuesta, 0, len(ids))
	for _, id := range ids {
		if o, ok := porID[id]; ok {
			lista = append(lista, o)
		}
	}
	return lista, nil
}

func ListarOrdenesCompra(ctx context.Context, c ConsultaTabla) (Pagina[OrdenCompraFila], error) {
	where, args := compraFiltrosComunes(c, "o")
	if estado := c.ValorDe("estado"); estado != "" {
		where += " and o.Estado = ?"
		args = append(args, estado)
	}
	orden := compraOrden(c, "o", map[string]string{
		"numero": "o.Numero", "proveedor": "p.Nombre", "estado": "o.Estado",
		"total": "(select sum(d.Cantidad * d.CostoUnitario) from OrdenCompraDetalle d where d.OrdenCompraId = o.Id)",
	})
	desde := `from OrdenesCompra o left join Proveedores p on p.Id = o.ProveedorId where ` + where

	total, err := db.SelectOne[int](ctx, "select count(*) "+desde, args...)
	if err != nil {
		return Pagina[OrdenCompraFila]{}, err
	}
	filas, err := db.Select[OrdenCompraFila](ctx, `select o.Id, o.Numero, o.ProveedorId, coalesce(p.Nombre, '') as Proveedor,
			o.Fecha, o.FechaEsperada, o.Estado,
			(select u.Nombre from Usuarios u where u.Id = o.UsuarioId) as Usuario,
			coalesce((select sum(d.Cantidad * d.CostoUnitario) from OrdenCompraDetalle d where d.OrdenCompraId = o.Id), 0) as Total
		`+desde+" order by "+orden+" limit ? offset ?",
		append(args, c.PorPaginaSegura(), c.Desplazamiento())...)
	if err != nil {
		return Pagina[OrdenCompraFila]{}, err
	}
	for i := range filas {
		filas[i].Total = filas[i].Total.Redondear(2)
	}
	return Pagina[OrdenCompraFila]{Items: compraVacio(filas), Total: total, Pagina: c.PaginaSegura(), PorPagina: c.PorPaginaSegura()}, nil
}

func ResumenOrdenesDeCompra(ctx context.Context) (ResumenOrdenesCompra, error) {
	type fila struct {
		Total       int `db:"Total"`
		Pendientes  int `db:"Pendientes"`
		Confirmadas int `db:"Confirmadas"`
	}
	f, err := db.SelectOne[fila](ctx, `select count(*) as Total,
		coalesce(sum(Estado = ?), 0) as Pendientes, coalesce(sum(Estado = ?), 0) as Confirmadas from OrdenesCompra`,
		EstadoOrdenPendiente, EstadoOrdenConfirmada)
	return ResumenOrdenesCompra(f), err
}

// --------------------------------------------------------------- Compras

// Compras es GET /compra: las últimas 300, con detalle, pagos y dónde se recibieron.
func Compras(ctx context.Context, estado string) ([]CompraRespuesta, error) {
	compras, err := compraUltimas(ctx, estado)
	if err != nil {
		return nil, err
	}
	return compras, compraConAlmacenDeRecepcion(ctx, compras)
}

// CompraDetallada es GetCompraAsync: la compra completa, para su pantalla y para Devoluciones a proveedor.
func CompraDetallada(ctx context.Context, id int64) (CompraRespuesta, error) {
	compras, err := compraArmar(ctx, []int64{id}, true)
	if err != nil {
		return CompraRespuesta{}, err
	}
	if len(compras) == 0 {
		return CompraRespuesta{}, errores.NoEncontrado("No existe la compra %d", id)
	}
	return compras[0], compraConAlmacenDeRecepcion(ctx, compras)
}

func compraUltimas(ctx context.Context, estado string) ([]CompraRespuesta, error) {
	ids, err := db.Select[int64](ctx, `select Id from Compras where (? = '' or Estado = ?)
		order by Fecha desc, Id desc limit 300`, estado, estado)
	if err != nil {
		return nil, err
	}
	return compraArmar(ctx, ids, true)
}

// ComprasAbiertas son las que esperan mercadería, para el modal de recepción: sin pagos, usuario ni orden.
func ComprasAbiertas(ctx context.Context) ([]CompraRespuesta, error) {
	ids, err := db.Select[int64](ctx, `select Id from Compras where Estado in (?, ?) order by Fecha desc, Id desc`,
		EstadoCompraPendiente, EstadoCompraRecibidaParcial)
	if err != nil {
		return nil, err
	}
	return compraArmar(ctx, ids, false)
}

// NumerosConRecepcion son los números de las compras que tienen alguna recepción (filtro de Recepciones).
func NumerosConRecepcion(ctx context.Context) ([]string, error) {
	numeros, err := db.Select[string](ctx, `select distinct c.Numero from DocumentosInventario d
		join Compras c on c.Id = d.CompraId where d.Tipo = ? order by c.Numero desc`, InvRecepcion)
	return compraVacio(numeros), err
}

// CuentasPorPagar es GET /compra/cuentasporpagar: de las últimas 300, las de crédito que todavía deben.
func CuentasPorPagar(ctx context.Context) ([]CompraRespuesta, error) {
	compras, err := compraUltimas(ctx, "")
	if err != nil {
		return nil, err
	}
	lista := []CompraRespuesta{}
	for _, c := range compras {
		// Sin dónde se recibió: en .NET esta lista no lo completa.
		c.AlmacenRecepcionID = nil
		if c.Estado != EstadoCompraAnulada && c.FormaPago == CompraCredito && c.Total.Menos(c.TotalPagado).Signo() > 0 {
			lista = append(lista, c)
		}
	}
	return lista, nil
}

// compraArmar arma las compras en el orden de ids. completa trae pagos, usuario y orden (como ComprasConDetalle);
// sin ella es lo que ve el modal de recepción.
func compraArmar(ctx context.Context, ids []int64, completa bool) ([]CompraRespuesta, error) {
	if len(ids) == 0 {
		return []CompraRespuesta{}, nil
	}
	type fila struct {
		ID                int64     `db:"Id"`
		Numero            string    `db:"Numero"`
		ProveedorID       int64     `db:"ProveedorId"`
		Proveedor         *string   `db:"Proveedor"`
		OrdenCompraID     *int64    `db:"OrdenCompraId"`
		OrdenCompraNumero *string   `db:"OrdenCompraNumero"`
		Fecha             net.Fecha `db:"Fecha"`
		Estado            string    `db:"Estado"`
		TipoComprobante   string    `db:"TipoComprobante"`
		SerieComprobante  *string   `db:"SerieComprobante"`
		NumeroComprobante *string   `db:"NumeroComprobante"`
		FormaPago         string    `db:"FormaPago"`
		Observacion       *string   `db:"Observacion"`
		Usuario           *string   `db:"Usuario"`
	}
	filas, err := db.Select[fila](ctx, `select c.Id, c.Numero, c.ProveedorId, p.Nombre as Proveedor, c.OrdenCompraId,
			o.Numero as OrdenCompraNumero, c.Fecha, c.Estado, c.TipoComprobante, c.SerieComprobante, c.NumeroComprobante,
			c.FormaPago, c.Observacion, u.Nombre as Usuario
		from Compras c
		left join Proveedores p on p.Id = c.ProveedorId
		left join OrdenesCompra o on o.Id = c.OrdenCompraId
		left join Usuarios u on u.Id = c.UsuarioId
		where c.Id in (?)`, db.In(ids))
	if err != nil {
		return nil, err
	}
	lineas, err := compraLineas(ctx, "CompraDetalle", "CompraId", ids)
	if err != nil {
		return nil, err
	}
	pagos := map[int64][]PagoCompraRespuesta{}
	if completa {
		if pagos, err = compraPagos(ctx, ids); err != nil {
			return nil, err
		}
	}

	porID := map[int64]CompraRespuesta{}
	for _, f := range filas {
		c := CompraRespuesta{ID: f.ID, Numero: f.Numero, ProveedorID: f.ProveedorID, Proveedor: compraTexto(f.Proveedor),
			OrdenCompraID: f.OrdenCompraID, Fecha: f.Fecha, Estado: f.Estado, TipoComprobante: f.TipoComprobante,
			SerieComprobante: f.SerieComprobante, NumeroComprobante: f.NumeroComprobante, FormaPago: f.FormaPago,
			Observacion: f.Observacion, Detalle: []CompraDetalleRespuesta{}, Pagos: []PagoCompraRespuesta{}}
		if completa {
			c.OrdenCompraNumero, c.Usuario = f.OrdenCompraNumero, f.Usuario
		}
		suma := net.DeEntero(0)
		for _, l := range lineas[f.ID] {
			c.Detalle = append(c.Detalle, l.detalleCompra())
			suma = suma.Mas(l.Cantidad.Por(l.CostoUnitario))
		}
		c.Total = suma.Redondear(2)
		pagado := net.DeEntero(0)
		for _, p := range pagos[f.ID] {
			c.Pagos = append(c.Pagos, p)
			if !p.Anulado {
				pagado = pagado.Mas(p.Monto)
			}
		}
		c.TotalPagado = pagado.Redondear(2)
		porID[f.ID] = c
	}
	lista := make([]CompraRespuesta, 0, len(ids))
	for _, id := range ids {
		if c, ok := porID[id]; ok {
			lista = append(lista, c)
		}
	}
	return lista, nil
}

// compraLinea es una línea de orden o de compra con lo que se muestra del producto y la presentación.
type compraLinea struct {
	ID                    int64       `db:"Id"`
	PadreID               int64       `db:"PadreId"`
	ProductoID            int64       `db:"ProductoId"`
	Codigo                *string     `db:"Codigo"`
	Producto              *string     `db:"Producto"`
	UnidadBase            *string     `db:"UnidadBase"`
	PresentacionID        *int64      `db:"PresentacionId"`
	Presentacion          *string     `db:"Presentacion"`
	PrecioPorPresentacion *bool       `db:"PrecioPorPresentacion"`
	CantidadPresentacion  net.Decimal `db:"CantidadPresentacion"`
	Cantidad              net.Decimal `db:"Cantidad"`
	CostoUnitario         net.Decimal `db:"CostoUnitario"`
	CantidadRecibida      net.Decimal `db:"CantidadRecibida"`
}

func (l compraLinea) linea() LineaCompraRespuesta {
	return LineaCompraRespuesta{ID: l.ID, ProductoID: l.ProductoID, Codigo: compraTexto(l.Codigo), Producto: compraTexto(l.Producto),
		UnidadBase: compraTexto(l.UnidadBase), PresentacionID: l.PresentacionID, Presentacion: l.Presentacion,
		CantidadPresentacion: l.CantidadPresentacion, PrecioPorPresentacion: l.PrecioPorPresentacion != nil && *l.PrecioPorPresentacion,
		Cantidad: l.Cantidad, CostoUnitario: l.CostoUnitario, CostoTotal: l.Cantidad.Por(l.CostoUnitario).Redondear(2)}
}

func (l compraLinea) detalleCompra() CompraDetalleRespuesta {
	b := l.linea()
	return CompraDetalleRespuesta{ID: b.ID, ProductoID: b.ProductoID, Codigo: b.Codigo, Producto: b.Producto,
		UnidadBase: b.UnidadBase, PresentacionID: b.PresentacionID, Presentacion: b.Presentacion,
		CantidadPresentacion: b.CantidadPresentacion, PrecioPorPresentacion: b.PrecioPorPresentacion,
		Cantidad: b.Cantidad, CostoUnitario: b.CostoUnitario, CostoTotal: b.CostoTotal,
		CantidadRecibida: l.CantidadRecibida, CantidadPendiente: l.Cantidad.Menos(l.CantidadRecibida)}
}

// compraLineas trae las líneas de OrdenCompraDetalle o de CompraDetalle, agrupadas por su documento.
func compraLineas(ctx context.Context, tabla, padre string, ids []int64) (map[int64][]compraLinea, error) {
	recibida := "0"
	if tabla == "CompraDetalle" {
		recibida = "d.CantidadRecibida"
	}
	filas, err := db.Select[compraLinea](ctx, `select d.Id, d.`+padre+` as PadreId, d.ProductoId, p.Codigo, p.Nombre as Producto,
			u.Codigo as UnidadBase, d.PresentacionId, pr.Nombre as Presentacion, pr.PrecioPorPresentacion,
			d.CantidadPresentacion, d.Cantidad, d.CostoUnitario, `+recibida+` as CantidadRecibida
		from `+tabla+` d
		left join Productos p on p.Id = d.ProductoId
		left join UnidadesMedida u on u.Id = p.UnidadBaseId
		left join ProductoPresentaciones pr on pr.Id = d.PresentacionId
		where d.`+padre+` in (?) order by d.Id`, db.In(ids))
	if err != nil {
		return nil, err
	}
	por := map[int64][]compraLinea{}
	for _, f := range filas {
		por[f.PadreID] = append(por[f.PadreID], f)
	}
	return por, nil
}

func compraPagos(ctx context.Context, ids []int64) (map[int64][]PagoCompraRespuesta, error) {
	type fila struct {
		ID           int64       `db:"Id"`
		CompraID     int64       `db:"CompraId"`
		MetodoPagoID *int64      `db:"MetodoPagoId"`
		MetodoPago   *string     `db:"MetodoPago"`
		Monto        net.Decimal `db:"Monto"`
		Fecha        net.Fecha   `db:"Fecha"`
		Usuario      *string     `db:"Usuario"`
		Anulado      bool        `db:"Anulado"`
		SaldoFavor   bool        `db:"SaldoFavor"`
		DesdeBoveda  bool        `db:"DesdeBoveda"`
	}
	filas, err := db.Select[fila](ctx, `select cp.Id, cp.CompraId, cp.MetodoPagoId, m.Nombre as MetodoPago, cp.Monto,
			cp.Fecha, u.Nombre as Usuario, cp.Anulado, cp.SaldoFavor, cp.DesdeBoveda
		from CompraPago cp
		left join MetodosPago m on m.Id = cp.MetodoPagoId
		left join Usuarios u on u.Id = cp.UsuarioId
		where cp.CompraId in (?) order by cp.Id`, db.In(ids))
	if err != nil {
		return nil, err
	}
	por := map[int64][]PagoCompraRespuesta{}
	for _, f := range filas {
		metodo := compraTexto(f.MetodoPago)
		if f.SaldoFavor {
			metodo = "Saldo a favor"
		}
		por[f.CompraID] = append(por[f.CompraID], PagoCompraRespuesta{ID: f.ID, MetodoPagoID: f.MetodoPagoID,
			MetodoPago: metodo, Monto: f.Monto, Fecha: f.Fecha, Usuario: f.Usuario, Anulado: f.Anulado,
			SaldoFavor: f.SaldoFavor, DesdeBoveda: f.DesdeBoveda})
	}
	return por, nil
}

// compraConAlmacenDeRecepcion pone dónde se recibió cada compra (la última recepción vigente): de ahí sale lo
// que se le devuelva al proveedor.
func compraConAlmacenDeRecepcion(ctx context.Context, compras []CompraRespuesta) error {
	if len(compras) == 0 {
		return nil
	}
	ids := make([]int64, len(compras))
	for i, c := range compras {
		ids[i] = c.ID
	}
	type fila struct {
		CompraID  int64 `db:"CompraId"`
		AlmacenID int64 `db:"AlmacenId"`
	}
	filas, err := db.Select[fila](ctx, `select d.CompraId, d.AlmacenId from DocumentosInventario d
		where d.Id in (select max(x.Id) from DocumentosInventario x
			where x.Tipo = ? and x.Estado = ? and x.CompraId in (?) group by x.CompraId)`,
		InvRecepcion, InvDocConfirmado, db.In(ids))
	if err != nil {
		return err
	}
	almacenes := map[int64]int64{}
	for _, f := range filas {
		almacenes[f.CompraID] = f.AlmacenID
	}
	for i := range compras {
		if a, ok := almacenes[compras[i].ID]; ok {
			compras[i].AlmacenRecepcionID = &a
		}
	}
	return nil
}

func ListarCompras(ctx context.Context, c ConsultaTabla) (Pagina[CompraFila], error) {
	where, args := compraFiltrosComunes(c, "c")
	if estado := c.ValorDe("estado"); estado != "" {
		where += " and c.Estado = ?"
		args = append(args, estado)
	}
	if tipo := c.ValorDe("tipoComprobante"); tipo != "" {
		where += " and c.TipoComprobante = ?"
		args = append(args, tipo)
	}
	// "Directa" es la que no viene de una orden de compra.
	if origen := c.ValorDe("ordenCompraNumero"); origen != "" {
		if strings.EqualFold(origen, "Directa") {
			where += " and c.OrdenCompraId is null"
		} else {
			where += " and c.OrdenCompraId is not null"
		}
	}
	orden := compraOrden(c, "c", map[string]string{
		"numero": "c.Numero", "proveedor": "p.Nombre", "estado": "c.Estado", "total": compraSqlTotal,
	})
	return compraPaginaFilas(ctx, c, where, args, orden)
}

const (
	compraSqlTotal  = "(select sum(d.Cantidad * d.CostoUnitario) from CompraDetalle d where d.CompraId = c.Id)"
	compraSqlPagado = "(select sum(cp.Monto) from CompraPago cp where cp.CompraId = c.Id and cp.Anulado = 0)"
	// Las de crédito que todavía deben: el total a centavos (ROUND de la base, como lo traducía EF) contra lo
	// pagado vigente.
	compraSqlDebe = ` and c.Estado <> 'ANULADA' and c.FormaPago = 'CREDITO'
		and round(coalesce(` + compraSqlTotal + `, 0), 2) > coalesce(` + compraSqlPagado + `, 0)`
)

func compraPaginaFilas(ctx context.Context, c ConsultaTabla, where string, args []any, orden string) (Pagina[CompraFila], error) {
	desde := "from Compras c left join Proveedores p on p.Id = c.ProveedorId where " + where
	total, err := db.SelectOne[int](ctx, "select count(*) "+desde, args...)
	if err != nil {
		return Pagina[CompraFila]{}, err
	}
	filas, err := db.Select[CompraFila](ctx, compraSqlFila+desde+" order by "+orden+" limit ? offset ?",
		append(args, c.PorPaginaSegura(), c.Desplazamiento())...)
	if err != nil {
		return Pagina[CompraFila]{}, err
	}
	for i := range filas {
		filas[i].Total = filas[i].Total.Redondear(2)
		filas[i].TotalPagado = filas[i].TotalPagado.Redondear(2)
	}
	return Pagina[CompraFila]{Items: compraVacio(filas), Total: total, Pagina: c.PaginaSegura(), PorPagina: c.PorPaginaSegura()}, nil
}

const compraSqlFila = `select c.Id, c.Numero, c.ProveedorId, coalesce(p.Nombre, '') as Proveedor,
	(select o.Numero from OrdenesCompra o where o.Id = c.OrdenCompraId) as OrdenCompraNumero,
	c.Fecha, c.Estado, c.TipoComprobante, c.SerieComprobante, c.NumeroComprobante, c.FormaPago,
	coalesce(` + compraSqlTotal + `, 0) as Total, coalesce(` + compraSqlPagado + `, 0) as TotalPagado `

func ResumenDeCompras(ctx context.Context) (ResumenCompras, error) {
	type fila struct {
		Total      int `db:"Total"`
		PorRecibir int `db:"PorRecibir"`
		Recibidas  int `db:"Recibidas"`
	}
	f, err := db.SelectOne[fila](ctx, `select count(*) as Total, coalesce(sum(Estado in (?, ?)), 0) as PorRecibir,
		coalesce(sum(Estado = ?), 0) as Recibidas from Compras`,
		EstadoCompraPendiente, EstadoCompraRecibidaParcial, EstadoCompraRecibidaTotal)
	return ResumenCompras(f), err
}

func ListarCuentasPorPagar(ctx context.Context, c ConsultaTabla) (Pagina[CompraFila], error) {
	where, args := compraFiltrosComunes(c, "c")
	where += compraSqlDebe
	orden := compraOrden(c, "c", map[string]string{
		"numero": "c.Numero", "proveedor": "p.Nombre",
		"saldo": "(coalesce(" + compraSqlTotal + ", 0) - coalesce(" + compraSqlPagado + ", 0))",
	})
	return compraPaginaFilas(ctx, c, where, args, orden)
}

func ResumenCuentasPorPagar(ctx context.Context) (ResumenCuentas, error) {
	filas, err := db.Select[CompraFila](ctx, compraSqlFila+
		"from Compras c left join Proveedores p on p.Id = c.ProveedorId where 1 = 1"+compraSqlDebe)
	if err != nil {
		return ResumenCuentas{}, err
	}
	facturado, cubierto := net.DeEntero(0), net.DeEntero(0)
	for _, f := range filas {
		facturado = facturado.Mas(f.Total.Redondear(2))
		cubierto = cubierto.Mas(f.TotalPagado.Redondear(2))
	}
	return ResumenCuentas{Cuentas: len(filas), TotalFacturado: facturado, TotalCubierto: cubierto,
		TotalPendiente: facturado.Menos(cubierto)}, nil
}

// compraFiltrosComunes son la búsqueda, el número, el proveedor y la fecha, que comparten los tres listados.
func compraFiltrosComunes(c ConsultaTabla, t string) (string, []any) {
	where, args := "1 = 1", []any{}
	if buscar := c.TextoBuscado(); buscar != "" {
		where += " and (" + t + ".Numero like ? or p.Nombre like ? or p.Documento like ?)"
		args = append(args, Like(buscar), Like(buscar), Like(buscar))
	}
	if numero := c.ValorDe("numero"); numero != "" {
		where += " and " + t + ".Numero like ?"
		args = append(args, Like(numero))
	}
	if proveedor := c.ValorDe("proveedor"); proveedor != "" {
		where += " and p.Nombre like ?"
		args = append(args, Like(proveedor))
	}
	desde, hasta := inventarioRangoFechas(c, "fecha")
	if desde != nil {
		where += " and " + t + ".Fecha >= ?"
		args = append(args, *desde)
	}
	if hasta != nil {
		where += " and " + t + ".Fecha <= ?"
		args = append(args, *hasta)
	}
	return where, args
}

// compraOrden es el "order by" pedido, con el Id de desempate en el mismo sentido; sin columna conocida, por fecha.
func compraOrden(c ConsultaTabla, t string, columnas map[string]string) string {
	sentido := " asc"
	if c.Descendente() {
		sentido = " desc"
	}
	columna, ok := columnas[c.Columna()]
	if !ok {
		columna = t + ".Fecha"
	}
	return columna + sentido + ", " + t + ".Id" + sentido
}

func compraTexto(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

func compraVacio[T any](lista []T) []T {
	if lista == nil {
		return []T{}
	}
	return lista
}
