package servicios

// Ventas: pedidos, notas de venta, sus cobros y recojos (VentasService y VentasController de .NET).
//
// Un pedido Pendiente es solo una intención; confirmarlo crea la nota de venta y ahí recién sale el stock.
// Si el descuento de stock falla al crear (o editar) la nota, la nota queda guardada pero Anulada: el número
// no se pierde y el error real llega a quien la creó.
//
// API exportada para los demás módulos (Comprobantes, Devoluciones, Cotizaciones):
//
//	CrearNotaVenta(ctx, d, soloComprobante) (NotaVentaRespuesta, error) // CrearNotaVentaAsync, con su alcance
//	VentaNotaRespuesta(ctx, id, conComprobantes) (NotaVentaRespuesta, error) // MapNotaVenta sin alcance
//	VentaCargarNota(ctx, id) (VentaNota, error)                // la nota con su detalle, pagos y recojos, sin alcance
//	VentaTotalNota(ctx, id) (net.Decimal, error)               // líneas vigentes − recojos vigentes, a centavos
//	VentaSqlTotal / VentaSqlPagado                             // las mismas cuentas como subconsulta sobre "n"
//	VentaAvisarNota(ctx, accion, id)                           // el aviso "notasventa" tras el commit
//
// Ganchos que enchufan otros módulos (nil = no disponible):
//
//	VentaCrearDevolucion: lo que ActualizarNotaVentaAsync manda a IDevolucionService.CrearAsync cuando la
//	edición le quita mercadería a la venta.

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"go.laravel.com/db"

	"app/models"
	"app/permisos"
	"app/support/errores"
	"app/support/net"
	"app/tiemporeal"
)

const (
	PedidoPendiente  = "PENDIENTE"
	PedidoConfirmado = "CONFIRMADO"
	PedidoAnulado    = "ANULADO"

	CobroVerificacionPendiente  = "PENDIENTE"
	CobroVerificacionVerificado = "VERIFICADO"
	CobroVerificacionRechazado  = "RECHAZADO"

	NovedadTipoLinea  = "LINEA"
	NovedadTipoPedido = "PEDIDO"

	NovedadPendiente  = "PENDIENTE"
	NovedadRecibida   = "RECIBIDA"
	NovedadFaltante   = "FALTANTE"
	NovedadSinRetorno = "SIN_RETORNO"
	NovedadAnulada    = "ANULADA"

	CpeFactura     = "01"
	CpeBoleta      = "03"
	CpeNotaCredito = "07"
	CpeNotaDebito  = "08"
	CpeRechazado   = "RECHAZADO"
	CpeAceptado    = "ACEPTADO"

	ventaDevolucionAprobada = "APROBADA"
	ventaDespachoArmado     = "ARMADO"
	ventaCotizacionEnEspera = "EN_ESPERA"
	ventaCotizacionAtendida = "ATENDIDA"
	ventaDescuentoAnulado   = "ANULADO"
)

// VentaLineaDevolucion es una línea que la edición de una venta le quita: se registra como devolución.
type VentaLineaDevolucion struct {
	NotaVentaDetalleID int64
	Cantidad           net.Decimal
	ReingresaStock     bool
}

// VentaCrearDevolucion es IDevolucionService.CrearAsync(new DevolucionRequest { NotaVentaId, Motivo, Detalle },
// usuarioId), llamado desde ActualizarNotaVentaAsync antes de tocar la venta: si falla (por ejemplo, se
// devuelve más de lo que queda), la edición entera se corta sin haber movido nada.
var VentaCrearDevolucion func(ctx context.Context, notaVentaID int64, motivo string, lineas []VentaLineaDevolucion, usuarioID *int64) error

// ------------------------------------------------------------------ Datos

type LineaVentaDatos struct {
	ID             *int64      `json:"id"`
	ProductoID     int64       `json:"productoId"`
	PresentacionID *int64      `json:"presentacionId"`
	Cantidad       net.Decimal `json:"cantidad"`
	PrecioUnitario net.Decimal `json:"precioUnitario"`
	Anulado        bool        `json:"anulado"`
}

type PedidoDatos struct {
	ClienteID     int64             `json:"clienteId"`
	ListaPrecioID *int64            `json:"listaPrecioId"`
	Fecha         *net.Fecha        `json:"fecha"`
	Observacion   *string           `json:"observacion"`
	CondicionPago *string           `json:"condicionPago"`
	ReservaStock  bool              `json:"reservaStock"`
	AlmacenID     *int64            `json:"almacenId"`
	CotizacionID  *int64            `json:"cotizacionId"`
	Detalle       []LineaVentaDatos `json:"detalle"`
}

type LineaEntregaDatos struct {
	PedidoDetalleID int64       `json:"pedidoDetalleId"`
	Cantidad        net.Decimal `json:"cantidad"`
	MotivoID        *int64      `json:"motivoId"`
	Observacion     *string     `json:"observacion"`
}

type PagoVentaDatos struct {
	MetodoPagoID    int64       `json:"metodoPagoId"`
	Monto           net.Decimal `json:"monto"`
	NumeroOperacion *string     `json:"numeroOperacion"`
}

type RecojoDatos struct {
	ProductoID     int64       `json:"productoId"`
	PresentacionID *int64      `json:"presentacionId"`
	Cantidad       net.Decimal `json:"cantidad"`
	PrecioUnitario net.Decimal `json:"precioUnitario"`
	MotivoID       int64       `json:"motivoId"`
	Observacion    *string     `json:"observacion"`
}

type ConfirmarPedidoDatos struct {
	AlmacenID *int64              `json:"almacenId"`
	Lineas    []LineaEntregaDatos `json:"lineas"`
	Recojos   []RecojoDatos       `json:"recojos"`
	Pagos     []PagoVentaDatos    `json:"pagos"`
}

type NoEntregadoDatos struct {
	MotivoID    int64   `json:"motivoId"`
	Observacion *string `json:"observacion"`
}

type NotaVentaDatos struct {
	ClienteID     int64             `json:"clienteId"`
	AlmacenID     int64             `json:"almacenId"`
	ListaPrecioID *int64            `json:"listaPrecioId"`
	Fecha         *net.Fecha        `json:"fecha"`
	FormaPago     *string           `json:"formaPago"`
	Pagos         []PagoVentaDatos  `json:"pagos"`
	Observacion   *string           `json:"observacion"`
	Detalle       []LineaVentaDatos `json:"detalle"`
	Recojos       []RecojoDatos     `json:"recojos"`
}

type VerificarRecojoDatos struct {
	AlmacenID int64 `json:"almacenId"`
}

func (l LineaVentaDatos) problemas() []string {
	return []string{
		errores.Si(l.ProductoID <= 0, "Elige el producto"),
		errores.Si(l.Cantidad.Signo() <= 0, "La cantidad debe ser mayor que cero"),
		errores.Si(l.PrecioUnitario.Signo() <= 0, "Indica el precio de venta"),
	}
}

func (p PagoVentaDatos) problemas() []string {
	return []string{
		errores.Si(p.MetodoPagoID <= 0, "Elige el método de pago"),
		errores.Si(p.Monto.Signo() <= 0, "El monto debe ser mayor que cero"),
		errores.Si(p.NumeroOperacion != nil && largo(*p.NumeroOperacion) > 30, "El número de operación es muy largo (máx. 30)"),
	}
}

func (r RecojoDatos) problemas() []string {
	return []string{
		errores.Si(r.ProductoID <= 0, "Elige el producto a recoger"),
		errores.Si(r.Cantidad.Signo() <= 0, "La cantidad a recoger debe ser mayor que cero"),
		errores.Si(r.PrecioUnitario.Signo() <= 0, "Indica el valor de lo recogido"),
		errores.Si(r.MotivoID <= 0, "Elige el motivo del recojo"),
		catalogoMaximoNulo("Observacion", r.Observacion, 250),
	}
}

func ventaFormaValida(f *string) bool {
	return f == nil || strings.TrimSpace(*f) == "" || *f == models.PagoContado || *f == models.PagoCredito
}

func (d PedidoDatos) validar() error {
	problemas := []string{
		errores.Si(!ventaFormaValida(d.CondicionPago), "La condición de pago debe ser CONTADO o CREDITO"),
		errores.Si(d.ClienteID <= 0, "Elige el cliente"),
		catalogoMaximoNulo("Observacion", d.Observacion, 250),
	}
	if d.ReservaStock {
		problemas = append(problemas,
			errores.Si(d.AlmacenID == nil, "'Almacen Id' no debe estar vacío."),
			errores.Si(d.AlmacenID != nil && *d.AlmacenID <= 0, "Elige el almacén para reservar el stock"))
	}
	problemas = append(problemas, errores.Si(len(d.Detalle) == 0, "Agrega al menos un producto"))
	for _, l := range d.Detalle {
		problemas = append(problemas, l.problemas()...)
	}
	return errores.Validar(problemas...)
}

func (d ConfirmarPedidoDatos) validar() error {
	problemas := []string{errores.Si(d.AlmacenID != nil && *d.AlmacenID <= 0, "Elige el almacén")}
	for _, p := range d.Pagos {
		problemas = append(problemas, p.problemas()...)
	}
	for _, l := range d.Lineas {
		problemas = append(problemas,
			errores.Si(l.PedidoDetalleID <= 0, "Línea inválida"),
			errores.Si(l.Cantidad.Signo() < 0, "La cantidad no puede ser negativa"),
			errores.Si(l.Observacion != nil && largo(*l.Observacion) > 250, "La observación es muy larga (máx. 250)"))
	}
	for _, r := range d.Recojos {
		problemas = append(problemas, r.problemas()...)
	}
	return errores.Validar(problemas...)
}

func (d NoEntregadoDatos) validar() error {
	return errores.Validar(
		errores.Si(d.MotivoID <= 0, "Elige el motivo por el que no se entregó"),
		errores.Si(d.Observacion != nil && largo(*d.Observacion) > 250, "La observación es muy larga (máx. 250)"))
}

func (d NotaVentaDatos) validar() error {
	problemas := []string{
		errores.Si(d.ClienteID <= 0, "Elige el cliente"),
		errores.Si(d.AlmacenID <= 0, "Elige el almacén"),
		errores.Si(!ventaFormaValida(d.FormaPago), "Forma de pago inválida"),
	}
	for _, p := range d.Pagos {
		problemas = append(problemas, p.problemas()...)
	}
	problemas = append(problemas,
		catalogoMaximoNulo("Observacion", d.Observacion, 250),
		errores.Si(len(d.Detalle) == 0, "Agrega al menos un producto"))
	for _, l := range d.Detalle {
		problemas = append(problemas, l.problemas()...)
	}
	for _, r := range d.Recojos {
		problemas = append(problemas, r.problemas()...)
	}
	return errores.Validar(problemas...)
}

// ------------------------------------------------------------------ Respuestas

type LineaVentaRespuesta struct {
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
	PrecioUnitario        net.Decimal `json:"precioUnitario"`
	PrecioPresentacion    net.Decimal `json:"precioPresentacion"`
	Subtotal              net.Decimal `json:"subtotal"`
	AfectoIgv             bool        `json:"afectoIgv"`
	Anulado               bool        `json:"anulado"`
}

type PedidoRespuesta struct {
	ID                     int64                 `json:"id"`
	Numero                 string                `json:"numero"`
	ClienteID              int64                 `json:"clienteId"`
	Cliente                string                `json:"cliente"`
	Ruta                   *string               `json:"ruta"`
	DiaVisita              *string               `json:"diaVisita"`
	ListaPrecioID          *int64                `json:"listaPrecioId"`
	ListaPrecio            *string               `json:"listaPrecio"`
	Fecha                  net.Fecha             `json:"fecha"`
	Estado                 string                `json:"estado"`
	CondicionPago          string                `json:"condicionPago"`
	Observacion            *string               `json:"observacion"`
	Usuario                *string               `json:"usuario"`
	CotizacionID           *int64                `json:"cotizacionId"`
	CotizacionNumero       *string               `json:"cotizacionNumero"`
	UsuarioTelefono        *string               `json:"usuarioTelefono"`
	ReservaStock           bool                  `json:"reservaStock"`
	AlmacenID              *int64                `json:"almacenId"`
	Almacen                *string               `json:"almacen"`
	NotaVentaID            *int64                `json:"notaVentaId"`
	NotaVentaNumero        *string               `json:"notaVentaNumero"`
	NoEntregadoMotivo      *string               `json:"noEntregadoMotivo"`
	NoEntregadoObservacion *string               `json:"noEntregadoObservacion"`
	Total                  net.Decimal           `json:"total"`
	Detalle                []LineaVentaRespuesta `json:"detalle"`
}

type PagoVentaRespuesta struct {
	ID                 int64       `json:"id"`
	MetodoPagoID       int64       `json:"metodoPagoId"`
	MetodoPago         string      `json:"metodoPago"`
	Monto              net.Decimal `json:"monto"`
	Fecha              net.Fecha   `json:"fecha"`
	Usuario            *string     `json:"usuario"`
	Anulado            bool        `json:"anulado"`
	NumeroOperacion    *string     `json:"numeroOperacion"`
	EstadoVerificacion *string     `json:"estadoVerificacion"`
}

type NotaVentaRespuesta struct {
	ID                int64                        `json:"id"`
	Numero            string                       `json:"numero"`
	ClienteID         int64                        `json:"clienteId"`
	Cliente           string                       `json:"cliente"`
	Ruta              *string                      `json:"ruta"`
	Mercado           *string                      `json:"mercado"`
	PedidoID          *int64                       `json:"pedidoId"`
	PedidoNumero      *string                      `json:"pedidoNumero"`
	AlmacenID         int64                        `json:"almacenId"`
	Almacen           string                       `json:"almacen"`
	Fecha             net.Fecha                    `json:"fecha"`
	Estado            string                       `json:"estado"`
	FormaPago         string                       `json:"formaPago"`
	Observacion       *string                      `json:"observacion"`
	Usuario           *string                      `json:"usuario"`
	UsuarioTelefono   *string                      `json:"usuarioTelefono"`
	Total             net.Decimal                  `json:"total"`
	Detalle           []LineaVentaRespuesta        `json:"detalle"`
	OpGravada         net.Decimal                  `json:"opGravada"`
	Igv               net.Decimal                  `json:"igv"`
	OpExonerada       net.Decimal                  `json:"opExonerada"`
	Pagos             []PagoVentaRespuesta         `json:"pagos"`
	TotalPagado       net.Decimal                  `json:"totalPagado"`
	ComprobanteID     *int64                       `json:"comprobanteId"`
	ComprobanteTipo   *string                      `json:"comprobanteTipo"`
	ComprobanteNumero *string                      `json:"comprobanteNumero"`
	ComprobanteEstado *string                      `json:"comprobanteEstado"`
	NotasCredito      int                          `json:"notasCredito"`
	NotasDebito       int                          `json:"notasDebito"`
	TotalDevuelto     net.Decimal                  `json:"totalDevuelto"`
	Devoluciones      []DevolucionDeVentaRespuesta `json:"devoluciones"`
	TotalRecogido     net.Decimal                  `json:"totalRecogido"`
	Recojos           []RecojoDeVentaRespuesta     `json:"recojos"`
}

type RecojoDeVentaRespuesta struct {
	ID                   int64       `json:"id"`
	Fecha                net.Fecha   `json:"fecha"`
	ProductoID           int64       `json:"productoId"`
	Producto             string      `json:"producto"`
	Presentacion         *string     `json:"presentacion"`
	UnidadBase           string      `json:"unidadBase"`
	CantidadPresentacion net.Decimal `json:"cantidadPresentacion"`
	AlmacenID            *int64      `json:"almacenId"`
	Almacen              *string     `json:"almacen"`
	Motivo               string      `json:"motivo"`
	Observacion          *string     `json:"observacion"`
	Usuario              *string     `json:"usuario"`
	Importe              net.Decimal `json:"importe"`
	Estado               string      `json:"estado"`
	VerificadoPor        *string     `json:"verificadoPor"`
	VerificadoEn         *net.Fecha  `json:"verificadoEn"`
}

type RecojoPendienteRespuesta struct {
	ID                   int64       `json:"id" db:"Id"`
	Fecha                net.Fecha   `json:"fecha" db:"Fecha"`
	NotaVentaID          int64       `json:"notaVentaId" db:"NotaVentaId"`
	NotaVenta            string      `json:"notaVenta" db:"NotaVenta"`
	Cliente              string      `json:"cliente" db:"Cliente"`
	ProductoID           int64       `json:"productoId" db:"ProductoId"`
	Producto             string      `json:"producto" db:"Producto"`
	Presentacion         *string     `json:"presentacion" db:"Presentacion"`
	UnidadBase           string      `json:"unidadBase" db:"UnidadBase"`
	CantidadPresentacion net.Decimal `json:"cantidadPresentacion" db:"CantidadPresentacion"`
	Motivo               string      `json:"motivo" db:"Motivo"`
	Observacion          *string     `json:"observacion" db:"Observacion"`
	Usuario              *string     `json:"usuario" db:"Usuario"`
	Importe              net.Decimal `json:"importe" db:"Importe"`
}

type DevolucionDeVentaRespuesta struct {
	ID            int64                    `json:"id"`
	Numero        string                   `json:"numero"`
	Fecha         net.Fecha                `json:"fecha"`
	Estado        string                   `json:"estado"`
	Motivo        *string                  `json:"motivo"`
	MotivoRechazo *string                  `json:"motivoRechazo"`
	Usuario       *string                  `json:"usuario"`
	AprobadoPor   *string                  `json:"aprobadoPor"`
	Total         net.Decimal              `json:"total"`
	Detalle       []LineaDevueltaRespuesta `json:"detalle"`
}

type LineaDevueltaRespuesta struct {
	NotaVentaDetalleID int64       `json:"notaVentaDetalleId"`
	Producto           string      `json:"producto"`
	Cantidad           net.Decimal `json:"cantidad"`
	Unidad             string      `json:"unidad"`
	Importe            net.Decimal `json:"importe"`
}

type NotaVentaFila struct {
	ID                int64       `json:"id" db:"Id"`
	Numero            string      `json:"numero" db:"Numero"`
	ClienteID         int64       `json:"clienteId" db:"ClienteId"`
	Cliente           string      `json:"cliente" db:"Cliente"`
	Ruta              *string     `json:"ruta" db:"Ruta"`
	Mercado           *string     `json:"mercado" db:"Mercado"`
	PedidoID          *int64      `json:"pedidoId" db:"PedidoId"`
	PedidoNumero      *string     `json:"pedidoNumero" db:"PedidoNumero"`
	Fecha             net.Fecha   `json:"fecha" db:"Fecha"`
	Estado            string      `json:"estado" db:"Estado"`
	FormaPago         string      `json:"formaPago" db:"FormaPago"`
	Usuario           *string     `json:"usuario" db:"Usuario"`
	Total             net.Decimal `json:"total" db:"Total"`
	TotalPagado       net.Decimal `json:"totalPagado" db:"TotalPagado"`
	ComprobanteID     *int64      `json:"comprobanteId" db:"ComprobanteId"`
	ComprobanteTipo   *string     `json:"comprobanteTipo" db:"ComprobanteTipo"`
	ComprobanteNumero *string     `json:"comprobanteNumero" db:"ComprobanteNumero"`
	ComprobanteEstado *string     `json:"comprobanteEstado" db:"ComprobanteEstado"`
	NotasCredito      int         `json:"notasCredito" db:"NotasCredito"`
	NotasDebito       int         `json:"notasDebito" db:"NotasDebito"`
}

type PedidoFila struct {
	ID                     int64       `json:"id" db:"Id"`
	Numero                 string      `json:"numero" db:"Numero"`
	ClienteID              int64       `json:"clienteId" db:"ClienteId"`
	Cliente                string      `json:"cliente" db:"Cliente"`
	Ruta                   *string     `json:"ruta" db:"Ruta"`
	DiaVisita              *string     `json:"diaVisita" db:"DiaVisita"`
	Fecha                  net.Fecha   `json:"fecha" db:"Fecha"`
	Estado                 string      `json:"estado" db:"Estado"`
	CondicionPago          string      `json:"condicionPago" db:"CondicionPago"`
	Usuario                *string     `json:"usuario" db:"Usuario"`
	ReservaStock           bool        `json:"reservaStock" db:"ReservaStock"`
	AlmacenID              *int64      `json:"almacenId" db:"AlmacenId"`
	Almacen                *string     `json:"almacen" db:"Almacen"`
	NotaVentaID            *int64      `json:"notaVentaId" db:"NotaVentaId"`
	NotaVentaNumero        *string     `json:"notaVentaNumero" db:"NotaVentaNumero"`
	NoEntregadoMotivo      *string     `json:"noEntregadoMotivo" db:"-"`
	NoEntregadoObservacion *string     `json:"noEntregadoObservacion" db:"-"`
	Total                  net.Decimal `json:"total" db:"Total"`
}

type OpcionesFiltroVentas struct {
	Clientes []string `json:"clientes"`
	Rutas    []string `json:"rutas"`
	Mercados []string `json:"mercados"`
}

type ResumenPedidos struct {
	Total       int `json:"total" db:"Total"`
	Pendientes  int `json:"pendientes" db:"Pendientes"`
	Confirmados int `json:"confirmados" db:"Confirmados"`
}

type ResumenNotasVenta struct {
	Total        int         `json:"total"`
	Confirmadas  int         `json:"confirmadas"`
	TotalVendido net.Decimal `json:"totalVendido"`
	Vendedores   []string    `json:"vendedores"`
}

// ------------------------------------------------------------------ Alcance

// ventaAlcance es AlcanceFiltro: hasta dónde ve quien pide. nil = sin restricción (todos, o sin usuario).
type ventaAlcance struct {
	propios   bool
	usuarioID int64
	rutas     []int64
}

func ventaAlcanceDe(ctx context.Context, submodulo string) (*ventaAlcance, error) {
	u := models.UsuarioActual(ctx)
	if u == nil {
		return nil, nil
	}
	alcance, err := permisos.Alcance(ctx, u.ID, submodulo)
	if err != nil || alcance == permisos.AlcanceTodos {
		return nil, err
	}
	rutas, err := clienteRutasDe(ctx, u.ID)
	if err != nil {
		return nil, err
	}
	return &ventaAlcance{propios: alcance == permisos.AlcancePropios, usuarioID: u.ID, rutas: rutas}, nil
}

// filtro es el "Acotar" de VentasRepository: "propios" ve lo que registró; "mis clientes" eso y lo de los
// clientes de sus rutas. t es el alias de la tabla (Pedidos o NotasVenta) y cl el del cliente.
func (a *ventaAlcance) filtro(t, cl string) (string, []any) {
	if a == nil {
		return "1 = 1", nil
	}
	if a.propios || len(a.rutas) == 0 {
		return t + ".UsuarioId = ?", []any{a.usuarioID}
	}
	return "(" + t + ".UsuarioId = ? or " + cl + ".RutaId in (?))", []any{a.usuarioID, db.In(a.rutas)}
}

// ventaExigirClienteDeMiRuta: con alcance "mis clientes" no se le vende a un cliente ajeno, aunque se mande el
// id a mano. "Propios" limita lo que se ve y "todos" no limita nada.
func ventaExigirClienteDeMiRuta(ctx context.Context, clienteID int64, submodulo string) error {
	a, err := ventaAlcanceDe(ctx, submodulo)
	if err != nil || a == nil || a.propios {
		return err
	}
	type fila struct {
		RutaID *int64 `db:"RutaId"`
	}
	rutas, err := db.Select[fila](ctx, "select RutaId from Clientes where Id = ?", clienteID)
	if err != nil {
		return err
	}
	if len(rutas) == 0 || rutas[0].RutaID == nil || !contiene(a.rutas, *rutas[0].RutaID) {
		return errores.Prohibido("Solo puedes vender a los clientes de tus rutas")
	}
	return nil
}

// ------------------------------------------------------------------ Auxiliares

func ventaActor(ctx context.Context) *int64 { return compraActor(ctx) }

// ventaSiguienteNumero sigue el correlativo del último registro: "PD-0042" → "PD-0043".
func ventaSiguienteNumero(ctx context.Context, tabla, prefijo string) (string, error) {
	ultimos, err := db.Select[string](ctx, "select Numero from "+tabla+" order by Id desc limit 1")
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

// ventaN2 es el formato "N2" de .NET: dos decimales redondeados lejos del cero y comas de miles.
func ventaN2(d net.Decimal) string {
	texto := d.Decimal.Round(2).String()
	signo := ""
	if strings.HasPrefix(texto, "-") {
		signo, texto = "-", texto[1:]
	}
	entero, decimales, _ := strings.Cut(texto, ".")
	for len(decimales) < 2 {
		decimales += "0"
	}
	var b strings.Builder
	for i, c := range entero {
		if i > 0 && (len(entero)-i)%3 == 0 {
			b.WriteByte(',')
		}
		b.WriteRune(c)
	}
	return signo + b.String() + "." + decimales
}

// ventaTexto2 es ToString("0.00", invariante): dos decimales redondeados lejos del cero.
func ventaTexto2(d net.Decimal) string {
	texto := d.Decimal.Round(2).String()
	entero, decimales, _ := strings.Cut(texto, ".")
	for len(decimales) < 2 {
		decimales += "0"
	}
	return entero + "." + decimales
}

func ventaCero() net.Decimal { return net.DeEntero(0) }

func ventaVacio[T any](lista []T) []T {
	if lista == nil {
		return []T{}
	}
	return lista
}

// VentaAvisarNota manda el aviso "notasventa" con la nota completa una vez confirmada la transacción.
func VentaAvisarNota(ctx context.Context, accion string, id int64) error {
	return db.AfterCommit(ctx, func(ctx context.Context) error {
		nota, err := VentaNotaRespuesta(ctx, id, true)
		if err != nil {
			return nil
		}
		tiemporeal.Avisar("notasventa", accion, nota)
		return nil
	})
}
