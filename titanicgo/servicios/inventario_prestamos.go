package servicios

import (
	"context"
	"sort"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/support/errores"
	"app/support/net"
	"app/tiemporeal"
)

// Préstamos de mercadería con terceros: DADO (sale lo propio y vuelve) o RECIBIDO (entra lo ajeno y se
// devuelve). Cada préstamo y cada devolución es además un documento de inventario que mueve stock.

const (
	PrestamoDado     = "DADO"
	PrestamoRecibido = "RECIBIDO"

	PrestamoPendiente = "PENDIENTE"
	PrestamoDevuelto  = "DEVUELTO"
	PrestamoAnulado   = "ANULADO"
)

type PrestamoDatos struct {
	Tipo        string               `json:"tipo"`
	Contraparte string               `json:"contraparte"`
	AlmacenID   int64                `json:"almacenId"`
	Fecha       *net.Fecha           `json:"fecha"`
	Observacion *string              `json:"observacion"`
	Detalle     []LineaPrestamoDatos `json:"detalle"`
}

type LineaPrestamoDatos struct {
	ProductoID        int64        `json:"productoId"`
	PresentacionID    *int64       `json:"presentacionId"`
	Cantidad          net.Decimal  `json:"cantidad"`
	CostoPresentacion *net.Decimal `json:"costoPresentacion"`
}

type DevolucionPrestamoDatos struct {
	AlmacenID int64                          `json:"almacenId"`
	Detalle   []LineaDevolucionPrestamoDatos `json:"detalle"`
}

type LineaDevolucionPrestamoDatos struct {
	PrestamoDetalleID int64       `json:"prestamoDetalleId"`
	Cantidad          net.Decimal `json:"cantidad"`
}

func (d PrestamoDatos) validar() error {
	problemas := []string{
		errores.Si(d.Tipo != PrestamoDado && d.Tipo != PrestamoRecibido, "El tipo debe ser DADO o RECIBIDO"),
		errores.Si(strings.TrimSpace(d.Contraparte) == "", "Indica a quién le prestas o quién te presta"),
		catalogoMaximo("Contraparte", d.Contraparte, 150),
		errores.Si(d.AlmacenID <= 0, "Elige el almacén"),
		catalogoMaximoNulo("Observacion", d.Observacion, 250),
		errores.Si(len(d.Detalle) == 0, "Agrega al menos un producto"),
	}
	for _, l := range d.Detalle {
		problemas = append(problemas,
			errores.Si(l.ProductoID <= 0, "Elige el producto"),
			errores.Si(l.Cantidad.Signo() <= 0, "La cantidad debe ser mayor que cero"),
			errores.Si(l.CostoPresentacion != nil && l.CostoPresentacion.Signo() < 0, "El costo no puede ser negativo"))
	}
	return errores.Validar(problemas...)
}

func (d DevolucionPrestamoDatos) validar() error {
	problemas := []string{
		errores.Si(d.AlmacenID <= 0, "Elige el almacén"),
		errores.Si(len(d.Detalle) == 0, "Indica qué se devuelve"),
	}
	for _, l := range d.Detalle {
		problemas = append(problemas,
			errores.Si(l.PrestamoDetalleID <= 0, "Elige la línea a devolver"),
			errores.Si(l.Cantidad.Signo() <= 0, "La cantidad debe ser mayor que cero"))
	}
	return errores.Validar(problemas...)
}

// ---------------------------------------------------------------------------------------------- Respuestas

type PrestamoRespuesta struct {
	ID           int64                         `json:"id"`
	Numero       string                        `json:"numero"`
	Tipo         string                        `json:"tipo"`
	Contraparte  string                        `json:"contraparte"`
	AlmacenID    int64                         `json:"almacenId"`
	Almacen      string                        `json:"almacen"`
	Fecha        net.Fecha                     `json:"fecha"`
	Estado       string                        `json:"estado"`
	Observacion  *string                       `json:"observacion"`
	Usuario      *string                       `json:"usuario"`
	Total        net.Decimal                   `json:"total"`
	Detalle      []PrestamoDetalleRespuesta    `json:"detalle"`
	Devoluciones []PrestamoDevolucionRespuesta `json:"devoluciones"`
}

type PrestamoDetalleRespuesta struct {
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
	CantidadDevuelta      net.Decimal `json:"cantidadDevuelta"`
	CantidadPendiente     net.Decimal `json:"cantidadPendiente"`
	CostoUnitario         net.Decimal `json:"costoUnitario"`
	CostoTotal            net.Decimal `json:"costoTotal"`
}

type PrestamoDevolucionRespuesta struct {
	ID        int64                         `json:"id"`
	Numero    string                        `json:"numero"`
	Fecha     net.Fecha                     `json:"fecha"`
	Estado    string                        `json:"estado"`
	AlmacenID int64                         `json:"almacenId"`
	Almacen   string                        `json:"almacen"`
	Usuario   *string                       `json:"usuario"`
	Detalle   []LineaDevolucionPrestamoResp `json:"detalle"`
}

type LineaDevolucionPrestamoResp struct {
	PrestamoDetalleID    int64       `json:"prestamoDetalleId"`
	Producto             string      `json:"producto"`
	Presentacion         *string     `json:"presentacion"`
	UnidadBase           string      `json:"unidadBase"`
	CantidadPresentacion net.Decimal `json:"cantidadPresentacion"`
	Cantidad             net.Decimal `json:"cantidad"`
}

type PrestamoFila struct {
	ID              int64       `json:"id"`
	Numero          string      `json:"numero"`
	Tipo            string      `json:"tipo"`
	Contraparte     string      `json:"contraparte"`
	AlmacenID       int64       `json:"almacenId"`
	Almacen         string      `json:"almacen"`
	Fecha           net.Fecha   `json:"fecha"`
	Estado          string      `json:"estado"`
	Total           net.Decimal `json:"total"`
	TieneDevolucion bool        `json:"tieneDevolucion"`
}

type ResumenPrestamos struct {
	Total      int64 `json:"total" db:"Total"`
	Pendientes int64 `json:"pendientes" db:"Pendientes"`
	Devueltos  int64 `json:"devueltos" db:"Devueltos"`
}

// ------------------------------------------------------------------------------------------------ Lectura

type prestamoCabecera struct {
	ID          int64     `db:"Id"`
	Numero      string    `db:"Numero"`
	Tipo        string    `db:"Tipo"`
	Contraparte string    `db:"Contraparte"`
	AlmacenID   int64     `db:"AlmacenId"`
	Almacen     *string   `db:"Almacen"`
	Fecha       net.Fecha `db:"Fecha"`
	Estado      string    `db:"Estado"`
	Observacion *string   `db:"Observacion"`
	Usuario     *string   `db:"Usuario"`
}

const prestamoCabeceraSQL = `select p.Id, p.Numero, p.Tipo, p.Contraparte, p.AlmacenId, a.Nombre as Almacen, p.Fecha,
	p.Estado, p.Observacion, u.Nombre as Usuario
	from Prestamos p
	left join Almacenes a on a.Id = p.AlmacenId
	left join Usuarios u on u.Id = p.UsuarioId`

// Prestamos son los últimos 300 con su detalle y devoluciones (GET /inventario/prestamos).
func Prestamos(ctx context.Context) ([]PrestamoRespuesta, error) {
	cabeceras, err := db.Select[prestamoCabecera](ctx, prestamoCabeceraSQL+" order by p.Fecha desc, p.Id desc limit 300")
	if err != nil {
		return nil, err
	}
	return prestamosCompletos(ctx, cabeceras)
}

func Prestamo(ctx context.Context, id int64) (PrestamoRespuesta, error) {
	cabeceras, err := db.Select[prestamoCabecera](ctx, prestamoCabeceraSQL+" where p.Id = ?", id)
	if err != nil {
		return PrestamoRespuesta{}, err
	}
	if len(cabeceras) == 0 {
		return PrestamoRespuesta{}, errores.NoEncontrado("No existe el préstamo %d", id)
	}
	lista, err := prestamosCompletos(ctx, cabeceras)
	if err != nil {
		return PrestamoRespuesta{}, err
	}
	return lista[0], nil
}

// prestamosCompletos carga de una vez el detalle y las devoluciones de varios préstamos.
func prestamosCompletos(ctx context.Context, cabeceras []prestamoCabecera) ([]PrestamoRespuesta, error) {
	lista := make([]PrestamoRespuesta, len(cabeceras))
	if len(cabeceras) == 0 {
		return lista, nil
	}
	ids := make([]int64, len(cabeceras))
	for i, c := range cabeceras {
		ids[i] = c.ID
	}

	type lineaFila struct {
		ID                    int64        `db:"Id"`
		PrestamoID            int64        `db:"PrestamoId"`
		ProductoID            int64        `db:"ProductoId"`
		Codigo                *string      `db:"Codigo"`
		Producto              *string      `db:"Producto"`
		UnidadBase            *string      `db:"UnidadBase"`
		PresentacionID        *int64       `db:"PresentacionId"`
		Presentacion          *string      `db:"Presentacion"`
		PrecioPorPresentacion *bool        `db:"PrecioPorPresentacion"`
		CantidadPresentacion  net.Decimal  `db:"CantidadPresentacion"`
		Cantidad              net.Decimal  `db:"Cantidad"`
		CantidadDevuelta      net.Decimal  `db:"CantidadDevuelta"`
		CostoUnitario         *net.Decimal `db:"CostoUnitario"`
		CostoTotal            *net.Decimal `db:"CostoTotal"`
	}
	lineas, err := db.Select[lineaFila](ctx, `select d.Id, d.PrestamoId, d.ProductoId, p.Codigo, p.Nombre as Producto,
		u.Codigo as UnidadBase, d.PresentacionId, pr.Nombre as Presentacion, pr.PrecioPorPresentacion,
		d.CantidadPresentacion, d.Cantidad, d.CantidadDevuelta, m.CostoUnitario, m.CostoTotal
		from PrestamoDetalle d
		left join Productos p on p.Id = d.ProductoId
		left join UnidadesMedida u on u.Id = p.UnidadBaseId
		left join ProductoPresentaciones pr on pr.Id = d.PresentacionId
		left join MovimientosInventario m on m.Id = d.MovimientoId
		where d.PrestamoId in (?) order by d.Id`, db.In(ids))
	if err != nil {
		return nil, err
	}

	type devolucionFila struct {
		MovimientoID         int64       `db:"MovimientoId"`
		PrestamoDetalleID    int64       `db:"PrestamoDetalleId"`
		DocumentoID          int64       `db:"DocumentoId"`
		Numero               *string     `db:"Numero"`
		Fecha                *net.Fecha  `db:"Fecha"`
		Estado               *string     `db:"Estado"`
		AlmacenID            *int64      `db:"AlmacenId"`
		Almacen              *string     `db:"Almacen"`
		Usuario              *string     `db:"Usuario"`
		Presentacion         *string     `db:"Presentacion"`
		CantidadPresentacion net.Decimal `db:"CantidadPresentacion"`
		Cantidad             net.Decimal `db:"Cantidad"`
	}
	devoluciones, err := db.Select[devolucionFila](ctx, `select m.Id as MovimientoId, m.PrestamoDetalleId, m.DocumentoId,
		doc.Numero, doc.Fecha, doc.Estado, doc.AlmacenId, a.Nombre as Almacen, u.Nombre as Usuario,
		pr.Nombre as Presentacion, m.CantidadPresentacion, m.Cantidad
		from MovimientosInventario m
		join PrestamoDetalle d on d.Id = m.PrestamoDetalleId
		left join DocumentosInventario doc on doc.Id = m.DocumentoId
		left join Almacenes a on a.Id = doc.AlmacenId
		left join Usuarios u on u.Id = doc.UsuarioId
		left join ProductoPresentaciones pr on pr.Id = m.PresentacionId
		where d.PrestamoId in (?) order by m.Id`, db.In(ids))
	if err != nil {
		return nil, err
	}
	porLinea := map[int64][]devolucionFila{}
	for _, dv := range devoluciones {
		porLinea[dv.PrestamoDetalleID] = append(porLinea[dv.PrestamoDetalleID], dv)
	}

	indice := map[int64]int{}
	for i, c := range cabeceras {
		indice[c.ID] = i
		lista[i] = PrestamoRespuesta{ID: c.ID, Numero: c.Numero, Tipo: c.Tipo, Contraparte: c.Contraparte,
			AlmacenID: c.AlmacenID, Almacen: inventarioDeref(c.Almacen), Fecha: c.Fecha, Estado: c.Estado,
			Observacion: c.Observacion, Usuario: c.Usuario, Total: net.DeEntero(0),
			Detalle: []PrestamoDetalleRespuesta{}, Devoluciones: []PrestamoDevolucionRespuesta{}}
	}

	// Cada devolución es un documento propio: se juntan sus líneas, en el orden en que aparecen recorriendo
	// las líneas del préstamo, para que salga como un solo renglón.
	type grupo struct {
		resp  PrestamoDevolucionRespuesta
		orden int
	}
	grupos := make([]map[int64]*grupo, len(cabeceras))
	totales := make([]net.Decimal, len(cabeceras))
	for i := range totales {
		totales[i] = net.DeEntero(0)
	}
	for _, l := range lineas {
		i := indice[l.PrestamoID]
		costoUnitario, costoTotal := net.DeEntero(0), net.DeEntero(0)
		if l.CostoUnitario != nil {
			costoUnitario = *l.CostoUnitario
		}
		if l.CostoTotal != nil {
			costoTotal = *l.CostoTotal
		}
		totales[i] = totales[i].Mas(costoTotal)
		lista[i].Detalle = append(lista[i].Detalle, PrestamoDetalleRespuesta{ID: l.ID, ProductoID: l.ProductoID,
			Codigo: inventarioDeref(l.Codigo), Producto: inventarioDeref(l.Producto), UnidadBase: inventarioDeref(l.UnidadBase),
			PresentacionID: l.PresentacionID, Presentacion: l.Presentacion, CantidadPresentacion: l.CantidadPresentacion,
			PrecioPorPresentacion: inventarioDeref(l.PrecioPorPresentacion), Cantidad: l.Cantidad,
			CantidadDevuelta: l.CantidadDevuelta, CantidadPendiente: l.Cantidad.Menos(l.CantidadDevuelta),
			CostoUnitario: costoUnitario, CostoTotal: costoTotal})

		if grupos[i] == nil {
			grupos[i] = map[int64]*grupo{}
		}
		for _, dv := range porLinea[l.ID] {
			g := grupos[i][dv.DocumentoID]
			if g == nil {
				fecha := net.Fecha{}
				if dv.Fecha != nil {
					fecha = *dv.Fecha
				}
				g = &grupo{orden: len(grupos[i]), resp: PrestamoDevolucionRespuesta{ID: dv.DocumentoID,
					Numero: inventarioDeref(dv.Numero), Fecha: fecha, Estado: inventarioDeref(dv.Estado),
					AlmacenID: inventarioDeref(dv.AlmacenID), Almacen: inventarioDeref(dv.Almacen), Usuario: dv.Usuario,
					Detalle: []LineaDevolucionPrestamoResp{}}}
				grupos[i][dv.DocumentoID] = g
			}
			g.resp.Detalle = append(g.resp.Detalle, LineaDevolucionPrestamoResp{PrestamoDetalleID: l.ID,
				Producto: inventarioDeref(l.Producto), Presentacion: dv.Presentacion, UnidadBase: inventarioDeref(l.UnidadBase),
				CantidadPresentacion: dv.CantidadPresentacion, Cantidad: dv.Cantidad})
		}
	}
	for i := range lista {
		lista[i].Total = totales[i].Redondear(2)
		ordenados := make([]*grupo, 0, len(grupos[i]))
		for _, g := range grupos[i] {
			ordenados = append(ordenados, g)
		}
		sort.Slice(ordenados, func(a, b int) bool { return ordenados[a].orden < ordenados[b].orden })
		// La más reciente primero (OrderByDescending es estable: a igual fecha e Id, queda como venía).
		sort.SliceStable(ordenados, func(a, b int) bool {
			fa, fb := ordenados[a].resp.Fecha.Time, ordenados[b].resp.Fecha.Time
			if !fa.Equal(fb) {
				return fa.After(fb)
			}
			return ordenados[a].resp.ID > ordenados[b].resp.ID
		})
		for _, g := range ordenados {
			lista[i].Devoluciones = append(lista[i].Devoluciones, g.resp)
		}
	}
	return lista, nil
}

func ResumenDePrestamos(ctx context.Context) (ResumenPrestamos, error) {
	return db.SelectOne[ResumenPrestamos](ctx, `select count(*) as Total,
		coalesce(sum(Estado = 'PENDIENTE'), 0) as Pendientes, coalesce(sum(Estado = 'DEVUELTO'), 0) as Devueltos
		from Prestamos`)
}

func ListarPrestamos(ctx context.Context, c ConsultaTabla) (Pagina[PrestamoFila], error) {
	where, args := " where 1 = 1", []any{}
	if texto := c.TextoBuscado(); texto != "" {
		where, args = where+" and (p.Numero like ? or p.Contraparte like ?)", append(args, Like(texto), Like(texto))
	}
	if v := c.ValorDe("numero"); v != "" {
		where, args = where+" and p.Numero like ?", append(args, Like(v))
	}
	if v := c.ValorDe("contraparte"); v != "" {
		where, args = where+" and p.Contraparte like ?", append(args, Like(v))
	}
	if v := c.ValorDe("estado"); v != "" {
		where, args = where+" and p.Estado = ?", append(args, v)
	}
	if v := c.ValorDe("tipo"); v != "" {
		where, args = where+" and p.Tipo = ?", append(args, v)
	}
	if v := c.ValorDe("almacen"); v != "" {
		where, args = where+" and a.Id is not null and a.Nombre = ?", append(args, v)
	}
	desde, hasta := inventarioRangoFechas(c, "fecha")
	if desde != nil {
		where, args = where+" and p.Fecha >= ?", append(args, *desde)
	}
	if hasta != nil {
		where, args = where+" and p.Fecha <= ?", append(args, *hasta)
	}
	const desdeSQL = " from Prestamos p left join Almacenes a on a.Id = p.AlmacenId"

	total, err := db.SelectOne[int](ctx, "select count(*)"+desdeSQL+where, args...)
	if err != nil {
		return Pagina[PrestamoFila]{}, err
	}
	sentido := " desc"
	if !c.Descendente() {
		sentido = ""
	}
	columna := map[string]string{"numero": "p.Numero", "contraparte": "p.Contraparte", "estado": "p.Estado"}[c.Columna()]
	if columna == "" {
		columna = "p.Fecha"
	}
	type fila struct {
		ID              int64       `db:"Id"`
		Numero          string      `db:"Numero"`
		Tipo            string      `db:"Tipo"`
		Contraparte     string      `db:"Contraparte"`
		AlmacenID       int64       `db:"AlmacenId"`
		Almacen         *string     `db:"Almacen"`
		Fecha           net.Fecha   `db:"Fecha"`
		Estado          string      `db:"Estado"`
		Total           net.Decimal `db:"Total"`
		TieneDevolucion bool        `db:"TieneDevolucion"`
	}
	filas, err := db.Select[fila](ctx, `select p.Id, p.Numero, p.Tipo, p.Contraparte, p.AlmacenId, a.Nombre as Almacen,
		p.Fecha, p.Estado,
		coalesce((select sum(m.CostoTotal) from PrestamoDetalle d join MovimientosInventario m on m.Id = d.MovimientoId
			where d.PrestamoId = p.Id), 0) as Total,
		exists (select 1 from PrestamoDetalle d where d.PrestamoId = p.Id and d.CantidadDevuelta > 0) as TieneDevolucion`+
		desdeSQL+where+" order by "+columna+sentido+", p.Id"+sentido+" limit ? offset ?",
		append(args, c.PorPaginaSegura(), c.Desplazamiento())...)
	if err != nil {
		return Pagina[PrestamoFila]{}, err
	}
	items := make([]PrestamoFila, len(filas))
	for i, f := range filas {
		items[i] = PrestamoFila{ID: f.ID, Numero: f.Numero, Tipo: f.Tipo, Contraparte: f.Contraparte, AlmacenID: f.AlmacenID,
			Almacen: inventarioDeref(f.Almacen), Fecha: f.Fecha, Estado: f.Estado, Total: f.Total.Redondear(2),
			TieneDevolucion: f.TieneDevolucion}
	}
	return Pagina[PrestamoFila]{Items: items, Total: total, Pagina: c.PaginaSegura(), PorPagina: c.PorPaginaSegura()}, nil
}

// --------------------------------------------------------------------------------------------- Escritura

func CrearPrestamo(ctx context.Context, d PrestamoDatos) (PrestamoRespuesta, error) {
	if err := d.validar(); err != nil {
		return PrestamoRespuesta{}, err
	}
	almacen, err := InventarioAlmacen(ctx, d.AlmacenID)
	if err != nil {
		return PrestamoRespuesta{}, err
	}
	if !almacen.Activo {
		return PrestamoRespuesta{}, errores.Invalido("El almacén está desactivado")
	}
	esDado := d.Tipo == PrestamoDado
	motivoID := InvMotivoPrestamoRecibido
	if esDado {
		motivoID = InvMotivoPrestamoDado
	}
	motivo, err := InventarioMotivo(ctx, motivoID)
	if err != nil {
		return PrestamoRespuesta{}, err
	}
	fecha := net.Ahora()
	if d.Fecha != nil {
		fecha = *d.Fecha
	}
	usuario := trasladoUsuario(ctx)
	observacion := limpiar(d.Observacion)
	documento := models.DocumentoInventario{Tipo: InvPrestamo, AlmacenId: almacen.ID, MotivoId: motivo.ID, Fecha: fecha,
		Observacion: observacion, UsuarioId: usuario}
	prestamo := models.Prestamo{Tipo: d.Tipo, Contraparte: strings.TrimSpace(d.Contraparte), AlmacenId: almacen.ID,
		Fecha: fecha, Estado: PrestamoPendiente, Observacion: observacion, UsuarioId: usuario, FechaCreacion: net.Ahora()}

	err = db.Transaction(ctx, func(ctx context.Context) error {
		numero, err := InventarioSiguienteNumero(ctx, InvPrestamo)
		if err != nil {
			return err
		}
		documento.Numero, prestamo.Numero = numero, numero
		if err := InventarioCrearDocumento(ctx, &documento); err != nil {
			return err
		}
		if err := model.Create(ctx, &prestamo); err != nil {
			return err
		}
		for _, linea := range d.Detalle {
			if err := prestarLinea(ctx, documento, prestamo, motivo, esDado, linea); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return PrestamoRespuesta{}, err
	}

	creado, err := Prestamo(ctx, prestamo.ID)
	if err != nil {
		return creado, err
	}
	creado.Fecha = fecha
	tiemporeal.Avisar("prestamos", "creado", creado)
	tiemporeal.Avisar("stock", "cambio", inventarioAvisoAlmacen{almacen.ID})
	tiemporeal.Avisar("kardex", "cambio", inventarioAvisoAlmacen{almacen.ID})
	return creado, nil
}

func prestarLinea(ctx context.Context, documento models.DocumentoInventario, prestamo models.Prestamo,
	motivo models.MotivoMovimiento, esDado bool, linea LineaPrestamoDatos) error {
	producto, err := InventarioProductoConStock(ctx, linea.ProductoID)
	if err != nil {
		return err
	}
	if !producto.ControlaStock {
		return errores.Invalido("'%s' no controla stock.", producto.Nombre)
	}
	factor, presentacion, err := InventarioResolverFactor(ctx, linea.PresentacionID, producto.ProductoInventario)
	if err != nil {
		return err
	}
	var presentacionID *int64
	if presentacion != nil {
		presentacionID = &presentacion.ID
	}
	cantidad := linea.Cantidad.Por(factor)
	m := models.MovimientoInventario{DocumentoId: documento.ID, ProductoId: producto.ID, AlmacenId: documento.AlmacenId,
		MotivoId: motivo.ID, Tipo: motivo.Tipo, PresentacionId: presentacionID, CantidadPresentacion: linea.Cantidad,
		Cantidad: cantidad, CostoUnitario: net.DeEntero(0), CostoTotal: net.DeEntero(0), Fecha: documento.Fecha}

	if esDado {
		// Sale como cualquier salida: hereda el costo de las capas que consume.
		if err := InventarioCrearMovimiento(ctx, &m); err != nil {
			return err
		}
		if err := InventarioConsumir(ctx, &m, producto.ProductoInventario, documento.AlmacenId, cantidad); err != nil {
			return err
		}
	} else {
		// No es compra: se valoriza al costo de referencia o al indicado, solo para que el stock no quede en
		// cero soles mientras está prestado.
		var costoPresentacion net.Decimal
		switch {
		case linea.CostoPresentacion != nil:
			costoPresentacion = *linea.CostoPresentacion
		case producto.CostoReferencia != nil:
			costoPresentacion = producto.CostoReferencia.Por(factor)
		default:
			costoPresentacion = net.DeEntero(0).Por(factor)
		}
		costoTotal := costoPresentacion.Por(linea.Cantidad)
		if !cantidad.IsZero() {
			m.CostoUnitario = InventarioDividir(costoTotal, cantidad).Redondear(4)
		}
		m.CostoTotal = costoTotal.Redondear(4)
		if err := InventarioCrearMovimiento(ctx, &m); err != nil {
			return err
		}
		if _, err := InventarioEntrada(ctx, &m, EntradaCapa{Origen: InvOrigenPrestamo}); err != nil {
			return err
		}
	}

	detalle := models.PrestamoDetalle{PrestamoId: prestamo.ID, ProductoId: producto.ID, PresentacionId: presentacionID,
		CantidadPresentacion: linea.Cantidad, Cantidad: cantidad, CantidadDevuelta: net.DeEntero(0), MovimientoId: m.ID}
	return model.Create(ctx, &detalle)
}

type prestamoLinea struct {
	models.PrestamoDetalle
	producto ProductoInventario
}

func DevolverPrestamo(ctx context.Context, prestamoID int64, d DevolucionPrestamoDatos) (PrestamoRespuesta, error) {
	if err := d.validar(); err != nil {
		return PrestamoRespuesta{}, err
	}
	prestamo, lineas, err := prestamoParaEscribir(ctx, prestamoID)
	if err != nil {
		return PrestamoRespuesta{}, err
	}
	almacen, err := InventarioAlmacen(ctx, d.AlmacenID)
	if err != nil {
		return PrestamoRespuesta{}, err
	}
	if !almacen.Activo {
		return PrestamoRespuesta{}, errores.Invalido("El almacén elegido está desactivado.")
	}
	if prestamo.Estado == PrestamoDevuelto {
		return PrestamoRespuesta{}, errores.Invalido("Este préstamo ya se devolvió por completo.")
	}
	esDado := prestamo.Tipo == PrestamoDado
	motivoID := InvMotivoDevolucionPrestamoRecibido
	if esDado {
		motivoID = InvMotivoDevolucionPrestamoDado
	}
	motivo, err := InventarioMotivo(ctx, motivoID)
	if err != nil {
		return PrestamoRespuesta{}, err
	}
	observacion := "Devolución de " + prestamo.Numero
	fecha := net.Ahora()
	documento := models.DocumentoInventario{Tipo: InvDevolucionPrestamo, AlmacenId: almacen.ID, MotivoId: motivo.ID,
		Fecha: fecha, Observacion: &observacion, UsuarioId: trasladoUsuario(ctx)}

	err = db.Transaction(ctx, func(ctx context.Context) error {
		if err := InventarioCrearDocumento(ctx, &documento); err != nil {
			return err
		}
		for _, linea := range d.Detalle {
			var detalle *prestamoLinea
			for i := range lineas {
				if lineas[i].ID == linea.PrestamoDetalleID {
					detalle = &lineas[i]
					break
				}
			}
			if detalle == nil {
				return errores.Invalido("La línea %d no pertenece a este préstamo.", linea.PrestamoDetalleID)
			}
			if err := devolverLinea(ctx, documento, prestamo, almacen.ID, motivo, esDado, detalle, linea.Cantidad); err != nil {
				return err
			}
		}
		estado := PrestamoPendiente
		todo := true
		for _, l := range lineas {
			if l.CantidadDevuelta.Cmp(l.Cantidad.Decimal) < 0 {
				todo = false
			}
		}
		if todo {
			estado = PrestamoDevuelto
		}
		prestamo.Estado = estado
		return model.Save(ctx, &prestamo)
	})
	if err != nil {
		return PrestamoRespuesta{}, err
	}

	respuesta, err := Prestamo(ctx, prestamo.ID)
	if err != nil {
		return respuesta, err
	}
	for i := range respuesta.Devoluciones {
		if respuesta.Devoluciones[i].ID == documento.ID {
			respuesta.Devoluciones[i].Fecha = fecha
		}
	}
	tiemporeal.Avisar("prestamos", "devolucion", respuesta)
	aviso := struct {
		PrestamoID int64 `json:"prestamoId"`
	}{prestamo.ID}
	tiemporeal.Avisar("stock", "cambio", aviso)
	tiemporeal.Avisar("kardex", "cambio", aviso)
	return respuesta, nil
}

func devolverLinea(ctx context.Context, documento models.DocumentoInventario, prestamo models.Prestamo, almacenID int64,
	motivo models.MotivoMovimiento, esDado bool, detalle *prestamoLinea, cantidad net.Decimal) error {
	unidad := inventarioDeref(detalle.producto.UnidadBase)
	pendiente := detalle.Cantidad.Menos(detalle.CantidadDevuelta)
	if cantidad.Cmp(pendiente.Decimal) > 0 {
		return errores.Invalido("'%s': quedan %s %s por devolver, no se puede devolver más que eso.",
			detalle.producto.Nombre, trasladoTexto(pendiente), unidad)
	}

	detalleID := detalle.ID
	// La devolución se registra en unidad base; la presentación queda solo como referencia.
	m := models.MovimientoInventario{DocumentoId: documento.ID, ProductoId: detalle.ProductoId, AlmacenId: almacenID,
		MotivoId: motivo.ID, Tipo: motivo.Tipo, PresentacionId: detalle.PresentacionId, CantidadPresentacion: cantidad,
		Cantidad: cantidad, CostoUnitario: net.DeEntero(0), CostoTotal: net.DeEntero(0), Fecha: documento.Fecha,
		PrestamoDetalleId: &detalleID}
	if err := InventarioCrearMovimiento(ctx, &m); err != nil {
		return err
	}

	switch {
	case esDado:
		// Entra como una capa nueva en el almacén elegido, al costo con que salió en su momento. Anularla luego
		// es el camino de cualquier entrada: se retira la capa que creó.
		consumos, err := InventarioConsumos(ctx, detalle.MovimientoId)
		if err != nil {
			return err
		}
		restante, costoTotal := cantidad, net.DeEntero(0)
		for _, c := range consumos {
			if restante.Signo() <= 0 {
				break
			}
			tomado := inventarioMin(c.Cantidad, restante)
			restante = restante.Menos(tomado)
			costoTotal = costoTotal.Mas(tomado.Por(c.CostoUnitario))
		}
		prestamoCostos(&m, costoTotal, cantidad)
		if err := model.Save(ctx, &m); err != nil {
			return err
		}
		if _, err := InventarioEntrada(ctx, &m, EntradaCapa{Origen: InvOrigenDevolucion}); err != nil {
			return err
		}
	case almacenID == prestamo.AlmacenId:
		// Mismo almacén: sale de la capa que este préstamo creó al entrar, no del stock en general.
		capas, err := trasladoCapasDeMovimiento(ctx, detalle.MovimientoId)
		if err != nil {
			return err
		}
		disponible := inventarioSumaDisponible(capas)
		if disponible.Cmp(cantidad.Decimal) < 0 {
			return errores.Invalido("'%s': ya se usó o se vendió parte de este préstamo, solo quedan %s %s para devolver.",
				detalle.producto.Nombre, trasladoTexto(disponible), unidad)
		}
		restante, costoTotal := cantidad, net.DeEntero(0)
		for i := range capas {
			if restante.Signo() <= 0 {
				break
			}
			capa := &capas[i]
			tomado := inventarioMin(capa.CantidadDisponible, restante)
			capa.CantidadDisponible = capa.CantidadDisponible.Menos(tomado)
			restante = restante.Menos(tomado)
			costoTotal = costoTotal.Mas(tomado.Por(capa.CostoUnitario))
			if err := model.Save(ctx, capa); err != nil {
				return err
			}
			consumo := models.ConsumoCapa{MovimientoId: m.ID, CapaId: capa.ID, Cantidad: tomado, CostoUnitario: capa.CostoUnitario}
			if err := model.Create(ctx, &consumo); err != nil {
				return err
			}
		}
		prestamoCostos(&m, costoTotal, cantidad)
		if err := model.Save(ctx, &m); err != nil {
			return err
		}
	default:
		// Otro almacén: sale del stock general de ese almacén, como cualquier salida.
		if err := InventarioConsumir(ctx, &m, detalle.producto, almacenID, cantidad); err != nil {
			return err
		}
	}

	detalle.CantidadDevuelta = detalle.CantidadDevuelta.Mas(cantidad)
	return model.Save(ctx, &detalle.PrestamoDetalle)
}

func prestamoCostos(m *models.MovimientoInventario, costoTotal, cantidad net.Decimal) {
	m.CostoTotal = costoTotal.Redondear(4)
	m.CostoUnitario = net.DeEntero(0)
	if !cantidad.IsZero() {
		m.CostoUnitario = InventarioDividir(costoTotal, cantidad).Redondear(4)
	}
}

// AnularPrestamo revierte el stock que movió al registrarse. No se puede si ya tiene alguna devolución.
func AnularPrestamo(ctx context.Context, prestamoID int64) (PrestamoRespuesta, error) {
	prestamo, lineas, err := prestamoParaEscribir(ctx, prestamoID)
	if err != nil {
		return PrestamoRespuesta{}, err
	}
	if prestamo.Estado == PrestamoAnulado {
		return PrestamoRespuesta{}, errores.Invalido("Este préstamo ya está anulado.")
	}
	for _, l := range lineas {
		if l.CantidadDevuelta.Signo() > 0 {
			return PrestamoRespuesta{}, errores.Invalido("No se puede anular: ya hay una devolución registrada sobre este préstamo. " +
				"Anula primero esa devolución.")
		}
	}
	if len(lineas) == 0 {
		return PrestamoRespuesta{}, errores.Invalido("El préstamo no tiene líneas.")
	}
	documentoID, err := db.SelectOne[int64](ctx, "select DocumentoId from MovimientosInventario where Id = ?", lineas[0].MovimientoId)
	if err != nil {
		return PrestamoRespuesta{}, err
	}
	if _, err := InventarioAnularDocumento(ctx, documentoID, trasladoUsuario(ctx)); err != nil {
		return PrestamoRespuesta{}, err
	}

	// Se vuelve a leer: la anulación del documento ya pudo tocarlo.
	prestamo, _, err = prestamoParaEscribir(ctx, prestamoID)
	if err != nil {
		return PrestamoRespuesta{}, err
	}
	prestamo.Estado = PrestamoAnulado
	if err := model.Save(ctx, &prestamo); err != nil {
		return PrestamoRespuesta{}, err
	}
	respuesta, err := Prestamo(ctx, prestamo.ID)
	if err != nil {
		return respuesta, err
	}
	tiemporeal.Avisar("prestamos", "anulado", respuesta)
	return respuesta, nil
}

// AnularDevolucionPrestamo anula una devolución registrada por error: el id es el del documento de la
// devolución. Revierte el stock y la línea vuelve a quedar pendiente por esa cantidad.
func AnularDevolucionPrestamo(ctx context.Context, documentoID int64) (DocumentoInventarioRespuesta, error) {
	return InventarioAnularDocumento(ctx, documentoID, trasladoUsuario(ctx))
}

func prestamoParaEscribir(ctx context.Context, id int64) (models.Prestamo, []prestamoLinea, error) {
	prestamos, err := db.Select[models.Prestamo](ctx, "select * from Prestamos where Id = ?", id)
	if err != nil {
		return models.Prestamo{}, nil, err
	}
	if len(prestamos) == 0 {
		return models.Prestamo{}, nil, errores.NoEncontrado("No existe el préstamo %d", id)
	}
	detalles, err := db.Select[models.PrestamoDetalle](ctx, "select * from PrestamoDetalle where PrestamoId = ? order by Id", id)
	if err != nil {
		return models.Prestamo{}, nil, err
	}
	lineas := make([]prestamoLinea, len(detalles))
	for i, d := range detalles {
		lineas[i].PrestamoDetalle = d
		p, err := db.Select[ProductoInventario](ctx, `select p.Id, p.Codigo, p.Nombre, u.Codigo as UnidadBase
			from Productos p left join UnidadesMedida u on u.Id = p.UnidadBaseId where p.Id = ?`, d.ProductoId)
		if err != nil {
			return models.Prestamo{}, nil, err
		}
		if len(p) > 0 {
			lineas[i].producto = p[0]
		}
	}
	return prestamos[0], lineas, nil
}
