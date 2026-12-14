package servicios

import (
	"context"
	"sort"
	"strings"
	"time"

	"go.laravel.com/db"

	"app/support/errores"
	"app/support/net"
)

// Stock por almacén, lo disponible y los lotes (InventarioService en .NET, sección Stock). El stock no se
// guarda: es la suma de las capas con saldo.

// inventarioDiasDeRitmo son los días de ventas que se miran para calcular para cuántos días alcanza: un mes.
const inventarioDiasDeRitmo = 30

type StockRespuesta struct {
	ProductoID    int64           `json:"productoId"`
	Codigo        string          `json:"codigo"`
	Producto      string          `json:"producto"`
	Categoria     *string         `json:"categoria"`
	Marca         *string         `json:"marca"`
	UnidadBase    string          `json:"unidadBase"`
	AlmacenID     int64           `json:"almacenId"`
	Almacen       string          `json:"almacen"`
	Stock         net.Decimal     `json:"stock"`
	Reservado     net.Decimal     `json:"reservado"`
	Disponible    net.Decimal     `json:"disponible"`
	StockMinimo   net.Decimal     `json:"stockMinimo"`
	BajoMinimo    bool            `json:"bajoMinimo"`
	CostoActual   *net.Decimal    `json:"costoActual"`
	CostoUltimo   *net.Decimal    `json:"costoUltimo"`
	Valorizado    net.Decimal     `json:"valorizado"`
	EnTransito    net.Decimal     `json:"enTransito"`
	UltimaEntrada *net.Fecha      `json:"ultimaEntrada"`
	UltimaSalida  *net.Fecha      `json:"ultimaSalida"`
	DiasStock     *int64          `json:"diasStock"`
	Capas         []CapaRespuesta `json:"capas"`
	Ubicaciones   []string        `json:"ubicaciones"`
}

type CapaRespuesta struct {
	ID                 int64       `json:"id"`
	CantidadInicial    net.Decimal `json:"cantidadInicial"`
	CantidadDisponible net.Decimal `json:"cantidadDisponible"`
	CostoUnitario      net.Decimal `json:"costoUnitario"`
	Valor              net.Decimal `json:"valor"`
	Origen             string      `json:"origen"`
	Lote               *string     `json:"lote"`
	FechaVencimiento   *net.Fecha  `json:"fechaVencimiento"`
	Fecha              net.Fecha   `json:"fecha"`
}

type LoteRespuesta struct {
	CapaID             int64       `json:"capaId"`
	ProductoID         int64       `json:"productoId"`
	Codigo             string      `json:"codigo"`
	Producto           string      `json:"producto"`
	UnidadBase         string      `json:"unidadBase"`
	AlmacenID          int64       `json:"almacenId"`
	Almacen            string      `json:"almacen"`
	Lote               *string     `json:"lote"`
	FechaVencimiento   *net.Fecha  `json:"fechaVencimiento"`
	DiasParaVencer     *int64      `json:"diasParaVencer"`
	CantidadDisponible net.Decimal `json:"cantidadDisponible"`
	CostoUnitario      net.Decimal `json:"costoUnitario"`
	Valor              net.Decimal `json:"valor"`
}

type DisponibleRespuesta struct {
	ProductoID int64       `json:"productoId"`
	Disponible net.Decimal `json:"disponible"`
	Reservado  net.Decimal `json:"reservado"`
}

type ResumenStockRespuesta struct {
	ConStock   int64       `json:"conStock"`
	BajoMinimo int64       `json:"bajoMinimo"`
	Valorizado net.Decimal `json:"valorizado"`
}

// inventarioProductoStock es la fila de producto de una pantalla de stock: sin presentaciones.
type inventarioProductoStock struct {
	ID          int64       `db:"Id"`
	Codigo      string      `db:"Codigo"`
	Nombre      string      `db:"Nombre"`
	Categoria   *string     `db:"Categoria"`
	Marca       *string     `db:"Marca"`
	UnidadBase  *string     `db:"UnidadBase"`
	StockMinimo net.Decimal `db:"StockMinimo"`
}

// u.Nombre no se usa: con esa columna MySQL elige el mismo plan que la consulta de EF, y el stock completo
// (que no tiene orden) sale en el mismo orden que daba .NET.
const inventarioProductosStockSQL = `select p.Id, p.Codigo, p.Nombre, c.Nombre as Categoria, m.Nombre as Marca,
	u.Codigo as UnidadBase, p.StockMinimo, u.Nombre as UnidadNombre
	from Productos p
	left join Categorias c on c.Id = p.CategoriaId
	left join Marcas m on m.Id = p.MarcaId
	join UnidadesMedida u on u.Id = p.UnidadBaseId`

// Solo lo que de verdad entró al almacén: un producto recién importado al catálogo no está "en" ningún
// almacén hasta que recibe mercadería.
// Sin almacén, la condición va sin "? is null": es la consulta que armaba EF y, como el listado completo no
// tiene orden, MySQL lo devuelve en el orden de ese plan.
func inventarioConCapas(almacenID *int64) (string, []any) {
	if almacenID == nil {
		return " where p.ControlaStock and exists (select 1 from CapasCosto k where k.ProductoId = p.Id)", nil
	}
	return ` where p.ControlaStock and exists (select 1 from CapasCosto k where k.ProductoId = p.Id and k.AlmacenId = ?)`,
		[]any{*almacenID}
}

type inventarioResumenProducto struct {
	ProductoID int64       `db:"ProductoId"`
	Stock      net.Decimal `db:"Stock"`
	Valorizado net.Decimal `db:"Valorizado"`
	CostoMin   net.Decimal `db:"CostoMin"`
	CostoMax   net.Decimal `db:"CostoMax"`
}

type inventarioActividad struct {
	ultimaEntrada, ultimaSalida *net.Fecha
	vendido                     net.Decimal
}

// Stock es el de todos los productos que pasaron por el almacén (o por cualquiera, sin almacén).
func Stock(ctx context.Context, almacenID *int64) ([]StockRespuesta, error) {
	where, args := inventarioConCapas(almacenID)
	productos, err := db.Select[inventarioProductoStock](ctx, inventarioProductosStockSQL+where, args...)
	if err != nil {
		return nil, err
	}
	return inventarioFilasStock(ctx, productos, almacenID, false, true)
}

// ListarStock es una página del stock: los agregados se piden solo para los productos de la página.
func ListarStock(ctx context.Context, c ConsultaTabla, almacenID *int64) (Pagina[StockRespuesta], error) {
	where, args := inventarioConCapas(almacenID)
	if texto := c.TextoBuscado(); texto != "" {
		like := Like(texto)
		// Buscar "A-03" o "P1" encuentra lo que está puesto en ese lugar del almacén.
		where += ` and (p.Codigo like ? or p.Nombre like ? or (c.Id is not null and c.Nombre like ?)
			or (m.Id is not null and m.Nombre like ?)
			or exists (select 1 from ProductosUbicacion pu join UbicacionesAlmacen ua on ua.Id = pu.UbicacionId
				where pu.ProductoId = p.Id and (? is null or ua.AlmacenId = ?)
				and (ua.Codigo like ? or (ua.Nombre is not null and ua.Nombre like ?))))`
		args = append(args, like, like, like, like, almacenID, almacenID, like, like)
	}
	if v := c.ValorDe("codigo"); v != "" {
		where, args = where+" and p.Codigo like ?", append(args, Like(v))
	}
	if v := c.ValorDe("producto"); v != "" {
		where, args = where+" and p.Nombre like ?", append(args, Like(v))
	}
	if v := c.ValorDe("categoria"); v != "" {
		where, args = where+" and c.Id is not null and c.Nombre = ?", append(args, v)
	}
	if v := c.ValorDe("marca"); v != "" {
		where, args = where+" and m.Id is not null and m.Nombre = ?", append(args, v)
	}
	// El stock de un producto es la suma de sus capas con saldo: ordenar o filtrar por él va como subconsulta.
	stock := `coalesce((select sum(k.CantidadDisponible) from CapasCosto k
		where k.ProductoId = p.Id and k.CantidadDisponible > 0 and (? is null or k.AlmacenId = ?)), 0)`
	if strings.EqualFold(c.ValorDe("bajoMinimo"), "Si") {
		where, args = where+" and p.StockMinimo > 0 and "+stock+" <= p.StockMinimo", append(args, almacenID, almacenID)
	}

	total, err := db.SelectOne[int](ctx, "select count(*) from ("+inventarioProductosStockSQL+where+") t", args...)
	if err != nil {
		return Pagina[StockRespuesta]{}, err
	}

	sentido := " desc"
	if !c.Descendente() {
		sentido = ""
	}
	orden, ordenArgs := "p.Nombre"+sentido+", p.Id"+sentido, []any{}
	switch c.Columna() {
	case "codigo":
		orden = "p.Codigo" + sentido + ", p.Id" + sentido
	case "categoria":
		orden = "c.Nombre" + sentido + ", p.Id" + sentido
	case "stock", "disponible":
		orden, ordenArgs = stock+sentido+", p.Id"+sentido, []any{almacenID, almacenID}
	}
	args = append(append(args, ordenArgs...), c.PorPaginaSegura(), c.Desplazamiento())
	productos, err := db.Select[inventarioProductoStock](ctx,
		inventarioProductosStockSQL+where+" order by "+orden+" limit ? offset ?", args...)
	if err != nil {
		return Pagina[StockRespuesta]{}, err
	}
	filas, err := inventarioFilasStock(ctx, productos, almacenID, true, false)
	if err != nil {
		return Pagina[StockRespuesta]{}, err
	}
	return Pagina[StockRespuesta]{Items: filas, Total: total, Pagina: c.PaginaSegura(), PorPagina: c.PorPaginaSegura()}, nil
}

// inventarioFilasStock completa las filas con el resumen de capas, lo reservado, el ritmo de venta, lo que
// está en camino y dónde está puesto cada producto. todos: la actividad se agrupa sin mandar la lista de ids.
func inventarioFilasStock(ctx context.Context, productos []inventarioProductoStock, almacenID *int64,
	conCapas, todos bool) ([]StockRespuesta, error) {
	ids := make([]int64, len(productos))
	for i, p := range productos {
		ids[i] = p.ID
	}
	resumen, err := inventarioResumenPorProducto(ctx, ids, almacenID)
	if err != nil {
		return nil, err
	}
	nombreAlmacen, err := inventarioNombreAlmacen(ctx, almacenID)
	if err != nil {
		return nil, err
	}
	reservado, err := InventarioReservadoPorProducto(ctx, almacenID, ids, todos)
	if err != nil {
		return nil, err
	}
	actividad, err := inventarioActividadPorProducto(ctx, ids, almacenID, todos)
	if err != nil {
		return nil, err
	}
	transito, err := InventarioEnTransitoPorProducto(ctx, ids, todos)
	if err != nil {
		return nil, err
	}
	ubicaciones, err := inventarioUbicacionesDeProductos(ctx, ids, almacenID)
	if err != nil {
		return nil, err
	}
	capas := map[int64][]CapaRespuesta{}
	if conCapas && len(ids) > 0 {
		todas, err := db.Select[inventarioCapaFila](ctx, `select * from CapasCosto
			where ProductoId in (?) and CantidadDisponible > 0 and (? is null or AlmacenId = ?)
			order by Fecha, Id`, db.In(ids), almacenID, almacenID)
		if err != nil {
			return nil, err
		}
		for _, k := range todas {
			capas[k.ProductoId] = append(capas[k.ProductoId], inventarioCapaRespuesta(k))
		}
	}

	filas := make([]StockRespuesta, len(productos))
	for i, p := range productos {
		r, conResumen := resumen[p.ID]
		stock := net.DeEntero(0)
		fila := StockRespuesta{
			ProductoID: p.ID, Codigo: p.Codigo, Producto: p.Nombre, Categoria: p.Categoria, Marca: p.Marca,
			UnidadBase: inventarioDeref(p.UnidadBase), AlmacenID: inventarioDeref(almacenID), Almacen: nombreAlmacen,
			StockMinimo: p.StockMinimo, Valorizado: net.DeEntero(0), Capas: []CapaRespuesta{}, Ubicaciones: []string{},
		}
		if conResumen {
			stock = r.Stock
			fila.CostoActual, fila.CostoUltimo, fila.Valorizado = &r.CostoMin, &r.CostoMax, r.Valorizado
		}
		res := inventarioCero(reservado[p.ID])
		fila.Stock, fila.Reservado, fila.Disponible = stock, res, stock.Menos(res)
		fila.BajoMinimo = p.StockMinimo.Signo() > 0 && stock.Cmp(p.StockMinimo.Decimal) <= 0
		fila.EnTransito = inventarioCero(transito[p.ID])
		if a, ok := actividad[p.ID]; ok {
			fila.UltimaEntrada, fila.UltimaSalida = a.ultimaEntrada, a.ultimaSalida
			// Para cuántos días alcanza: el stock entre lo que se vende al día en el último mes. Sin ventas no hay
			// ritmo que proyectar: decir "alcanza para infinito" sería peor que no decir nada.
			porDia := InventarioDividir(a.vendido, net.DeEntero(inventarioDiasDeRitmo))
			if porDia.Signo() > 0 {
				dias := inventarioPiso(InventarioDividir(stock, porDia))
				fila.DiasStock = &dias
			}
		}
		if k, ok := capas[p.ID]; ok {
			fila.Capas = k
		}
		if u, ok := ubicaciones[p.ID]; ok {
			fila.Ubicaciones = u
		}
		filas[i] = fila
	}
	return filas, nil
}

func ResumenStock(ctx context.Context, almacenID *int64) (ResumenStockRespuesta, error) {
	type porProducto struct {
		ProductoID int64       `db:"ProductoId"`
		Stock      net.Decimal `db:"Stock"`
	}
	stocks, err := db.Select[porProducto](ctx, `select ProductoId, sum(CantidadDisponible) as Stock from CapasCosto
		where CantidadDisponible > 0 and (? is null or AlmacenId = ?) group by ProductoId`, almacenID, almacenID)
	if err != nil {
		return ResumenStockRespuesta{}, err
	}
	type minimo struct {
		ID          int64       `db:"Id"`
		StockMinimo net.Decimal `db:"StockMinimo"`
	}
	minimos, err := db.Select[minimo](ctx, "select Id, StockMinimo from Productos where ControlaStock = 1 and StockMinimo > 0")
	if err != nil {
		return ResumenStockRespuesta{}, err
	}
	valorizado, err := db.SelectOne[net.Decimal](ctx, `select coalesce(sum(CantidadDisponible * CostoUnitario), 0) from CapasCosto
		where CantidadDisponible > 0 and (? is null or AlmacenId = ?)`, almacenID, almacenID)
	if err != nil {
		return ResumenStockRespuesta{}, err
	}
	r := ResumenStockRespuesta{Valorizado: valorizado}
	porID := map[int64]net.Decimal{}
	for _, s := range stocks {
		porID[s.ProductoID] = s.Stock
		if s.Stock.Signo() > 0 {
			r.ConStock++
		}
	}
	// Un producto sin capas también está bajo el mínimo: tiene cero.
	for _, m := range minimos {
		if inventarioCero(porID[m.ID]).Cmp(m.StockMinimo.Decimal) <= 0 {
			r.BajoMinimo++
		}
	}
	return r, nil
}

// StockDeProducto es el stock y las capas de costo de un producto, en un almacén o en todos.
func StockDeProducto(ctx context.Context, productoID int64, almacenID *int64) (StockRespuesta, error) {
	productos, err := db.Select[inventarioProductoStock](ctx, inventarioProductosStockSQL+" where p.Id = ?", productoID)
	if err != nil {
		return StockRespuesta{}, err
	}
	if len(productos) == 0 {
		return StockRespuesta{}, errores.NoEncontrado("No existe el producto %d", productoID)
	}
	p := productos[0]
	capas, err := db.Select[inventarioCapaFila](ctx, `select * from CapasCosto
		where ProductoId = ? and CantidadDisponible > 0 and (? is null or AlmacenId = ?) order by Fecha, Id`,
		productoID, almacenID, almacenID)
	if err != nil {
		return StockRespuesta{}, err
	}
	ultimas, err := db.Select[inventarioCapaFila](ctx, `select * from CapasCosto
		where ProductoId = ? and (? is null or AlmacenId = ?) order by Fecha desc, Id desc limit 1`,
		productoID, almacenID, almacenID)
	if err != nil {
		return StockRespuesta{}, err
	}
	nombreAlmacen, err := inventarioNombreAlmacen(ctx, almacenID)
	if err != nil {
		return StockRespuesta{}, err
	}
	reservado, err := InventarioReservadoPorProducto(ctx, almacenID, nil, true)
	if err != nil {
		return StockRespuesta{}, err
	}

	stock, valorizado := net.DeEntero(0), net.DeEntero(0)
	lista := make([]CapaRespuesta, len(capas))
	for i, k := range capas {
		stock = stock.Mas(k.CantidadDisponible)
		valorizado = valorizado.Mas(k.CantidadDisponible.Por(k.CostoUnitario))
		lista[i] = inventarioCapaRespuesta(k)
	}
	res := inventarioCero(reservado[productoID])
	r := StockRespuesta{
		ProductoID: p.ID, Codigo: p.Codigo, Producto: p.Nombre, Categoria: p.Categoria, Marca: p.Marca,
		UnidadBase: inventarioDeref(p.UnidadBase), AlmacenID: inventarioDeref(almacenID), Almacen: nombreAlmacen,
		Stock: stock, Reservado: res, Disponible: stock.Menos(res), StockMinimo: p.StockMinimo,
		BajoMinimo: p.StockMinimo.Signo() > 0 && stock.Cmp(p.StockMinimo.Decimal) <= 0,
		Valorizado: valorizado, EnTransito: net.DeEntero(0), Capas: lista, Ubicaciones: []string{},
	}
	// La más antigua con mercadería: es la que se consume ahora.
	if len(capas) > 0 {
		r.CostoActual = &capas[0].CostoUnitario
	}
	if len(ultimas) > 0 {
		r.CostoUltimo = &ultimas[0].CostoUnitario
	}
	return r, nil
}

// Lotes es todo lo que tiene fecha de vencimiento y todavía tiene stock, lo que vence primero arriba.
func Lotes(ctx context.Context) ([]LoteRespuesta, error) {
	type fila struct {
		inventarioCapaFila
		Codigo     *string `db:"ProductoCodigo"`
		Producto   *string `db:"ProductoNombre"`
		UnidadBase *string `db:"UnidadBase"`
		Almacen    *string `db:"AlmacenNombre"`
	}
	filas, err := db.Select[fila](ctx, `select k.*, p.Codigo as ProductoCodigo, p.Nombre as ProductoNombre,
		u.Codigo as UnidadBase, a.Nombre as AlmacenNombre
		from CapasCosto k
		join Productos p on p.Id = k.ProductoId
		left join UnidadesMedida u on u.Id = p.UnidadBaseId
		join Almacenes a on a.Id = k.AlmacenId
		where k.CantidadDisponible > 0 and k.FechaVencimiento is not null
		order by k.FechaVencimiento, k.Id`)
	if err != nil {
		return nil, err
	}
	hoy := time.Now().UTC().Truncate(24 * time.Hour)
	lista := make([]LoteRespuesta, len(filas))
	for i, f := range filas {
		l := LoteRespuesta{
			CapaID: f.ID, ProductoID: f.ProductoId, Codigo: inventarioDeref(f.Codigo), Producto: inventarioDeref(f.Producto),
			UnidadBase: inventarioDeref(f.UnidadBase), AlmacenID: f.AlmacenId, Almacen: inventarioDeref(f.Almacen), Lote: f.Lote,
			FechaVencimiento: f.FechaVencimiento, CantidadDisponible: f.CantidadDisponible, CostoUnitario: f.CostoUnitario,
			Valor: InventarioRedondear(f.CantidadDisponible.Por(f.CostoUnitario), 2),
		}
		if f.FechaVencimiento != nil {
			v := f.FechaVencimiento.UTC().Truncate(24 * time.Hour)
			dias := int64(v.Sub(hoy).Hours() / 24)
			l.DiasParaVencer = &dias
		}
		lista[i] = l
	}
	return lista, nil
}

// Disponible es cuánto se puede prometer de cada producto: el stock menos lo que apartan los pedidos
// pendientes. Sin catálogo ni costos: lo lee cualquiera que venda o compre.
func Disponible(ctx context.Context, almacenID *int64) ([]DisponibleRespuesta, error) {
	type fila struct {
		ProductoID int64       `db:"ProductoId"`
		Stock      net.Decimal `db:"Stock"`
	}
	stocks, err := db.Select[fila](ctx, `select k.ProductoId, sum(k.CantidadDisponible) as Stock
		from CapasCosto k join Productos p on p.Id = k.ProductoId
		where k.CantidadDisponible > 0 and (? is null or k.AlmacenId = ?) and p.ControlaStock = 1
		group by k.ProductoId`, almacenID, almacenID)
	if err != nil {
		return nil, err
	}
	reservas, err := inventarioReservas(ctx, almacenID, nil, true)
	if err != nil {
		return nil, err
	}
	reservado := map[int64]net.Decimal{}
	for _, r := range reservas {
		reservado[r.ProductoID] = r.Cantidad
	}
	lista := []DisponibleRespuesta{}
	vistos := map[int64]bool{}
	for _, s := range stocks {
		vistos[s.ProductoID] = true
		r := inventarioCero(reservado[s.ProductoID])
		lista = append(lista, DisponibleRespuesta{s.ProductoID, s.Stock.Menos(r), r})
	}
	for _, r := range reservas {
		if !vistos[r.ProductoID] {
			vistos[r.ProductoID] = true
			lista = append(lista, DisponibleRespuesta{r.ProductoID, net.DeEntero(0).Menos(r.Cantidad), r.Cantidad})
		}
	}
	return lista, nil
}

type inventarioCantidadProducto struct {
	ProductoID int64       `db:"ProductoId"`
	Cantidad   net.Decimal `db:"Cantidad"`
}

// InventarioReservadoPorProducto es lo que apartan los pedidos pendientes que reservan stock (en un almacén o
// en todos). todos=false limita la consulta a los ids dados.
func InventarioReservadoPorProducto(ctx context.Context, almacenID *int64, ids []int64, todos bool) (map[int64]net.Decimal, error) {
	filas, err := inventarioReservas(ctx, almacenID, ids, todos)
	if err != nil {
		return nil, err
	}
	reservado := map[int64]net.Decimal{}
	for _, f := range filas {
		reservado[f.ProductoID] = f.Cantidad
	}
	return reservado, nil
}

func inventarioReservas(ctx context.Context, almacenID *int64, ids []int64, todos bool) ([]inventarioCantidadProducto, error) {
	if !todos && len(ids) == 0 {
		return nil, nil
	}
	consulta, args := `select d.ProductoId, sum(d.Cantidad) as Cantidad from PedidoDetalle d
		join Pedidos p on p.Id = d.PedidoId
		where p.Estado = 'PENDIENTE' and p.ReservaStock = 1 and d.Anulado = 0 and (? is null or p.AlmacenId = ?)`,
		[]any{almacenID, almacenID}
	if !todos {
		consulta, args = consulta+" and d.ProductoId in (?)", append(args, db.In(ids))
	}
	return db.Select[inventarioCantidadProducto](ctx, consulta+" group by d.ProductoId", args...)
}

// InventarioEnTransitoPorProducto es lo comprado que todavía no llega: compras pendientes o recibidas a medias.
func InventarioEnTransitoPorProducto(ctx context.Context, ids []int64, todos bool) (map[int64]net.Decimal, error) {
	if !todos && len(ids) == 0 {
		return map[int64]net.Decimal{}, nil
	}
	consulta, args := `select d.ProductoId, sum(d.Cantidad - d.CantidadRecibida) as Cantidad from CompraDetalle d
		join Compras c on c.Id = d.CompraId
		where (c.Estado = 'PENDIENTE' or c.Estado = 'RECIBIDA_PARCIAL') and d.Cantidad > d.CantidadRecibida`, []any{}
	if !todos {
		consulta, args = consulta+" and d.ProductoId in (?)", append(args, db.In(ids))
	}
	filas, err := db.Select[inventarioCantidadProducto](ctx, consulta+" group by d.ProductoId", args...)
	if err != nil {
		return nil, err
	}
	transito := map[int64]net.Decimal{}
	for _, f := range filas {
		transito[f.ProductoID] = f.Cantidad
	}
	return transito, nil
}

func inventarioResumenPorProducto(ctx context.Context, ids []int64, almacenID *int64) (map[int64]inventarioResumenProducto, error) {
	resumen := map[int64]inventarioResumenProducto{}
	if len(ids) == 0 {
		return resumen, nil
	}
	filas, err := db.Select[inventarioResumenProducto](ctx, `select ProductoId, sum(CantidadDisponible) as Stock,
		sum(CantidadDisponible * CostoUnitario) as Valorizado, min(CostoUnitario) as CostoMin, max(CostoUnitario) as CostoMax
		from CapasCosto where ProductoId in (?) and CantidadDisponible > 0 and (? is null or AlmacenId = ?)
		group by ProductoId`, db.In(ids), almacenID, almacenID)
	if err != nil {
		return nil, err
	}
	for _, f := range filas {
		resumen[f.ProductoID] = f
	}
	return resumen, nil
}

// inventarioActividadPorProducto es la última entrada, la última salida y lo vendido en el último mes. Solo
// lo que salió POR VENTA: un traslado o un ajuste no dicen nada de cuánto dura el stock.
func inventarioActividadPorProducto(ctx context.Context, ids []int64, almacenID *int64, todos bool) (map[int64]inventarioActividad, error) {
	actividad := map[int64]inventarioActividad{}
	if !todos && len(ids) == 0 {
		return actividad, nil
	}
	filtro, args := "(? is null or AlmacenId = ?)", []any{almacenID, almacenID}
	if !todos {
		filtro, args = filtro+" and ProductoId in (?)", append(args, db.In(ids))
	}
	type ultima struct {
		ProductoID int64     `db:"ProductoId"`
		Tipo       string    `db:"Tipo"`
		Fecha      net.Fecha `db:"Fecha"`
	}
	ultimas, err := db.Select[ultima](ctx, "select ProductoId, Tipo, max(Fecha) as Fecha from MovimientosInventario where "+
		filtro+" group by ProductoId, Tipo, AlmacenId", args...)
	if err != nil {
		return nil, err
	}
	desde := time.Now().UTC().AddDate(0, 0, -inventarioDiasDeRitmo)
	vendidos, err := db.Select[inventarioCantidadProducto](ctx, "select ProductoId, sum(Cantidad) as Cantidad from MovimientosInventario where "+
		filtro+" and MotivoId = ? and Fecha >= ? group by ProductoId", append(args, InvMotivoVenta, desde)...)
	if err != nil {
		return nil, err
	}
	vendido := map[int64]net.Decimal{}
	for _, v := range vendidos {
		vendido[v.ProductoID] = v.Cantidad
	}
	for _, u := range ultimas {
		a, ok := actividad[u.ProductoID]
		if !ok {
			a.vendido = inventarioCero(vendido[u.ProductoID])
		}
		fecha := u.Fecha
		switch u.Tipo {
		case InvEntrada:
			if a.ultimaEntrada == nil || fecha.After(a.ultimaEntrada.Time) {
				a.ultimaEntrada = &fecha
			}
		case InvSalida:
			if a.ultimaSalida == nil || fecha.After(a.ultimaSalida.Time) {
				a.ultimaSalida = &fecha
			}
		}
		actividad[u.ProductoID] = a
	}
	return actividad, nil
}

// inventarioUbicacionesDeProductos: dónde está puesto cada producto, como "A-01-03" (o "ALM · A-01-03" si se
// miran todos los almacenes). La ruta sale de subir por los padres del lugar.
func inventarioUbicacionesDeProductos(ctx context.Context, ids []int64, almacenID *int64) (map[int64][]string, error) {
	resultado := map[int64][]string{}
	if len(ids) == 0 {
		return resultado, nil
	}
	type puesto struct {
		ProductoID  int64  `db:"ProductoId"`
		UbicacionID int64  `db:"UbicacionId"`
		AlmacenID   int64  `db:"AlmacenId"`
		Almacen     string `db:"Almacen"`
	}
	puestos, err := db.Select[puesto](ctx, `select pu.ProductoId, pu.UbicacionId, ua.AlmacenId, a.Codigo as Almacen
		from ProductosUbicacion pu join UbicacionesAlmacen ua on ua.Id = pu.UbicacionId join Almacenes a on a.Id = ua.AlmacenId
		where pu.ProductoId in (?) and (? is null or ua.AlmacenId = ?)`, db.In(ids), almacenID, almacenID)
	if err != nil || len(puestos) == 0 {
		return resultado, err
	}
	almacenes := []int64{}
	for _, p := range puestos {
		almacenes = append(almacenes, p.AlmacenID)
	}
	type lugar struct {
		ID      int64  `db:"Id"`
		PadreID *int64 `db:"PadreId"`
		Codigo  string `db:"Codigo"`
	}
	filas, err := db.Select[lugar](ctx, "select Id, PadreId, Codigo from UbicacionesAlmacen where AlmacenId in (?)", db.In(almacenes))
	if err != nil {
		return nil, err
	}
	lugares := map[int64]lugar{}
	for _, l := range filas {
		lugares[l.ID] = l
	}
	ruta := func(id int64) string {
		partes := []string{}
		actual := &id
		for actual != nil {
			l, ok := lugares[*actual]
			if !ok {
				break
			}
			partes = append([]string{l.Codigo}, partes...)
			actual = l.PadreID
		}
		return strings.Join(partes, "-")
	}
	for _, p := range puestos {
		texto := ruta(p.UbicacionID)
		if almacenID == nil {
			texto = p.Almacen + " · " + texto
		}
		resultado[p.ProductoID] = append(resultado[p.ProductoID], texto)
	}
	for id := range resultado {
		sort.SliceStable(resultado[id], func(i, j int) bool {
			return inventarioOrdinalIgnoreCase(resultado[id][i], resultado[id][j]) < 0
		})
	}
	return resultado, nil
}

// inventarioOrdinalIgnoreCase compara como StringComparer.OrdinalIgnoreCase: por código, sin mayúsculas.
func inventarioOrdinalIgnoreCase(a, b string) int {
	return strings.Compare(strings.ToUpper(a), strings.ToUpper(b))
}

func inventarioNombreAlmacen(ctx context.Context, almacenID *int64) (string, error) {
	if almacenID == nil {
		return "Todos", nil
	}
	nombres, err := db.Select[string](ctx, "select Nombre from Almacenes where Id = ?", *almacenID)
	if err != nil {
		return "", err
	}
	if len(nombres) == 0 {
		return "Todos", nil
	}
	return nombres[0], nil
}

type inventarioCapaFila struct {
	ID                 int64       `db:"Id"`
	ProductoId         int64       `db:"ProductoId"`
	AlmacenId          int64       `db:"AlmacenId"`
	MovimientoId       int64       `db:"MovimientoId"`
	CantidadInicial    net.Decimal `db:"CantidadInicial"`
	CantidadDisponible net.Decimal `db:"CantidadDisponible"`
	CostoUnitario      net.Decimal `db:"CostoUnitario"`
	Origen             string      `db:"Origen"`
	Fecha              net.Fecha   `db:"Fecha"`
	FechaVencimiento   *net.Fecha  `db:"FechaVencimiento"`
	Lote               *string     `db:"Lote"`
}

func inventarioCapaRespuesta(k inventarioCapaFila) CapaRespuesta {
	return CapaRespuesta{ID: k.ID, CantidadInicial: k.CantidadInicial, CantidadDisponible: k.CantidadDisponible,
		CostoUnitario: k.CostoUnitario, Valor: InventarioRedondear(k.CantidadDisponible.Por(k.CostoUnitario), 4),
		Origen: k.Origen, Lote: k.Lote, FechaVencimiento: k.FechaVencimiento, Fecha: k.Fecha}
}

// inventarioCero: un decimal que no se encontró (valor cero de Go) vale 0.
func inventarioCero(d net.Decimal) net.Decimal {
	if d.Decimal == (net.Decimal{}).Decimal {
		return net.DeEntero(0)
	}
	return d
}

func inventarioDeref[T any](p *T) T {
	var cero T
	if p == nil {
		return cero
	}
	return *p
}
