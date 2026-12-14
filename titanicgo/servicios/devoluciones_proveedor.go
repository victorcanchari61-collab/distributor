package servicios

// Devoluciones a proveedor y el saldo a favor que dejan (DevolucionProveedorService en .NET).
//
//   - Una devolución nace de una compra y es parcial: unas líneas, unas cantidades. Cada línea dice de dónde sale
//     (lo que ya había llegado sale del stock; lo que no llegó, no) y qué da el proveedor a cambio.
//   - Reposición: el proveedor traerá lo mismo otro día. La plata no se toca y esa cantidad vuelve a quedar por
//     recibir en la compra: la reposición se recibe con una recepción normal.
//   - Descuento: la línea de la compra baja de cantidad, así que la compra entera baja de total (y con ella lo que
//     se debe). Si ya se le había pagado más que el total nuevo, la diferencia queda como saldo a favor.
//   - El saldo a favor se cierra cuando se cierre: el proveedor devuelve la plata o se usa para pagar otra compra.
//   - Anular una devolución la deshace entera, salvo que ya se haya recibido la reposición o se haya cobrado o
//     usado el saldo a favor que dio: eso hay que deshacerlo primero.

import (
	"context"
	"sort"

	"go.laravel.com/db"

	"app/models"
	"app/support/errores"
	"app/support/net"
)

const (
	DevolucionProveedorConfirmada = "CONFIRMADA"
	DevolucionProveedorAnulada    = "ANULADA"

	DevolucionOrigenRecibido  = "RECIBIDO"
	DevolucionOrigenPendiente = "PENDIENTE"

	DevolucionReposicion = "REPOSICION"
	DevolucionDescuento  = "DESCUENTO"

	SaldoProveedorGenerado = "GENERADO"
	SaldoProveedorCobrado  = "COBRADO"
	SaldoProveedorAplicado = "APLICADO"
)

// ------------------------------------------------------------------ Respuestas

type DevolucionProveedorLineaRespuesta struct {
	ID                 int64       `json:"id"`
	CompraDetalleID    int64       `json:"compraDetalleId"`
	ProductoID         int64       `json:"productoId"`
	Codigo             string      `json:"codigo"`
	Producto           string      `json:"producto"`
	UnidadBase         string      `json:"unidadBase"`
	Presentacion       *string     `json:"presentacion"`
	Cantidad           net.Decimal `json:"cantidad"`
	CostoUnitario      net.Decimal `json:"costoUnitario"`
	Importe            net.Decimal `json:"importe"`
	Origen             string      `json:"origen"`
	Resolucion         string      `json:"resolucion"`
	CantidadPorReponer net.Decimal `json:"cantidadPorReponer"`
}

type DevolucionProveedorRespuesta struct {
	ID                  int64                               `json:"id"`
	Numero              string                              `json:"numero"`
	CompraID            int64                               `json:"compraId"`
	CompraNumero        string                              `json:"compraNumero"`
	ProveedorID         int64                               `json:"proveedorId"`
	Proveedor           string                              `json:"proveedor"`
	Fecha               net.Fecha                           `json:"fecha"`
	Estado              string                              `json:"estado"`
	Motivo              string                              `json:"motivo"`
	Observacion         *string                             `json:"observacion"`
	AlmacenID           *int64                              `json:"almacenId"`
	Almacen             *string                             `json:"almacen"`
	DocumentoInventario *string                             `json:"documentoInventario"`
	FechaReposicion     *net.Fecha                          `json:"fechaReposicion"`
	SerieNotaCredito    *string                             `json:"serieNotaCredito"`
	NumeroNotaCredito   *string                             `json:"numeroNotaCredito"`
	MontoDescuento      net.Decimal                         `json:"montoDescuento"`
	SaldoFavorGenerado  net.Decimal                         `json:"saldoFavorGenerado"`
	MontoReposicion     net.Decimal                         `json:"montoReposicion"`
	MontoPorReponer     net.Decimal                         `json:"montoPorReponer"`
	Usuario             *string                             `json:"usuario"`
	Detalle             []DevolucionProveedorLineaRespuesta `json:"detalle"`
}

// SaldoFavorProveedorRespuesta es un proveedor que debe devolver plata (o descontarla de la próxima compra).
type SaldoFavorProveedorRespuesta struct {
	ProveedorID      int64       `json:"proveedorId"`
	Proveedor        string      `json:"proveedor"`
	Saldo            net.Decimal `json:"saldo"`
	TotalGenerado    net.Decimal `json:"totalGenerado"`
	UltimoMovimiento net.Fecha   `json:"ultimoMovimiento"`
}

// SaldoDeProveedor es lo que responde GET saldos/{proveedorId}.
type SaldoDeProveedor struct {
	ProveedorID int64       `json:"proveedorId"`
	Saldo       net.Decimal `json:"saldo"`
}

// MovimientoSaldoProveedorRespuesta es una línea del libro del saldo a favor de un proveedor.
type MovimientoSaldoProveedorRespuesta struct {
	ID          int64       `json:"id"`
	Tipo        string      `json:"tipo"`
	Monto       net.Decimal `json:"monto"`
	Fecha       net.Fecha   `json:"fecha"`
	Documento   *string     `json:"documento"`
	MetodoPago  *string     `json:"metodoPago"`
	Anulado     bool        `json:"anulado"`
	Observacion *string     `json:"observacion"`
	Usuario     *string     `json:"usuario"`
}

// ------------------------------------------------------------------ Lecturas

// DevolucionesProveedor son las últimas 500, de una compra o de todas.
func DevolucionesProveedor(ctx context.Context, compraID *int64) ([]DevolucionProveedorRespuesta, error) {
	devoluciones, err := devolucionCargar(ctx, compraID, nil)
	if err != nil {
		return nil, err
	}
	porReponer := devolucionPorReponer(devoluciones)
	lista := make([]DevolucionProveedorRespuesta, len(devoluciones))
	for i, d := range devoluciones {
		lista[i] = devolucionRespuesta(d, porReponer)
	}
	return lista, nil
}

func DevolucionProveedor(ctx context.Context, id int64) (DevolucionProveedorRespuesta, error) {
	d, err := devolucionOError(ctx, id)
	if err != nil {
		return DevolucionProveedorRespuesta{}, err
	}
	return devolucionConSuCompra(ctx, d)
}

// devolucionConSuCompra arma la respuesta de una devolución: lo que le falta reponer depende de las demás
// devoluciones de su compra.
func devolucionConSuCompra(ctx context.Context, d devolucionCargada) (DevolucionProveedorRespuesta, error) {
	hermanas, err := devolucionCargar(ctx, &d.CompraId, nil)
	if err != nil {
		return DevolucionProveedorRespuesta{}, err
	}
	return devolucionRespuesta(d, devolucionPorReponer(hermanas)), nil
}

// SaldosFavorProveedores son los proveedores que deben devolver plata. También lo mira Cuentas por pagar.
func SaldosFavorProveedores(ctx context.Context) ([]SaldoFavorProveedorRespuesta, error) {
	type fila struct {
		ProveedorID int64       `db:"ProveedorId"`
		Nombre      string      `db:"Nombre"`
		Saldo       net.Decimal `db:"Saldo"`
		Generado    net.Decimal `db:"Generado"`
		Ultimo      net.Fecha   `db:"Ultimo"`
	}
	filas, err := db.Select[fila](ctx, `select m.ProveedorId, p.Nombre,
			sum(case when m.Tipo = ? then m.Monto else -m.Monto end) as Saldo,
			sum(case when m.Tipo = ? then m.Monto else 0.0 end) as Generado,
			max(m.Fecha) as Ultimo
		from MovimientosSaldoProveedor m join Proveedores p on p.Id = m.ProveedorId
		where m.Anulado = 0
		group by m.ProveedorId, p.Nombre`, SaldoProveedorGenerado, SaldoProveedorGenerado)
	if err != nil {
		return nil, err
	}
	var vigentes []fila
	for _, f := range filas {
		if f.Saldo.Redondear(2).Signo() > 0 {
			vigentes = append(vigentes, f)
		}
	}
	sort.SliceStable(vigentes, func(i, j int) bool { return vigentes[i].Saldo.Cmp(vigentes[j].Saldo.Decimal) > 0 })

	lista := make([]SaldoFavorProveedorRespuesta, len(vigentes))
	for i, f := range vigentes {
		lista[i] = SaldoFavorProveedorRespuesta{ProveedorID: f.ProveedorID, Proveedor: f.Nombre,
			Saldo: f.Saldo.Redondear(2), TotalGenerado: f.Generado.Redondear(2), UltimoMovimiento: f.Ultimo}
	}
	return lista, nil
}

// SaldoFavorProveedor es lo que el proveedor debe: lo generado suma, lo cobrado y lo aplicado restan, lo anulado
// no cuenta.
func SaldoFavorProveedor(ctx context.Context, proveedorID int64) (net.Decimal, error) {
	type fila struct {
		Saldo *net.Decimal `db:"Saldo"`
	}
	filas, err := db.Select[fila](ctx, `select sum(case when Tipo = ? then Monto else -Monto end) as Saldo
		from MovimientosSaldoProveedor where Anulado = 0 and ProveedorId = ?`, SaldoProveedorGenerado, proveedorID)
	if err != nil {
		return net.Decimal{}, err
	}
	if len(filas) == 0 || filas[0].Saldo == nil {
		// La suma vacía llega de .NET como 0.00: la escala de la columna.
		return net.D("0.00"), nil
	}
	return filas[0].Saldo.Redondear(2), nil
}

// MovimientosSaldoProveedor es el libro del saldo a favor de un proveedor, lo último primero.
func MovimientosSaldoProveedor(ctx context.Context, proveedorID int64) ([]MovimientoSaldoProveedorRespuesta, error) {
	return devolucionMovimientos(ctx, "m.ProveedorId = ?", proveedorID)
}

func devolucionMovimientos(ctx context.Context, where string, args ...any) ([]MovimientoSaldoProveedorRespuesta, error) {
	type fila struct {
		models.MovimientoSaldoProveedor
		Devolucion *string `db:"DevolucionNumero"`
		Compra     *string `db:"CompraNumero"`
		Metodo     *string `db:"MetodoNombre"`
		Usuario    *string `db:"UsuarioNombre"`
	}
	filas, err := db.Select[fila](ctx, `select m.*, dp.Numero as DevolucionNumero, c.Numero as CompraNumero,
			mp.Nombre as MetodoNombre, u.Nombre as UsuarioNombre
		from MovimientosSaldoProveedor m
		left join DevolucionesProveedor dp on dp.Id = m.DevolucionProveedorId
		left join CompraPago cp on cp.Id = m.CompraPagoId
		left join Compras c on c.Id = cp.CompraId
		left join MetodosPago mp on mp.Id = m.MetodoPagoId
		left join Usuarios u on u.Id = m.UsuarioId
		where `+where+` order by m.Fecha desc, m.Id desc`, args...)
	if err != nil {
		return nil, err
	}
	lista := make([]MovimientoSaldoProveedorRespuesta, len(filas))
	for i, f := range filas {
		documento := f.Devolucion
		if documento == nil {
			documento = f.Compra
		}
		lista[i] = MovimientoSaldoProveedorRespuesta{ID: f.ID, Tipo: f.Tipo, Monto: f.Monto, Fecha: f.Fecha,
			Documento: documento, MetodoPago: f.Metodo, Anulado: f.Anulado, Observacion: f.Observacion, Usuario: f.Usuario}
	}
	return lista, nil
}

// ------------------------------------------------------------------ Carga

type devolucionLinea struct {
	models.DevolucionProveedorDetalle
	Codigo       *string      `db:"ProductoCodigo"`
	Producto     *string      `db:"ProductoNombre"`
	Unidad       *string      `db:"UnidadCodigo"`
	Presentacion *string      `db:"PresentacionNombre"`
	DetCantidad  *net.Decimal `db:"DetalleCantidad"`
	DetRecibida  *net.Decimal `db:"DetalleRecibida"`
}

type devolucionCargada struct {
	models.DevolucionProveedor
	CompraNumero *string `db:"CompraNumero"`
	Proveedor    *string `db:"ProveedorNombre"`
	Almacen      *string `db:"AlmacenNombre"`
	Documento    *string `db:"DocumentoNumero"`
	Usuario      *string `db:"UsuarioNombre"`
	lineas       []devolucionLinea
}

// devolucionCargar trae devoluciones con su detalle (GetDevolucionesAsync / GetDevolucionAsync en .NET).
func devolucionCargar(ctx context.Context, compraID, id *int64) ([]devolucionCargada, error) {
	devoluciones, err := db.Select[devolucionCargada](ctx, `select d.*, c.Numero as CompraNumero,
			p.Nombre as ProveedorNombre, a.Nombre as AlmacenNombre, di.Numero as DocumentoNumero,
			u.Nombre as UsuarioNombre
		from DevolucionesProveedor d
		left join Compras c on c.Id = d.CompraId
		left join Proveedores p on p.Id = d.ProveedorId
		left join Almacenes a on a.Id = d.AlmacenId
		left join DocumentosInventario di on di.Id = d.DocumentoInventarioId
		left join Usuarios u on u.Id = d.UsuarioId
		where (? is null or d.CompraId = ?) and (? is null or d.Id = ?)
		order by d.Fecha desc, d.Id desc
		limit 500`, compraID, compraID, id, id)
	if err != nil || len(devoluciones) == 0 {
		return devoluciones, err
	}

	ids := make([]int64, len(devoluciones))
	indice := map[int64]int{}
	for i, d := range devoluciones {
		ids[i] = d.ID
		indice[d.ID] = i
	}
	lineas, err := db.Select[devolucionLinea](ctx, `select l.*, pr.Codigo as ProductoCodigo,
			pr.Nombre as ProductoNombre, um.Codigo as UnidadCodigo, pp.Nombre as PresentacionNombre,
			cd.Cantidad as DetalleCantidad, cd.CantidadRecibida as DetalleRecibida
		from DevolucionProveedorDetalles l
		left join Productos pr on pr.Id = l.ProductoId
		left join UnidadesMedida um on um.Id = pr.UnidadBaseId
		left join CompraDetalle cd on cd.Id = l.CompraDetalleId
		left join ProductoPresentaciones pp on pp.Id = cd.PresentacionId
		where l.DevolucionProveedorId in (?)
		order by l.Id`, db.In(ids))
	if err != nil {
		return nil, err
	}
	for _, l := range lineas {
		i := indice[l.DevolucionProveedorId]
		devoluciones[i].lineas = append(devoluciones[i].lineas, l)
	}
	return devoluciones, nil
}

func devolucionOError(ctx context.Context, id int64) (devolucionCargada, error) {
	lista, err := devolucionCargar(ctx, nil, &id)
	if err != nil {
		return devolucionCargada{}, err
	}
	if len(lista) == 0 {
		return devolucionCargada{}, errores.NoEncontrado("No existe la devolución %d", id)
	}
	return lista[0], nil
}

// devolucionPorReponer es, por línea de devolución, cuánto de lo que se mandó a reponer todavía no llega.
//
// Lo repuesto llega con una recepción normal de la compra, así que no se sabe a qué devolución corresponde: se
// mira cuánto le falta recibir a la línea de la compra y, si hay varias reposiciones de esa línea, lo que llegó
// se cuenta primero contra la más antigua (lo que falta es de las más nuevas).
func devolucionPorReponer(devoluciones []devolucionCargada) map[int64]net.Decimal {
	type item struct {
		devolucion *devolucionCargada
		linea      devolucionLinea
	}
	var orden []int64
	grupos := map[int64][]item{}
	for i := range devoluciones {
		d := &devoluciones[i]
		if d.Estado == DevolucionProveedorAnulada {
			continue
		}
		for _, l := range d.lineas {
			if l.Resolucion != DevolucionReposicion {
				continue
			}
			if _, ok := grupos[l.CompraDetalleId]; !ok {
				orden = append(orden, l.CompraDetalleId)
			}
			grupos[l.CompraDetalleId] = append(grupos[l.CompraDetalleId], item{d, l})
		}
	}

	resultado := map[int64]net.Decimal{}
	for _, detalleID := range orden {
		grupo := grupos[detalleID]
		falta := net.DeEntero(0)
		if primera := grupo[0].linea; primera.DetCantidad != nil && primera.DetRecibida != nil {
			falta = devolucionMax(net.DeEntero(0), primera.DetCantidad.Menos(*primera.DetRecibida))
		}
		sort.SliceStable(grupo, func(i, j int) bool {
			a, b := grupo[i].devolucion, grupo[j].devolucion
			if !a.Fecha.Equal(b.Fecha.Time) {
				return a.Fecha.After(b.Fecha.Time)
			}
			return a.ID > b.ID
		})
		for _, x := range grupo {
			queda := devolucionMin(x.linea.Cantidad, falta)
			resultado[x.linea.ID] = queda
			falta = falta.Menos(queda)
		}
	}
	return resultado
}

func devolucionRespuesta(d devolucionCargada, porReponer map[int64]net.Decimal) DevolucionProveedorRespuesta {
	anulada := d.Estado == DevolucionProveedorAnulada
	r := DevolucionProveedorRespuesta{ID: d.ID, Numero: d.Numero, CompraID: d.CompraId,
		CompraNumero: devolucionTexto(d.CompraNumero), ProveedorID: d.ProveedorId,
		Proveedor: devolucionTexto(d.Proveedor), Fecha: d.Fecha, Estado: d.Estado, Motivo: d.Motivo,
		Observacion: d.Observacion, AlmacenID: d.AlmacenId, Almacen: d.Almacen, DocumentoInventario: d.Documento,
		FechaReposicion: d.FechaReposicion, SerieNotaCredito: d.SerieNotaCredito,
		NumeroNotaCredito: d.NumeroNotaCredito, MontoDescuento: d.MontoDescuento,
		SaldoFavorGenerado: d.SaldoFavorGenerado, Usuario: d.Usuario,
		Detalle: []DevolucionProveedorLineaRespuesta{}}

	reposicion, porReponerMonto := net.DeEntero(0), net.DeEntero(0)
	for _, l := range d.lineas {
		if l.Resolucion == DevolucionReposicion {
			reposicion = reposicion.Mas(l.Cantidad.Por(l.CostoUnitario))
		}
		pendiente, ok := porReponer[l.ID]
		if !ok {
			pendiente = net.DeEntero(0)
		}
		porReponerMonto = porReponerMonto.Mas(pendiente.Por(l.CostoUnitario))
		if anulada {
			pendiente = net.DeEntero(0)
		}
		r.Detalle = append(r.Detalle, DevolucionProveedorLineaRespuesta{ID: l.ID, CompraDetalleID: l.CompraDetalleId,
			ProductoID: l.ProductoId, Codigo: devolucionTexto(l.Codigo), Producto: devolucionTexto(l.Producto),
			UnidadBase: devolucionTexto(l.Unidad), Presentacion: l.Presentacion, Cantidad: l.Cantidad,
			CostoUnitario: l.CostoUnitario, Importe: l.Cantidad.Por(l.CostoUnitario).Redondear(2),
			Origen: l.Origen, Resolucion: l.Resolucion, CantidadPorReponer: pendiente})
	}
	r.MontoReposicion = reposicion.Redondear(2)
	r.MontoPorReponer = porReponerMonto.Redondear(2)
	if anulada {
		r.MontoPorReponer = net.DeEntero(0)
	}
	return r
}

func devolucionTexto(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

// devolucionMax y devolucionMin son Math.Max y Math.Min de decimal: en el empate devuelven el primero (Max) o el
// segundo (Min), con su escala.
func devolucionMax(a, b net.Decimal) net.Decimal {
	if a.Cmp(b.Decimal) >= 0 {
		return a
	}
	return b
}

func devolucionMin(a, b net.Decimal) net.Decimal {
	if a.Cmp(b.Decimal) < 0 {
		return a
	}
	return b
}
