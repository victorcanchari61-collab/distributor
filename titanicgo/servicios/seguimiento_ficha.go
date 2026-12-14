package servicios

// La ficha de un cliente en Gestión y seguimiento: sus datos, cuánto compra, en qué estado está y su historia.
// El estado (Crítico, En riesgo, En seguimiento, Normal) sale de la misma cuenta que Clientes con caída: lo
// comprado del 1 de enero a hoy contra el mismo tramo del año anterior.

import (
	"context"
	"slices"
	"time"

	"go.laravel.com/db"

	"app/support/net"
	"app/support/zona"
)

const (
	seguimientoMaxCompras    = 50
	seguimientoMaxDocumentos = 30
	// seguimientoPrincipales son los productos que se muestran antes de juntar el resto en "Otros".
	seguimientoTopProductos = 6
)

// SeguimientoPeriodo es el tramo de la ficha: sin fechas, del 1 de enero a hoy contra el mismo tramo del año
// anterior (PeriodoComparado.Crear).
func SeguimientoPeriodo(desde, hasta *time.Time) (CaidaPeriodo, error) {
	fin := zona.Hoy()
	if hasta != nil {
		fin = caidaSoloDia(*hasta)
	}
	ini := time.Date(fin.Year(), 1, 1, 0, 0, 0, 0, time.UTC)
	if desde != nil {
		ini = caidaSoloDia(*desde)
	}
	p, err := CaidaPeriodoDe(&ini, &fin, "anio")
	return p, err
}

type EstadoCliente struct {
	Clave    string `json:"clave"`
	Etiqueta string `json:"etiqueta"`
}

type DatosCliente struct {
	ID              int64         `json:"id"`
	Codigo          string        `json:"codigo"`
	Nombre          string        `json:"nombre"`
	Tipo            string        `json:"tipo"`
	TipoDoc         string        `json:"tipoDoc"`
	Documento       string        `json:"documento"`
	Telefono        *string       `json:"telefono"`
	Email           *string       `json:"email"`
	Direccion       *string       `json:"direccion"`
	Ciudad          *string       `json:"ciudad"`
	Mercado         *string       `json:"mercado"`
	Ruta            *string       `json:"ruta"`
	Vendedor        *string       `json:"vendedor"`
	ListaPrecio     *string       `json:"listaPrecio"`
	DiaVisita       *string       `json:"diaVisita"`
	CategoriaCodigo *string       `json:"categoriaCodigo"`
	Categoria       *string       `json:"categoria"`
	CategoriaColor  *string       `json:"categoriaColor"`
	Activo          bool          `json:"activo"`
	FechaAlta       net.Fecha     `json:"fechaAlta"`
	Estado          EstadoCliente `json:"estado"`
}

type UltimaCompra struct {
	ID        int64       `json:"id"`
	Fecha     net.Fecha   `json:"fecha"`
	Documento string      `json:"documento"`
	Monto     net.Decimal `json:"monto"`
}

type KpisCliente struct {
	DiasSinComprar *int          `json:"diasSinComprar"`
	UltimaCompra   *UltimaCompra `json:"ultimaCompra"`
	SaldoPorCobrar net.Decimal   `json:"saldoPorCobrar"`
}

type PeriodoCliente struct {
	Desde            net.Fecha    `json:"desde"`
	Hasta            net.Fecha    `json:"hasta"`
	Etiqueta         string       `json:"etiqueta"`
	EtiquetaAnterior string       `json:"etiquetaAnterior"`
	Ventas           net.Decimal  `json:"ventas"`
	Compras          int          `json:"compras"`
	TicketPromedio   net.Decimal  `json:"ticketPromedio"`
	VentasAnterior   net.Decimal  `json:"ventasAnterior"`
	Variacion        net.Decimal  `json:"variacion"`
	CaidaPct         *net.Decimal `json:"caidaPct"`
}

type ProductoPrincipal struct {
	Producto   string      `json:"producto"`
	Codigo     *string     `json:"codigo"`
	Monto      net.Decimal `json:"monto"`
	Porcentaje net.Decimal `json:"porcentaje"`
}

type MesCliente struct {
	Mes     net.Fecha   `json:"mes"`
	Importe net.Decimal `json:"importe"`
}

type FichaCliente struct {
	Cliente              DatosCliente        `json:"cliente"`
	Kpis                 KpisCliente         `json:"kpis"`
	Periodo              PeriodoCliente      `json:"periodo"`
	UltimaGestion        *GestionRespuesta   `json:"ultimaGestion"`
	ProximaGestion       *GestionRespuesta   `json:"proximaGestion"`
	ProductosPrincipales []ProductoPrincipal `json:"productosPrincipales"`
	Meses                []MesCliente        `json:"meses"`
}

func seguimientoPeriodoCliente(p CaidaPeriodo) PeriodoCliente {
	return PeriodoCliente{
		Desde: net.Fecha{Time: p.Desde}, Hasta: net.Fecha{Time: p.Hasta},
		Etiqueta:         CaidaEtiquetaTramo(p.Desde, p.Hasta),
		EtiquetaAnterior: CaidaEtiquetaTramo(p.AnteriorDesde, p.AnteriorHasta),
		Compras:          0, TicketPromedio: caidaCero,
	}
}

func seguimientoVentaDe(ctx context.Context, p CaidaPeriodo, clienteID int64) (CaidaVenta, error) {
	ventas, err := CaidaVentasPorCliente(ctx, p, &clienteID)
	if err != nil {
		return CaidaVenta{}, err
	}
	v, ok := ventas[clienteID]
	if !ok {
		v = CaidaVenta{caidaCero, caidaCero}
	}
	return v, nil
}

// SeguimientoFicha es todo lo que se ve de un cliente al abrirlo.
func SeguimientoFicha(ctx context.Context, clienteID int64, desde, hasta *time.Time) (FichaCliente, error) {
	if err := seguimientoExigirVisible(ctx, clienteID); err != nil {
		return FichaCliente{}, err
	}
	hoy := zona.Hoy()
	periodo, err := SeguimientoPeriodo(desde, hasta)
	if err != nil {
		return FichaCliente{}, err
	}
	type datos struct {
		ID            int64     `db:"Id"`
		Nombre        string    `db:"Nombre"`
		TipoDoc       string    `db:"TipoDoc"`
		Documento     string    `db:"Documento"`
		Telefono      *string   `db:"Telefono"`
		Email         *string   `db:"Email"`
		Direccion     *string   `db:"Direccion"`
		DiaVisita     *string   `db:"DiaVisita"`
		Activo        bool      `db:"Activo"`
		FechaCreacion net.Fecha `db:"FechaCreacion"`
		Ciudad        *string   `db:"Ciudad"`
		Mercado       *string   `db:"Mercado"`
		Ruta          *string   `db:"Ruta"`
		Vendedor      *string   `db:"Vendedor"`
		ListaPrecio   *string   `db:"ListaPrecio"`
	}
	c, err := db.SelectOne[datos](ctx, `select c.Id, c.Nombre, c.TipoDoc, c.Documento, c.Telefono, c.Email, c.Direccion,
		c.DiaVisita, c.Activo, c.FechaCreacion, d.Nombre as Ciudad, m.Nombre as Mercado, r.Nombre as Ruta,
		v.Nombre as Vendedor, l.Nombre as ListaPrecio
		from Clientes c left join Distritos d on d.Id = c.DistritoId left join Mercados m on m.Id = c.MercadoId
		left join Rutas r on r.Id = c.RutaId left join Usuarios v on v.Id = c.VendedorId
		left join ListasPrecio l on l.Id = c.ListaPrecioId where c.Id = ?`, clienteID)
	if err != nil {
		return FichaCliente{}, err
	}

	venta, err := seguimientoVentaDe(ctx, periodo, clienteID)
	if err != nil {
		return FichaCliente{}, err
	}
	actual, anterior := venta.Actual.Redondear(2), venta.Anterior.Redondear(2)
	estado := CaidaClasificar(actual, anterior)

	categorias, err := CaidaCategoriasPorCliente(ctx)
	if err != nil {
		return FichaCliente{}, err
	}

	type ultima struct {
		ID     int64       `db:"Id"`
		Numero string      `db:"Numero"`
		Fecha  net.Fecha   `db:"Fecha"`
		Monto  net.Decimal `db:"Monto"`
	}
	ultimas, err := db.Select[ultima](ctx, `select n.Id, n.Numero, n.Fecha,
		coalesce((select sum(d.CantidadPresentacion * d.PrecioPresentacion) from NotaVentaDetalle d
			where d.NotaVentaId = n.Id and d.Anulado = 0), 0.0) as Monto
		from NotasVenta n where n.ClienteId = ? and n.Estado <> 'ANULADA' order by n.Fecha desc limit 1`, clienteID)
	if err != nil {
		return FichaCliente{}, err
	}
	compras, err := db.SelectOne[int](ctx, `select count(*) from NotasVenta where ClienteId = ? and Estado <> 'ANULADA'
		and Fecha >= ? and Fecha < ?`, clienteID, periodo.ActualIni(), periodo.ActualFin())
	if err != nil {
		return FichaCliente{}, err
	}
	gestiones, err := seguimientoGestiones(ctx, clienteID, hoy)
	if err != nil {
		return FichaCliente{}, err
	}
	saldos, err := CaidaSaldosPorCobrar(ctx, &clienteID)
	if err != nil {
		return FichaCliente{}, err
	}

	tipo := "Persona"
	if c.TipoDoc == clienteTipoRUC {
		tipo = "Empresa"
	}
	ficha := FichaCliente{
		Cliente: DatosCliente{
			ID: c.ID, Codigo: CodigoCliente(c.ID), Nombre: c.Nombre, Tipo: tipo, TipoDoc: c.TipoDoc,
			Documento: c.Documento, Telefono: c.Telefono, Email: c.Email, Direccion: c.Direccion, Ciudad: c.Ciudad,
			Mercado: c.Mercado, Ruta: c.Ruta, Vendedor: c.Vendedor, ListaPrecio: c.ListaPrecio, DiaVisita: c.DiaVisita,
			Activo: c.Activo, FechaAlta: net.Fecha{Time: caidaDiaDe(c.FechaCreacion.Time)},
			Estado: EstadoCliente{estado, CaidaEtiqueta(estado)},
		},
		Periodo: seguimientoPeriodoCliente(periodo),
	}
	if cat, ok := categorias[clienteID]; ok {
		ficha.Cliente.CategoriaCodigo, ficha.Cliente.Categoria, ficha.Cliente.CategoriaColor = &cat.Codigo, &cat.Nombre, &cat.Color
	}

	ficha.Kpis.SaldoPorCobrar = caidaCero
	if s, ok := saldos[clienteID]; ok {
		ficha.Kpis.SaldoPorCobrar = s
	}
	if len(ultimas) > 0 {
		u := ultimas[0]
		dias := max(0, caidaDiasEntre(caidaDiaDe(u.Fecha.Time), hoy))
		ficha.Kpis.DiasSinComprar = &dias
		ficha.Kpis.UltimaCompra = &UltimaCompra{ID: u.ID, Fecha: u.Fecha, Documento: u.Numero, Monto: u.Monto.Redondear(2)}
	}

	ficha.Periodo.Ventas, ficha.Periodo.Compras, ficha.Periodo.VentasAnterior = actual, compras, anterior
	if compras > 0 {
		ficha.Periodo.TicketPromedio = caidaDividir(actual, net.DeEntero(int64(compras))).Redondear(2)
	}
	ficha.Periodo.Variacion = actual.Menos(anterior)
	ficha.Periodo.CaidaPct = CaidaPct(actual, anterior)

	if len(gestiones.Items) > 0 {
		ficha.UltimaGestion = &gestiones.Items[0]
	}
	ficha.ProximaGestion = gestiones.ProximaGestion

	if ficha.ProductosPrincipales, err = seguimientoPrincipales(ctx, clienteID, periodo); err != nil {
		return FichaCliente{}, err
	}
	if ficha.Meses, err = seguimientoMeses(ctx, clienteID, hoy); err != nil {
		return FichaCliente{}, err
	}
	return ficha, nil
}

// seguimientoPrincipales son los productos del tramo con más compras, y el resto junto en "Otros". El % es del
// total del tramo.
func seguimientoPrincipales(ctx context.Context, clienteID int64, p CaidaPeriodo) ([]ProductoPrincipal, error) {
	type fila struct {
		Codigo   *string     `db:"Codigo"`
		Producto *string     `db:"Producto"`
		Monto    net.Decimal `db:"Monto"`
	}
	filas, err := db.Select[fila](ctx, `select max(pr.Codigo) as Codigo, max(pr.Nombre) as Producto,
		coalesce(sum(`+caidaSumaLinea+`), 0.0) as Monto
		from NotaVentaDetalle d join NotasVenta n on n.Id = d.NotaVentaId join Productos pr on pr.Id = d.ProductoId
		where d.Anulado = 0 and n.ClienteId = ? and n.Estado <> 'ANULADA' and n.Fecha >= ? and n.Fecha < ?
		group by d.ProductoId`, clienteID, p.ActualIni(), p.ActualFin())
	if err != nil {
		return nil, err
	}
	total := caidaSumar(filas, func(f fila) net.Decimal { return f.Monto })
	if total.Signo() <= 0 {
		return []ProductoPrincipal{}, nil
	}
	slices.SortStableFunc(filas, func(a, b fila) int { return b.Monto.Cmp(a.Monto.Decimal) })
	porcentaje := func(m net.Decimal) net.Decimal { return caidaDividir(m, total).Por(caidaCien).Redondear(1) }
	lista := []ProductoPrincipal{}
	for i, f := range filas {
		if i >= seguimientoTopProductos {
			break
		}
		nombre := ""
		if f.Producto != nil {
			nombre = *f.Producto
		}
		lista = append(lista, ProductoPrincipal{Producto: nombre, Codigo: f.Codigo, Monto: f.Monto.Redondear(2), Porcentaje: porcentaje(f.Monto)})
	}
	if len(filas) > seguimientoTopProductos {
		resto := caidaSumar(filas[seguimientoTopProductos:], func(f fila) net.Decimal { return f.Monto })
		if resto.Signo() > 0 {
			lista = append(lista, ProductoPrincipal{Producto: "Otros", Monto: resto.Redondear(2), Porcentaje: porcentaje(resto)})
		}
	}
	return lista, nil
}

// seguimientoMeses es lo comprado por mes en los últimos 24 meses (mes de Perú): las líneas vigentes menos lo
// recogido.
func seguimientoMeses(ctx context.Context, clienteID int64, hoy time.Time) ([]MesCliente, error) {
	primero := time.Date(hoy.Year(), hoy.Month()-23, 1, 0, 0, 0, 0, time.UTC)
	inicio := zona.AUtc(primero)
	type fila struct {
		Fecha   net.Fecha   `db:"Fecha"`
		Importe net.Decimal `db:"Importe"`
	}
	lineas, err := db.Select[fila](ctx, `select n.Fecha, `+caidaSumaLinea+` as Importe
		from NotaVentaDetalle d join NotasVenta n on n.Id = d.NotaVentaId
		where d.Anulado = 0 and n.ClienteId = ? and n.Estado <> 'ANULADA' and n.Fecha >= ?`, clienteID, inicio)
	if err != nil {
		return nil, err
	}
	recojos, err := db.Select[fila](ctx, `select n.Fecha, r.Importe from RecojosVenta r join NotasVenta n on n.Id = r.NotaVentaId
		where r.Estado <> 'ANULADO' and n.ClienteId = ? and n.Estado <> 'ANULADA' and n.Fecha >= ?`, clienteID, inicio)
	if err != nil {
		return nil, err
	}
	mesDe := func(f net.Fecha) time.Time {
		d := caidaDiaDe(f.Time)
		return time.Date(d.Year(), d.Month(), 1, 0, 0, 0, 0, time.UTC)
	}
	porMes := map[time.Time]net.Decimal{}
	for _, l := range lineas {
		m := mesDe(l.Fecha)
		if v, ok := porMes[m]; ok {
			porMes[m] = v.Mas(l.Importe)
		} else {
			porMes[m] = caidaCero.Mas(l.Importe)
		}
	}
	for _, r := range recojos {
		m := mesDe(r.Fecha)
		v, ok := porMes[m]
		if !ok {
			v = caidaCero
		}
		porMes[m] = v.Menos(r.Importe)
	}
	meses := make([]MesCliente, 0, 24)
	for i := range 24 {
		mes := primero.AddDate(0, i, 0)
		v, ok := porMes[mes]
		if !ok {
			v = caidaCero
		}
		meses = append(meses, MesCliente{Mes: net.Fecha{Time: mes}, Importe: caidaMayor(caidaCero, v).Redondear(2)})
	}
	return meses, nil
}

// ------------------------------------------------------------------ Compras y documentos

type CompraCliente struct {
	NotaVentaID int64       `json:"notaVentaId" db:"Id"`
	Numero      string      `json:"numero" db:"Numero"`
	Fecha       net.Fecha   `json:"fecha" db:"Fecha"`
	Estado      string      `json:"estado" db:"Estado"`
	FormaPago   string      `json:"formaPago" db:"FormaPago"`
	Vendedor    *string     `json:"vendedor" db:"Vendedor"`
	Total       net.Decimal `json:"total" db:"Total"`
	Pagado      net.Decimal `json:"pagado" db:"Pagado"`
	Saldo       net.Decimal `json:"saldo" db:"-"`
}

type ComprasCliente struct {
	Periodo   PeriodoCliente           `json:"periodo"`
	Ventas    []CompraCliente          `json:"ventas"`
	Productos []CaidaSituacionProducto `json:"productos"`
}

// SeguimientoCompras son las últimas ventas del cliente y qué productos dejó de comprar en el tramo.
func SeguimientoCompras(ctx context.Context, clienteID int64, desde, hasta *time.Time) (ComprasCliente, error) {
	if err := seguimientoExigirVisible(ctx, clienteID); err != nil {
		return ComprasCliente{}, err
	}
	periodo, err := SeguimientoPeriodo(desde, hasta)
	if err != nil {
		return ComprasCliente{}, err
	}
	notas, err := db.Select[CompraCliente](ctx, `select n.Id, n.Numero, n.Fecha, n.Estado, n.FormaPago, u.Nombre as Vendedor,
		coalesce((select sum(d.CantidadPresentacion * d.PrecioPresentacion) from NotaVentaDetalle d
			where d.NotaVentaId = n.Id and d.Anulado = 0), 0.0) as Total,
		coalesce((select sum(p.Monto) from PagoVenta p where p.NotaVentaId = n.Id and p.Anulado = 0), 0.0) as Pagado
		from NotasVenta n left join Usuarios u on u.Id = n.UsuarioId
		where n.ClienteId = ? order by n.Fecha desc limit ?`, clienteID, seguimientoMaxCompras)
	if err != nil {
		return ComprasCliente{}, err
	}
	for i, n := range notas {
		notas[i].Total, notas[i].Pagado, notas[i].Saldo = n.Total.Redondear(2), n.Pagado.Redondear(2), caidaCero
		// Solo una venta a crédito vigente deja deuda: al contado o anulada no se debe nada.
		if n.Estado == "CONFIRMADA" && n.FormaPago == "CREDITO" {
			notas[i].Saldo = caidaMayor(caidaCero, n.Total.Menos(n.Pagado).Redondear(2))
		}
	}
	venta, err := seguimientoVentaDe(ctx, periodo, clienteID)
	if err != nil {
		return ComprasCliente{}, err
	}
	res := ComprasCliente{Periodo: seguimientoPeriodoCliente(periodo), Ventas: notas}
	res.Periodo.Ventas, res.Periodo.VentasAnterior = venta.Actual.Redondear(2), venta.Anterior.Redondear(2)
	res.Periodo.Variacion = venta.Actual.Menos(venta.Anterior).Redondear(2)
	res.Periodo.CaidaPct = CaidaPct(venta.Actual, venta.Anterior)
	if res.Productos, err = CaidaProductosDelCliente(ctx, clienteID, periodo); err != nil {
		return ComprasCliente{}, err
	}
	if res.Productos == nil {
		res.Productos = []CaidaSituacionProducto{}
	}
	return res, nil
}

type PedidoCliente struct {
	ID            int64     `json:"id" db:"Id"`
	Numero        string    `json:"numero" db:"Numero"`
	Fecha         net.Fecha `json:"fecha" db:"Fecha"`
	Estado        string    `json:"estado" db:"Estado"`
	CondicionPago string    `json:"condicionPago" db:"CondicionPago"`
}

type DevolucionDeCliente struct {
	ID        int64     `json:"id" db:"Id"`
	Numero    string    `json:"numero" db:"Numero"`
	NotaVenta string    `json:"notaVenta" db:"NotaVenta"`
	Fecha     net.Fecha `json:"fecha" db:"Fecha"`
	Estado    string    `json:"estado" db:"Estado"`
	Motivo    *string   `json:"motivo" db:"Motivo"`
}

type DocumentosCliente struct {
	Pedidos      []PedidoCliente       `json:"pedidos"`
	Devoluciones []DevolucionDeCliente `json:"devoluciones"`
}

// SeguimientoDocumentos son los últimos pedidos y devoluciones del cliente.
func SeguimientoDocumentos(ctx context.Context, clienteID int64) (DocumentosCliente, error) {
	if err := seguimientoExigirVisible(ctx, clienteID); err != nil {
		return DocumentosCliente{}, err
	}
	pedidos, err := db.Select[PedidoCliente](ctx, `select Id, Numero, Fecha, Estado, CondicionPago from Pedidos
		where ClienteId = ? order by Fecha desc limit ?`, clienteID, seguimientoMaxDocumentos)
	if err != nil {
		return DocumentosCliente{}, err
	}
	devoluciones, err := db.Select[DevolucionDeCliente](ctx, `select d.Id, d.Numero, n.Numero as NotaVenta, d.Fecha,
		d.Estado, d.Motivo from Devoluciones d join NotasVenta n on n.Id = d.NotaVentaId
		where n.ClienteId = ? order by d.Fecha desc limit ?`, clienteID, seguimientoMaxDocumentos)
	if err != nil {
		return DocumentosCliente{}, err
	}
	return DocumentosCliente{Pedidos: pedidos, Devoluciones: devoluciones}, nil
}
