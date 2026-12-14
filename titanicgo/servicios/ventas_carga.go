package servicios

import (
	"context"
	"strings"

	"go.laravel.com/db"

	"app/models"
	"app/support/errores"
	"app/support/net"
)

// La lectura de pedidos y notas con todo lo que muestran (los Include de VentasRepository) y su armado en la
// respuesta (MapPedido / MapNotaVenta). Las colecciones van en una consulta cada una, como el AsSplitQuery.

// ------------------------------------------------------------------ Líneas

type ventaLineaFila struct {
	ID                    int64       `db:"Id"`
	DocID                 int64       `db:"DocId"`
	ProductoID            int64       `db:"ProductoId"`
	PresentacionID        *int64      `db:"PresentacionId"`
	CantidadPresentacion  net.Decimal `db:"CantidadPresentacion"`
	Cantidad              net.Decimal `db:"Cantidad"`
	PrecioUnitario        net.Decimal `db:"PrecioUnitario"`
	Anulado               bool        `db:"Anulado"`
	PrecioPresentacion    net.Decimal `db:"PrecioPresentacion"`
	AfectoIgv             bool        `db:"AfectoIgv"`
	Codigo                string      `db:"Codigo"`
	Producto              string      `db:"Producto"`
	UnidadBase            string      `db:"UnidadBase"`
	Presentacion          *string     `db:"Presentacion"`
	PrecioPorPresentacion bool        `db:"PrecioPorPresentacion"`
}

func ventaLineas(ctx context.Context, tabla, columna string, ids []int64) (map[int64][]ventaLineaFila, error) {
	resultado := map[int64][]ventaLineaFila{}
	if len(ids) == 0 {
		return resultado, nil
	}
	filas, err := db.Select[ventaLineaFila](ctx, `select d.Id, d.`+columna+` as DocId, d.ProductoId, d.PresentacionId,
		d.CantidadPresentacion, d.Cantidad, d.PrecioUnitario, d.Anulado, d.PrecioPresentacion, d.AfectoIgv,
		coalesce(pr.Codigo, '') as Codigo, coalesce(pr.Nombre, '') as Producto, coalesce(u.Codigo, '') as UnidadBase,
		ps.Nombre as Presentacion, coalesce(ps.PrecioPorPresentacion, 0) as PrecioPorPresentacion
		from `+tabla+` d
		left join Productos pr on pr.Id = d.ProductoId
		left join UnidadesMedida u on u.Id = pr.UnidadBaseId
		left join ProductoPresentaciones ps on ps.Id = d.PresentacionId
		where d.`+columna+` in (?) order by d.`+columna+`, d.Id`, db.In(ids))
	if err != nil {
		return nil, err
	}
	for _, f := range filas {
		resultado[f.DocID] = append(resultado[f.DocID], f)
	}
	return resultado, nil
}

func (f ventaLineaFila) respuesta() LineaVentaRespuesta {
	return LineaVentaRespuesta{ID: f.ID, ProductoID: f.ProductoID, Codigo: f.Codigo, Producto: f.Producto,
		UnidadBase: f.UnidadBase, PresentacionID: f.PresentacionID, Presentacion: f.Presentacion,
		CantidadPresentacion: f.CantidadPresentacion, PrecioPorPresentacion: f.PrecioPorPresentacion,
		Cantidad: f.Cantidad, PrecioUnitario: f.PrecioUnitario, PrecioPresentacion: f.PrecioPresentacion,
		Subtotal: f.CantidadPresentacion.Por(f.PrecioPresentacion).Redondear(2), AfectoIgv: f.AfectoIgv,
		Anulado: f.Anulado}
}

// ventaTelefono es TelefonoDe: el del usuario o, si no tiene, el de su ficha de empleado.
func ventaTelefono(usuario, empleado *string) *string {
	for _, t := range []*string{usuario, empleado} {
		if t != nil && strings.TrimSpace(*t) != "" {
			limpio := strings.TrimSpace(*t)
			return &limpio
		}
	}
	return nil
}

// ------------------------------------------------------------------ Pedidos

type ventaPedidoCab struct {
	ID               int64     `db:"Id"`
	Numero           string    `db:"Numero"`
	ClienteID        int64     `db:"ClienteId"`
	ListaPrecioID    *int64    `db:"ListaPrecioId"`
	Fecha            net.Fecha `db:"Fecha"`
	Estado           string    `db:"Estado"`
	Observacion      *string   `db:"Observacion"`
	ReservaStock     bool      `db:"ReservaStock"`
	AlmacenID        *int64    `db:"AlmacenId"`
	CondicionPago    string    `db:"CondicionPago"`
	CotizacionID     *int64    `db:"CotizacionId"`
	Cliente          string    `db:"Cliente"`
	Ruta             *string   `db:"Ruta"`
	DiaVisita        *string   `db:"DiaVisita"`
	ListaPrecio      *string   `db:"ListaPrecio"`
	Usuario          *string   `db:"Usuario"`
	UsuarioTelefono  *string   `db:"UsuarioTelefono"`
	EmpleadoTelefono *string   `db:"EmpleadoTelefono"`
	CotizacionNumero *string   `db:"CotizacionNumero"`
	Almacen          *string   `db:"Almacen"`
}

const ventaSqlPedidos = `select p.Id, p.Numero, p.ClienteId, p.ListaPrecioId, p.Fecha, p.Estado, p.Observacion,
	p.ReservaStock, p.AlmacenId, p.CondicionPago, p.CotizacionId, coalesce(cl.Nombre, '') as Cliente,
	r.Nombre as Ruta, cl.DiaVisita, lp.Nombre as ListaPrecio, u.Nombre as Usuario, u.Telefono as UsuarioTelefono,
	e.Telefono as EmpleadoTelefono, co.Numero as CotizacionNumero, a.Nombre as Almacen
	from Pedidos p
	left join Clientes cl on cl.Id = p.ClienteId
	left join Rutas r on r.Id = cl.RutaId
	left join ListasPrecio lp on lp.Id = p.ListaPrecioId
	left join Usuarios u on u.Id = p.UsuarioId
	left join Empleados e on e.Id = u.EmpleadoId
	left join Cotizaciones co on co.Id = p.CotizacionId
	left join Almacenes a on a.Id = p.AlmacenId
	where `

type ventaVigente struct {
	ID       int64  `db:"Id"`
	Numero   string `db:"Numero"`
	PedidoID int64  `db:"PedidoId"`
}

// ventaVigentesDe es la venta viva de cada pedido: la que nació de él y no está anulada.
func ventaVigentesDe(ctx context.Context, pedidoIDs []int64) (map[int64]ventaVigente, error) {
	resultado := map[int64]ventaVigente{}
	if len(pedidoIDs) == 0 {
		return resultado, nil
	}
	filas, err := db.Select[ventaVigente](ctx, `select Id, Numero, PedidoId from NotasVenta
		where PedidoId in (?) and Estado <> ? order by Id`, db.In(pedidoIDs), models.NotaVentaAnulada)
	if err != nil {
		return nil, err
	}
	for _, f := range filas {
		if _, ya := resultado[f.PedidoID]; !ya {
			resultado[f.PedidoID] = f
		}
	}
	return resultado, nil
}

type ventaMarca struct {
	PedidoID    int64   `db:"PedidoId"`
	Motivo      string  `db:"Motivo"`
	Observacion *string `db:"Observacion"`
}

// ventaNoEntregados es GetNoEntregadosAsync: por qué se marcó cada pedido como no entregado.
func ventaNoEntregados(ctx context.Context, pedidoIDs []int64) (map[int64]ventaMarca, error) {
	resultado := map[int64]ventaMarca{}
	if len(pedidoIDs) == 0 {
		return resultado, nil
	}
	filas, err := db.Select[ventaMarca](ctx, `select n.PedidoId, coalesce(m.Nombre, '') as Motivo, n.Observacion
		from NovedadesEntrega n left join MotivosNovedad m on m.Id = n.MotivoId
		where n.PedidoId in (?) and n.Tipo = ? and n.Estado <> ? order by n.Id desc`,
		db.In(pedidoIDs), NovedadTipoPedido, NovedadAnulada)
	if err != nil {
		return nil, err
	}
	for _, f := range filas {
		if _, ya := resultado[f.PedidoID]; !ya {
			resultado[f.PedidoID] = f
		}
	}
	return resultado, nil
}

// ventaPedidos arma los pedidos que cumplen la condición. conMarcas agrega el "no entregado" (ConNoEntregados).
func ventaPedidos(ctx context.Context, donde string, args []any, conMarcas bool) ([]PedidoRespuesta, error) {
	cabeceras, err := db.Select[ventaPedidoCab](ctx, ventaSqlPedidos+donde, args...)
	if err != nil {
		return nil, err
	}
	ids := make([]int64, len(cabeceras))
	for i, c := range cabeceras {
		ids[i] = c.ID
	}
	lineas, err := ventaLineas(ctx, "PedidoDetalle", "PedidoId", ids)
	if err != nil {
		return nil, err
	}
	vigentes, err := ventaVigentesDe(ctx, ids)
	if err != nil {
		return nil, err
	}
	marcas := map[int64]ventaMarca{}
	if conMarcas {
		if marcas, err = ventaNoEntregados(ctx, ids); err != nil {
			return nil, err
		}
	}

	lista := make([]PedidoRespuesta, 0, len(cabeceras))
	for _, c := range cabeceras {
		p := PedidoRespuesta{ID: c.ID, Numero: c.Numero, ClienteID: c.ClienteID, Cliente: c.Cliente, Ruta: c.Ruta,
			DiaVisita: c.DiaVisita, ListaPrecioID: c.ListaPrecioID, ListaPrecio: c.ListaPrecio, Fecha: c.Fecha,
			Estado: c.Estado, CondicionPago: c.CondicionPago, Observacion: c.Observacion, Usuario: c.Usuario,
			CotizacionID: c.CotizacionID, CotizacionNumero: c.CotizacionNumero,
			UsuarioTelefono: ventaTelefono(c.UsuarioTelefono, c.EmpleadoTelefono), ReservaStock: c.ReservaStock,
			AlmacenID: c.AlmacenID, Almacen: c.Almacen, Detalle: []LineaVentaRespuesta{}}
		if v, ok := vigentes[c.ID]; ok {
			id, numero := v.ID, v.Numero
			p.NotaVentaID, p.NotaVentaNumero = &id, &numero
		}
		if m, ok := marcas[c.ID]; ok && p.NotaVentaID == nil {
			motivo := m.Motivo
			p.NoEntregadoMotivo, p.NoEntregadoObservacion = &motivo, m.Observacion
		}
		total := ventaCero()
		for _, l := range lineas[c.ID] {
			if !l.Anulado {
				total = total.Mas(l.CantidadPresentacion.Por(l.PrecioPresentacion))
			}
			p.Detalle = append(p.Detalle, l.respuesta())
		}
		p.Total = total.Redondear(2)
		lista = append(lista, p)
	}
	return lista, nil
}

// ventaPedidoRespuesta es un pedido acotado al alcance de quien pide: fuera de él, "no existe".
func ventaPedidoRespuesta(ctx context.Context, id int64, conMarcas bool) (PedidoRespuesta, error) {
	alcance, err := ventaAlcanceDe(ctx, "fact.pedidos")
	if err != nil {
		return PedidoRespuesta{}, err
	}
	filtro, args := alcance.filtro("p", "cl")
	lista, err := ventaPedidos(ctx, "p.Id = ? and "+filtro, append([]any{id}, args...), conMarcas)
	if err != nil {
		return PedidoRespuesta{}, err
	}
	if len(lista) == 0 {
		return PedidoRespuesta{}, errores.NoEncontrado("No existe el pedido %d", id)
	}
	return lista[0], nil
}

// VentaPedido es el pedido con su detalle, para escribir. Pasa por el alcance de fact.pedidos.
type VentaPedido struct {
	Pedido  models.Pedido
	Detalle []models.PedidoDetalle
	// Vigente es la venta viva que nació de este pedido, si la hay.
	Vigente *ventaVigente
}

func ventaCargarPedido(ctx context.Context, id int64) (VentaPedido, error) {
	alcance, err := ventaAlcanceDe(ctx, "fact.pedidos")
	if err != nil {
		return VentaPedido{}, err
	}
	filtro, args := alcance.filtro("p", "cl")
	pedidos, err := db.Select[models.Pedido](ctx, "select p.* from Pedidos p left join Clientes cl on cl.Id = p.ClienteId where p.Id = ? and "+filtro,
		append([]any{id}, args...)...)
	if err != nil {
		return VentaPedido{}, err
	}
	if len(pedidos) == 0 {
		return VentaPedido{}, errores.NoEncontrado("No existe el pedido %d", id)
	}
	detalle, err := db.Select[models.PedidoDetalle](ctx, "select * from PedidoDetalle where PedidoId = ? order by Id", id)
	if err != nil {
		return VentaPedido{}, err
	}
	vigentes, err := ventaVigentesDe(ctx, []int64{id})
	if err != nil {
		return VentaPedido{}, err
	}
	v := VentaPedido{Pedido: pedidos[0], Detalle: detalle}
	if vig, ok := vigentes[id]; ok {
		v.Vigente = &vig
	}
	return v, nil
}

// ------------------------------------------------------------------ Notas de venta

type ventaNotaCab struct {
	ID               int64     `db:"Id"`
	Numero           string    `db:"Numero"`
	ClienteID        int64     `db:"ClienteId"`
	PedidoID         *int64    `db:"PedidoId"`
	AlmacenID        int64     `db:"AlmacenId"`
	Fecha            net.Fecha `db:"Fecha"`
	Estado           string    `db:"Estado"`
	FormaPago        string    `db:"FormaPago"`
	Observacion      *string   `db:"Observacion"`
	Cliente          string    `db:"Cliente"`
	Ruta             *string   `db:"Ruta"`
	Mercado          *string   `db:"Mercado"`
	PedidoNumero     *string   `db:"PedidoNumero"`
	Almacen          string    `db:"Almacen"`
	Usuario          *string   `db:"Usuario"`
	UsuarioTelefono  *string   `db:"UsuarioTelefono"`
	EmpleadoTelefono *string   `db:"EmpleadoTelefono"`
}

const ventaSqlNotas = `select n.Id, n.Numero, n.ClienteId, n.PedidoId, n.AlmacenId, n.Fecha, n.Estado, n.FormaPago,
	n.Observacion, coalesce(cl.Nombre, '') as Cliente, r.Nombre as Ruta, m.Nombre as Mercado,
	pe.Numero as PedidoNumero, coalesce(a.Nombre, '') as Almacen, u.Nombre as Usuario,
	u.Telefono as UsuarioTelefono, e.Telefono as EmpleadoTelefono
	from NotasVenta n
	left join Clientes cl on cl.Id = n.ClienteId
	left join Rutas r on r.Id = cl.RutaId
	left join Mercados m on m.Id = cl.MercadoId
	left join Pedidos pe on pe.Id = n.PedidoId
	left join Almacenes a on a.Id = n.AlmacenId
	left join Usuarios u on u.Id = n.UsuarioId
	left join Empleados e on e.Id = u.EmpleadoId
	where `

type ventaPagoFila struct {
	ID                 int64       `db:"Id"`
	NotaVentaID        int64       `db:"NotaVentaId"`
	MetodoPagoID       int64       `db:"MetodoPagoId"`
	MetodoPago         string      `db:"MetodoPago"`
	Monto              net.Decimal `db:"Monto"`
	Fecha              net.Fecha   `db:"Fecha"`
	Usuario            *string     `db:"Usuario"`
	Anulado            bool        `db:"Anulado"`
	NumeroOperacion    *string     `db:"NumeroOperacion"`
	EstadoVerificacion *string     `db:"EstadoVerificacion"`
}

type ventaRecojoFila struct {
	ID                   int64       `db:"Id"`
	NotaVentaID          int64       `db:"NotaVentaId"`
	Fecha                net.Fecha   `db:"Fecha"`
	ProductoID           int64       `db:"ProductoId"`
	Producto             string      `db:"Producto"`
	ProductoAfectoIgv    bool        `db:"ProductoAfectoIgv"`
	Presentacion         *string     `db:"Presentacion"`
	UnidadBase           string      `db:"UnidadBase"`
	CantidadPresentacion net.Decimal `db:"CantidadPresentacion"`
	AlmacenID            *int64      `db:"AlmacenId"`
	Almacen              *string     `db:"Almacen"`
	Motivo               string      `db:"Motivo"`
	Observacion          *string     `db:"Observacion"`
	Usuario              *string     `db:"Usuario"`
	Importe              net.Decimal `db:"Importe"`
	Estado               string      `db:"Estado"`
	VerificadoPor        *string     `db:"VerificadoPor"`
	VerificadoEn         *net.Fecha  `db:"VerificadoEn"`
}

type ventaDevolucionFila struct {
	ID            int64     `db:"Id"`
	NotaVentaID   int64     `db:"NotaVentaId"`
	Numero        string    `db:"Numero"`
	Fecha         net.Fecha `db:"Fecha"`
	Estado        string    `db:"Estado"`
	Motivo        *string   `db:"Motivo"`
	MotivoRechazo *string   `db:"MotivoRechazo"`
	Usuario       *string   `db:"Usuario"`
	AprobadoPor   *string   `db:"AprobadoPor"`
}

type ventaDevueltaFila struct {
	DevolucionID         int64       `db:"DevolucionId"`
	NotaVentaDetalleID   int64       `db:"NotaVentaDetalleId"`
	Producto             string      `db:"Producto"`
	CantidadPresentacion net.Decimal `db:"CantidadPresentacion"`
	Cantidad             net.Decimal `db:"Cantidad"`
	PrecioUnitario       net.Decimal `db:"PrecioUnitario"`
	Unidad               string      `db:"Unidad"`
}

type ventaComprobanteFila struct {
	ID          int64  `db:"Id"`
	NotaVentaID int64  `db:"NotaVentaId"`
	Tipo        string `db:"Tipo"`
	Serie       string `db:"Serie"`
	Numero      string `db:"Numero"`
	Estado      string `db:"Estado"`
}

// ventaNotas arma las notas que cumplen la condición; conComprobantes agrega su factura o boleta y el conteo
// de notas (AgregarComprobantesAsync): unas pantallas lo piden y otras no, igual que en .NET.
func ventaNotas(ctx context.Context, donde string, args []any, conComprobantes bool) ([]NotaVentaRespuesta, error) {
	cabeceras, err := db.Select[ventaNotaCab](ctx, ventaSqlNotas+donde, args...)
	if err != nil {
		return nil, err
	}
	if len(cabeceras) == 0 {
		return []NotaVentaRespuesta{}, nil
	}
	ids := make([]int64, len(cabeceras))
	for i, c := range cabeceras {
		ids[i] = c.ID
	}
	lineas, err := ventaLineas(ctx, "NotaVentaDetalle", "NotaVentaId", ids)
	if err != nil {
		return nil, err
	}
	pagos, err := db.Select[ventaPagoFila](ctx, `select p.Id, p.NotaVentaId, p.MetodoPagoId,
		coalesce(mp.Nombre, '') as MetodoPago, p.Monto, p.Fecha, u.Nombre as Usuario, p.Anulado, p.NumeroOperacion,
		p.EstadoVerificacion from PagoVenta p left join MetodosPago mp on mp.Id = p.MetodoPagoId
		left join Usuarios u on u.Id = p.UsuarioId where p.NotaVentaId in (?) order by p.NotaVentaId, p.Id`, db.In(ids))
	if err != nil {
		return nil, err
	}
	recojos, err := db.Select[ventaRecojoFila](ctx, `select r.Id, r.NotaVentaId, r.Fecha, r.ProductoId,
		coalesce(pr.Nombre, '') as Producto, coalesce(pr.AfectoIgv, 0) as ProductoAfectoIgv, ps.Nombre as Presentacion,
		coalesce(um.Codigo, '') as UnidadBase, r.CantidadPresentacion, r.AlmacenId, a.Nombre as Almacen,
		coalesce(mo.Nombre, '') as Motivo, r.Observacion, u.Nombre as Usuario, r.Importe, r.Estado,
		v.Nombre as VerificadoPor, r.VerificadoEn
		from RecojosVenta r left join Productos pr on pr.Id = r.ProductoId
		left join UnidadesMedida um on um.Id = pr.UnidadBaseId
		left join ProductoPresentaciones ps on ps.Id = r.PresentacionId
		left join Almacenes a on a.Id = r.AlmacenId left join MotivosNovedad mo on mo.Id = r.MotivoId
		left join Usuarios u on u.Id = r.UsuarioId left join Usuarios v on v.Id = r.VerificadoPorId
		where r.NotaVentaId in (?) order by r.NotaVentaId, r.Id desc`, db.In(ids))
	if err != nil {
		return nil, err
	}
	devoluciones, err := db.Select[ventaDevolucionFila](ctx, `select d.Id, d.NotaVentaId, d.Numero, d.Fecha, d.Estado,
		d.Motivo, d.MotivoRechazo, u.Nombre as Usuario, ap.Nombre as AprobadoPor
		from Devoluciones d left join Usuarios u on u.Id = d.UsuarioId left join Usuarios ap on ap.Id = d.AprobadoPorId
		where d.NotaVentaId in (?) order by d.NotaVentaId, d.Id desc`, db.In(ids))
	if err != nil {
		return nil, err
	}
	devueltas := map[int64][]ventaDevueltaFila{}
	if len(devoluciones) > 0 {
		devIDs := make([]int64, len(devoluciones))
		for i, d := range devoluciones {
			devIDs[i] = d.ID
		}
		filas, err := db.Select[ventaDevueltaFila](ctx, `select l.DevolucionId, l.NotaVentaDetalleId,
			coalesce(pr.Nombre, '') as Producto, l.CantidadPresentacion, l.Cantidad, l.PrecioUnitario,
			coalesce(ps.Nombre, um.Codigo, '') as Unidad
			from DevolucionDetalles l left join NotaVentaDetalle vd on vd.Id = l.NotaVentaDetalleId
			left join Productos pr on pr.Id = vd.ProductoId left join UnidadesMedida um on um.Id = pr.UnidadBaseId
			left join ProductoPresentaciones ps on ps.Id = vd.PresentacionId
			where l.DevolucionId in (?) order by l.DevolucionId, l.Id`, db.In(devIDs))
		if err != nil {
			return nil, err
		}
		for _, f := range filas {
			devueltas[f.DevolucionID] = append(devueltas[f.DevolucionID], f)
		}
	}
	var comprobantes map[int64][]ventaComprobanteFila
	if conComprobantes {
		filas, err := db.Select[ventaComprobanteFila](ctx, `select Id, NotaVentaId, Tipo, Serie, Numero, Estado
			from ComprobantesElectronicos where NotaVentaId in (?)`, db.In(ids))
		if err != nil {
			return nil, err
		}
		comprobantes = map[int64][]ventaComprobanteFila{}
		for _, f := range filas {
			comprobantes[f.NotaVentaID] = append(comprobantes[f.NotaVentaID], f)
		}
	}

	pagosDe := map[int64][]ventaPagoFila{}
	for _, p := range pagos {
		pagosDe[p.NotaVentaID] = append(pagosDe[p.NotaVentaID], p)
	}
	recojosDe := map[int64][]ventaRecojoFila{}
	for _, r := range recojos {
		recojosDe[r.NotaVentaID] = append(recojosDe[r.NotaVentaID], r)
	}
	devolucionesDe := map[int64][]ventaDevolucionFila{}
	for _, d := range devoluciones {
		devolucionesDe[d.NotaVentaID] = append(devolucionesDe[d.NotaVentaID], d)
	}

	lista := make([]NotaVentaRespuesta, 0, len(cabeceras))
	for _, c := range cabeceras {
		n := ventaArmarNota(c, lineas[c.ID], pagosDe[c.ID], recojosDe[c.ID], devolucionesDe[c.ID], devueltas)
		if conComprobantes {
			ventaPonerComprobante(&n, comprobantes[c.ID])
		}
		lista = append(lista, n)
	}
	return lista, nil
}

func ventaArmarNota(c ventaNotaCab, lineas []ventaLineaFila, pagos []ventaPagoFila, recojos []ventaRecojoFila,
	devoluciones []ventaDevolucionFila, devueltas map[int64][]ventaDevueltaFila) NotaVentaRespuesta {
	n := NotaVentaRespuesta{ID: c.ID, Numero: c.Numero, ClienteID: c.ClienteID, Cliente: c.Cliente, Ruta: c.Ruta,
		Mercado: c.Mercado, PedidoID: c.PedidoID, PedidoNumero: c.PedidoNumero, AlmacenID: c.AlmacenID,
		Almacen: c.Almacen, Fecha: c.Fecha, Estado: c.Estado, FormaPago: c.FormaPago, Observacion: c.Observacion,
		Usuario: c.Usuario, UsuarioTelefono: ventaTelefono(c.UsuarioTelefono, c.EmpleadoTelefono),
		Detalle: []LineaVentaRespuesta{}, Pagos: []PagoVentaRespuesta{}, Devoluciones: []DevolucionDeVentaRespuesta{},
		Recojos: []RecojoDeVentaRespuesta{}}

	lineasVivas, gravado, exonerado := ventaCero(), ventaCero(), ventaCero()
	for _, l := range lineas {
		if !l.Anulado {
			importe := l.CantidadPresentacion.Por(l.PrecioPresentacion)
			lineasVivas = lineasVivas.Mas(importe)
			if l.AfectoIgv {
				gravado = gravado.Mas(importe)
			} else {
				exonerado = exonerado.Mas(importe)
			}
		}
		n.Detalle = append(n.Detalle, l.respuesta())
	}

	recogido, recojoGravado, recojoExonerado := ventaCero(), ventaCero(), ventaCero()
	for _, r := range recojos {
		if r.Estado != models.RecojoAnulado {
			recogido = recogido.Mas(r.Importe)
			if r.ProductoAfectoIgv {
				recojoGravado = recojoGravado.Mas(r.Importe)
			} else {
				recojoExonerado = recojoExonerado.Mas(r.Importe)
			}
		}
		n.Recojos = append(n.Recojos, RecojoDeVentaRespuesta{ID: r.ID, Fecha: r.Fecha, ProductoID: r.ProductoID,
			Producto: r.Producto, Presentacion: r.Presentacion, UnidadBase: r.UnidadBase,
			CantidadPresentacion: r.CantidadPresentacion, AlmacenID: r.AlmacenID, Almacen: r.Almacen, Motivo: r.Motivo,
			Observacion: r.Observacion, Usuario: r.Usuario, Importe: r.Importe, Estado: r.Estado,
			VerificadoPor: r.VerificadoPor, VerificadoEn: r.VerificadoEn})
	}
	n.Total = lineasVivas.Menos(recogido).Redondear(2)
	n.OpGravada, n.Igv, n.OpExonerada = ventaCalcularIgv(gravado, exonerado, recojoGravado, recojoExonerado)

	pagado := ventaCero()
	for _, p := range pagos {
		if !p.Anulado {
			pagado = pagado.Mas(p.Monto)
		}
		n.Pagos = append(n.Pagos, PagoVentaRespuesta{ID: p.ID, MetodoPagoID: p.MetodoPagoID, MetodoPago: p.MetodoPago,
			Monto: p.Monto, Fecha: p.Fecha, Usuario: p.Usuario, Anulado: p.Anulado, NumeroOperacion: p.NumeroOperacion,
			EstadoVerificacion: p.EstadoVerificacion})
	}
	n.TotalPagado = pagado.Redondear(2)

	devuelto := ventaCero()
	for _, d := range devoluciones {
		total := ventaCero()
		r := DevolucionDeVentaRespuesta{ID: d.ID, Numero: d.Numero, Fecha: d.Fecha, Estado: d.Estado, Motivo: d.Motivo,
			MotivoRechazo: d.MotivoRechazo, Usuario: d.Usuario, AprobadoPor: d.AprobadoPor,
			Detalle: []LineaDevueltaRespuesta{}}
		for _, l := range devueltas[d.ID] {
			importe := l.Cantidad.Por(l.PrecioUnitario)
			total = total.Mas(importe)
			r.Detalle = append(r.Detalle, LineaDevueltaRespuesta{NotaVentaDetalleID: l.NotaVentaDetalleID,
				Producto: l.Producto, Cantidad: l.CantidadPresentacion, Unidad: l.Unidad, Importe: importe.Redondear(2)})
		}
		r.Total = total.Redondear(2)
		if d.Estado == ventaDevolucionAprobada {
			devuelto = devuelto.Mas(total)
		}
		n.Devoluciones = append(n.Devoluciones, r)
	}
	n.TotalDevuelto = devuelto.Redondear(2)
	n.TotalRecogido = recogido.Redondear(2)
	return n
}

// ventaCalcularIgv desglosa el total en Op. Gravada + IGV + Op. Exonerada. Lo recogido se resta primero de lo
// gravado y, si lo pasa, de lo exonerado, para que la suma siga cuadrando con el total.
func ventaCalcularIgv(gravado, exonerado, recojoGravado, recojoExonerado net.Decimal) (net.Decimal, net.Decimal, net.Decimal) {
	netoGravado := gravado.Menos(recojoGravado).Menos(recojoExonerado)
	netoExonerado := exonerado
	if netoGravado.Signo() < 0 {
		netoExonerado = netoExonerado.Mas(netoGravado)
		netoGravado = ventaCero()
	}
	if netoExonerado.Signo() < 0 {
		netoExonerado = ventaCero()
	}
	opGravada := compraDividir(netoGravado, net.D("1.18")).Redondear(2)
	igv := netoGravado.Menos(opGravada).Redondear(2)
	return opGravada, igv, netoExonerado.Redondear(2)
}

// ventaPonerComprobante: la factura o boleta vigente (la no rechazada y, entre ellas, la más nueva) y cuántas
// notas de crédito y débito no rechazadas tiene.
func ventaPonerComprobante(n *NotaVentaRespuesta, filas []ventaComprobanteFila) {
	var principal *ventaComprobanteFila
	for i := range filas {
		f := &filas[i]
		if f.Tipo != CpeFactura && f.Tipo != CpeBoleta {
			continue
		}
		if principal == nil || ventaComprobanteAntes(*f, *principal) {
			principal = f
		}
	}
	if principal == nil {
		return
	}
	id, tipo, numero, estado := principal.ID, principal.Tipo, principal.Serie+"-"+principal.Numero, principal.Estado
	n.ComprobanteID, n.ComprobanteTipo, n.ComprobanteNumero, n.ComprobanteEstado = &id, &tipo, &numero, &estado
	for _, f := range filas {
		if f.Estado == CpeRechazado {
			continue
		}
		switch f.Tipo {
		case CpeNotaCredito:
			n.NotasCredito++
		case CpeNotaDebito:
			n.NotasDebito++
		}
	}
}

func ventaComprobanteAntes(a, b ventaComprobanteFila) bool {
	ra, rb := a.Estado == CpeRechazado, b.Estado == CpeRechazado
	if ra != rb {
		return !ra
	}
	return a.ID > b.ID
}

func ventaNotaUna(ctx context.Context, id int64, alcance *ventaAlcance, conComprobantes bool) (NotaVentaRespuesta, error) {
	filtro, args := alcance.filtro("n", "cl")
	lista, err := ventaNotas(ctx, "n.Id = ? and "+filtro, append([]any{id}, args...), conComprobantes)
	if err != nil {
		return NotaVentaRespuesta{}, err
	}
	if len(lista) == 0 {
		return NotaVentaRespuesta{}, errores.NoEncontrado("No existe la nota de venta %d", id)
	}
	return lista[0], nil
}

// ventaNotaRespuesta es GetNotaVentaOrThrowAsync + MapNotaVenta: acotada a lo que ve quien pide.
func ventaNotaRespuesta(ctx context.Context, id int64, conComprobantes bool) (NotaVentaRespuesta, error) {
	alcance, err := ventaAlcanceDe(ctx, "fact.notaventa")
	if err != nil {
		return NotaVentaRespuesta{}, err
	}
	return ventaNotaUna(ctx, id, alcance, conComprobantes)
}

// VentaNotaRespuesta es la nota como la devuelve el API, sin acotar al alcance (para los demás módulos).
func VentaNotaRespuesta(ctx context.Context, id int64, conComprobantes bool) (NotaVentaRespuesta, error) {
	return ventaNotaUna(ctx, id, nil, conComprobantes)
}

// VentaNota es la nota con sus filas tal como están en la base, para escribir.
type VentaNota struct {
	Nota    models.NotaVenta
	Detalle []models.NotaVentaDetalle
	Pagos   []models.PagoVenta
	Recojos []models.RecojoVenta
}

func ventaCargarNota(ctx context.Context, id int64, alcance *ventaAlcance) (VentaNota, error) {
	filtro, args := alcance.filtro("n", "cl")
	notas, err := db.Select[models.NotaVenta](ctx, "select n.* from NotasVenta n left join Clientes cl on cl.Id = n.ClienteId where n.Id = ? and "+filtro,
		append([]any{id}, args...)...)
	if err != nil {
		return VentaNota{}, err
	}
	if len(notas) == 0 {
		return VentaNota{}, errores.NoEncontrado("No existe la nota de venta %d", id)
	}
	v := VentaNota{Nota: notas[0]}
	if v.Detalle, err = db.Select[models.NotaVentaDetalle](ctx, "select * from NotaVentaDetalle where NotaVentaId = ? order by Id", id); err != nil {
		return v, err
	}
	if v.Pagos, err = db.Select[models.PagoVenta](ctx, "select * from PagoVenta where NotaVentaId = ? order by Id", id); err != nil {
		return v, err
	}
	v.Recojos, err = db.Select[models.RecojoVenta](ctx, "select * from RecojosVenta where NotaVentaId = ? order by Id", id)
	return v, err
}

// ventaCargarNotaAcotada pasa por el alcance de fact.notaventa: fuera de él responde "no existe".
func ventaCargarNotaAcotada(ctx context.Context, id int64) (VentaNota, error) {
	alcance, err := ventaAlcanceDe(ctx, "fact.notaventa")
	if err != nil {
		return VentaNota{}, err
	}
	return ventaCargarNota(ctx, id, alcance)
}

// VentaCargarNota es la nota con su detalle, pagos y recojos, sin acotar al alcance.
func VentaCargarNota(ctx context.Context, id int64) (VentaNota, error) {
	return ventaCargarNota(ctx, id, nil)
}

// Total es lo que vale la nota: sus líneas vigentes menos lo recogido vigente, a centavos.
func (v VentaNota) Total() net.Decimal {
	total := ventaCero()
	for _, d := range v.Detalle {
		if !d.Anulado {
			total = total.Mas(d.CantidadPresentacion.Por(d.PrecioPresentacion))
		}
	}
	for _, r := range v.Recojos {
		if r.Estado != models.RecojoAnulado {
			total = total.Menos(r.Importe)
		}
	}
	return total.Redondear(2)
}

// Pagado es lo cobrado vigente (sin los pagos anulados), a centavos.
func (v VentaNota) Pagado() net.Decimal {
	pagado := ventaCero()
	for _, p := range v.Pagos {
		if !p.Anulado {
			pagado = pagado.Mas(p.Monto)
		}
	}
	return pagado.Redondear(2)
}

// VentaTotalNota es el total de una nota: líneas vigentes menos recojos vigentes, redondeado a centavos.
func VentaTotalNota(ctx context.Context, id int64) (net.Decimal, error) {
	total, err := db.SelectOne[net.Decimal](ctx, "select coalesce("+VentaSqlTotal+", 0) from NotasVenta n where n.Id = ?", id)
	if err != nil {
		return net.Decimal{}, err
	}
	return total.Redondear(2), nil
}

// Las cuentas de una nota "n" como subconsultas, para listados y filtros que las resuelve la base.
const (
	VentaSqlTotal = `(coalesce((select sum(d.CantidadPresentacion * d.PrecioPresentacion) from NotaVentaDetalle d
		where d.NotaVentaId = n.Id and d.Anulado = 0), 0)
		- coalesce((select sum(r.Importe) from RecojosVenta r where r.NotaVentaId = n.Id and r.Estado <> 'ANULADO'), 0))`
	VentaSqlPagado = `coalesce((select sum(p.Monto) from PagoVenta p where p.NotaVentaId = n.Id and p.Anulado = 0), 0)`
)
