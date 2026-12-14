package servicios

// Lo que un cliente devuelve de una venta (DevolucionService). Nace Solicitada y no mueve nada; al aprobarla
// entra la mercadería y la venta baja de importe, con lo que la deuda del cliente baja sola: el saldo se calcula
// como lo vendido menos lo devuelto menos lo pagado. No emite nota de crédito: .NET tampoco lo hacía.

import (
	"context"
	"fmt"
	"strings"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/support/errores"
	"app/support/net"
	"app/tiemporeal"
)

const (
	DevolucionSolicitada = "SOLICITADA"
	DevolucionAprobada   = "APROBADA"
	DevolucionRechazada  = "RECHAZADA"

	devClienteNotaAnulada = "ANULADA"
)

type DevolucionLineaRespuesta struct {
	ID                   int64       `json:"id"`
	NotaVentaDetalleID   int64       `json:"notaVentaDetalleId"`
	ProductoID           int64       `json:"productoId"`
	Codigo               string      `json:"codigo"`
	Producto             string      `json:"producto"`
	UnidadBase           string      `json:"unidadBase"`
	Presentacion         *string     `json:"presentacion"`
	CantidadPresentacion net.Decimal `json:"cantidadPresentacion"`
	Cantidad             net.Decimal `json:"cantidad"`
	PrecioUnitario       net.Decimal `json:"precioUnitario"`
	Importe              net.Decimal `json:"importe"`
	ReingresaStock       bool        `json:"reingresaStock"`
}

type DevolucionRespuesta struct {
	ID            int64                      `json:"id"`
	Numero        string                     `json:"numero"`
	Fecha         net.Fecha                  `json:"fecha"`
	NotaVentaID   int64                      `json:"notaVentaId"`
	NotaVenta     string                     `json:"notaVenta"`
	ClienteID     int64                      `json:"clienteId"`
	Cliente       string                     `json:"cliente"`
	AlmacenID     int64                      `json:"almacenId"`
	Almacen       string                     `json:"almacen"`
	Estado        string                     `json:"estado"`
	Motivo        *string                    `json:"motivo"`
	Observacion   *string                    `json:"observacion"`
	MotivoRechazo *string                    `json:"motivoRechazo"`
	Usuario       *string                    `json:"usuario"`
	AprobadoPor   *string                    `json:"aprobadoPor"`
	ResueltaEn    *net.Fecha                 `json:"resueltaEn"`
	Total         net.Decimal                `json:"total"`
	Detalle       []DevolucionLineaRespuesta `json:"detalle"`
}

type LineaDevolvibleRespuesta struct {
	NotaVentaDetalleID int64       `json:"notaVentaDetalleId"`
	ProductoID         int64       `json:"productoId"`
	Codigo             string      `json:"codigo"`
	Producto           string      `json:"producto"`
	UnidadBase         string      `json:"unidadBase"`
	Presentacion       *string     `json:"presentacion"`
	Vendida            net.Decimal `json:"vendida"`
	Devuelta           net.Decimal `json:"devuelta"`
	Disponible         net.Decimal `json:"disponible"`
	PrecioUnitario     net.Decimal `json:"precioUnitario"`
}

type ResumenDevolucionesRespuesta struct {
	Total       int         `json:"total"`
	Solicitadas int         `json:"solicitadas"`
	Aprobadas   int         `json:"aprobadas"`
	Importe     net.Decimal `json:"importe"`
}

type DevolucionRechazo struct {
	Motivo string `json:"motivo"`
}

// DevolucionDatos es DevolucionRequest. Ningún endpoint del panel crea devoluciones (en .NET tampoco):
// CrearDevolucionCliente queda para quien las registre (la app del repartidor) y para las pruebas.
type DevolucionDatos struct {
	NotaVentaID int64                  `json:"notaVentaId"`
	Motivo      *string                `json:"motivo"`
	Observacion *string                `json:"observacion"`
	Detalle     []DevolucionLineaDatos `json:"detalle"`
}

type DevolucionLineaDatos struct {
	NotaVentaDetalleID int64       `json:"notaVentaDetalleId"`
	Cantidad           net.Decimal `json:"cantidad"`
	ReingresaStock     *bool       `json:"reingresaStock"`
}

type devClienteFila struct {
	models.Devolucion
	NotaVenta   *string `db:"NotaVentaNumero"`
	ClienteID   *int64  `db:"ClienteId"`
	Cliente     *string `db:"Cliente"`
	Almacen     *string `db:"Almacen"`
	Usuario     *string `db:"Usuario"`
	AprobadoPor *string `db:"AprobadoPor"`
}

const devClienteSelect = `select d.*, n.Numero as NotaVentaNumero, n.ClienteId, c.Nombre as Cliente, a.Nombre as Almacen,
	u.Nombre as Usuario, ap.Nombre as AprobadoPor
	from Devoluciones d
	left join NotasVenta n on n.Id = d.NotaVentaId
	left join Clientes c on c.Id = n.ClienteId
	left join Almacenes a on a.Id = d.AlmacenId
	left join Usuarios u on u.Id = d.UsuarioId
	left join Usuarios ap on ap.Id = d.AprobadoPorId`

// DevolucionesCliente sin rango (lo que pide la app) son las 300 más recientes; con rango no se corta nada y las
// pendientes salen siempre, aunque sean viejas: son las que hay que resolver.
func DevolucionesCliente(ctx context.Context, estado *string, desde, hasta *time.Time) ([]DevolucionRespuesta, error) {
	where, args := "1 = 1", []any{}
	if estado != nil {
		where, args = where+" and d.Estado = ?", append(args, *estado)
	}
	limite := ""
	if desde == nil && hasta == nil {
		limite = " limit 300"
	} else {
		inicio, fin := inventarioRangoUtc(desde, hasta)
		where, args = where+" and ((d.Fecha >= ? and d.Fecha < ?) or d.Estado = ?)",
			append(args, inicio, fin, DevolucionSolicitada)
	}
	filas, err := db.Select[devClienteFila](ctx, devClienteSelect+" where "+where+" order by d.Fecha desc, d.Id desc"+limite, args...)
	if err != nil {
		return nil, err
	}
	return devClienteMapear(ctx, filas)
}

func DevolucionCliente(ctx context.Context, id int64) (DevolucionRespuesta, error) {
	filas, err := db.Select[devClienteFila](ctx, devClienteSelect+" where d.Id = ?", id)
	if err != nil {
		return DevolucionRespuesta{}, err
	}
	if len(filas) == 0 {
		return DevolucionRespuesta{}, errores.NoEncontrado("No existe la devolución %d", id)
	}
	lista, err := devClienteMapear(ctx, filas)
	if err != nil {
		return DevolucionRespuesta{}, err
	}
	return lista[0], nil
}

// ResumenDevolucionesCliente: contado y sumado en la base.
func ResumenDevolucionesCliente(ctx context.Context) (ResumenDevolucionesRespuesta, error) {
	type porEstado struct {
		Estado   string `db:"Estado"`
		Cantidad int    `db:"Cantidad"`
	}
	filas, err := db.Select[porEstado](ctx, "select Estado, count(*) as Cantidad from Devoluciones group by Estado")
	if err != nil {
		return ResumenDevolucionesRespuesta{}, err
	}
	var r ResumenDevolucionesRespuesta
	for _, f := range filas {
		r.Total += f.Cantidad
		switch f.Estado {
		case DevolucionSolicitada:
			r.Solicitadas = f.Cantidad
		case DevolucionAprobada:
			r.Aprobadas = f.Cantidad
		}
	}
	type suma struct {
		Importe *net.Decimal `db:"Importe"`
	}
	importe, err := db.SelectOne[suma](ctx, `select coalesce(sum(l.Cantidad * l.PrecioUnitario), 0) as Importe from DevolucionDetalles l
		join Devoluciones d on d.Id = l.DevolucionId where d.Estado = ?`, DevolucionAprobada)
	if err != nil {
		return r, err
	}
	r.Importe = net.DeEntero(0)
	if importe.Importe != nil {
		r.Importe = *importe.Importe
	}
	return r, nil
}

type devClienteLineaVenta struct {
	models.NotaVentaDetalle
	Codigo       *string `db:"Codigo"`
	Producto     *string `db:"Producto"`
	UnidadBase   *string `db:"UnidadBase"`
	Presentacion *string `db:"Presentacion"`
}

// DevolvibleDeVenta es lo que aún se puede devolver de cada línea viva de una venta, en su presentación.
func DevolvibleDeVenta(ctx context.Context, notaVentaID int64) ([]LineaDevolvibleRespuesta, error) {
	if err := devClienteExigirVenta(ctx, notaVentaID); err != nil {
		return nil, err
	}
	lineas, err := db.Select[devClienteLineaVenta](ctx, `select l.*, p.Codigo, p.Nombre as Producto,
		u.Codigo as UnidadBase, pp.Nombre as Presentacion
		from NotaVentaDetalle l
		left join Productos p on p.Id = l.ProductoId
		left join UnidadesMedida u on u.Id = p.UnidadBaseId
		left join ProductoPresentaciones pp on pp.Id = l.PresentacionId
		where l.NotaVentaId = ? and l.Anulado = 0 order by l.Id`, notaVentaID)
	if err != nil {
		return nil, err
	}
	devueltas, err := devClientePendientes(ctx, notaVentaID)
	if err != nil {
		return nil, err
	}
	lista := make([]LineaDevolvibleRespuesta, 0, len(lineas))
	for _, l := range lineas {
		devuelta, ok := devueltas[l.ID]
		if !ok {
			devuelta = net.DeEntero(0)
		}
		factor := devClienteFactor(l.NotaVentaDetalle)
		enPresentacion := devuelta
		if factor.Signo() > 0 {
			enPresentacion = compraDividir(devuelta, factor)
		}
		lista = append(lista, LineaDevolvibleRespuesta{NotaVentaDetalleID: l.ID, ProductoID: l.ProductoId,
			Codigo: extrasTexto(l.Codigo), Producto: extrasTexto(l.Producto), UnidadBase: extrasTexto(l.UnidadBase),
			Presentacion: l.Presentacion, Vendida: l.CantidadPresentacion, Devuelta: enPresentacion,
			Disponible: l.CantidadPresentacion.Menos(enPresentacion), PrecioUnitario: l.PrecioUnitario.Por(factor)})
	}
	return lista, nil
}

// CrearDevolucionCliente registra la solicitud. No se puede devolver más de lo vendido, contando también lo
// que espera aprobación: si no, dos solicitudes por el total harían entrar el doble de lo que salió.
func CrearDevolucionCliente(ctx context.Context, d DevolucionDatos) (DevolucionRespuesta, error) {
	if err := devClienteExigirVenta(ctx, d.NotaVentaID); err != nil {
		return DevolucionRespuesta{}, err
	}
	nota, err := db.SelectOne[models.NotaVenta](ctx, "select * from NotasVenta where Id = ?", d.NotaVentaID)
	if err != nil {
		return DevolucionRespuesta{}, err
	}
	pedidas := []DevolucionLineaDatos{}
	for _, l := range d.Detalle {
		if l.Cantidad.Signo() > 0 {
			pedidas = append(pedidas, l)
		}
	}
	if len(pedidas) == 0 {
		return DevolucionRespuesta{}, errores.Invalido("Marca al menos una línea para devolver")
	}
	ventas, err := db.Select[models.NotaVentaDetalle](ctx, "select * from NotaVentaDetalle where NotaVentaId = ?", nota.ID)
	if err != nil {
		return DevolucionRespuesta{}, err
	}
	devueltas, err := devClientePendientes(ctx, nota.ID)
	if err != nil {
		return DevolucionRespuesta{}, err
	}

	var uid *int64
	if u := models.UsuarioActual(ctx); u != nil {
		id := u.ID
		uid = &id
	}
	devolucion := models.Devolucion{NotaVentaId: nota.ID, AlmacenId: nota.AlmacenId, Fecha: net.Ahora(),
		Estado: DevolucionSolicitada, Motivo: devClienteLimpiar(d.Motivo), Observacion: devClienteLimpiar(d.Observacion),
		UsuarioId: uid}
	detalle := []models.DevolucionDetalle{}
	tolerancia := net.D("0.0001")
	for _, l := range pedidas {
		var venta *models.NotaVentaDetalle
		for i := range ventas {
			if ventas[i].ID == l.NotaVentaDetalleID && !ventas[i].Anulado {
				venta = &ventas[i]
				break
			}
		}
		if venta == nil {
			return DevolucionRespuesta{}, errores.Invalido("Una de las líneas no pertenece a esta venta.")
		}
		factor := devClienteFactor(*venta)
		base := l.Cantidad.Por(factor)
		ya, ok := devueltas[venta.ID]
		if !ok {
			ya = net.DeEntero(0)
		}
		if base.Mas(ya).Cmp(venta.Cantidad.Mas(tolerancia).Decimal) > 0 {
			divisor := factor
			if divisor.Signo() <= 0 {
				divisor = net.DeEntero(1)
			}
			resto := compraDividir(venta.Cantidad.Menos(ya), divisor)
			return DevolucionRespuesta{}, errores.Invalido("De esa línea solo quedan %s por devolver.", devClienteCuatro(resto))
		}
		reingresa := l.ReingresaStock == nil || *l.ReingresaStock
		detalle = append(detalle, models.DevolucionDetalle{NotaVentaDetalleId: venta.ID, CantidadPresentacion: l.Cantidad,
			Cantidad: base, PrecioUnitario: venta.PrecioUnitario, ReingresaStock: reingresa})
	}

	err = db.Transaction(ctx, func(ctx context.Context) error {
		numero, err := devClienteSiguienteNumero(ctx)
		if err != nil {
			return err
		}
		devolucion.Numero = numero
		if err := model.Create(ctx, &devolucion); err != nil {
			return err
		}
		for i := range detalle {
			detalle[i].DevolucionId = devolucion.ID
			if err := model.Create(ctx, &detalle[i]); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return DevolucionRespuesta{}, err
	}
	creada, err := DevolucionCliente(ctx, devolucion.ID)
	if err != nil {
		return creada, err
	}
	creada.Fecha = devolucion.Fecha
	tiemporeal.Avisar("devoluciones", "creada", creada)
	return creada, nil
}

// AprobarDevolucionCliente mete la mercadería al almacén y deja la venta con lo que el cliente NO devolvió. Lo
// vendido originalmente no se pierde: vive en la devolución. Todo o nada.
func AprobarDevolucionCliente(ctx context.Context, id int64) (DevolucionRespuesta, error) {
	devolucion, err := devClientePendiente(ctx, id)
	if err != nil {
		return DevolucionRespuesta{}, err
	}
	uid := devClienteUsuario(ctx)
	resuelta := net.Ahora()

	err = db.Transaction(ctx, func(ctx context.Context) error {
		detalle, err := db.Select[models.DevolucionDetalle](ctx,
			"select * from DevolucionDetalles where DevolucionId = ? order by Id", id)
		if err != nil {
			return err
		}
		lineas := make([]LineaDevolucionCliente, 0, len(detalle))
		for _, l := range detalle {
			venta, err := db.SelectOne[models.NotaVentaDetalle](ctx, "select * from NotaVentaDetalle where Id = ?", l.NotaVentaDetalleId)
			if err != nil {
				return err
			}
			lineas = append(lineas, LineaDevolucionCliente{Detalle: l, Venta: &venta})
		}

		documento, err := InventarioDevolucionCliente(ctx, devolucion, lineas, uid)
		if err != nil {
			return err
		}
		devolucion.Estado = DevolucionAprobada
		devolucion.AprobadoPorId = uid
		devolucion.ResueltaEn = &resuelta
		devolucion.DocumentoInventarioId = &documento.ID
		if err := model.Save(ctx, &devolucion); err != nil {
			return err
		}

		tolerancia := net.D("0.0001")
		for _, l := range lineas {
			venta := *l.Venta
			factor := devClienteFactor(venta)
			venta.Cantidad = venta.Cantidad.Menos(l.Detalle.Cantidad)
			if venta.Cantidad.Signo() < 0 {
				venta.Cantidad = net.DeEntero(0)
			}
			venta.CantidadPresentacion = net.DeEntero(0)
			if factor.Signo() > 0 {
				venta.CantidadPresentacion = InventarioDividir(venta.Cantidad, factor).Redondear(4)
			}
			// Sin nada, la línea se anula en vez de borrarse: queda el rastro de que ese producto estuvo en la venta.
			if venta.Cantidad.Cmp(tolerancia.Decimal) <= 0 {
				venta.Anulado = true
			}
			if err := model.Save(ctx, &venta); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return DevolucionRespuesta{}, err
	}

	aprobada, err := DevolucionCliente(ctx, id)
	if err != nil {
		return aprobada, err
	}
	aprobada.ResueltaEn = &resuelta
	tiemporeal.Avisar("devoluciones", "aprobada", aprobada)
	// La deuda del cliente baja al aprobarse: las cuentas por cobrar tienen que enterarse.
	tiemporeal.Avisar("notasventa", "actualizada", struct {
		ID int64 `json:"id"`
	}{devolucion.NotaVentaId})
	return aprobada, nil
}

func RechazarDevolucionCliente(ctx context.Context, id int64, d DevolucionRechazo) (DevolucionRespuesta, error) {
	if strings.TrimSpace(d.Motivo) == "" {
		return DevolucionRespuesta{}, errores.Invalido("Di por qué se rechaza: sin motivo nadie puede explicarlo después.")
	}
	devolucion, err := devClientePendiente(ctx, id)
	if err != nil {
		return DevolucionRespuesta{}, err
	}
	motivo := strings.TrimSpace(d.Motivo)
	resuelta := net.Ahora()
	devolucion.Estado = DevolucionRechazada
	devolucion.MotivoRechazo = &motivo
	devolucion.AprobadoPorId = devClienteUsuario(ctx)
	devolucion.ResueltaEn = &resuelta
	if err := model.Save(ctx, &devolucion); err != nil {
		return DevolucionRespuesta{}, err
	}
	rechazada, err := DevolucionCliente(ctx, id)
	if err != nil {
		return rechazada, err
	}
	rechazada.ResueltaEn = &resuelta
	tiemporeal.Avisar("devoluciones", "rechazada", rechazada)
	return rechazada, nil
}

func devClientePendiente(ctx context.Context, id int64) (models.Devolucion, error) {
	filas, err := db.Select[models.Devolucion](ctx, "select * from Devoluciones where Id = ?", id)
	if err != nil {
		return models.Devolucion{}, err
	}
	if len(filas) == 0 {
		return models.Devolucion{}, errores.NoEncontrado("No existe la devolución %d", id)
	}
	d := filas[0]
	if d.Estado != DevolucionSolicitada {
		if d.Estado == DevolucionAprobada {
			return d, errores.Invalido("Esta devolución ya fue aprobada.")
		}
		return d, errores.Invalido("Esta devolución ya fue rechazada.")
	}
	return d, nil
}

func devClienteExigirVenta(ctx context.Context, notaVentaID int64) error {
	estados, err := db.Select[string](ctx, "select Estado from NotasVenta where Id = ?", notaVentaID)
	if err != nil {
		return err
	}
	if len(estados) == 0 {
		return errores.NoEncontrado("No existe la nota de venta %d", notaVentaID)
	}
	if estados[0] == devClienteNotaAnulada {
		return errores.Invalido("Esta venta está anulada: no hay nada que devolver.")
	}
	return nil
}

// devClientePendientes es lo que espera aprobación de cada línea, en unidad base. Lo aprobado ya se le descontó
// a la línea de la venta: contarlo aquí lo restaría dos veces.
func devClientePendientes(ctx context.Context, notaVentaID int64) (map[int64]net.Decimal, error) {
	type fila struct {
		LineaID  int64       `db:"NotaVentaDetalleId"`
		Cantidad net.Decimal `db:"Cantidad"`
	}
	filas, err := db.Select[fila](ctx, `select l.NotaVentaDetalleId, sum(l.Cantidad) as Cantidad
		from DevolucionDetalles l join Devoluciones d on d.Id = l.DevolucionId
		where d.NotaVentaId = ? and d.Estado = ? group by l.NotaVentaDetalleId`, notaVentaID, DevolucionSolicitada)
	if err != nil {
		return nil, err
	}
	m := map[int64]net.Decimal{}
	for _, f := range filas {
		m[f.LineaID] = f.Cantidad
	}
	return m, nil
}

// devClienteFactor pasa la presentación a unidad base: lo que la línea guardó al venderse.
func devClienteFactor(l models.NotaVentaDetalle) net.Decimal {
	if l.CantidadPresentacion.Signo() > 0 {
		return compraDividir(l.Cantidad, l.CantidadPresentacion)
	}
	return net.DeEntero(1)
}

func devClienteSiguienteNumero(ctx context.Context) (string, error) {
	numeros, err := db.Select[string](ctx, "select Numero from Devoluciones order by Id desc limit 1")
	if err != nil {
		return "", err
	}
	correlativo := 1
	if len(numeros) > 0 {
		partes := strings.Split(numeros[0], "-")
		var n int
		if _, err := fmt.Sscanf(partes[len(partes)-1], "%d", &n); err == nil {
			correlativo = n + 1
		}
	}
	return fmt.Sprintf("DV-%04d", correlativo), nil
}

func devClienteUsuario(ctx context.Context) *int64 {
	if u := models.UsuarioActual(ctx); u != nil {
		id := u.ID
		return &id
	}
	return nil
}

func devClienteLimpiar(s *string) *string {
	if s == nil || strings.TrimSpace(*s) == "" {
		return nil
	}
	t := strings.TrimSpace(*s)
	return &t
}

// devClienteCuatro es el formato "0.####" de .NET: hasta cuatro decimales, sin ceros sobrantes.
func devClienteCuatro(d net.Decimal) string {
	s := d.Redondear(4).Round(4).String()
	if strings.Contains(s, ".") {
		s = strings.TrimRight(strings.TrimRight(s, "0"), ".")
	}
	return s
}

func devClienteMapear(ctx context.Context, filas []devClienteFila) ([]DevolucionRespuesta, error) {
	lista := make([]DevolucionRespuesta, 0, len(filas))
	if len(filas) == 0 {
		return lista, nil
	}
	ids := make([]int64, 0, len(filas))
	for _, f := range filas {
		ids = append(ids, f.ID)
	}
	type linea struct {
		models.DevolucionDetalle
		ProductoID   *int64  `db:"ProductoId"`
		Codigo       *string `db:"Codigo"`
		Producto     *string `db:"Producto"`
		UnidadBase   *string `db:"UnidadBase"`
		Presentacion *string `db:"Presentacion"`
	}
	lineas, err := db.Select[linea](ctx, `select l.*, v.ProductoId, p.Codigo, p.Nombre as Producto,
		u.Codigo as UnidadBase, pp.Nombre as Presentacion
		from DevolucionDetalles l
		left join NotaVentaDetalle v on v.Id = l.NotaVentaDetalleId
		left join Productos p on p.Id = v.ProductoId
		left join UnidadesMedida u on u.Id = p.UnidadBaseId
		left join ProductoPresentaciones pp on pp.Id = v.PresentacionId
		where l.DevolucionId in (?) order by l.Id`, db.In(ids))
	if err != nil {
		return nil, err
	}
	detalle := map[int64][]DevolucionLineaRespuesta{}
	for _, l := range lineas {
		var productoID int64
		if l.ProductoID != nil {
			productoID = *l.ProductoID
		}
		detalle[l.DevolucionId] = append(detalle[l.DevolucionId], DevolucionLineaRespuesta{ID: l.ID,
			NotaVentaDetalleID: l.NotaVentaDetalleId, ProductoID: productoID, Codigo: extrasTexto(l.Codigo),
			Producto: extrasTexto(l.Producto), UnidadBase: extrasTexto(l.UnidadBase), Presentacion: l.Presentacion,
			CantidadPresentacion: l.CantidadPresentacion, Cantidad: l.Cantidad, PrecioUnitario: l.PrecioUnitario,
			Importe: l.Cantidad.Por(l.PrecioUnitario), ReingresaStock: l.ReingresaStock})
	}
	for _, f := range filas {
		var clienteID int64
		if f.ClienteID != nil {
			clienteID = *f.ClienteID
		}
		r := DevolucionRespuesta{ID: f.ID, Numero: f.Numero, Fecha: f.Fecha, NotaVentaID: f.NotaVentaId,
			NotaVenta: extrasTexto(f.NotaVenta), ClienteID: clienteID, Cliente: extrasTexto(f.Cliente), AlmacenID: f.AlmacenId,
			Almacen: extrasTexto(f.Almacen), Estado: f.Estado, Motivo: f.Motivo, Observacion: f.Observacion,
			MotivoRechazo: f.MotivoRechazo, Usuario: f.Usuario, AprobadoPor: f.AprobadoPor, ResueltaEn: f.ResueltaEn,
			Total: net.DeEntero(0), Detalle: detalle[f.ID]}
		if r.Detalle == nil {
			r.Detalle = []DevolucionLineaRespuesta{}
		}
		for _, l := range r.Detalle {
			r.Total = r.Total.Mas(l.Importe)
		}
		lista = append(lista, r)
	}
	return lista, nil
}
