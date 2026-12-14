package servicios

import (
	"context"
	"slices"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/db"
	"golang.org/x/text/collate"
	"golang.org/x/text/language"

	"app/models"
	"app/support/errores"
	"app/support/net"
	"app/support/zona"
)

// El reparto del día: qué pedidos van en qué camión (DespachoService en .NET). Un despacho lleva una o varias
// rutas, un vehículo y un conductor; sus pedidos se entregan y se convierten en venta en la calle.

const (
	DespachoArmado  = "ARMADO"
	DespachoAnulado = "ANULADO"
)

// DespachoPedidoRespuesta es un pedido dentro del camión, con lo que hace falta para repartirlo.
type DespachoPedidoRespuesta struct {
	PedidoID               int64       `json:"pedidoId"`
	Numero                 string      `json:"numero"`
	ClienteID              int64       `json:"clienteId"`
	Cliente                string      `json:"cliente"`
	ClienteDocumento       *string     `json:"clienteDocumento"`
	Fecha                  net.Fecha   `json:"fecha"`
	Direccion              *string     `json:"direccion"`
	Mercado                *string     `json:"mercado"`
	MercadoID              int64       `json:"mercadoId"`
	Telefono               *string     `json:"telefono"`
	RutaCliente            *string     `json:"rutaCliente"`
	DiaVisita              *string     `json:"diaVisita"`
	Total                  net.Decimal `json:"total"`
	Lineas                 int         `json:"lineas"`
	NotaVentaID            *int64      `json:"notaVentaId"`
	NotaVentaNumero        *string     `json:"notaVentaNumero"`
	NoEntregadoMotivo      *string     `json:"noEntregadoMotivo"`
	NoEntregadoObservacion *string     `json:"noEntregadoObservacion"`
	LineasConNovedad       int         `json:"lineasConNovedad"`
}

type DespachoRespuesta struct {
	ID           int64                     `json:"id"`
	Numero       string                    `json:"numero"`
	Fecha        net.Fecha                 `json:"fecha"`
	PedidosDesde *net.Fecha                `json:"pedidosDesde"`
	PedidosHasta *net.Fecha                `json:"pedidosHasta"`
	RutaID       int64                     `json:"rutaId"`
	Ruta         string                    `json:"ruta"`
	RutaIDs      []int64                   `json:"rutaIds"`
	Rutas        []string                  `json:"rutas"`
	DiaVisita    *string                   `json:"diaVisita"`
	VehiculoID   int64                     `json:"vehiculoId"`
	Vehiculo     string                    `json:"vehiculo"`
	ConductorID  int64                     `json:"conductorId"`
	Conductor    string                    `json:"conductor"`
	Estado       string                    `json:"estado"`
	Observacion  *string                   `json:"observacion"`
	Usuario      *string                   `json:"usuario"`
	Pedidos      int                       `json:"pedidos"`
	Total        net.Decimal               `json:"total"`
	Entregados   int                       `json:"entregados"`
	NoEntregados int                       `json:"noEntregados"`
	Detalle      []DespachoPedidoRespuesta `json:"detalle"`
}

// DespachoFila es un despacho como fila del listado: los conteos y el total ya sumados, sin los pedidos.
type DespachoFila struct {
	ID           int64       `json:"id" db:"Id"`
	Numero       string      `json:"numero" db:"Numero"`
	Fecha        net.Fecha   `json:"fecha" db:"Fecha"`
	Ruta         string      `json:"ruta" db:"-"`
	DiaVisita    *string     `json:"diaVisita" db:"DiaVisita"`
	Vehiculo     string      `json:"vehiculo" db:"Vehiculo"`
	Conductor    string      `json:"conductor" db:"Conductor"`
	Estado       string      `json:"estado" db:"Estado"`
	Pedidos      int         `json:"pedidos" db:"Pedidos"`
	Entregados   int         `json:"entregados" db:"Entregados"`
	NoEntregados int         `json:"noEntregados" db:"NoEntregados"`
	Total        net.Decimal `json:"total" db:"-"`
}

type ResumenDespachos struct {
	Total         int `json:"total"`
	Armados       int `json:"armados"`
	PedidosEnRuta int `json:"pedidosEnRuta"`
}

// ------------------------------------------------------------------ Lecturas

func Despachos(ctx context.Context, estado *string) ([]DespachoRespuesta, error) {
	var ids []int64
	var err error
	if estado == nil {
		ids, err = db.Select[int64](ctx, "select Id from Despachos order by Fecha desc, Id desc limit 300")
	} else {
		ids, err = db.Select[int64](ctx, "select Id from Despachos where Estado = ? order by Fecha desc, Id desc limit 300", *estado)
	}
	if err != nil {
		return nil, err
	}
	return despachosCompletos(ctx, ids, true)
}

func Despacho(ctx context.Context, id int64) (DespachoRespuesta, error) {
	lista, err := despachosCompletos(ctx, []int64{id}, true)
	if err != nil {
		return DespachoRespuesta{}, err
	}
	if len(lista) == 0 {
		return DespachoRespuesta{}, errores.NoEncontrado("No existe el despacho %d", id)
	}
	return lista[0], nil
}

// ListarDespachos es el listado de la web, por fecha de reparto: por defecto el último mes y todo lo programado de
// ahí en adelante; con las dos fechas, nunca más de un año.
func ListarDespachos(ctx context.Context, desde, hasta *time.Time) ([]DespachoFila, error) {
	inicio := zona.Hoy().AddDate(0, 0, -30)
	if desde != nil {
		inicio = despachoDia(*desde)
	}
	var fin *time.Time
	if hasta != nil {
		f := despachoDia(*hasta)
		fin = &f
		if f.Sub(inicio).Hours()/24 > 366 {
			inicio = f.AddDate(0, 0, -366)
		}
	}

	type fila struct {
		DespachoFila
		RutaPrincipal *string      `db:"RutaPrincipal"`
		Suma          *net.Decimal `db:"Suma"`
	}
	filas, err := db.Select[fila](ctx, `
		select d.Id, d.Numero, d.Fecha, d.DiaVisita, d.Estado,
			rp.Nombre RutaPrincipal,
			coalesce(v.Placa, '') Vehiculo,
			coalesce(c.Nombre, '') Conductor,
			(select count(*) from DespachoDetalles x where x.DespachoId = d.Id) Pedidos,
			(select count(*) from DespachoDetalles x where x.DespachoId = d.Id
				and exists (select 1 from NotasVenta nv where nv.PedidoId = x.PedidoId and nv.Estado <> ?)) Entregados,
			(select count(*) from DespachoDetalles x where x.DespachoId = d.Id
				and not exists (select 1 from NotasVenta nv where nv.PedidoId = x.PedidoId and nv.Estado <> ?)
				and exists (select 1 from NovedadesEntrega n where n.DespachoId = d.Id and n.PedidoId = x.PedidoId
					and n.Tipo = ? and n.Estado <> ?)) NoEntregados,
			(select sum(l.CantidadPresentacion * l.PrecioPresentacion) from DespachoDetalles x
				join PedidoDetalle l on l.PedidoId = x.PedidoId
				where x.DespachoId = d.Id and l.Anulado = 0) Suma
		from Despachos d
		left join Rutas rp on rp.Id = d.RutaId
		left join Vehiculos v on v.Id = d.VehiculoId
		left join Conductores c on c.Id = d.ConductorId
		where d.Fecha >= ? and (? is null or d.Fecha <= ?)
		order by d.Fecha desc, d.Id desc`,
		models.NotaVentaAnulada, models.NotaVentaAnulada, NovedadTipoPedido, NovedadAnulada, inicio, fin, fin)
	if err != nil {
		return nil, err
	}
	ids := make([]int64, len(filas))
	for i, f := range filas {
		ids[i] = f.ID
	}
	rutas, err := despachoRutas(ctx, ids)
	if err != nil {
		return nil, err
	}

	lista := make([]DespachoFila, len(filas))
	for i, f := range filas {
		d := f.DespachoFila
		// Los de antes no tienen lista de rutas: queda la principal.
		if nombres := rutas[f.ID]; len(nombres) > 0 {
			d.Ruta = strings.Join(despachoNombres(nombres), " · ")
		} else if f.RutaPrincipal != nil {
			d.Ruta = *f.RutaPrincipal
		}
		d.Total = net.D("0")
		if f.Suma != nil {
			d.Total = f.Suma.Redondear(2)
		}
		lista[i] = d
	}
	return lista, nil
}

func ResumenDeDespachos(ctx context.Context) (ResumenDespachos, error) {
	var r ResumenDespachos
	fila, err := db.SelectOne[struct {
		Total         int `db:"Total"`
		Armados       int `db:"Armados"`
		PedidosEnRuta int `db:"PedidosEnRuta"`
	}](ctx, `select
			(select count(*) from Despachos) Total,
			(select count(*) from Despachos where Estado = ?) Armados,
			(select count(*) from DespachoDetalles x join Despachos d on d.Id = x.DespachoId
				where d.Estado = ? and not exists (select 1 from NotasVenta nv where nv.PedidoId = x.PedidoId and nv.Estado <> ?)) PedidosEnRuta`,
		DespachoArmado, DespachoArmado, models.NotaVentaAnulada)
	if err != nil {
		return r, err
	}
	return ResumenDespachos{fila.Total, fila.Armados, fila.PedidosEnRuta}, nil
}

// PedidosDisponiblesDespacho son los pedidos pendientes de esas rutas que no viajan ya en otro camión. Al editar
// un despacho se siguen viendo los suyos. Con día de visita, solo los clientes que se visitan ese día.
func PedidosDisponiblesDespacho(ctx context.Context, rutaIDs []int64, despachoID *int64, diaVisita *string) ([]DespachoPedidoRespuesta, error) {
	if len(rutaIDs) == 0 {
		return []DespachoPedidoRespuesta{}, nil
	}
	dia := clienteNormalizarDia(diaVisita)
	var otro int64
	if despachoID != nil {
		otro = *despachoID
	}
	ids, err := db.Select[int64](ctx, `
		select p.Id from Pedidos p
		join Clientes c on c.Id = p.ClienteId
		where p.Estado = ? and c.RutaId is not null and c.RutaId in (?)
			and (? is null or c.DiaVisita = ?)
			and p.Id not in (select x.PedidoId from DespachoDetalles x join Despachos d on d.Id = x.DespachoId
				where d.Estado = ? and (? = 0 or d.Id <> ?))
		order by p.Fecha, p.Id`,
		PedidoPendiente, db.In(rutaIDs), dia, dia, DespachoArmado, otro, otro)
	if err != nil {
		return nil, err
	}
	pedidos, err := despachoPedidos(ctx, ids)
	if err != nil {
		return nil, err
	}
	lista := make([]DespachoPedidoRespuesta, 0, len(ids))
	for _, id := range ids {
		lista = append(lista, pedidos[id])
	}
	return lista, nil
}

// ------------------------------------------------------------------ Armado de la respuesta

type despachoCabecera struct {
	ID            int64      `db:"Id"`
	Numero        string     `db:"Numero"`
	Fecha         net.Fecha  `db:"Fecha"`
	PedidosDesde  *net.Fecha `db:"PedidosDesde"`
	PedidosHasta  *net.Fecha `db:"PedidosHasta"`
	RutaID        int64      `db:"RutaId"`
	RutaPrincipal *string    `db:"RutaPrincipal"`
	DiaVisita     *string    `db:"DiaVisita"`
	VehiculoID    int64      `db:"VehiculoId"`
	Vehiculo      *string    `db:"Vehiculo"`
	ConductorID   int64      `db:"ConductorId"`
	Conductor     *string    `db:"Conductor"`
	Estado        string     `db:"Estado"`
	Observacion   *string    `db:"Observacion"`
	Usuario       *string    `db:"Usuario"`
}

type despachoRutaFila struct {
	DespachoID int64  `db:"DespachoId"`
	RutaID     int64  `db:"RutaId"`
	Nombre     string `db:"Nombre"`
}

// despachosCompletos son los despachos con sus rutas y pedidos, en el orden de ids. Con novedades, cada pedido
// dice si no se entregó o se entregó en parte en ese camión.
func despachosCompletos(ctx context.Context, ids []int64, novedades bool) ([]DespachoRespuesta, error) {
	if len(ids) == 0 {
		return []DespachoRespuesta{}, nil
	}
	cabeceras, err := db.Select[despachoCabecera](ctx, `
		select d.Id, d.Numero, d.Fecha, d.PedidosDesde, d.PedidosHasta, d.RutaId, rp.Nombre RutaPrincipal, d.DiaVisita,
			d.VehiculoId, v.Placa Vehiculo, d.ConductorId, c.Nombre Conductor, d.Estado, d.Observacion, u.Nombre Usuario
		from Despachos d
		left join Rutas rp on rp.Id = d.RutaId
		left join Vehiculos v on v.Id = d.VehiculoId
		left join Conductores c on c.Id = d.ConductorId
		left join Usuarios u on u.Id = d.UsuarioId
		where d.Id in (?)`, db.In(ids))
	if err != nil {
		return nil, err
	}
	porID := map[int64]despachoCabecera{}
	for _, c := range cabeceras {
		porID[c.ID] = c
	}
	rutas, err := despachoRutas(ctx, ids)
	if err != nil {
		return nil, err
	}
	detalle, err := db.Select[struct {
		DespachoID int64 `db:"DespachoId"`
		PedidoID   int64 `db:"PedidoId"`
	}](ctx, "select DespachoId, PedidoId from DespachoDetalles where DespachoId in (?) order by Id", db.In(ids))
	if err != nil {
		return nil, err
	}
	pedidoIDs := make([]int64, 0, len(detalle))
	propios := map[int64][]int64{}
	for _, x := range detalle {
		pedidoIDs = append(pedidoIDs, x.PedidoID)
		propios[x.DespachoID] = append(propios[x.DespachoID], x.PedidoID)
	}
	pedidos, err := despachoPedidos(ctx, pedidoIDs)
	if err != nil {
		return nil, err
	}

	lista := make([]DespachoRespuesta, 0, len(ids))
	for _, id := range ids {
		c, ok := porID[id]
		if !ok {
			continue
		}
		d := DespachoRespuesta{ID: c.ID, Numero: c.Numero, Fecha: c.Fecha, PedidosDesde: c.PedidosDesde,
			PedidosHasta: c.PedidosHasta, RutaID: c.RutaID, DiaVisita: c.DiaVisita, VehiculoID: c.VehiculoID,
			Vehiculo: pdfTexto(c.Vehiculo), ConductorID: c.ConductorID, Conductor: pdfTexto(c.Conductor),
			Estado: c.Estado, Observacion: c.Observacion, Usuario: c.Usuario, RutaIDs: []int64{}, Rutas: []string{}}
		for _, r := range rutas[id] {
			d.RutaIDs = append(d.RutaIDs, r.RutaID)
			d.Rutas = append(d.Rutas, r.Nombre)
		}
		// Si es de los de antes (sin lista), la ruta principal.
		if len(d.Rutas) == 0 && c.RutaPrincipal != nil {
			d.Rutas = append(d.Rutas, *c.RutaPrincipal)
		}
		d.Ruta = strings.Join(d.Rutas, " · ")

		d.Detalle = make([]DespachoPedidoRespuesta, 0, len(propios[id]))
		for _, p := range propios[id] {
			d.Detalle = append(d.Detalle, pedidos[p])
		}
		despachoPorRutaYMercado(d.Detalle)
		d.Pedidos = len(d.Detalle)
		d.Total = net.D("0")
		for _, p := range d.Detalle {
			d.Total = d.Total.Mas(p.Total)
			if p.NotaVentaID != nil {
				d.Entregados++
			}
		}
		lista = append(lista, d)
	}
	if novedades {
		if err := despachoAnotarNovedades(ctx, lista); err != nil {
			return nil, err
		}
	}
	return lista, nil
}

func despachoRutas(ctx context.Context, ids []int64) (map[int64][]despachoRutaFila, error) {
	resultado := map[int64][]despachoRutaFila{}
	if len(ids) == 0 {
		return resultado, nil
	}
	filas, err := db.Select[despachoRutaFila](ctx, `
		select dr.DespachoId, dr.RutaId, r.Nombre from DespachoRutas dr join Rutas r on r.Id = dr.RutaId
		where dr.DespachoId in (?) order by dr.Id`, db.In(ids))
	if err != nil {
		return nil, err
	}
	for _, f := range filas {
		resultado[f.DespachoID] = append(resultado[f.DespachoID], f)
	}
	return resultado, nil
}

func despachoNombres(rutas []despachoRutaFila) []string {
	nombres := make([]string, len(rutas))
	for i, r := range rutas {
		nombres[i] = r.Nombre
	}
	return nombres
}

// despachoPedidos arma cada pedido como va en el camión. El total es con el precio pactado por presentación, como
// el que se le cobra al cliente: el derivado por unidad base no cierra al volver a multiplicar.
func despachoPedidos(ctx context.Context, ids []int64) (map[int64]DespachoPedidoRespuesta, error) {
	resultado := map[int64]DespachoPedidoRespuesta{}
	if len(ids) == 0 {
		return resultado, nil
	}
	filas, err := db.Select[struct {
		ID        int64     `db:"Id"`
		Numero    string    `db:"Numero"`
		ClienteID int64     `db:"ClienteId"`
		Fecha     net.Fecha `db:"Fecha"`
		Cliente   *string   `db:"Cliente"`
		Documento *string   `db:"Documento"`
		Direccion *string   `db:"Direccion"`
		Telefono  *string   `db:"Telefono"`
		DiaVisita *string   `db:"DiaVisita"`
		MercadoID *int64    `db:"MercadoId"`
		Mercado   *string   `db:"Mercado"`
		Ruta      *string   `db:"Ruta"`
	}](ctx, `
		select p.Id, p.Numero, p.ClienteId, p.Fecha, c.Nombre Cliente, c.Documento, c.Direccion, c.Telefono, c.DiaVisita,
			c.MercadoId, m.Nombre Mercado, r.Nombre Ruta
		from Pedidos p
		left join Clientes c on c.Id = p.ClienteId
		left join Mercados m on m.Id = c.MercadoId
		left join Rutas r on r.Id = c.RutaId
		where p.Id in (?)`, db.In(ids))
	if err != nil {
		return nil, err
	}
	lineas, err := db.Select[struct {
		PedidoID             int64       `db:"PedidoId"`
		CantidadPresentacion net.Decimal `db:"CantidadPresentacion"`
		PrecioPresentacion   net.Decimal `db:"PrecioPresentacion"`
	}](ctx, "select PedidoId, CantidadPresentacion, PrecioPresentacion from PedidoDetalle where PedidoId in (?) and Anulado = 0 order by Id", db.In(ids))
	if err != nil {
		return nil, err
	}
	ventas, err := db.Select[struct {
		ID       int64  `db:"Id"`
		Numero   string `db:"Numero"`
		PedidoID int64  `db:"PedidoId"`
	}](ctx, "select Id, Numero, PedidoId from NotasVenta where PedidoId in (?) and Estado <> ? order by Id", db.In(ids), models.NotaVentaAnulada)
	if err != nil {
		return nil, err
	}

	for _, f := range filas {
		p := DespachoPedidoRespuesta{PedidoID: f.ID, Numero: f.Numero, ClienteID: f.ClienteID, Cliente: pdfTexto(f.Cliente),
			ClienteDocumento: f.Documento, Fecha: f.Fecha, Direccion: f.Direccion, Mercado: f.Mercado,
			Telefono: f.Telefono, RutaCliente: f.Ruta, DiaVisita: f.DiaVisita, Total: net.D("0")}
		if f.MercadoID != nil {
			p.MercadoID = *f.MercadoID
		}
		resultado[f.ID] = p
	}
	for _, l := range lineas {
		p := resultado[l.PedidoID]
		p.Total = p.Total.Mas(l.CantidadPresentacion.Por(l.PrecioPresentacion))
		p.Lineas++
		resultado[l.PedidoID] = p
	}
	for _, v := range ventas {
		p := resultado[v.PedidoID]
		if p.NotaVentaID == nil {
			id, numero := v.ID, v.Numero
			p.NotaVentaID, p.NotaVentaNumero = &id, &numero
			resultado[v.PedidoID] = p
		}
	}
	return resultado, nil
}

// despachoAnotarNovedades suma a cada pedido lo que no se entregó: el motivo si se marcó entero como no entregado,
// y en cuántos productos se recortó si se entregó en parte. Una sola consulta para todos los despachos.
func despachoAnotarNovedades(ctx context.Context, despachos []DespachoRespuesta) error {
	ids := make([]int64, len(despachos))
	for i, d := range despachos {
		ids[i] = d.ID
	}
	if len(ids) == 0 {
		return nil
	}
	novedades, err := db.Select[struct {
		DespachoID  int64   `db:"DespachoId"`
		PedidoID    int64   `db:"PedidoId"`
		Tipo        string  `db:"Tipo"`
		Motivo      string  `db:"Motivo"`
		Observacion *string `db:"Observacion"`
	}](ctx, `
		select n.DespachoId, n.PedidoId, n.Tipo, m.Nombre Motivo, n.Observacion
		from NovedadesEntrega n join MotivosNovedad m on m.Id = n.MotivoId
		where n.DespachoId in (?) and n.Estado <> ? order by n.Id`, db.In(ids), NovedadAnulada)
	if err != nil {
		return err
	}
	type clave struct{ despacho, pedido int64 }
	type novedad struct {
		tipo, motivo string
		observacion  *string
	}
	porPedido := map[clave][]novedad{}
	for _, n := range novedades {
		k := clave{n.DespachoID, n.PedidoID}
		porPedido[k] = append(porPedido[k], novedad{n.Tipo, n.Motivo, n.Observacion})
	}
	for i := range despachos {
		d := &despachos[i]
		d.NoEntregados = 0
		for j := range d.Detalle {
			p := &d.Detalle[j]
			propias := porPedido[clave{d.ID, p.PedidoID}]
			// Ya se entregó (hay venta): una marca vieja de "no entregado" no puede seguir apareciendo.
			if p.NotaVentaID == nil {
				for _, n := range propias {
					if n.tipo == NovedadTipoPedido {
						motivo := n.motivo
						p.NoEntregadoMotivo, p.NoEntregadoObservacion = &motivo, n.observacion
						break
					}
				}
			}
			p.LineasConNovedad = 0
			for _, n := range propias {
				if n.tipo == NovedadTipoLinea {
					p.LineasConNovedad++
				}
			}
			if p.NoEntregadoMotivo != nil {
				d.NoEntregados++
			}
		}
	}
	return nil
}

// ------------------------------------------------------------------ Orden

// despachoNumero es int.TryParse de .NET: el texto como número si lo es.
func despachoNumero(s *string) (int, bool) {
	if s == nil {
		return 0, false
	}
	n, err := strconv.ParseInt(strings.TrimSpace(*s), 10, 32)
	return int(n), err == nil
}

// despachoClave es "como número cuando lo es": el número, o int.MaxValue si no lo es.
func despachoClave(s *string) int {
	if n, ok := despachoNumero(s); ok {
		return n
	}
	return int(^uint32(0) >> 1)
}

func despachoSinCaso(a, b string) int { return strings.Compare(strings.ToUpper(a), strings.ToUpper(b)) }

func despachoTexto(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

// despachoPorRutaYMercado ordena los pedidos como la hoja de ruta: por ruta, luego por mercado y por cliente. Ruta
// y mercado van como número cuando lo son (el 7 antes que el 11); los que tienen nombre después, y un pedido sin
// mercado al final.
func despachoPorRutaYMercado(pedidos []DespachoPedidoRespuesta) {
	grupoMercado := func(p DespachoPedidoRespuesta) int {
		if p.Mercado == nil {
			return 2
		}
		if _, ok := despachoNumero(p.Mercado); ok {
			return 0
		}
		return 1
	}
	slices.SortStableFunc(pedidos, func(a, b DespachoPedidoRespuesta) int {
		if c := despachoClave(a.RutaCliente) - despachoClave(b.RutaCliente); c != 0 {
			return despachoSigno(c)
		}
		if c := despachoSinCaso(despachoTexto(a.RutaCliente), despachoTexto(b.RutaCliente)); c != 0 {
			return c
		}
		if c := grupoMercado(a) - grupoMercado(b); c != 0 {
			return c
		}
		if c := despachoClave(a.Mercado) - despachoClave(b.Mercado); c != 0 {
			return despachoSigno(c)
		}
		if c := despachoSinCaso(despachoTexto(a.Mercado), despachoTexto(b.Mercado)); c != 0 {
			return c
		}
		return despachoSinCaso(a.Cliente, b.Cliente)
	})
}

func despachoSigno(n int) int {
	switch {
	case n < 0:
		return -1
	case n > 0:
		return 1
	}
	return 0
}

// despachoCultura es la comparación de texto por defecto de .NET (string.Compare con la cultura): la usan los
// OrderBy sin comparador. Un Collator no se comparte entre goroutines, así que cada orden pide el suyo.
func despachoCultura() func(a, b string) int {
	c := collate.New(language.Spanish)
	return c.CompareString
}

// despachoDia es DateTime.Date: el día, sin la hora.
func despachoDia(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
}
