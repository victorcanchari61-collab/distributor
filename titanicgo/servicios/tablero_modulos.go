package servicios

// Los tableros de Maestros, DMS, CRM, RR. HH. y Configuración (DashboardModulosService en .NET). Todo va por día de
// calle (hora de Lima) y los números salen de las mismas reglas que las pantallas de cada módulo: una visita
// atendida es la que tiene un pedido no anulado ese día, un cliente en caída es el que dice Clientes con caída, etc.

import (
	"context"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"time"

	"go.laravel.com/db"

	"app/models"
	"app/permisos"
	"app/support/errores"
	"app/support/net"
	"app/support/zona"
)

const (
	tmMaximoDias   = 366
	tmSinRuta      = "Sin ruta"
	tmSinDia       = "Sin día"
	tmSinCategoria = "Sin categoría"
	tmSinMarca     = "Sin marca"
	tmSinArea      = "Sin área"
	tmSinMotivo    = "Sin motivo"
	// Cuántas barras muestra una lista larga antes de juntar el resto en "Otros".
	tmTopBarras = 8
)

var (
	tmNombresDia = []string{"Lunes", "Martes", "Miércoles", "Jueves", "Viernes", "Sábado", "Domingo"}
	tmDiasSemana = []string{"LUNES", "MARTES", "MIERCOLES", "JUEVES", "VIERNES", "SABADO", "DOMINGO"}
	tmMeses      = []string{"ene", "feb", "mar", "abr", "may", "jun", "jul", "ago", "sep", "oct", "nov", "dic"}
)

// TableroModItem es una barra o porción de un gráfico (DashItem): Cantidad acompaña al valor (clientes, notas…).
type TableroModItem struct {
	Nombre   string      `json:"nombre"`
	Valor    net.Decimal `json:"valor"`
	Cantidad int         `json:"cantidad"`
}

type TableroModItemColor struct {
	Nombre string      `json:"nombre"`
	Valor  net.Decimal `json:"valor"`
	Color  *string     `json:"color"`
}

// tmLista es una lista que solo va si quien pide puede verla: sin permiso, .NET la mandaba nula.
func tmLista[T any](items []T) *[]T { return &items }

func tmItem(nombre string, n int) TableroModItem {
	return TableroModItem{Nombre: nombre, Valor: net.DeEntero(int64(n)), Cantidad: n}
}

// tmRango es el período del tablero: sin fechas, los últimos 30 días.
func tmRango(desde, hasta *time.Time) (time.Time, time.Time, error) {
	ultimo := zona.Hoy()
	if hasta != nil {
		ultimo = tmTruncar(*hasta)
	}
	primero := ultimo.AddDate(0, 0, -29)
	if desde != nil {
		primero = tmTruncar(*desde)
	}
	if primero.After(ultimo) {
		return primero, ultimo, errores.Invalido("El \"desde\" no puede ser después del \"hasta\".")
	}
	if caidaDiasEntre(primero, ultimo) >= tmMaximoDias {
		return primero, ultimo, errores.Invalido("Elige un rango de hasta %d días.", tmMaximoDias)
	}
	return primero, ultimo, nil
}

// tmTruncar es DateTime.Date: conserva la zona, que dice si .NET escribía la fecha con "Z".
func tmTruncar(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, t.Location())
}

func tmUsuario(ctx context.Context) (int64, error) {
	u := models.UsuarioActual(ctx)
	if u == nil {
		return 0, errores.NoAutorizado("Inicia sesión para ver el tablero")
	}
	return u.ID, nil
}

func tmPuedeVer(ctx context.Context, submodulo string) (bool, error) {
	uid, err := tmUsuario(ctx)
	if err != nil {
		return false, err
	}
	return permisos.Puede(ctx, uid, submodulo, permisos.Ver)
}

func tmR2(d net.Decimal) net.Decimal { return d.Redondear(2) }

// tmPct es Math.Round((decimal)parte / total * 100, 1); nulo sin total.
func tmPct(parte, total int) *net.Decimal {
	if total <= 0 {
		return nil
	}
	// Si la división es exacta y entera, .NET deja el número sin decimales ("100"); si no, Round lo deja en uno.
	if parte%total == 0 {
		p := net.DeEntero(int64(parte / total * 100))
		return &p
	}
	num := int64(parte) * 1000
	q, resto := num/int64(total), num%int64(total)
	if 2*resto > int64(total) || (2*resto == int64(total) && q%2 != 0) {
		q++
	}
	p := net.D(fmt.Sprintf("%d.%d", q/10, q%10))
	return &p
}

func tmPctO0(parte, total int) net.Decimal {
	if p := tmPct(parte, total); p != nil {
		return *p
	}
	return caidaCero
}

// tmConOtros son las primeras barras y el resto sumado en "Otros", para que el gráfico se lea.
func tmConOtros(items []TableroModItem) []TableroModItem {
	orden := slices.Clone(items)
	slices.SortStableFunc(orden, func(a, b TableroModItem) int { return b.Valor.Cmp(a.Valor.Decimal) })
	if len(orden) <= tmTopBarras+1 {
		return orden
	}
	resto := orden[tmTopBarras:]
	otros := TableroModItem{Nombre: fmt.Sprintf("Otros (%d)", len(resto)), Valor: caidaCero}
	for _, r := range resto {
		otros.Valor, otros.Cantidad = otros.Valor.Mas(r.Valor), otros.Cantidad+r.Cantidad
	}
	return append(slices.Clone(orden[:tmTopBarras]), otros)
}

// tmContar agrupa por clave en el orden en que aparece cada una y cuenta.
func tmContar[T any](filas []T, clave func(T) string) []TableroModItem {
	orden, cuenta := []string{}, map[string]int{}
	for _, f := range filas {
		k := clave(f)
		if _, ok := cuenta[k]; !ok {
			orden = append(orden, k)
		}
		cuenta[k]++
	}
	items := make([]TableroModItem, len(orden))
	for i, k := range orden {
		items[i] = tmItem(k, cuenta[k])
	}
	return items
}

func tmDiaSemana(d time.Time) string { return tmDiasSemana[(int(d.Weekday())+6)%7] }

func tmFecha(t time.Time) net.Fecha { return net.Fecha{Time: t} }

// ------------------------------------------------------------------ Maestros

type TableroMaestros struct {
	Desde                 net.Fecha         `json:"desde"`
	Hasta                 net.Fecha         `json:"hasta"`
	SoloPropio            bool              `json:"soloPropio"`
	ClientesActivos       int               `json:"clientesActivos"`
	ClientesInactivos     int               `json:"clientesInactivos"`
	ClientesNuevos        int               `json:"clientesNuevos"`
	ClientesSinRuta       int               `json:"clientesSinRuta"`
	NuevosPorMes          []TableroModItem  `json:"nuevosPorMes"`
	ClientesPorRuta       []TableroModItem  `json:"clientesPorRuta"`
	ClientesPorDia        []TableroModItem  `json:"clientesPorDia"`
	Completitud           []TableroModItem  `json:"completitud"`
	ProductosActivos      *int              `json:"productosActivos"`
	Presentaciones        *int              `json:"presentaciones"`
	ProductosSinPrecio    *int              `json:"productosSinPrecio"`
	ProductosSinFoto      *int              `json:"productosSinFoto"`
	ProductosPorCategoria *[]TableroModItem `json:"productosPorCategoria"`
	ProductosPorMarca     *[]TableroModItem `json:"productosPorMarca"`
	ProveedoresActivos    *int              `json:"proveedoresActivos"`
}

func TableroDeMaestros(ctx context.Context, desde, hasta *time.Time) (TableroMaestros, error) {
	primero, ultimo, err := tmRango(desde, hasta)
	if err != nil {
		return TableroMaestros{}, err
	}
	if _, err := tmUsuario(ctx); err != nil {
		return TableroMaestros{}, err
	}
	// Los clientes que puede mirar quien pide en Clientes: todos, o los de sus rutas y los que tiene asignados.
	visibles, args, acotado, err := caidaClientesVisiblesEn(ctx, "c", "maestros.clientes")
	if err != nil {
		return TableroMaestros{}, err
	}
	type cliente struct {
		Activo        bool      `db:"Activo"`
		FechaCreacion net.Fecha `db:"FechaCreacion"`
		Ruta          *string   `db:"Ruta"`
		DiaVisita     *string   `db:"DiaVisita"`
		ConTelefono   bool      `db:"ConTelefono"`
		ConDireccion  bool      `db:"ConDireccion"`
		ConCorreo     bool      `db:"ConCorreo"`
		ConUbicacion  bool      `db:"ConUbicacion"`
	}
	filas, err := db.Select[cliente](ctx, `select c.Activo, c.FechaCreacion, r.Nombre as Ruta, c.DiaVisita,
		(c.Telefono is not null and c.Telefono <> '') as ConTelefono,
		(c.Direccion is not null and c.Direccion <> '') as ConDireccion,
		(c.Email is not null and c.Email <> '') as ConCorreo,
		(c.DistritoId is not null or c.MercadoId is not null) as ConUbicacion
		from Clientes c left join Rutas r on r.Id = c.RutaId where `+visibles+" order by c.Id", args...)
	if err != nil {
		return TableroMaestros{}, err
	}
	activos := productosDonde(filas, func(c cliente) bool { return c.Activo })
	cuantos := func(cumple func(cliente) bool) int { return len(productosDonde(activos, cumple)) }
	inicioUtc, finUtc := zona.AUtc(primero), zona.AUtc(ultimo.AddDate(0, 0, 1))

	// Doce meses que terminan en el mes del "hasta".
	mesFin := time.Date(ultimo.Year(), ultimo.Month(), 1, 0, 0, 0, 0, time.UTC)
	nuevosPorMes := make([]TableroModItem, 0, 12)
	for i := range 12 {
		mes := mesFin.AddDate(0, i-11, 0)
		n := len(productosDonde(filas, func(c cliente) bool {
			d := caidaDiaDe(c.FechaCreacion.Time)
			return d.Year() == mes.Year() && d.Month() == mes.Month()
		}))
		nuevosPorMes = append(nuevosPorMes, tmItem(fmt.Sprintf("%s %02d", tmMeses[mes.Month()-1], mes.Year()%100), n))
	}

	total := len(activos)
	dato := func(nombre string, n int) TableroModItem {
		return TableroModItem{Nombre: nombre, Valor: tmPctO0(n, total), Cantidad: n}
	}
	// En orden de semana, que es como se lee; el domingo solo si alguien tiene ese día.
	porDia := []TableroModItem{}
	for i, d := range tmDiasSemana {
		item := tmItem(tmNombresDia[i], cuantos(func(c cliente) bool { return c.DiaVisita != nil && *c.DiaVisita == d }))
		if i < 6 || item.Valor.Signo() > 0 {
			porDia = append(porDia, item)
		}
	}
	porDia = append(porDia, tmItem(tmSinDia, cuantos(func(c cliente) bool { return c.DiaVisita == nil })))

	respuesta := TableroMaestros{
		Desde: tmFecha(primero), Hasta: tmFecha(ultimo), SoloPropio: acotado,
		ClientesActivos:   total,
		ClientesInactivos: len(filas) - total,
		ClientesNuevos: len(productosDonde(filas, func(c cliente) bool {
			return !c.FechaCreacion.Before(inicioUtc) && c.FechaCreacion.Before(finUtc)
		})),
		ClientesSinRuta: cuantos(func(c cliente) bool { return c.Ruta == nil }),
		NuevosPorMes:    nuevosPorMes,
		ClientesPorRuta: tmConOtros(tmContar(activos, func(c cliente) string {
			if c.Ruta == nil {
				return tmSinRuta
			}
			return *c.Ruta
		})),
		ClientesPorDia: porDia,
		Completitud: []TableroModItem{
			dato("Con ruta", cuantos(func(c cliente) bool { return c.Ruta != nil })),
			dato("Con día de visita", cuantos(func(c cliente) bool { return c.DiaVisita != nil })),
			dato("Con teléfono", cuantos(func(c cliente) bool { return c.ConTelefono })),
			dato("Con dirección", cuantos(func(c cliente) bool { return c.ConDireccion })),
			dato("Con distrito o mercado", cuantos(func(c cliente) bool { return c.ConUbicacion })),
			dato("Con correo", cuantos(func(c cliente) bool { return c.ConCorreo })),
		},
	}

	if ve, err := tmPuedeVer(ctx, "maestros.productos"); err != nil {
		return TableroMaestros{}, err
	} else if ve {
		type producto struct {
			Categoria      *string `db:"Categoria"`
			Marca          *string `db:"Marca"`
			SinFoto        bool    `db:"SinFoto"`
			Presentaciones int     `db:"Presentaciones"`
			SinPrecio      bool    `db:"SinPrecio"`
		}
		// Sin precio es como lo resuelve la venta: sin precio de una lista activa para alguna presentación a la
		// venta, ni precio de referencia, el producto no se puede vender.
		productos, err := db.Select[producto](ctx, `select ca.Nombre as Categoria, m.Nombre as Marca,
			(p.Foto is null or p.Foto = '') as SinFoto,
			(select count(*) from ProductoPresentaciones x where x.ProductoId = p.Id and x.Activo = 1) as Presentaciones,
			((p.PrecioReferencia is null or p.PrecioReferencia <= 0) and not exists (
				select 1 from Precios pr join ListasPrecio l on l.Id = pr.ListaPrecioId
				join ProductoPresentaciones pp on pp.Id = pr.PresentacionId
				where pr.Activo = 1 and pr.Precio > 0 and l.Activo = 1 and pp.ProductoId = p.Id
				and pp.Activo = 1 and pp.EsVenta = 1)) as SinPrecio
			from Productos p left join Categorias ca on ca.Id = p.CategoriaId left join Marcas m on m.Id = p.MarcaId
			where p.Activo = 1 order by p.Id`)
		if err != nil {
			return TableroMaestros{}, err
		}
		activosP, presentaciones, sinPrecio, sinFoto := len(productos), 0, 0, 0
		for _, p := range productos {
			presentaciones += p.Presentaciones
			if p.SinPrecio {
				sinPrecio++
			}
			if p.SinFoto {
				sinFoto++
			}
		}
		respuesta.ProductosActivos, respuesta.Presentaciones = &activosP, &presentaciones
		respuesta.ProductosSinPrecio, respuesta.ProductosSinFoto = &sinPrecio, &sinFoto
		respuesta.ProductosPorCategoria = tmLista(tmConOtros(tmContar(productos, func(p producto) string {
			if p.Categoria == nil {
				return tmSinCategoria
			}
			return *p.Categoria
		})))
		respuesta.ProductosPorMarca = tmLista(tmConOtros(tmContar(productos, func(p producto) string {
			if p.Marca == nil {
				return tmSinMarca
			}
			return *p.Marca
		})))
	}

	if ve, err := tmPuedeVer(ctx, "maestros.proveedores"); err != nil {
		return TableroMaestros{}, err
	} else if ve {
		n, err := db.SelectOne[int](ctx, "select count(*) from Proveedores where Activo = 1")
		if err != nil {
			return TableroMaestros{}, err
		}
		respuesta.ProveedoresActivos = &n
	}
	return respuesta, nil
}

// ------------------------------------------------------------------ DMS (visitas)

type TableroDiaVisitas struct {
	Fecha       net.Fecha `json:"fecha"`
	Programadas int       `json:"programadas"`
	Atendidas   int       `json:"atendidas"`
}

type TableroVisitas struct {
	Desde                 net.Fecha           `json:"desde"`
	Hasta                 net.Fecha           `json:"hasta"`
	SoloPropio            bool                `json:"soloPropio"`
	Programadas           int                 `json:"programadas"`
	Atendidas             int                 `json:"atendidas"`
	Importe               net.Decimal         `json:"importe"`
	Serie                 []TableroDiaVisitas `json:"serie"`
	PorRuta               []TableroModItem    `json:"porRuta"`
	PorDiaSemana          []TableroModItem    `json:"porDiaSemana"`
	DevolucionesAprobadas *net.Decimal        `json:"devolucionesAprobadas"`
	CantidadAprobadas     *int                `json:"cantidadAprobadas"`
	PorAprobar            *int                `json:"porAprobar"`
	DevolucionesPorMotivo *[]TableroModItem   `json:"devolucionesPorMotivo"`
	DevolucionesDestino   *[]TableroModItem   `json:"devolucionesDestino"`
}

type tmVisita struct {
	fecha    time.Time
	ruta     string
	atendida bool
	importe  net.Decimal
}

func TableroDeVisitas(ctx context.Context, desde, hasta *time.Time) (TableroVisitas, error) {
	primero, ultimo, err := tmRango(desde, hasta)
	if err != nil {
		return TableroVisitas{}, err
	}
	uid, err := tmUsuario(ctx)
	if err != nil {
		return TableroVisitas{}, err
	}
	// Lo programado no tiene futuro: un día que aún no llega no cuenta como visita sin atender.
	hoy := zona.Hoy()
	hastaVisitas := ultimo
	if ultimo.After(hoy) {
		hastaVisitas = hoy
	}

	// Como en Visitas: cada quien ve las rutas que tiene a cargo; el administrador, todas.
	admin, err := permisos.EsAdministrador(ctx, uid)
	if err != nil {
		return TableroVisitas{}, err
	}
	where, args := "c.Activo = 1 and c.DiaVisita is not null", []any{}
	if !admin {
		rutas, err := clienteRutasDe(ctx, uid)
		if err != nil {
			return TableroVisitas{}, err
		}
		if len(rutas) == 0 {
			where += " and 1 = 0"
		} else {
			where, args = where+" and c.RutaId in (?)", append(args, db.In(rutas))
		}
	}
	type cliente struct {
		ID        int64  `db:"Id"`
		DiaVisita string `db:"DiaVisita"`
		Ruta      string `db:"Ruta"`
	}
	clientes, err := db.Select[cliente](ctx, `select c.Id, c.DiaVisita, coalesce(r.Nombre, '`+tmSinRuta+`') as Ruta
		from Clientes c left join Rutas r on r.Id = c.RutaId where `+where+" order by c.Id", args...)
	if err != nil {
		return TableroVisitas{}, err
	}

	// Los pedidos no anulados de esos clientes en el período: con uno ese día, la visita está atendida.
	inicioUtc, finUtc := zona.AUtc(primero), zona.AUtc(hastaVisitas.AddDate(0, 0, 1))
	type claveDia struct {
		cliente int64
		dia     time.Time
	}
	pedidos := map[claveDia]net.Decimal{}
	if len(clientes) > 0 && !hastaVisitas.Before(primero) {
		ids := make([]int64, len(clientes))
		for i, c := range clientes {
			ids[i] = c.ID
		}
		type pedido struct {
			ClienteID int64       `db:"ClienteId"`
			Fecha     net.Fecha   `db:"Fecha"`
			Total     net.Decimal `db:"Total"`
		}
		filas, err := db.Select[pedido](ctx, `select p.ClienteId, p.Fecha,
			coalesce((select sum(d.Cantidad * d.PrecioUnitario) from PedidoDetalle d where d.PedidoId = p.Id and d.Anulado = 0), 0.0) as Total
			from Pedidos p where p.ClienteId in (?) and p.Estado <> 'ANULADO' and p.Fecha >= ? and p.Fecha < ? order by p.Id`,
			db.In(ids), inicioUtc, finUtc)
		if err != nil {
			return TableroVisitas{}, err
		}
		for _, p := range filas {
			k := claveDia{p.ClienteID, caidaDiaDe(p.Fecha.Time)}
			previo, ok := pedidos[k]
			if !ok {
				previo = caidaCero
			}
			pedidos[k] = previo.Mas(p.Total)
		}
	}

	visitas := []tmVisita{}
	for dia := primero; !dia.After(hastaVisitas); dia = dia.AddDate(0, 0, 1) {
		nombre := tmDiaSemana(dia)
		for _, c := range clientes {
			if c.DiaVisita != nombre {
				continue
			}
			importe, atendida := pedidos[claveDia{c.ID, dia.UTC()}]
			if !atendida {
				importe = caidaCero
			}
			visitas = append(visitas, tmVisita{dia, c.Ruta, atendida, importe})
		}
	}
	atendidas := func(vs []tmVisita) int {
		return len(productosDonde(vs, func(v tmVisita) bool { return v.atendida }))
	}

	dias := caidaDiasEntre(primero, ultimo) + 1
	serie := make([]TableroDiaVisitas, dias)
	for i := range dias {
		d := primero.AddDate(0, 0, i)
		delDia := productosDonde(visitas, func(v tmVisita) bool { return v.fecha.Equal(d) })
		serie[i] = TableroDiaVisitas{Fecha: tmFecha(d), Programadas: len(delDia), Atendidas: atendidas(delDia)}
	}
	orden, grupos := []string{}, map[string][]tmVisita{}
	for _, v := range visitas {
		if _, ok := grupos[v.ruta]; !ok {
			orden = append(orden, v.ruta)
		}
		grupos[v.ruta] = append(grupos[v.ruta], v)
	}
	porRuta := make([]TableroModItem, 0, len(orden))
	for _, r := range orden {
		g := grupos[r]
		porRuta = append(porRuta, TableroModItem{Nombre: r, Valor: tmPctO0(atendidas(g), len(g)), Cantidad: len(g)})
	}
	slices.SortStableFunc(porRuta, func(a, b TableroModItem) int { return b.Valor.Cmp(a.Valor.Decimal) })
	porDiaSemana := []TableroModItem{}
	for i, d := range tmDiasSemana {
		delas := productosDonde(visitas, func(v tmVisita) bool { return tmDiaSemana(v.fecha) == d })
		if len(delas) > 0 {
			porDiaSemana = append(porDiaSemana, TableroModItem{Nombre: tmNombresDia[i], Valor: tmPctO0(atendidas(delas), len(delas)), Cantidad: len(delas)})
		}
	}

	respuesta := TableroVisitas{
		Desde: tmFecha(primero), Hasta: tmFecha(ultimo), SoloPropio: !admin,
		Programadas: len(visitas), Atendidas: atendidas(visitas),
		Importe:      tmR2(caidaSumar(visitas, func(v tmVisita) net.Decimal { return v.importe })),
		Serie:        serie,
		PorRuta:      porRuta,
		PorDiaSemana: porDiaSemana,
	}

	if ve, err := tmPuedeVer(ctx, "dms.devoluciones"); err != nil {
		return TableroVisitas{}, err
	} else if ve {
		type devolucion struct {
			Estado    string      `db:"Estado"`
			Motivo    *string     `db:"Motivo"`
			Reingresa net.Decimal `db:"Reingresa"`
			Merma     net.Decimal `db:"Merma"`
		}
		devoluciones, err := db.Select[devolucion](ctx, `select d.Estado, d.Motivo,
			coalesce((select sum(x.Cantidad * x.PrecioUnitario) from DevolucionDetalles x where x.DevolucionId = d.Id and x.ReingresaStock = 1), 0.0) as Reingresa,
			coalesce((select sum(x.Cantidad * x.PrecioUnitario) from DevolucionDetalles x where x.DevolucionId = d.Id and x.ReingresaStock = 0), 0.0) as Merma
			from Devoluciones d where d.Fecha >= ? and d.Fecha < ? and d.Estado <> 'RECHAZADA' order by d.Id`,
			inicioUtc, zona.AUtc(ultimo.AddDate(0, 0, 1)))
		if err != nil {
			return TableroVisitas{}, err
		}
		aprobadas := productosDonde(devoluciones, func(d devolucion) bool { return d.Estado == "APROBADA" })
		total := func(d devolucion) net.Decimal { return d.Reingresa.Mas(d.Merma) }
		importe := tmR2(caidaSumar(aprobadas, total))
		cantidad := len(aprobadas)
		porAprobar, err := db.SelectOne[int](ctx, "select count(*) from Devoluciones where Estado = 'SOLICITADA'")
		if err != nil {
			return TableroVisitas{}, err
		}
		// El motivo es texto libre: se agrupa sin distinguir mayúsculas ni espacios de más.
		ordenM, gruposM := []string{}, map[string][]devolucion{}
		for _, d := range aprobadas {
			k := tmSinMotivo
			if !caidaTextoVacio(d.Motivo) {
				k = strings.ToUpper(strings.TrimSpace(*d.Motivo))
			}
			if _, ok := gruposM[k]; !ok {
				ordenM = append(ordenM, k)
			}
			gruposM[k] = append(gruposM[k], d)
		}
		porMotivo := make([]TableroModItem, 0, len(ordenM))
		for _, k := range ordenM {
			g := gruposM[k]
			nombre := tmSinMotivo
			if k != tmSinMotivo {
				nombre = strings.TrimSpace(*g[0].Motivo)
			}
			porMotivo = append(porMotivo, TableroModItem{Nombre: nombre, Valor: tmR2(caidaSumar(g, total)), Cantidad: len(g)})
		}
		respuesta.DevolucionesAprobadas, respuesta.CantidadAprobadas, respuesta.PorAprobar = &importe, &cantidad, &porAprobar
		respuesta.DevolucionesPorMotivo = tmLista(tmConOtros(porMotivo))
		respuesta.DevolucionesDestino = tmLista([]TableroModItem{
			{Nombre: "Volvió al stock", Valor: tmR2(caidaSumar(aprobadas, func(d devolucion) net.Decimal { return d.Reingresa }))},
			{Nombre: "Merma", Valor: tmR2(caidaSumar(aprobadas, func(d devolucion) net.Decimal { return d.Merma }))},
		})
	}
	return respuesta, nil
}

// tmLegible es "NotaVenta" → "Nota venta": el nombre de la tabla tal como se lee.
var tmMayusculaTrasMinuscula = regexp.MustCompile(`([a-záéíóú])([A-Z])`)

func tmLegible(entidad string) string {
	con := tmMayusculaTrasMinuscula.ReplaceAllString(entidad, "$1 $2")
	con = tmMayusculaTrasMinuscula.ReplaceAllString(con, "$1 $2")
	r := []rune(con)
	if len(r) > 1 {
		return string(r[:1]) + strings.ToLower(string(r[1:]))
	}
	return con
}
