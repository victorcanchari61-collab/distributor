package servicios

// Los reportes de CRM sobre la caída de ventas (CaidaService en .NET). Todos miden lo mismo y con la misma regla:
// el estado de un cliente por cuánto cayó su compra frente al mismo tramo del mes anterior (o del año anterior).
// El alcance de quien pregunta manda: quien solo ve "sus clientes" no ve la cartera de otro.

import (
	"context"
	"slices"
	"strings"
	"time"

	"go.laravel.com/db"

	"app/support/errores"
	"app/support/net"
	"app/support/zona"
)

type CaidaEstadoResumen struct {
	Estado   string      `json:"estado"`
	Etiqueta string      `json:"etiqueta"`
	Clientes int         `json:"clientes"`
	Monto    net.Decimal `json:"monto"`
}

type CaidaFila struct {
	ID                 int64        `json:"id"`
	Codigo             string       `json:"codigo"`
	Cliente            string       `json:"cliente"`
	Documento          string       `json:"documento"`
	Telefono           *string      `json:"telefono"`
	Vendedor           *string      `json:"vendedor"`
	VendedorID         *int64       `json:"vendedorId"`
	Mercado            *string      `json:"mercado"`
	MercadoID          *int64       `json:"mercadoId"`
	Ruta               *string      `json:"ruta"`
	RutaID             *int64       `json:"rutaId"`
	CategoriaCodigo    *string      `json:"categoriaCodigo"`
	Categoria          *string      `json:"categoria"`
	CategoriaColor     *string      `json:"categoriaColor"`
	UltimaCompra       *net.Fecha   `json:"ultimaCompra"`
	DiasSinCompra      *int         `json:"diasSinCompra"`
	VentaAnterior      net.Decimal  `json:"ventaAnterior"`
	VentaActual        net.Decimal  `json:"ventaActual"`
	Variacion          net.Decimal  `json:"variacion"`
	CaidaPct           *net.Decimal `json:"caidaPct"`
	MontoRiesgo        net.Decimal  `json:"montoRiesgo"`
	Estado             string       `json:"estado"`
	SaldoPorCobrar     net.Decimal  `json:"saldoPorCobrar"`
	GestionResultado   *string      `json:"gestionResultado"`
	GestionEtiqueta    *string      `json:"gestionEtiqueta"`
	GestionTono        *string      `json:"gestionTono"`
	GestionFecha       *net.Fecha   `json:"gestionFecha"`
	ProximoSeguimiento *net.Fecha   `json:"proximoSeguimiento"`
	ProximaAccion      *string      `json:"proximaAccion"`
	SeguimientoVencido bool         `json:"seguimientoVencido"`
}

type CaidaEvolucion struct {
	Anio     int            `json:"anio"`
	Actual   []*net.Decimal `json:"actual"`
	Anterior []net.Decimal  `json:"anterior"`
}

type CaidaClientes struct {
	Periodo       CaidaPeriodoRespuesta `json:"periodo"`
	Estados       []CaidaEstadoResumen  `json:"estados"`
	VentaAnterior net.Decimal           `json:"ventaAnterior"`
	VentaActual   net.Decimal           `json:"ventaActual"`
	SoloPropios   bool                  `json:"soloPropios"`
	Items         []CaidaFila           `json:"items"`
	Evolucion     CaidaEvolucion        `json:"evolucion"`
}

// CaidaConsulta son los filtros de Clientes con caída (ConsultaCaida).
type CaidaConsulta struct {
	Desde, Hasta                  *time.Time
	MercadoID, RutaID, VendedorID *int64
	Estado, Buscar, Comparar      string
}

// ------------------------------------------------------------------ Clientes con caída

func CaidaDeClientes(ctx context.Context, c CaidaConsulta) (CaidaClientes, error) {
	if e := strings.TrimSpace(c.Estado); e != "" && caidaIndice(strings.ToUpper(e)) < 0 {
		return CaidaClientes{}, errores.Invalido("Ese estado no existe en este reporte.")
	}
	periodo, err := CaidaPeriodoDe(c.Desde, c.Hasta, c.Comparar)
	if err != nil {
		return CaidaClientes{}, err
	}
	filas, soloPropios, err := caidaFilas(ctx, periodo, c.MercadoID, c.RutaID, c.VendedorID, c.Buscar)
	if err != nil {
		return CaidaClientes{}, err
	}

	// Las tarjetas son de todo lo filtrado ANTES de elegir un estado: si no, al tocar "Crítico" las demás se
	// irían a cero y no habría cómo volver a verlas.
	estados := caidaResumenEstados(filas, func(f CaidaFila) string { return f.Estado },
		func(f CaidaFila) net.Decimal { return f.MontoRiesgo })

	items := filas
	if e := strings.TrimSpace(c.Estado); e != "" {
		items = []CaidaFila{}
		for _, f := range filas {
			if f.Estado == strings.ToUpper(e) {
				items = append(items, f)
			}
		}
	}

	anio := periodo.Hasta.Year()
	ids := make([]int64, len(items))
	for i, f := range items {
		ids[i] = f.ID
	}
	porMesActual, porMesAnterior, err := CaidaVentasPorMes(ctx, ids, anio)
	if err != nil {
		return CaidaClientes{}, err
	}
	ultimoMes := int(periodo.Hasta.Month())
	evolucion := CaidaEvolucion{Anio: anio, Actual: make([]*net.Decimal, 12), Anterior: porMesAnterior[:]}
	for i := range 12 {
		if i < ultimoMes {
			v := porMesActual[i]
			evolucion.Actual[i] = &v
		}
	}

	ordenados := slices.Clone(items)
	slices.SortStableFunc(ordenados, func(a, b CaidaFila) int {
		if d := caidaIndice(a.Estado) - caidaIndice(b.Estado); d != 0 {
			return d
		}
		if d := b.MontoRiesgo.Cmp(a.MontoRiesgo.Decimal); d != 0 {
			return d
		}
		return caidaCompararTexto(a.Cliente, b.Cliente)
	})

	return CaidaClientes{
		Periodo:       periodo.Describir(),
		Estados:       estados,
		VentaAnterior: caidaSumar(filas, func(f CaidaFila) net.Decimal { return f.VentaAnterior }),
		VentaActual:   caidaSumar(filas, func(f CaidaFila) net.Decimal { return f.VentaActual }),
		SoloPropios:   soloPropios,
		Items:         ordenados,
		Evolucion:     evolucion,
	}, nil
}

func caidaResumenEstados[T any](filas []T, estado func(T) string, monto func(T) net.Decimal) []CaidaEstadoResumen {
	resumen := make([]CaidaEstadoResumen, 0, len(CaidaEstados))
	for _, e := range CaidaEstados {
		del := []T{}
		for _, f := range filas {
			if estado(f) == e {
				del = append(del, f)
			}
		}
		resumen = append(resumen, CaidaEstadoResumen{Estado: e, Etiqueta: CaidaEtiqueta(e), Clientes: len(del),
			Monto: caidaSumar(del, monto)})
	}
	return resumen
}

// caidaFilas es una fila por cliente activo que compró en alguno de los dos tramos, con su estado, su última
// gestión y lo que debe. Es la base de Clientes con caída, de Zonas y de lo que muestra Visitas.
func caidaFilas(ctx context.Context, periodo CaidaPeriodo, mercadoID, rutaID, vendedorID *int64, buscar string) ([]CaidaFila, bool, error) {
	visibles, args, soloPropios, err := CaidaVisibles(ctx, "c")
	if err != nil {
		return nil, false, err
	}
	where := "c.Activo = 1 and " + visibles
	if mercadoID != nil {
		where, args = where+" and c.MercadoId = ?", append(args, *mercadoID)
	}
	if rutaID != nil {
		where, args = where+" and c.RutaId = ?", append(args, *rutaID)
	}
	if vendedorID != nil {
		where, args = where+" and c.VendedorId = ?", append(args, *vendedorID)
	}
	if texto := strings.TrimSpace(buscar); texto != "" {
		patron := "%" + caidaLikeEscapar(texto) + "%"
		where, args = where+" and (c.Nombre like ? or c.Documento like ?)", append(args, patron, patron)
	}
	datos, err := db.Select[CaidaCliente](ctx, caidaSelectCliente+" where "+where+" order by c.Id", args...)
	if err != nil {
		return nil, false, err
	}
	ventas, err := CaidaVentasPorCliente(ctx, periodo, nil)
	if err != nil {
		return nil, false, err
	}
	ultimas, err := CaidaUltimasCompras(ctx, nil)
	if err != nil {
		return nil, false, err
	}
	saldos, err := CaidaSaldosPorCobrar(ctx, nil)
	if err != nil {
		return nil, false, err
	}
	gestiones, err := CaidaGestionesPorCliente(ctx, nil)
	if err != nil {
		return nil, false, err
	}
	categorias, err := CaidaCategoriasPorCliente(ctx)
	if err != nil {
		return nil, false, err
	}

	hoy := zona.Hoy()
	ahora := time.Now().UTC()
	filas := []CaidaFila{}
	for _, c := range datos {
		venta, ok := ventas[c.ID]
		if !ok {
			venta = CaidaVenta{caidaCero, caidaCero}
		}
		if venta.Actual.Signo() <= 0 && venta.Anterior.Signo() <= 0 {
			continue
		}
		actual, anterior := venta.Actual.Redondear(2), venta.Anterior.Redondear(2)
		riesgo := caidaCero
		if anterior.Cmp(actual.Decimal) > 0 {
			riesgo = anterior.Menos(actual)
		}
		saldo, ok := saldos[c.ID]
		if !ok {
			saldo = caidaCero
		}
		f := CaidaFila{
			ID: c.ID, Codigo: CodigoCliente(c.ID), Cliente: c.Nombre, Documento: c.Documento, Telefono: c.Telefono,
			Vendedor: c.Vendedor, VendedorID: c.VendedorID, Mercado: c.Mercado, MercadoID: c.MercadoID,
			Ruta: c.Ruta, RutaID: c.RutaID,
			VentaAnterior: anterior, VentaActual: actual, Variacion: actual.Menos(anterior),
			CaidaPct: CaidaPct(actual, anterior), MontoRiesgo: riesgo, Estado: CaidaClasificar(actual, anterior),
			SaldoPorCobrar: saldo,
		}
		if cat, ok := categorias[c.ID]; ok {
			f.CategoriaCodigo, f.Categoria, f.CategoriaColor = &cat.Codigo, &cat.Nombre, &cat.Color
		}
		if ultima, ok := ultimas[c.ID]; ok {
			dia := caidaDiaDe(ultima)
			dias := max(0, caidaDiasEntre(dia, hoy))
			f.UltimaCompra, f.DiasSinCompra = &net.Fecha{Time: dia}, &dias
		}
		if g, ok := gestiones[c.ID]; ok {
			f.GestionResultado, f.GestionFecha, f.ProximoSeguimiento, f.ProximaAccion = g.Resultado, g.Fecha, g.Proximo, g.Accion
			if g.Resultado != nil {
				etiqueta, tono := CaidaResultadoDe(*g.Resultado)
				f.GestionEtiqueta, f.GestionTono = &etiqueta, &tono
			}
			f.SeguimientoVencido = g.Proximo != nil && g.Proximo.Before(ahora)
		}
		filas = append(filas, f)
	}
	return filas, soloPropios, nil
}

func caidaLikeEscapar(s string) string {
	return strings.NewReplacer(`\`, `\\`, "%", `\%`, "_", `\_`).Replace(s)
}

// ------------------------------------------------------------------ Qué dejó de comprar

type CaidaSituacionProducto struct {
	ProductoID    int64       `json:"productoId"`
	Codigo        string      `json:"codigo"`
	Producto      string      `json:"producto"`
	VentaAnterior net.Decimal `json:"ventaAnterior"`
	VentaActual   net.Decimal `json:"ventaActual"`
	Variacion     net.Decimal `json:"variacion"`
	Situacion     string      `json:"situacion"`
}

type CaidaQueDejoDeComprar struct {
	ClienteID int64                    `json:"clienteId"`
	Cliente   string                   `json:"cliente"`
	Periodo   CaidaPeriodoRespuesta    `json:"periodo"`
	Productos []CaidaSituacionProducto `json:"productos"`
}

func CaidaQueDejoDeComprarDe(ctx context.Context, clienteID int64, desde, hasta *time.Time, comparar string) (CaidaQueDejoDeComprar, error) {
	periodo, err := CaidaPeriodoDe(desde, hasta, comparar)
	if err != nil {
		return CaidaQueDejoDeComprar{}, err
	}
	visibles, args, _, err := CaidaVisibles(ctx, "c")
	if err != nil {
		return CaidaQueDejoDeComprar{}, err
	}
	nombres, err := db.Select[string](ctx, "select c.Nombre from Clientes c where c.Id = ? and "+visibles+" limit 1",
		append([]any{clienteID}, args...)...)
	if err != nil {
		return CaidaQueDejoDeComprar{}, err
	}
	if len(nombres) == 0 {
		existe, err := db.Select[int64](ctx, "select Id from Clientes where Id = ? limit 1", clienteID)
		if err != nil {
			return CaidaQueDejoDeComprar{}, err
		}
		if len(existe) == 0 {
			return CaidaQueDejoDeComprar{}, errores.NoEncontrado("Cliente no encontrado")
		}
		return CaidaQueDejoDeComprar{}, errores.Prohibido("Este cliente no es de tus rutas")
	}
	productos, err := CaidaProductosDelCliente(ctx, clienteID, periodo)
	if err != nil {
		return CaidaQueDejoDeComprar{}, err
	}
	return CaidaQueDejoDeComprar{ClienteID: clienteID, Cliente: nombres[0], Periodo: periodo.Describir(), Productos: productos}, nil
}

// CaidaProductosDelCliente es cada producto que el cliente compró en alguno de los dos tramos, con qué le pasó:
// lo dejó, es nuevo, igual, compra más o compra menos. Lo que dejó de comprar va primero.
func CaidaProductosDelCliente(ctx context.Context, clienteID int64, p CaidaPeriodo) ([]CaidaSituacionProducto, error) {
	ai, af, bi, bf := p.ActualIni(), p.ActualFin(), p.AnteriorIni(), p.AnteriorFin()
	type fila struct {
		ProductoID int64       `db:"ProductoId"`
		Codigo     *string     `db:"Codigo"`
		Producto   *string     `db:"Producto"`
		Actual     net.Decimal `db:"Actual"`
		Anterior   net.Decimal `db:"Anterior"`
	}
	filas, err := db.Select[fila](ctx, `select d.ProductoId, max(pr.Codigo) as Codigo, max(pr.Nombre) as Producto,
		coalesce(sum(case when n.Fecha >= ? and n.Fecha < ? then `+caidaSumaLinea+` else 0.0 end), 0.0) as Actual,
		coalesce(sum(case when n.Fecha >= ? and n.Fecha < ? then `+caidaSumaLinea+` else 0.0 end), 0.0) as Anterior
		from NotaVentaDetalle d join NotasVenta n on n.Id = d.NotaVentaId join Productos pr on pr.Id = d.ProductoId
		where d.Anulado = 0 and n.ClienteId = ? and n.Estado <> 'ANULADA'
		and ((n.Fecha >= ? and n.Fecha < ?) or (n.Fecha >= ? and n.Fecha < ?))
		group by d.ProductoId`, ai, af, bi, bf, clienteID, ai, af, bi, bf)
	if err != nil {
		return nil, err
	}
	situacion := func(actual, anterior net.Decimal) string {
		switch {
		case anterior.Signo() > 0 && actual.Signo() <= 0:
			return "DEJO"
		case anterior.Signo() <= 0 && actual.Signo() > 0:
			return "NUEVO"
		case actual.Cmp(anterior.Decimal) == 0:
			return "IGUAL"
		case actual.Cmp(anterior.Decimal) > 0:
			return "MAS"
		}
		return "MENOS"
	}
	orden := []string{"DEJO", "MENOS", "IGUAL", "MAS", "NUEVO"}
	productos := make([]CaidaSituacionProducto, 0, len(filas))
	for _, f := range filas {
		codigo, nombre := "", ""
		if f.Codigo != nil {
			codigo = *f.Codigo
		}
		if f.Producto != nil {
			nombre = *f.Producto
		}
		productos = append(productos, CaidaSituacionProducto{
			ProductoID: f.ProductoID, Codigo: codigo, Producto: nombre,
			VentaAnterior: f.Anterior.Redondear(2), VentaActual: f.Actual.Redondear(2),
			Variacion: f.Actual.Menos(f.Anterior).Redondear(2), Situacion: situacion(f.Actual, f.Anterior),
		})
	}
	slices.SortStableFunc(productos, func(a, b CaidaSituacionProducto) int {
		if d := slices.Index(orden, a.Situacion) - slices.Index(orden, b.Situacion); d != 0 {
			return d
		}
		if d := a.Variacion.Cmp(b.Variacion.Decimal); d != 0 {
			return d
		}
		return caidaCompararTexto(a.Producto, b.Producto)
	})
	return productos, nil
}

// ------------------------------------------------------------------ Vendedores con caída

type CaidaVendedorFila struct {
	UsuarioID        int64        `json:"usuarioId"`
	Vendedor         string       `json:"vendedor"`
	VentaAnterior    net.Decimal  `json:"ventaAnterior"`
	VentaActual      net.Decimal  `json:"ventaActual"`
	Variacion        net.Decimal  `json:"variacion"`
	CaidaPct         *net.Decimal `json:"caidaPct"`
	Estado           string       `json:"estado"`
	Clientes         int          `json:"clientes"`
	ClientesEnCaida  int          `json:"clientesEnCaida"`
	ClientesCriticos int          `json:"clientesCriticos"`
	MontoRiesgo      net.Decimal  `json:"montoRiesgo"`
}

type CaidaVendedores struct {
	Periodo CaidaPeriodoRespuesta `json:"periodo"`
	Estados []CaidaEstadoResumen  `json:"estados"`
	Items   []CaidaVendedorFila   `json:"items"`
}

func CaidaDeVendedores(ctx context.Context, desde, hasta *time.Time, comparar string) (CaidaVendedores, error) {
	periodo, err := CaidaPeriodoDe(desde, hasta, comparar)
	if err != nil {
		return CaidaVendedores{}, err
	}
	visibles, args, _, err := CaidaVisibles(ctx, "c")
	if err != nil {
		return CaidaVendedores{}, err
	}
	ai, af, bi, bf := periodo.ActualIni(), periodo.ActualFin(), periodo.AnteriorIni(), periodo.AnteriorFin()
	type linea struct {
		UsuarioID *int64      `db:"UsuarioId"`
		ClienteID int64       `db:"ClienteId"`
		Actual    net.Decimal `db:"Actual"`
		Anterior  net.Decimal `db:"Anterior"`
	}
	lineas, err := db.Select[linea](ctx, `select n.UsuarioId, n.ClienteId,
		coalesce(sum(case when n.Fecha >= ? and n.Fecha < ? then `+caidaSumaLinea+` else 0.0 end), 0.0) as Actual,
		coalesce(sum(case when n.Fecha >= ? and n.Fecha < ? then `+caidaSumaLinea+` else 0.0 end), 0.0) as Anterior
		from NotaVentaDetalle d join NotasVenta n on n.Id = d.NotaVentaId
		where d.Anulado = 0 and n.Estado <> 'ANULADA'
		and n.ClienteId in (select c.Id from Clientes c where `+visibles+`)
		and ((n.Fecha >= ? and n.Fecha < ?) or (n.Fecha >= ? and n.Fecha < ?))
		group by n.UsuarioId, n.ClienteId`, append(append([]any{ai, af, bi, bf}, args...), ai, af, bi, bf)...)
	if err != nil {
		return CaidaVendedores{}, err
	}
	type usuario struct {
		ID     int64  `db:"Id"`
		Nombre string `db:"Nombre"`
	}
	usuarios, err := db.Select[usuario](ctx, "select Id, Nombre from Usuarios")
	if err != nil {
		return CaidaVendedores{}, err
	}
	nombres := map[int64]string{}
	for _, u := range usuarios {
		nombres[u.ID] = u.Nombre
	}

	orden, grupos := []int64{}, map[int64][]linea{}
	for _, l := range lineas {
		clave := int64(0)
		if l.UsuarioID != nil {
			clave = *l.UsuarioID
		}
		if _, ok := grupos[clave]; !ok {
			orden = append(orden, clave)
		}
		grupos[clave] = append(grupos[clave], l)
	}
	enCaida := []string{CaidaCritico, CaidaRiesgo, CaidaSeguimiento}
	filas := []CaidaVendedorFila{}
	for _, clave := range orden {
		g := grupos[clave]
		actual := caidaSumar(g, func(l linea) net.Decimal { return l.Actual }).Redondear(2)
		anterior := caidaSumar(g, func(l linea) net.Decimal { return l.Anterior }).Redondear(2)
		criticos, cayendo, riesgo := 0, 0, caidaCero
		for _, l := range g {
			estado := CaidaClasificar(l.Actual, l.Anterior)
			if estado == CaidaCritico {
				criticos++
			}
			if slices.Contains(enCaida, estado) {
				cayendo++
				riesgo = riesgo.Mas(caidaMayor(caidaCero, l.Anterior.Menos(l.Actual)))
			}
		}
		vendedor := "Sin vendedor"
		if clave != 0 {
			vendedor = "Vendedor"
			if n, ok := nombres[clave]; ok {
				vendedor = n
			}
		}
		f := CaidaVendedorFila{UsuarioID: clave, Vendedor: vendedor, VentaAnterior: anterior, VentaActual: actual,
			Variacion: actual.Menos(anterior), CaidaPct: CaidaPct(actual, anterior), Estado: CaidaClasificar(actual, anterior),
			Clientes: len(g), ClientesEnCaida: cayendo, ClientesCriticos: criticos, MontoRiesgo: riesgo.Redondear(2)}
		if f.VentaActual.Signo() > 0 || f.VentaAnterior.Signo() > 0 {
			filas = append(filas, f)
		}
	}

	estados := caidaResumenEstados(filas, func(f CaidaVendedorFila) string { return f.Estado },
		func(f CaidaVendedorFila) net.Decimal {
			return caidaMayor(caidaCero, f.VentaAnterior.Menos(f.VentaActual))
		})
	items := slices.Clone(filas)
	slices.SortStableFunc(items, func(a, b CaidaVendedorFila) int {
		if d := caidaIndice(a.Estado) - caidaIndice(b.Estado); d != 0 {
			return d
		}
		return a.Variacion.Cmp(b.Variacion.Decimal)
	})
	return CaidaVendedores{Periodo: periodo.Describir(), Estados: estados, Items: items}, nil
}

// ------------------------------------------------------------------ Zonas (tablero)

type CaidaZona struct {
	ZonaID         *int64       `json:"zonaId"`
	Nombre         string       `json:"nombre"`
	Clientes       int          `json:"clientes"`
	ConVentas      int          `json:"conVentas"`
	Criticos       int          `json:"criticos"`
	EnRiesgo       int          `json:"enRiesgo"`
	EnSeguimiento  int          `json:"enSeguimiento"`
	SinComparacion int          `json:"sinComparacion"`
	VentaAnterior  net.Decimal  `json:"ventaAnterior"`
	VentaActual    net.Decimal  `json:"ventaActual"`
	Variacion      net.Decimal  `json:"variacion"`
	CaidaPct       *net.Decimal `json:"caidaPct"`
	VentaPerdida   net.Decimal  `json:"ventaPerdida"`
	SaldoPorCobrar net.Decimal  `json:"saldoPorCobrar"`
}

type CaidaZonas struct {
	Periodo     CaidaPeriodoRespuesta `json:"periodo"`
	Agrupar     string                `json:"agrupar"`
	SoloPropios bool                  `json:"soloPropios"`
	Items       []CaidaZona           `json:"items"`
}

// CaidaDeZonas es cómo le va a cada mercado o ruta frente al mismo tramo del mes (o año) anterior.
func CaidaDeZonas(ctx context.Context, desde, hasta *time.Time, agrupar, comparar string) (CaidaZonas, error) {
	por := strings.ToLower(strings.TrimSpace(agrupar))
	if por == "" {
		por = "mercado"
	}
	if por != "mercado" && por != "ruta" {
		return CaidaZonas{}, errores.Invalido("Agrupa por mercado o por ruta.")
	}
	porMercado := por == "mercado"

	periodo, err := CaidaPeriodoDe(desde, hasta, comparar)
	if err != nil {
		return CaidaZonas{}, err
	}
	filas, soloPropios, err := caidaFilas(ctx, periodo, nil, nil, nil, "")
	if err != nil {
		return CaidaZonas{}, err
	}

	columna, tabla, sinZona := "c.MercadoId", "Mercados", "Sin mercado"
	if !porMercado {
		columna, tabla, sinZona = "c.RutaId", "Rutas", "Sin ruta"
	}
	visibles, args, _, err := CaidaVisibles(ctx, "c")
	if err != nil {
		return CaidaZonas{}, err
	}
	type activo struct {
		ZonaID   *int64 `db:"ZonaId"`
		Clientes int    `db:"Clientes"`
	}
	activos, err := db.Select[activo](ctx, "select "+columna+" as ZonaId, count(*) as Clientes from Clientes c where c.Activo = 1 and "+
		visibles+" group by "+columna, args...)
	if err != nil {
		return CaidaZonas{}, err
	}
	type nombre struct {
		ID     int64  `db:"Id"`
		Nombre string `db:"Nombre"`
	}
	lista, err := db.Select[nombre](ctx, "select Id, Nombre from "+tabla)
	if err != nil {
		return CaidaZonas{}, err
	}
	nombres := map[int64]string{}
	for _, n := range lista {
		nombres[n.ID] = n.Nombre
	}

	zonaDe := func(f CaidaFila) *int64 {
		if porMercado {
			return f.MercadoID
		}
		return f.RutaID
	}
	clave := func(z *int64) int64 {
		if z == nil {
			return -1
		}
		return *z
	}
	totales := map[int64]int{}
	for _, a := range activos {
		k := int64(0)
		if a.ZonaID != nil {
			k = *a.ZonaID
		}
		totales[k] = a.Clientes
	}
	// Todas las zonas que tienen clientes o ventas, aunque estén sin actividad.
	zonas, vistas := []*int64{}, map[int64]bool{}
	agregar := func(z *int64) {
		if !vistas[clave(z)] {
			vistas[clave(z)] = true
			zonas = append(zonas, z)
		}
	}
	for _, a := range activos {
		agregar(a.ZonaID)
	}
	for _, f := range filas {
		agregar(zonaDe(f))
	}

	items := make([]CaidaZona, 0, len(zonas))
	for _, z := range zonas {
		clientes := []CaidaFila{}
		for _, f := range filas {
			if clave(zonaDe(f)) == clave(z) {
				clientes = append(clientes, f)
			}
		}
		cuenta := func(estado string) int {
			n := 0
			for _, c := range clientes {
				if c.Estado == estado {
					n++
				}
			}
			return n
		}
		actual := caidaSumar(clientes, func(c CaidaFila) net.Decimal { return c.VentaActual })
		anterior := caidaSumar(clientes, func(c CaidaFila) net.Decimal { return c.VentaAnterior })
		nombreZona := sinZona
		if z != nil {
			if n, ok := nombres[*z]; ok {
				nombreZona = n
			}
		}
		total := 0
		if z == nil {
			total = totales[0]
		} else {
			total = totales[*z]
		}
		items = append(items, CaidaZona{ZonaID: z, Nombre: nombreZona, Clientes: total, ConVentas: len(clientes),
			Criticos: cuenta(CaidaCritico), EnRiesgo: cuenta(CaidaRiesgo), EnSeguimiento: cuenta(CaidaSeguimiento),
			SinComparacion: cuenta(CaidaSinBase), VentaAnterior: anterior, VentaActual: actual,
			Variacion: actual.Menos(anterior), CaidaPct: CaidaPct(actual, anterior),
			VentaPerdida:   caidaSumar(clientes, func(c CaidaFila) net.Decimal { return c.MontoRiesgo }),
			SaldoPorCobrar: caidaSumar(clientes, func(c CaidaFila) net.Decimal { return c.SaldoPorCobrar })})
	}
	slices.SortStableFunc(items, func(a, b CaidaZona) int {
		if d := b.VentaPerdida.Cmp(a.VentaPerdida.Decimal); d != 0 {
			return d
		}
		if d := a.Variacion.Cmp(b.Variacion.Decimal); d != 0 {
			return d
		}
		return caidaCompararTexto(a.Nombre, b.Nombre)
	})
	return CaidaZonas{Periodo: periodo.Describir(), Agrupar: por, SoloPropios: soloPropios, Items: items}, nil
}
