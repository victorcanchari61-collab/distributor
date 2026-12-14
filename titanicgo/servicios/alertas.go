package servicios

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"time"

	"go.laravel.com/db"

	"app/models"
	"app/permisos"
	"app/support/net"
	"app/support/zona"
)

// Alertas junta lo que ya calculan Inventario, Compras, Ventas, Flota, Accesos y el CRM y arma la lista de lo
// que conviene mirar (AlertasService en .NET). No tiene tabla: se calcula al vuelo, así nunca queda
// desactualizada ni hay que marcarla como leída. Cada tipo tiene su umbral fijo.

const (
	alertaDiasPorVencer       = 30
	alertaDiasCompraPendiente = 5
	alertaDiasCredito         = 15
	alertaDiasReserva         = 3
	alertaHorasRepuesto       = 48
	alertaDiasProductoNuevo   = 7
	alertaDiasRespuesta       = 7
	alertaDiasAvisoFlota      = 30
	alertaTope                = 20

	alertaCritica     = "CRITICA"
	alertaAdvertencia = "ADVERTENCIA"
	alertaInfo        = "INFO"
)

type AlertaRespuesta struct {
	ID        string     `json:"id"`
	Tipo      string     `json:"tipo"`
	Severidad string     `json:"severidad"`
	Titulo    string     `json:"titulo"`
	Detalle   string     `json:"detalle"`
	Ruta      *string    `json:"ruta"`
	Fecha     *net.Fecha `json:"fecha"`
}

// Alertas son las de quien pregunta: las del negocio para todos y, además, las que dependen de sus permisos.
// Crítica primero, luego advertencia y al final las buenas noticias; dentro de cada una, lo más reciente arriba.
func Alertas(ctx context.Context) ([]AlertaRespuesta, error) {
	var usuarioID *int64
	if u := models.UsuarioActual(ctx); u != nil {
		usuarioID = &u.ID
	}
	ahora := time.Now().UTC()

	fuentes := []func() ([]AlertaRespuesta, error){
		func() ([]AlertaRespuesta, error) { return alertasStockBajo(ctx) },
		func() ([]AlertaRespuesta, error) { return alertasLotes(ctx, ahora) },
		func() ([]AlertaRespuesta, error) { return alertasComprasPendientes(ctx, ahora) },
		func() ([]AlertaRespuesta, error) { return alertasCreditos(ctx, ahora) },
		func() ([]AlertaRespuesta, error) { return alertasReservas(ctx, ahora) },
		func() ([]AlertaRespuesta, error) { return alertasStockRepuesto(ctx, ahora) },
		func() ([]AlertaRespuesta, error) { return alertasVehiculos(ctx, ahora) },
		func() ([]AlertaRespuesta, error) { return alertasLicencias(ctx, ahora) },
		func() ([]AlertaRespuesta, error) { return alertasSolicitudesAcceso(ctx, usuarioID) },
		func() ([]AlertaRespuesta, error) { return alertasSeguimiento(ctx, usuarioID, ahora) },
		func() ([]AlertaRespuesta, error) { return alertasSolicitudesCompra(ctx, usuarioID, ahora) },
	}
	alertas := []AlertaRespuesta{}
	for _, fuente := range fuentes {
		lista, err := fuente()
		if err != nil {
			return nil, err
		}
		alertas = append(alertas, lista...)
	}

	slices.SortStableFunc(alertas, func(a, b AlertaRespuesta) int {
		if d := alertaPeso(a.Severidad) - alertaPeso(b.Severidad); d != 0 {
			return d
		}
		return -alertaCompararFecha(a.Fecha, b.Fecha)
	})
	return alertas, nil
}

func alertaPeso(severidad string) int {
	switch severidad {
	case alertaCritica:
		return 0
	case alertaAdvertencia:
		return 1
	}
	return 2
}

// alertaCompararFecha ordena como un DateTime? de .NET: sin fecha va antes que cualquier fecha.
func alertaCompararFecha(a, b *net.Fecha) int {
	switch {
	case a == nil && b == nil:
		return 0
	case a == nil:
		return -1
	case b == nil:
		return 1
	}
	return a.Compare(b.Time)
}

// ------------------------------------------------------------- Inventario

// alertasStockBajo: los productos que ya recibieron mercadería y quedaron en su mínimo o por debajo.
func alertasStockBajo(ctx context.Context) ([]AlertaRespuesta, error) {
	type fila struct {
		ID          int64       `db:"Id"`
		Nombre      string      `db:"Nombre"`
		Unidad      *string     `db:"Unidad"`
		StockMinimo net.Decimal `db:"StockMinimo"`
		Stock       net.Decimal `db:"Stock"`
	}
	filas, err := db.Select[fila](ctx, `select p.Id, p.Nombre, u.Codigo as Unidad, p.StockMinimo,
		coalesce((select sum(c.CantidadDisponible) from CapasCosto c where c.ProductoId = p.Id and c.CantidadDisponible > 0), 0) as Stock
		from Productos p left join UnidadesMedida u on u.Id = p.UnidadBaseId
		where p.ControlaStock = 1 and exists (select 1 from CapasCosto c where c.ProductoId = p.Id)
		order by p.Id`)
	if err != nil {
		return nil, err
	}
	bajos := slices.DeleteFunc(filas, func(f fila) bool {
		return !(f.StockMinimo.Sign() > 0 && f.Stock.Cmp(f.StockMinimo.Decimal) <= 0)
	})
	slices.SortStableFunc(bajos, func(a, b fila) int { return a.Stock.Cmp(b.Stock.Decimal) })

	alertas := []AlertaRespuesta{}
	for _, f := range bajos[:min(alertaTope, len(bajos))] {
		severidad, titulo := alertaAdvertencia, "Stock bajo: "+f.Nombre
		if f.Stock.Sign() <= 0 {
			severidad, titulo = alertaCritica, "Sin stock: "+f.Nombre
		}
		alertas = append(alertas, AlertaRespuesta{
			ID: fmt.Sprintf("stock-%d", f.ID), Tipo: "STOCK_BAJO", Severidad: severidad, Titulo: titulo,
			Detalle: fmt.Sprintf("%s %s disponibles, mínimo %s", alertaCantidad(f.Stock), alertaTexto(f.Unidad), alertaCantidad(f.StockMinimo)),
			Ruta:    alertaRuta("inv.stock"),
		})
	}
	return alertas, nil
}

// alertasLotes: lo que vence en los próximos días o ya venció, de lo que todavía queda.
func alertasLotes(ctx context.Context, ahora time.Time) ([]AlertaRespuesta, error) {
	type fila struct {
		ID                 int64       `db:"Id"`
		Producto           *string     `db:"Producto"`
		Unidad             *string     `db:"Unidad"`
		Almacen            *string     `db:"Almacen"`
		Lote               *string     `db:"Lote"`
		FechaVencimiento   net.Fecha   `db:"FechaVencimiento"`
		CantidadDisponible net.Decimal `db:"CantidadDisponible"`
	}
	filas, err := db.Select[fila](ctx, `select c.Id, p.Nombre as Producto, u.Codigo as Unidad, a.Nombre as Almacen, c.Lote,
		c.FechaVencimiento, c.CantidadDisponible
		from CapasCosto c left join Productos p on p.Id = c.ProductoId left join UnidadesMedida u on u.Id = p.UnidadBaseId
		left join Almacenes a on a.Id = c.AlmacenId
		where c.CantidadDisponible > 0 and c.FechaVencimiento is not null
		order by c.FechaVencimiento, c.Id`)
	if err != nil {
		return nil, err
	}
	hoy := alertaDia(ahora)
	type lote struct {
		fila
		dias int
	}
	lotes := []lote{}
	for _, f := range filas {
		if d := alertaDias(alertaDia(f.FechaVencimiento.Time), hoy); d <= alertaDiasPorVencer {
			lotes = append(lotes, lote{f, d})
		}
	}
	slices.SortStableFunc(lotes, func(a, b lote) int { return a.dias - b.dias })

	alertas := []AlertaRespuesta{}
	for _, l := range lotes[:min(alertaTope, len(lotes))] {
		producto := alertaTexto(l.Producto)
		detalle := fmt.Sprintf("%s %s en %s", alertaCantidad(l.CantidadDisponible), alertaTexto(l.Unidad), alertaTexto(l.Almacen))
		if l.Lote != nil {
			detalle += " · lote " + *l.Lote
		}
		severidad, titulo := alertaAdvertencia, "Por vencer: "+producto
		if l.dias < 0 {
			severidad, titulo = alertaCritica, "Vencido: "+producto
			detalle += fmt.Sprintf(" · venció hace %d días", -l.dias)
		} else {
			detalle += fmt.Sprintf(" · vence en %d días", l.dias)
		}
		vence := l.FechaVencimiento
		alertas = append(alertas, AlertaRespuesta{
			ID: fmt.Sprintf("lote-%d", l.ID), Tipo: "LOTE_POR_VENCER", Severidad: severidad, Titulo: titulo,
			Detalle: detalle, Ruta: alertaRuta("inv.lotes"), Fecha: &vence,
		})
	}
	return alertas, nil
}

// alertasStockRepuesto: mercadería que entró hace poco (recepción o ajuste), por producto y almacén, para que
// ventas sepa que ya puede ofrecerla, sea un producto nuevo o uno que se repuso.
func alertasStockRepuesto(ctx context.Context, ahora time.Time) ([]AlertaRespuesta, error) {
	type fila struct {
		ProductoID int64       `db:"ProductoId"`
		AlmacenID  int64       `db:"AlmacenId"`
		Producto   string      `db:"Producto"`
		Creado     net.Fecha   `db:"Creado"`
		Unidad     *string     `db:"Unidad"`
		Almacen    string      `db:"Almacen"`
		Cantidad   net.Decimal `db:"Cantidad"`
		Fecha      net.Fecha   `db:"Fecha"`
	}
	filas, err := db.Select[fila](ctx, `select m.ProductoId, m.AlmacenId, p.Nombre as Producto, p.FechaCreacion as Creado,
		u.Codigo as Unidad, a.Nombre as Almacen, m.Cantidad, m.Fecha
		from MovimientosInventario m join DocumentosInventario d on d.Id = m.DocumentoId
		join Productos p on p.Id = m.ProductoId left join UnidadesMedida u on u.Id = p.UnidadBaseId
		join Almacenes a on a.Id = m.AlmacenId
		where m.Tipo = 'ENTRADA' and m.Fecha >= ? and d.Estado = 'CONFIRMADO' and d.Tipo in ('RECEPCION', 'AJUSTE')
		order by m.Fecha desc`, ahora.Add(-alertaHorasRepuesto*time.Hour))
	if err != nil {
		return nil, err
	}

	type grupo struct {
		primera  fila
		cantidad net.Decimal
		ultima   net.Fecha
	}
	orden := []*grupo{}
	grupos := map[[2]int64]*grupo{}
	for _, f := range filas {
		clave := [2]int64{f.ProductoID, f.AlmacenID}
		g, ok := grupos[clave]
		if !ok {
			g = &grupo{primera: f, cantidad: net.DeEntero(0), ultima: f.Fecha}
			grupos[clave] = g
			orden = append(orden, g)
		}
		g.cantidad = g.cantidad.Mas(f.Cantidad)
		if f.Fecha.After(g.ultima.Time) {
			g.ultima = f.Fecha
		}
	}
	slices.SortStableFunc(orden, func(a, b *grupo) int { return b.ultima.Compare(a.ultima.Time) })

	alertas := []AlertaRespuesta{}
	for _, g := range orden[:min(alertaTope, len(orden))] {
		f := g.primera
		titulo := "Llegó stock: " + f.Producto
		if !f.Creado.Before(ahora.AddDate(0, 0, -alertaDiasProductoNuevo)) {
			titulo = "Nuevo producto: " + f.Producto
		}
		ultima := g.ultima
		alertas = append(alertas, AlertaRespuesta{
			ID: fmt.Sprintf("repuesto-%d-%d", f.ProductoID, f.AlmacenID), Tipo: "STOCK_REPUESTO", Severidad: alertaInfo,
			Titulo:  titulo,
			Detalle: fmt.Sprintf("%s %s en %s", alertaCantidad(g.cantidad), alertaTexto(f.Unidad), f.Almacen),
			Ruta:    alertaRuta("inv.stock"), Fecha: &ultima,
		})
	}
	return alertas, nil
}

// ------------------------------------------------------------- Compras y ventas

// alertasComprasPendientes: compras que hace días esperan y no llegó nada.
func alertasComprasPendientes(ctx context.Context, ahora time.Time) ([]AlertaRespuesta, error) {
	type fila struct {
		ID        int64     `db:"Id"`
		Numero    string    `db:"Numero"`
		Fecha     net.Fecha `db:"Fecha"`
		Proveedor *string   `db:"Proveedor"`
	}
	// Las 300 más recientes, como el listado de compras del que salía.
	filas, err := db.Select[fila](ctx, `select c.Id, c.Numero, c.Fecha, p.Nombre as Proveedor
		from Compras c left join Proveedores p on p.Id = c.ProveedorId
		where c.Estado = 'PENDIENTE' order by c.Fecha desc, c.Id desc limit 300`)
	if err != nil {
		return nil, err
	}
	limite := ahora.AddDate(0, 0, -alertaDiasCompraPendiente)
	viejas := slices.DeleteFunc(filas, func(f fila) bool { return f.Fecha.After(limite) })
	slices.SortStableFunc(viejas, func(a, b fila) int { return a.Fecha.Compare(b.Fecha.Time) })

	alertas := []AlertaRespuesta{}
	for _, c := range viejas[:min(alertaTope, len(viejas))] {
		fecha := c.Fecha
		alertas = append(alertas, AlertaRespuesta{
			ID: fmt.Sprintf("compra-%d", c.ID), Tipo: "COMPRA_PENDIENTE", Severidad: alertaAdvertencia,
			Titulo:  "Compra sin recibir: " + c.Numero,
			Detalle: fmt.Sprintf("%s · hace %d días", alertaTexto(c.Proveedor), alertaDiasDesde(ahora, c.Fecha.Time)),
			Ruta:    alertaRuta("compras.compras"), Fecha: &fecha,
		})
	}
	return alertas, nil
}

// alertasCreditos: ventas al crédito de hace días que todavía deben.
func alertasCreditos(ctx context.Context, ahora time.Time) ([]AlertaRespuesta, error) {
	type fila struct {
		ID        int64       `db:"Id"`
		Numero    string      `db:"Numero"`
		Fecha     net.Fecha   `db:"Fecha"`
		FormaPago string      `db:"FormaPago"`
		Cliente   *string     `db:"Cliente"`
		Total     net.Decimal `db:"Total"`
		Pagado    net.Decimal `db:"Pagado"`
	}
	// Las 300 más recientes; el total y lo pagado, como los sumaba el listado: todas las líneas y todos los pagos.
	filas, err := db.Select[fila](ctx, `select n.Id, n.Numero, n.Fecha, n.FormaPago, c.Nombre as Cliente,
		coalesce((select sum(d.Cantidad * d.PrecioUnitario) from NotaVentaDetalle d where d.NotaVentaId = n.Id), 0) as Total,
		coalesce((select sum(p.Monto) from PagoVenta p where p.NotaVentaId = n.Id), 0) as Pagado
		from NotasVenta n left join Clientes c on c.Id = n.ClienteId
		where n.Estado = ? order by n.Fecha desc, n.Id desc limit 300`, models.NotaVentaConfirmada)
	if err != nil {
		return nil, err
	}
	limite := ahora.AddDate(0, 0, -alertaDiasCredito)
	centimo := net.D("0.01")
	deben := slices.DeleteFunc(filas, func(f fila) bool {
		return f.FormaPago != models.PagoCredito || f.Fecha.After(limite) ||
			f.Pagado.Cmp(f.Total.Menos(centimo).Decimal) >= 0
	})
	slices.SortStableFunc(deben, func(a, b fila) int { return a.Fecha.Compare(b.Fecha.Time) })

	alertas := []AlertaRespuesta{}
	for _, n := range deben[:min(alertaTope, len(deben))] {
		dias := alertaDiasDesde(ahora, n.Fecha.Time)
		severidad := alertaAdvertencia
		if dias > 30 {
			severidad = alertaCritica
		}
		fecha := n.Fecha
		alertas = append(alertas, AlertaRespuesta{
			ID: fmt.Sprintf("credito-%d", n.ID), Tipo: "CREDITO_PENDIENTE", Severidad: severidad,
			Titulo: "Crédito sin cobrar: " + n.Numero,
			Detalle: fmt.Sprintf("%s · debe S/ %s · hace %d días", alertaTexto(n.Cliente),
				n.Total.Menos(n.Pagado).Round(2).String(), dias),
			Ruta: alertaRuta("fact.notaventa"), Fecha: &fecha,
		})
	}
	return alertas, nil
}

// alertasReservas: pedidos que apartan stock y llevan días sin confirmarse.
func alertasReservas(ctx context.Context, ahora time.Time) ([]AlertaRespuesta, error) {
	type fila struct {
		ID           int64     `db:"Id"`
		Numero       string    `db:"Numero"`
		Fecha        net.Fecha `db:"Fecha"`
		ReservaStock bool      `db:"ReservaStock"`
		Cliente      *string   `db:"Cliente"`
		Almacen      *string   `db:"Almacen"`
	}
	filas, err := db.Select[fila](ctx, `select p.Id, p.Numero, p.Fecha, p.ReservaStock, c.Nombre as Cliente, a.Nombre as Almacen
		from Pedidos p left join Clientes c on c.Id = p.ClienteId left join Almacenes a on a.Id = p.AlmacenId
		where p.Estado = 'PENDIENTE' order by p.Fecha desc, p.Id desc limit 300`)
	if err != nil {
		return nil, err
	}
	limite := ahora.AddDate(0, 0, -alertaDiasReserva)
	viejos := slices.DeleteFunc(filas, func(f fila) bool { return !f.ReservaStock || f.Fecha.After(limite) })
	slices.SortStableFunc(viejos, func(a, b fila) int { return a.Fecha.Compare(b.Fecha.Time) })

	alertas := []AlertaRespuesta{}
	for _, p := range viejos[:min(alertaTope, len(viejos))] {
		fecha := p.Fecha
		alertas = append(alertas, AlertaRespuesta{
			ID: fmt.Sprintf("reserva-%d", p.ID), Tipo: "RESERVA_VENCIDA", Severidad: alertaAdvertencia,
			Titulo: "Reserva de stock vieja: " + p.Numero,
			Detalle: fmt.Sprintf("%s · %s · hace %d días sin confirmar", alertaTexto(p.Cliente), alertaTexto(p.Almacen),
				alertaDiasDesde(ahora, p.Fecha.Time)),
			Ruta: alertaRuta("fact.pedidos"), Fecha: &fecha,
		})
	}
	return alertas, nil
}

// ------------------------------------------------------------- Flota

type alertaVencimiento struct {
	nombre string
	vence  net.Fecha
	dias   int
}

// alertaVencidos son los documentos vencidos o por vencer, comparados por día: un SOAT que vence hoy vale hoy.
func alertaVencidos(hoy time.Time, documentos map[string]*net.Fecha, orden []string) []alertaVencimiento {
	lista := []alertaVencimiento{}
	for _, nombre := range orden {
		vence := documentos[nombre]
		if vence == nil {
			continue
		}
		if dias := alertaDias(alertaDia(vence.Time), hoy); dias <= alertaDiasAvisoFlota {
			lista = append(lista, alertaVencimiento{nombre, *vence, dias})
		}
	}
	return lista
}

// alertaPlazo es lo accionable: "vence en 12 días" o "venció hace 3 días".
func alertaPlazo(dias int) string {
	plural := func(n int) string {
		if n == 1 {
			return ""
		}
		return "s"
	}
	switch {
	case dias < 0:
		return fmt.Sprintf("venció hace %d día%s", -dias, plural(-dias))
	case dias == 0:
		return "vence hoy"
	}
	return fmt.Sprintf("vence en %d día%s", dias, plural(dias))
}

// alertasVehiculos: SOAT, revisión técnica y permiso por vencer o vencidos, solo de los vehículos activos.
// Vencido es crítico: esa unidad no puede circular hoy.
func alertasVehiculos(ctx context.Context, ahora time.Time) ([]AlertaRespuesta, error) {
	type fila struct {
		ID                      int64      `db:"Id"`
		Placa                   string     `db:"Placa"`
		SoatVence               *net.Fecha `db:"SoatVence"`
		RevisionTecnicaVence    *net.Fecha `db:"RevisionTecnicaVence"`
		PermisoCirculacionVence *net.Fecha `db:"PermisoCirculacionVence"`
		Conductor               *string    `db:"Conductor"`
	}
	filas, err := db.Select[fila](ctx, `select v.Id, v.Placa, v.SoatVence, v.RevisionTecnicaVence, v.PermisoCirculacionVence,
		c.Nombre as Conductor from Vehiculos v left join Conductores c on c.Id = v.ConductorId
		where v.Activo = 1 order by v.Placa`)
	if err != nil {
		return nil, err
	}
	hoy := alertaDia(ahora)
	alertas := []AlertaRespuesta{}
	for _, v := range filas {
		orden := []string{"SOAT", "Revisión técnica", "Permiso de circulación"}
		documentos := map[string]*net.Fecha{orden[0]: v.SoatVence, orden[1]: v.RevisionTecnicaVence, orden[2]: v.PermisoCirculacionVence}
		for _, d := range alertaVencidos(hoy, documentos, orden) {
			severidad, titulo := alertaAdvertencia, fmt.Sprintf("%s por vencer: %s", d.nombre, v.Placa)
			if d.dias < 0 {
				severidad, titulo = alertaCritica, fmt.Sprintf("%s vencido: %s", d.nombre, v.Placa)
			}
			detalle := alertaPlazo(d.dias)
			if v.Conductor != nil {
				detalle += " · " + *v.Conductor
			}
			vence := d.vence
			alertas = append(alertas, AlertaRespuesta{
				ID: fmt.Sprintf("vehiculo-%d-%s", v.ID, d.nombre), Tipo: "DOCUMENTO_VEHICULO", Severidad: severidad,
				Titulo: titulo, Detalle: detalle, Ruta: alertaRuta("tms.flota"), Fecha: &vence,
			})
		}
	}
	return alertaPrimeras(alertas), nil
}

// alertasLicencias: licencias de conducir vencidas o por vencer de los conductores activos.
func alertasLicencias(ctx context.Context, ahora time.Time) ([]AlertaRespuesta, error) {
	type fila struct {
		ID                int64      `db:"Id"`
		Nombre            string     `db:"Nombre"`
		LicenciaCategoria *string    `db:"LicenciaCategoria"`
		LicenciaVence     *net.Fecha `db:"LicenciaVence"`
	}
	filas, err := db.Select[fila](ctx,
		"select Id, Nombre, LicenciaCategoria, LicenciaVence from Conductores where Activo = 1 order by Nombre")
	if err != nil {
		return nil, err
	}
	hoy := alertaDia(ahora)
	alertas := []AlertaRespuesta{}
	for _, c := range filas {
		for _, d := range alertaVencidos(hoy, map[string]*net.Fecha{"Licencia": c.LicenciaVence}, []string{"Licencia"}) {
			severidad, titulo := alertaAdvertencia, "Licencia por vencer: "+c.Nombre
			if d.dias < 0 {
				severidad, titulo = alertaCritica, "Licencia vencida: "+c.Nombre
			}
			detalle := alertaPlazo(d.dias)
			if c.LicenciaCategoria != nil {
				detalle += " · categoría " + *c.LicenciaCategoria
			}
			vence := d.vence
			alertas = append(alertas, AlertaRespuesta{
				ID: fmt.Sprintf("conductor-%d-%s", c.ID, d.nombre), Tipo: "LICENCIA_CONDUCTOR", Severidad: severidad,
				Titulo: titulo, Detalle: detalle, Ruta: alertaRuta("tms.conductores"), Fecha: &vence,
			})
		}
	}
	return alertaPrimeras(alertas), nil
}

// alertaPrimeras ordena por la fecha que vence primero y se queda con las primeras.
func alertaPrimeras(alertas []AlertaRespuesta) []AlertaRespuesta {
	slices.SortStableFunc(alertas, func(a, b AlertaRespuesta) int { return alertaCompararFecha(a.Fecha, b.Fecha) })
	return alertas[:min(alertaTope, len(alertas))]
}

// ------------------------------------------------------------- Personales

// alertasSolicitudesAcceso: los accesos pedidos y sin resolver. Solo los ve quien puede abrir esa bandeja: al
// resto no le sirven y además dirían quién anda pidiendo qué.
func alertasSolicitudesAcceso(ctx context.Context, usuarioID *int64) ([]AlertaRespuesta, error) {
	if usuarioID == nil {
		return nil, nil
	}
	if puede, err := permisos.Puede(ctx, *usuarioID, "config.accesos", permisos.Ver); err != nil || !puede {
		return nil, err
	}
	type fila struct {
		ID             int64     `db:"Id"`
		Submodulo      string    `db:"Submodulo"`
		Accion         string    `db:"Accion"`
		Motivo         *string   `db:"Motivo"`
		FechaSolicitud net.Fecha `db:"FechaSolicitud"`
		Usuario        *string   `db:"Usuario"`
	}
	filas, err := db.Select[fila](ctx, `select s.Id, s.Submodulo, s.Accion, s.Motivo, s.FechaSolicitud, u.Nombre as Usuario
		from SolicitudesPermiso s left join Usuarios u on u.Id = s.UsuarioId
		where s.Estado = 0 order by s.FechaSolicitud desc limit 200`)
	if err != nil {
		return nil, err
	}
	alertas := []AlertaRespuesta{}
	for _, s := range filas {
		nombre := "Un usuario"
		if s.Usuario != nil {
			nombre = *s.Usuario
		}
		detalle := s.Submodulo + " · " + s.Accion
		if s.Motivo != nil && strings.TrimSpace(*s.Motivo) != "" {
			detalle += " · " + *s.Motivo
		}
		fecha := s.FechaSolicitud
		// Advertencia y no crítica: no se cae nada, pero hay alguien parado sin poder trabajar.
		alertas = append(alertas, AlertaRespuesta{
			ID: fmt.Sprintf("solicitud-%d", s.ID), Tipo: "SOLICITUD_ACCESO", Severidad: alertaAdvertencia,
			Titulo: "Pide acceso: " + nombre, Detalle: detalle, Ruta: alertaRuta("config.accesos"), Fecha: &fecha,
		})
	}
	return alertas, nil
}

// alertasSeguimiento: los contactos con clientes que la persona dejó programados (o de sus clientes) y ya
// debieron hacerse, y los que tocan hoy.
func alertasSeguimiento(ctx context.Context, usuarioID *int64, ahora time.Time) ([]AlertaRespuesta, error) {
	if usuarioID == nil {
		return nil, nil
	}
	id := *usuarioID
	if puede, err := permisos.Puede(ctx, id, "crm.seguimiento", permisos.Ver); err != nil || !puede {
		return nil, err
	}
	alcance, err := permisos.Alcance(ctx, id, "crm.seguimiento")
	if err != nil {
		return nil, err
	}
	rutas, err := clienteRutasDe(ctx, id)
	if err != nil {
		return nil, err
	}
	enRutas, rutasArgs := "1 = 0", []any{}
	if len(rutas) > 0 {
		enRutas, rutasArgs = "c.RutaId in (?)", []any{db.In(rutas)}
	}
	donde := "g.SeguimientoEstado = 'PROGRAMADO' and g.ProximoSeguimiento is not null"
	args := []any{}
	if alcance != permisos.AlcanceTodos {
		donde += " and (c.VendedorId = ? or " + enRutas + ")"
		args = append(append(args, id), rutasArgs...)
	}
	donde += " and (g.UsuarioId = ? or c.VendedorId = ? or " + enRutas + ")"
	args = append(append(args, id, id), rutasArgs...)

	fechas, err := db.Select[net.Fecha](ctx, "select g.ProximoSeguimiento from GestionesCliente g join Clientes c on c.Id = g.ClienteId where "+donde, args...)
	if err != nil {
		return nil, err
	}
	hoy := zona.Hoy()
	vencidos, paraHoy := 0, 0
	var desde *net.Fecha
	for _, f := range fechas {
		if f.Before(ahora) {
			vencidos++
			if desde == nil || f.Before(desde.Time) {
				primera := f
				desde = &primera
			}
		} else if alertaDia(zona.ALocal(f.Time)).Equal(hoy) {
			paraHoy++
		}
	}

	alertas := []AlertaRespuesta{}
	if vencidos > 0 {
		titulo := fmt.Sprintf("%d contactos de seguimiento vencidos", vencidos)
		if vencidos == 1 {
			titulo = "1 contacto de seguimiento vencido"
		}
		alertas = append(alertas, AlertaRespuesta{
			ID: "seguimiento-vencidas", Tipo: "SEGUIMIENTO_CLIENTE", Severidad: alertaAdvertencia, Titulo: titulo,
			Detalle: "Contactos programados con clientes (llamada, visita, WhatsApp o correo) cuya hora ya pasó.",
			Ruta:    alertaRuta("crm.seguimiento"), Fecha: desde,
		})
	}
	if paraHoy > 0 {
		titulo := fmt.Sprintf("%d contactos de seguimiento para hoy", paraHoy)
		if paraHoy == 1 {
			titulo = "1 contacto de seguimiento para hoy"
		}
		dia := net.Fecha{Time: hoy}
		alertas = append(alertas, AlertaRespuesta{
			ID: "seguimiento-hoy", Tipo: "SEGUIMIENTO_CLIENTE", Severidad: alertaInfo, Titulo: titulo,
			Detalle: "Los contactos que dejaste programados para hoy con tus clientes.",
			Ruta:    alertaRuta("crm.seguimiento"), Fecha: &dia,
		})
	}
	return alertas, nil
}

// alertasSolicitudesCompra: a quien las atiende, cada solicitud enviada que espera (la urgente, crítica); a quien
// pidió, la respuesta durante unos días. Los borradores no avisan a nadie.
func alertasSolicitudesCompra(ctx context.Context, usuarioID *int64, ahora time.Time) ([]AlertaRespuesta, error) {
	if usuarioID == nil {
		return nil, nil
	}
	id := *usuarioID
	visibles, err := alertaSolicitudesVisibles(ctx, id)
	if err != nil {
		return nil, err
	}

	alertas := []AlertaRespuesta{}
	puede, err := permisos.Puede(ctx, id, "compras.solicitudes", permisos.Confirmar)
	if err != nil {
		return nil, err
	}
	if puede {
		pendientes := 0
		for _, s := range visibles {
			if s.Estado != "PENDIENTE" || pendientes == alertaTope {
				continue
			}
			pendientes++
			urgente := s.Urgencia == "URGENTE"
			solicitante := "el almacén"
			if s.Solicitante != nil {
				solicitante = *s.Solicitante
			}
			productos := "s"
			if s.Lineas == 1 {
				productos = ""
			}
			partes := []string{"Pidió " + solicitante, alertaTexto(s.Almacen), fmt.Sprintf("%d producto%s", s.Lineas, productos)}
			if s.Observacion != nil && strings.TrimSpace(*s.Observacion) != "" {
				partes = append(partes, *s.Observacion)
			}
			severidad, titulo := alertaAdvertencia, "Solicitud de compra: "+s.Numero
			if urgente {
				severidad, titulo = alertaCritica, "Solicitud de compra URGENTE: "+s.Numero
			}
			fecha := s.Fecha
			alertas = append(alertas, AlertaRespuesta{
				ID: fmt.Sprintf("solicitud-compra-%d", s.ID), Tipo: "SOLICITUD_COMPRA", Severidad: severidad,
				Titulo: titulo, Detalle: strings.Join(partes, " · "), Ruta: alertaRuta("compras.solicitudes"), Fecha: &fecha,
			})
		}
	}

	desde := ahora.AddDate(0, 0, -alertaDiasRespuesta)
	for _, s := range visibles {
		if s.UsuarioID == nil || *s.UsuarioID != id || s.FechaRespuesta == nil || s.FechaRespuesta.Before(desde) ||
			(s.Estado != "RECHAZADA" && s.Estado != "ATENDIDA") {
			continue
		}
		almacen := alertaTexto(s.Almacen)
		a := AlertaRespuesta{ID: fmt.Sprintf("solicitud-compra-resp-%d", s.ID), Tipo: "SOLICITUD_COMPRA_RESPUESTA",
			Ruta: alertaRuta("compras.solicitudes"), Fecha: s.FechaRespuesta}
		if s.Estado == "RECHAZADA" {
			a.Severidad, a.Titulo, a.Detalle = alertaAdvertencia, "Rechazaron tu solicitud "+s.Numero, almacen
			if s.MotivoRechazo != nil && strings.TrimSpace(*s.MotivoRechazo) != "" {
				a.Detalle = *s.MotivoRechazo + " · " + almacen
			}
		} else {
			a.Severidad, a.Titulo, a.Detalle = alertaInfo, fmt.Sprintf("Tu solicitud %s ya tiene orden de compra", s.Numero), almacen
			if len(s.ordenes) > 0 {
				a.Detalle = strings.Join(s.ordenes, ", ") + " · " + almacen
			}
		}
		alertas = append(alertas, a)
	}
	return alertas, nil
}

type alertaSolicitud struct {
	ID             int64      `db:"Id"`
	Numero         string     `db:"Numero"`
	Fecha          net.Fecha  `db:"Fecha"`
	Urgencia       string     `db:"Urgencia"`
	Estado         string     `db:"Estado"`
	Observacion    *string    `db:"Observacion"`
	MotivoRechazo  *string    `db:"MotivoRechazo"`
	FechaRespuesta *net.Fecha `db:"FechaRespuesta"`
	UsuarioID      *int64     `db:"UsuarioId"`
	Almacen        *string    `db:"Almacen"`
	Solicitante    *string    `db:"Solicitante"`
	Lineas         int64      `db:"Lineas"`
	ordenes        []string
}

// alertaSolicitudesVisibles es el listado de solicitudes de compra que esa persona ve: todas si su alcance es
// "todos" o solo las suyas, y de los borradores solo los propios. Lo pendiente y lo urgente, primero.
func alertaSolicitudesVisibles(ctx context.Context, usuarioID int64) ([]alertaSolicitud, error) {
	alcance, err := permisos.Alcance(ctx, usuarioID, "compras.solicitudes")
	if err != nil {
		return nil, err
	}
	donde, args := "(s.Estado <> 'BORRADOR' or s.UsuarioId = ?)", []any{usuarioID}
	if alcance != permisos.AlcanceTodos {
		donde += " and s.UsuarioId = ?"
		args = append(args, usuarioID)
	}
	lista, err := db.Select[alertaSolicitud](ctx, `select s.Id, s.Numero, s.Fecha, s.Urgencia, s.Estado, s.Observacion,
		s.MotivoRechazo, s.FechaRespuesta, s.UsuarioId, a.Nombre as Almacen, u.Nombre as Solicitante,
		(select count(*) from SolicitudCompraDetalle d where d.SolicitudCompraId = s.Id) as Lineas
		from SolicitudesCompra s left join Almacenes a on a.Id = s.AlmacenId left join Usuarios u on u.Id = s.UsuarioId
		where `+donde+`
		order by case s.Estado when 'PENDIENTE' then 0 when 'BORRADOR' then 1 else 2 end, s.Urgencia = 'URGENTE' desc, s.Fecha desc
		limit 500`, args...)
	if err != nil || len(lista) == 0 {
		return lista, err
	}
	ids := make([]int64, len(lista))
	for i, s := range lista {
		ids[i] = s.ID
	}
	type orden struct {
		SolicitudID int64  `db:"SolicitudCompraId"`
		Numero      string `db:"Numero"`
	}
	ordenes, err := db.Select[orden](ctx,
		"select SolicitudCompraId, Numero from OrdenesCompra where SolicitudCompraId in (?) order by Id", db.In(ids))
	if err != nil {
		return nil, err
	}
	porSolicitud := map[int64][]string{}
	for _, o := range ordenes {
		porSolicitud[o.SolicitudID] = append(porSolicitud[o.SolicitudID], o.Numero)
	}
	for i := range lista {
		lista[i].ordenes = porSolicitud[lista[i].ID]
	}
	return lista, nil
}

// ------------------------------------------------------------- Ayudas

func alertaRuta(vista string) *string { return &vista }

func alertaTexto(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

// alertaCantidad es una cantidad como se dice, no como se guarda: "1250 KG" y no "1250.0000 KG".
func alertaCantidad(d net.Decimal) string {
	texto := d.Round(4).String()
	if strings.Contains(texto, ".") {
		texto = strings.TrimRight(strings.TrimRight(texto, "0"), ".")
	}
	if texto == "-0" {
		return "0"
	}
	return texto
}

func alertaDia(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
}

// alertaDias son los días enteros de un día al otro (pueden ser negativos).
func alertaDias(dia, desde time.Time) int { return int(dia.Sub(desde).Hours() / 24) }

// alertaDiasDesde son los días completos que pasaron, como TimeSpan.Days.
func alertaDiasDesde(ahora, fecha time.Time) int { return int(ahora.Sub(fecha).Hours() / 24) }
