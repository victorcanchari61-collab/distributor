package servicios

// Cotizaciones del portal de clientes, vistas desde el panel (CotizacionService: GetAllAsync, GetAsync y
// DescartarAsync). Lo del portal (catálogo, favoritos, crear y cancelar) va con el token del cliente y no está
// aquí; al portarlo, CrearAsync avisaba por WhatsApp a los vendedores de la ruta.

import (
	"context"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/permisos"
	"app/support/errores"
	"app/support/net"
	"app/tiemporeal"
)

const (
	CotizacionEnEspera   = "EN_ESPERA"
	CotizacionAtendida   = "ATENDIDA"
	CotizacionDescartada = "DESCARTADA"
	CotizacionCancelada  = "CANCELADA"
)

type CotizacionLineaRespuesta struct {
	ID                 int64       `json:"id"`
	ProductoID         int64       `json:"productoId"`
	Codigo             string      `json:"codigo"`
	Producto           string      `json:"producto"`
	PresentacionID     int64       `json:"presentacionId"`
	Presentacion       string      `json:"presentacion"`
	Factor             net.Decimal `json:"factor"`
	Cantidad           net.Decimal `json:"cantidad"`
	PrecioPresentacion net.Decimal `json:"precioPresentacion"`
	Subtotal           net.Decimal `json:"subtotal"`
}

type CotizacionRespuesta struct {
	ID               int64                      `json:"id"`
	Numero           string                     `json:"numero"`
	Fecha            net.Fecha                  `json:"fecha"`
	Estado           string                     `json:"estado"`
	ClienteID        int64                      `json:"clienteId"`
	Cliente          string                     `json:"cliente"`
	ClienteDocumento string                     `json:"clienteDocumento"`
	Ruta             *string                    `json:"ruta"`
	VendedorID       *int64                     `json:"vendedorId"`
	Vendedor         *string                    `json:"vendedor"`
	ListaPrecioID    *int64                     `json:"listaPrecioId"`
	Nota             *string                    `json:"nota"`
	Total            net.Decimal                `json:"total"`
	PedidoID         *int64                     `json:"pedidoId"`
	PedidoNumero     *string                    `json:"pedidoNumero"`
	FechaCierre      *net.Fecha                 `json:"fechaCierre"`
	CerradaPor       *string                    `json:"cerradaPor"`
	MotivoDescarte   *string                    `json:"motivoDescarte"`
	Detalle          []CotizacionLineaRespuesta `json:"detalle"`
}

type CotizacionDescarte struct {
	Motivo string `json:"motivo"`
}

// extrasAlcance es AlcanceFiltro: "todos" no acota; si no, cuentan las rutas de quien pide y lo suyo.
type extrasAlcance struct {
	todos     bool
	usuarioID int64
	rutas     []int64
}

func extrasAlcanceDe(ctx context.Context, submodulo string) (extrasAlcance, bool, error) {
	u := models.UsuarioActual(ctx)
	if u == nil {
		return extrasAlcance{}, false, nil
	}
	alcance, err := permisos.Alcance(ctx, u.ID, submodulo)
	if err != nil {
		return extrasAlcance{}, true, err
	}
	rutas, err := clienteRutasDe(ctx, u.ID)
	if err != nil {
		return extrasAlcance{}, true, err
	}
	return extrasAlcance{todos: alcance == permisos.AlcanceTodos, usuarioID: u.ID, rutas: rutas}, true, nil
}

type cotizacionFila struct {
	models.Cotizacion
	ClienteNombre    *string `db:"ClienteNombre"`
	ClienteDocumento *string `db:"ClienteDocumento"`
	ClienteRutaID    *int64  `db:"ClienteRutaId"`
	Ruta             *string `db:"Ruta"`
	Vendedor         *string `db:"Vendedor"`
	CerradaPor       *string `db:"CerradaPor"`
}

const cotizacionSelect = `select c.*, cl.Nombre as ClienteNombre, cl.Documento as ClienteDocumento,
	cl.RutaId as ClienteRutaId, r.Nombre as Ruta, v.Nombre as Vendedor, cp.Nombre as CerradaPor
	from Cotizaciones c
	left join Clientes cl on cl.Id = c.ClienteId
	left join Rutas r on r.Id = cl.RutaId
	left join Usuarios v on v.Id = c.VendedorId
	left join Usuarios cp on cp.Id = c.CerradaPorId`

// Cotizaciones es la bandeja del panel: quien no ve todo ve las de los clientes de sus rutas y las que le
// llegaron a él. "Propios" se trata igual que "mis clientes": una cotización no la registra el vendedor.
func Cotizaciones(ctx context.Context, estado string, clienteID *int64) ([]CotizacionRespuesta, error) {
	where, args := "1 = 1", []any{}
	if strings.TrimSpace(estado) != "" {
		where, args = where+" and c.Estado = ?", append(args, estado)
	}
	if clienteID != nil {
		where, args = where+" and c.ClienteId = ?", append(args, *clienteID)
	}
	alcance, hay, err := extrasAlcanceDe(ctx, "fact.pedidos")
	if err != nil {
		return nil, err
	}
	if hay && !alcance.todos {
		if len(alcance.rutas) == 0 {
			where, args = where+" and c.VendedorId = ?", append(args, alcance.usuarioID)
		} else {
			where, args = where+" and (c.VendedorId = ? or cl.RutaId in (?))", append(args, alcance.usuarioID, db.In(alcance.rutas))
		}
	}
	filas, err := db.Select[cotizacionFila](ctx, cotizacionSelect+" where "+where+
		" order by c.Fecha desc, c.Id desc limit 500", args...)
	if err != nil {
		return nil, err
	}
	return cotizacionMapear(ctx, filas)
}

func Cotizacion(ctx context.Context, id int64) (CotizacionRespuesta, error) {
	fila, err := cotizacionVisible(ctx, id)
	if err != nil {
		return CotizacionRespuesta{}, err
	}
	lista, err := cotizacionMapear(ctx, []cotizacionFila{fila})
	if err != nil {
		return CotizacionRespuesta{}, err
	}
	return lista[0], nil
}

// DescartarCotizacion cierra una cotización en espera sin atenderla; el motivo lo ve el cliente.
func DescartarCotizacion(ctx context.Context, id int64, d CotizacionDescarte) (CotizacionRespuesta, error) {
	motivo := strings.TrimSpace(d.Motivo)
	if motivo == "" {
		return CotizacionRespuesta{}, errores.Invalido("Escribe por qué no se atiende: lo verá el cliente.")
	}
	if largo(motivo) > 250 {
		return CotizacionRespuesta{}, errores.Invalido("El motivo puede tener hasta 250 caracteres.")
	}
	fila, err := cotizacionVisible(ctx, id)
	if err != nil {
		return CotizacionRespuesta{}, err
	}
	if fila.Estado != CotizacionEnEspera {
		return CotizacionRespuesta{}, errores.Invalido("Solo se puede descartar una cotización en espera.")
	}

	cotizacion := fila.Cotizacion
	cierre := net.Ahora()
	cotizacion.Estado = CotizacionDescartada
	cotizacion.MotivoDescarte = &motivo
	cotizacion.FechaCierre = &cierre
	if u := models.UsuarioActual(ctx); u != nil {
		uid := u.ID
		cotizacion.CerradaPorId = &uid
	}
	if err := model.Save(ctx, &cotizacion); err != nil {
		return CotizacionRespuesta{}, err
	}

	resp, err := Cotizacion(ctx, id)
	if err != nil {
		return resp, err
	}
	// .NET responde con la entidad que tiene en memoria: la fecha recién puesta lleva su "Z".
	resp.FechaCierre = &cierre
	tiemporeal.Avisar("cotizaciones", "descartada", resp)
	return resp, nil
}

func cotizacionVisible(ctx context.Context, id int64) (cotizacionFila, error) {
	filas, err := db.Select[cotizacionFila](ctx, cotizacionSelect+" where c.Id = ?", id)
	if err != nil {
		return cotizacionFila{}, err
	}
	if len(filas) == 0 {
		return cotizacionFila{}, errores.NoEncontrado("No existe la cotización %d", id)
	}
	alcance, hay, err := extrasAlcanceDe(ctx, "fact.pedidos")
	if err != nil {
		return cotizacionFila{}, err
	}
	f := filas[0]
	if hay && !alcance.todos {
		suya := f.VendedorId != nil && *f.VendedorId == alcance.usuarioID
		deSuRuta := f.ClienteRutaID != nil && contiene(alcance.rutas, *f.ClienteRutaID)
		if !suya && !deSuRuta {
			return cotizacionFila{}, errores.NoEncontrado("No existe la cotización %d", id)
		}
	}
	return f, nil
}

func cotizacionMapear(ctx context.Context, filas []cotizacionFila) ([]CotizacionRespuesta, error) {
	lista := make([]CotizacionRespuesta, 0, len(filas))
	if len(filas) == 0 {
		return lista, nil
	}
	ids, atendidas := []int64{}, []int64{}
	for _, f := range filas {
		ids = append(ids, f.ID)
		if f.Estado == CotizacionAtendida {
			atendidas = append(atendidas, f.ID)
		}
	}

	type linea struct {
		models.CotizacionDetalle
		Codigo       *string      `db:"Codigo"`
		Producto     *string      `db:"Producto"`
		Presentacion *string      `db:"Presentacion"`
		Factor       *net.Decimal `db:"Factor"`
	}
	lineas, err := db.Select[linea](ctx, `select d.*, p.Codigo, p.Nombre as Producto, pp.Nombre as Presentacion,
		pp.Factor from CotizacionDetalle d
		left join Productos p on p.Id = d.ProductoId
		left join ProductoPresentaciones pp on pp.Id = d.PresentacionId
		where d.CotizacionId in (?) order by d.Id`, db.In(ids))
	if err != nil {
		return nil, err
	}
	detalle := map[int64][]CotizacionLineaRespuesta{}
	for _, l := range lineas {
		factor := net.DeEntero(1)
		if l.Factor != nil {
			factor = *l.Factor
		}
		detalle[l.CotizacionId] = append(detalle[l.CotizacionId], CotizacionLineaRespuesta{ID: l.ID,
			ProductoID: l.ProductoId, Codigo: extrasTexto(l.Codigo), Producto: extrasTexto(l.Producto),
			PresentacionID: l.PresentacionId, Presentacion: extrasTexto(l.Presentacion), Factor: factor,
			Cantidad: l.Cantidad, PrecioPresentacion: l.PrecioPresentacion, Subtotal: l.Subtotal})
	}

	type pedido struct {
		CotizacionID int64  `db:"CotizacionId"`
		ID           int64  `db:"Id"`
		Numero       string `db:"Numero"`
	}
	pedidos := map[int64]pedido{}
	if len(atendidas) > 0 {
		filasPedido, err := db.Select[pedido](ctx,
			"select CotizacionId, Id, Numero from Pedidos where CotizacionId in (?)", db.In(atendidas))
		if err != nil {
			return nil, err
		}
		for _, p := range filasPedido {
			pedidos[p.CotizacionID] = p
		}
	}

	for _, f := range filas {
		r := CotizacionRespuesta{ID: f.ID, Numero: f.Numero, Fecha: f.Fecha, Estado: f.Estado, ClienteID: f.ClienteId,
			Cliente: extrasTexto(f.ClienteNombre), ClienteDocumento: extrasTexto(f.ClienteDocumento), Ruta: f.Ruta,
			VendedorID: f.VendedorId, Vendedor: f.Vendedor, ListaPrecioID: f.ListaPrecioId, Nota: f.Nota, Total: f.Total,
			FechaCierre: f.FechaCierre, CerradaPor: f.CerradaPor, MotivoDescarte: f.MotivoDescarte,
			Detalle: detalle[f.ID]}
		if r.Detalle == nil {
			r.Detalle = []CotizacionLineaRespuesta{}
		}
		if p, ok := pedidos[f.ID]; ok {
			id, numero := p.ID, p.Numero
			r.PedidoID, r.PedidoNumero = &id, &numero
		}
		lista = append(lista, r)
	}
	return lista, nil
}

func extrasTexto(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}
