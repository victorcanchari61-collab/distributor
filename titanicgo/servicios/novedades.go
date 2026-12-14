package servicios

import (
	"context"
	"slices"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"golang.org/x/text/collate"
	"golang.org/x/text/language"

	"app/models"
	"app/support/errores"
	"app/support/net"
	"app/tiemporeal"
)

// Novedades de entrega (NovedadService en .NET): el catálogo de motivos y de resultados de la revisión, y el
// listado de lo que no se entregó completo con la revisión de lo que vuelve en el camión. Lo que registra las
// novedades al entregar un pedido vive en ventas_novedades.go, junto a quien lo usa.

// novedadTipoRecojo es el tipo con el que un recojo sale en el listado: no es una novedad, pero también es
// mercadería que vuelve en el camión y se revisa aquí.
const novedadTipoRecojo = "RECOJO"

// Los dos resultados sembrados: los usan las revisiones que llegan con el estado de antes del catálogo.
const (
	resultadoVolvioCompleta int64 = 1
	resultadoFaltoAlgo      int64 = 2
)

// novedadesMaximoExportar: un papel de más de un par de miles de filas ya no lo lee nadie.
const novedadesMaximoExportar = 2000

// ------------------------------------------------------------------ Motivos

type MotivoNovedadDatos struct {
	Nombre           string  `json:"nombre"`
	Descripcion      *string `json:"descripcion"`
	RegresaAlAlmacen bool    `json:"regresaAlAlmacen"`
	Activo           bool    `json:"activo"`
}

type MotivoNovedadRespuesta struct {
	ID               int64   `json:"id" db:"Id"`
	Nombre           string  `json:"nombre" db:"Nombre"`
	Descripcion      *string `json:"descripcion" db:"Descripcion"`
	RegresaAlAlmacen bool    `json:"regresaAlAlmacen" db:"RegresaAlAlmacen"`
	Activo           bool    `json:"activo" db:"Activo"`
	Usos             int     `json:"usos" db:"Usos"`
}

type MotivoNovedadOpcion struct {
	ID          int64   `json:"id" db:"Id"`
	Nombre      string  `json:"nombre" db:"Nombre"`
	Descripcion *string `json:"descripcion" db:"Descripcion"`
}

type novedadAviso struct {
	ID int64 `json:"id"`
}

func MotivosNovedad(ctx context.Context) ([]MotivoNovedadRespuesta, error) {
	return motivosNovedad(ctx, nil)
}

func motivosNovedad(ctx context.Context, id *int64) ([]MotivoNovedadRespuesta, error) {
	donde, args := "", []any{}
	if id != nil {
		donde, args = "where m.Id = ?", append(args, *id)
	}
	return db.Select[MotivoNovedadRespuesta](ctx, `select m.Id, m.Nombre, m.Descripcion, m.RegresaAlAlmacen, m.Activo,
		(select count(*) from NovedadesEntrega n where n.MotivoId = m.Id) as Usos
		from MotivosNovedad m `+donde+` order by m.Activo desc, m.Nombre`, args...)
}

// MotivosNovedadOpciones son los activos, para elegir uno al entregar un pedido.
func MotivosNovedadOpciones(ctx context.Context) ([]MotivoNovedadOpcion, error) {
	return db.Select[MotivoNovedadOpcion](ctx,
		"select Id, Nombre, Descripcion from MotivosNovedad where Activo = 1 order by Nombre")
}

func CrearMotivoNovedad(ctx context.Context, d MotivoNovedadDatos) (MotivoNovedadRespuesta, error) {
	nombre, err := novedadExigir(d.Nombre, "Ponle un nombre al motivo")
	if err != nil {
		return MotivoNovedadRespuesta{}, err
	}
	if err := novedadNombreLibre(ctx, "MotivosNovedad", nombre, 0, "Ya existe un motivo con ese nombre"); err != nil {
		return MotivoNovedadRespuesta{}, err
	}
	m := models.MotivoNovedad{Nombre: nombre, Descripcion: limpiar(d.Descripcion), RegresaAlAlmacen: d.RegresaAlAlmacen,
		Activo: d.Activo, FechaCreacion: net.Ahora()}
	if err := model.Create(ctx, &m); err != nil {
		return MotivoNovedadRespuesta{}, err
	}
	tiemporeal.Avisar("novedades", "motivoCreado", novedadAviso{m.ID})
	return motivoNovedad(ctx, m.ID)
}

func EditarMotivoNovedad(ctx context.Context, id int64, d MotivoNovedadDatos) (MotivoNovedadRespuesta, error) {
	m, err := novedadUna[models.MotivoNovedad](ctx, "Motivo no encontrado", "select * from MotivosNovedad where Id = ?", id)
	if err != nil {
		return MotivoNovedadRespuesta{}, err
	}
	nombre, err := novedadExigir(d.Nombre, "Ponle un nombre al motivo")
	if err != nil {
		return MotivoNovedadRespuesta{}, err
	}
	if err := novedadNombreLibre(ctx, "MotivosNovedad", nombre, id, "Ya existe un motivo con ese nombre"); err != nil {
		return MotivoNovedadRespuesta{}, err
	}
	m.Nombre, m.Descripcion, m.RegresaAlAlmacen, m.Activo = nombre, limpiar(d.Descripcion), d.RegresaAlAlmacen, d.Activo
	if err := model.Save(ctx, &m); err != nil {
		return MotivoNovedadRespuesta{}, err
	}
	tiemporeal.Avisar("novedades", "motivoActualizado", novedadAviso{m.ID})
	return motivoNovedad(ctx, id)
}

func motivoNovedad(ctx context.Context, id int64) (MotivoNovedadRespuesta, error) {
	lista, err := motivosNovedad(ctx, &id)
	if err != nil {
		return MotivoNovedadRespuesta{}, err
	}
	return lista[0], nil
}

// ------------------------------------------------------------------ Resultados de la revisión

type ResultadoRevisionDatos struct {
	Nombre      string  `json:"nombre"`
	Descripcion *string `json:"descripcion"`
	VolvioTodo  bool    `json:"volvioTodo"`
	Activo      bool    `json:"activo"`
}

type ResultadoRevisionRespuesta struct {
	ID          int64   `json:"id" db:"Id"`
	Nombre      string  `json:"nombre" db:"Nombre"`
	Descripcion *string `json:"descripcion" db:"Descripcion"`
	VolvioTodo  bool    `json:"volvioTodo" db:"VolvioTodo"`
	Activo      bool    `json:"activo" db:"Activo"`
	Usos        int     `json:"usos" db:"Usos"`
}

type ResultadoRevisionOpcion struct {
	ID          int64   `json:"id" db:"Id"`
	Nombre      string  `json:"nombre" db:"Nombre"`
	Descripcion *string `json:"descripcion" db:"Descripcion"`
	VolvioTodo  bool    `json:"volvioTodo" db:"VolvioTodo"`
}

func ResultadosRevision(ctx context.Context) ([]ResultadoRevisionRespuesta, error) {
	return resultadosRevision(ctx, nil)
}

func resultadosRevision(ctx context.Context, id *int64) ([]ResultadoRevisionRespuesta, error) {
	donde, args := "", []any{}
	if id != nil {
		donde, args = "where r.Id = ?", append(args, *id)
	}
	return db.Select[ResultadoRevisionRespuesta](ctx, `select r.Id, r.Nombre, r.Descripcion, r.VolvioTodo, r.Activo,
		(select count(*) from NovedadesEntrega n where n.ResultadoRevisionId = r.Id) as Usos
		from ResultadosRevision r `+donde+` order by r.Activo desc, r.Id`, args...)
}

// ResultadosRevisionOpciones son los activos, para elegir uno al revisar una novedad.
func ResultadosRevisionOpciones(ctx context.Context) ([]ResultadoRevisionOpcion, error) {
	return db.Select[ResultadoRevisionOpcion](ctx,
		"select Id, Nombre, Descripcion, VolvioTodo from ResultadosRevision where Activo = 1 order by Id")
}

func CrearResultadoRevision(ctx context.Context, d ResultadoRevisionDatos) (ResultadoRevisionRespuesta, error) {
	nombre, err := novedadExigir(d.Nombre, "Ponle un nombre al resultado")
	if err != nil {
		return ResultadoRevisionRespuesta{}, err
	}
	if err := novedadNombreLibre(ctx, "ResultadosRevision", nombre, 0, "Ya existe un resultado con ese nombre"); err != nil {
		return ResultadoRevisionRespuesta{}, err
	}
	r := models.ResultadoRevision{Nombre: nombre, Descripcion: limpiar(d.Descripcion), VolvioTodo: d.VolvioTodo,
		Activo: d.Activo, FechaCreacion: net.Ahora()}
	if err := model.Create(ctx, &r); err != nil {
		return ResultadoRevisionRespuesta{}, err
	}
	tiemporeal.Avisar("novedades", "resultadoCreado", novedadAviso{r.ID})
	return resultadoRevision(ctx, r.ID)
}

func EditarResultadoRevision(ctx context.Context, id int64, d ResultadoRevisionDatos) (ResultadoRevisionRespuesta, error) {
	r, err := novedadUna[models.ResultadoRevision](ctx, "Resultado no encontrado", "select * from ResultadosRevision where Id = ?", id)
	if err != nil {
		return ResultadoRevisionRespuesta{}, err
	}
	nombre, err := novedadExigir(d.Nombre, "Ponle un nombre al resultado")
	if err != nil {
		return ResultadoRevisionRespuesta{}, err
	}
	if err := novedadNombreLibre(ctx, "ResultadosRevision", nombre, id, "Ya existe un resultado con ese nombre"); err != nil {
		return ResultadoRevisionRespuesta{}, err
	}
	// Cambiar si "volvió todo" dejaría revisiones con un estado que ya no corresponde a su resultado.
	if r.VolvioTodo != d.VolvioTodo {
		usos, err := db.SelectOne[int](ctx, "select count(*) from NovedadesEntrega where ResultadoRevisionId = ?", id)
		if err != nil {
			return ResultadoRevisionRespuesta{}, err
		}
		if usos > 0 {
			return ResultadoRevisionRespuesta{}, errores.Invalido(
				"Este resultado ya se usó en revisiones: no se puede cambiar si volvió todo. Crea otro resultado.")
		}
	}
	r.Nombre, r.Descripcion, r.VolvioTodo, r.Activo = nombre, limpiar(d.Descripcion), d.VolvioTodo, d.Activo
	if err := model.Save(ctx, &r); err != nil {
		return ResultadoRevisionRespuesta{}, err
	}
	tiemporeal.Avisar("novedades", "resultadoActualizado", novedadAviso{r.ID})
	return resultadoRevision(ctx, id)
}

func resultadoRevision(ctx context.Context, id int64) (ResultadoRevisionRespuesta, error) {
	lista, err := resultadosRevision(ctx, &id)
	if err != nil {
		return ResultadoRevisionRespuesta{}, err
	}
	return lista[0], nil
}

// ------------------------------------------------------------------ Listado

// NovedadRespuesta es una fila del listado: una novedad de entrega o un recojo. Las cantidades van en unidad
// base; la pantalla las parte en cajas y sueltas.
type NovedadRespuesta struct {
	ID                      int64        `json:"id" db:"Id"`
	Tipo                    string       `json:"tipo" db:"Tipo"`
	Fecha                   net.Fecha    `json:"fecha" db:"Fecha"`
	Estado                  string       `json:"estado" db:"Estado"`
	PedidoID                int64        `json:"pedidoId" db:"PedidoId"`
	Pedido                  string       `json:"pedido" db:"Pedido"`
	Cliente                 string       `json:"cliente" db:"Cliente"`
	DespachoID              *int64       `json:"despachoId" db:"DespachoId"`
	Despacho                *string      `json:"despacho" db:"Despacho"`
	NotaVentaID             *int64       `json:"notaVentaId" db:"NotaVentaId"`
	NotaVenta               *string      `json:"notaVenta" db:"NotaVenta"`
	ProductoID              int64        `json:"productoId" db:"ProductoId"`
	Codigo                  string       `json:"codigo" db:"Codigo"`
	Producto                string       `json:"producto" db:"Producto"`
	Presentacion            *string      `json:"presentacion" db:"Presentacion"`
	Factor                  net.Decimal  `json:"factor" db:"Factor"`
	UnidadBase              string       `json:"unidadBase" db:"UnidadBase"`
	CantidadPedida          net.Decimal  `json:"cantidadPedida" db:"CantidadPedida"`
	CantidadEntregada       net.Decimal  `json:"cantidadEntregada" db:"CantidadEntregada"`
	CantidadNoEntregada     net.Decimal  `json:"cantidadNoEntregada" db:"CantidadNoEntregada"`
	Importe                 net.Decimal  `json:"importe" db:"Importe"`
	MotivoID                int64        `json:"motivoId" db:"MotivoId"`
	Motivo                  string       `json:"motivo" db:"Motivo"`
	RegresaAlAlmacen        bool         `json:"regresaAlAlmacen" db:"RegresaAlAlmacen"`
	Observacion             *string      `json:"observacion" db:"Observacion"`
	Usuario                 *string      `json:"usuario" db:"Usuario"`
	CantidadRegresada       *net.Decimal `json:"cantidadRegresada" db:"CantidadRegresada"`
	VerificadoPor           *string      `json:"verificadoPor" db:"VerificadoPor"`
	VerificadoEn            *net.Fecha   `json:"verificadoEn" db:"VerificadoEn"`
	ObservacionVerificacion *string      `json:"observacionVerificacion" db:"ObservacionVerificacion"`
	ResultadoID             *int64       `json:"resultadoId" db:"ResultadoId"`
	Resultado               *string      `json:"resultado" db:"Resultado"`
}

// novedadSqlNovedades es una novedad de entrega como fila del listado (Proyectar en .NET).
const novedadSqlNovedades = `select n.Id, n.Tipo, n.Fecha, n.Estado, n.PedidoId, pe.Numero as Pedido, c.Nombre as Cliente,
	n.DespachoId, d.Numero as Despacho, n.NotaVentaId, nv.Numero as NotaVenta, n.ProductoId, p.Codigo,
	p.Nombre as Producto, pr.Nombre as Presentacion, case when pr.Id is not null then pr.Factor else 1.0 end as Factor,
	coalesce(u.Codigo, '') as UnidadBase, n.CantidadPedida, n.CantidadEntregada,
	n.CantidadPedida - n.CantidadEntregada as CantidadNoEntregada, n.Importe, n.MotivoId, m.Nombre as Motivo,
	m.RegresaAlAlmacen, n.Observacion, us.Nombre as Usuario, n.CantidadRegresada, ve.Nombre as VerificadoPor,
	n.VerificadoEn, n.ObservacionVerificacion, n.ResultadoRevisionId as ResultadoId, rr.Nombre as Resultado
	from NovedadesEntrega n
	join Pedidos pe on pe.Id = n.PedidoId
	join Clientes c on c.Id = pe.ClienteId
	left join Despachos d on d.Id = n.DespachoId
	left join NotasVenta nv on nv.Id = n.NotaVentaId
	join Productos p on p.Id = n.ProductoId
	left join UnidadesMedida u on u.Id = p.UnidadBaseId
	left join ProductoPresentaciones pr on pr.Id = n.PresentacionId
	join MotivosNovedad m on m.Id = n.MotivoId
	left join Usuarios us on us.Id = n.UsuarioId
	left join Usuarios ve on ve.Id = n.VerificadoPorId
	left join ResultadosRevision rr on rr.Id = n.ResultadoRevisionId`

// novedadSqlRecojos es un recojo como fila del listado, con las mismas columnas en el mismo orden: el union
// las empareja por posición. Su estado se dice como el de una novedad y siempre vuelve al almacén.
const novedadSqlRecojos = `select r.Id, 'RECOJO', r.Fecha,
	case when r.Estado = 'VERIFICADO' then 'RECIBIDA' when r.Estado = 'ANULADO' then 'ANULADA' else 'PENDIENTE' end,
	coalesce(nv.PedidoId, 0), case when pe.Id is not null then pe.Numero else nv.Numero end, c.Nombre,
	null, null, r.NotaVentaId, nv.Numero, r.ProductoId, p.Codigo, p.Nombre, pr.Nombre,
	case when pr.Id is not null then pr.Factor else 1.0 end, coalesce(u.Codigo, ''), r.Cantidad, 0.0, r.Cantidad,
	r.Importe, r.MotivoId, m.Nombre, true, r.Observacion, us.Nombre,
	case when r.Estado = 'VERIFICADO' then r.Cantidad end, ve.Nombre, r.VerificadoEn,
	case when a.Id is not null then concat('Entró a ', a.Nombre) end, null, null
	from RecojosVenta r
	join NotasVenta nv on nv.Id = r.NotaVentaId
	left join Pedidos pe on pe.Id = nv.PedidoId
	join Clientes c on c.Id = nv.ClienteId
	join Productos p on p.Id = r.ProductoId
	left join UnidadesMedida u on u.Id = p.UnidadBaseId
	left join ProductoPresentaciones pr on pr.Id = r.PresentacionId
	join MotivosNovedad m on m.Id = r.MotivoId
	left join Usuarios us on us.Id = r.UsuarioId
	left join Usuarios ve on ve.Id = r.VerificadoPorId
	left join Almacenes a on a.Id = r.AlmacenId`

// novedadesFiltradas es la búsqueda, los filtros y el orden del listado; lo comparten la pantalla y el PDF. Se
// filtra sobre la fila ya armada, así un mismo filtro sirve para novedades y recojos.
func novedadesFiltradas(c ConsultaTabla) (string, []any) {
	var donde []string
	var args []any
	if texto := c.TextoBuscado(); texto != "" {
		like := Like(texto)
		donde = append(donde, `(x.Producto like ? or x.Codigo like ? or x.Pedido like ? or x.Cliente like ?
			or x.Motivo like ? or (x.Despacho is not null and x.Despacho like ?))`)
		args = append(args, like, like, like, like, like, like)
	}
	// Producto, pedido, cliente y despacho se eligen de una lista, así que llegan exactos.
	for _, columna := range []struct{ filtro, campo string }{{"pedido", "Pedido"}, {"cliente", "Cliente"},
		{"despacho", "Despacho"}, {"producto", "Producto"}, {"motivo", "Motivo"}, {"tipo", "Tipo"}} {
		if v := c.ValorDe(columna.filtro); v != "" {
			donde = append(donde, "x."+columna.campo+" = ?")
			args = append(args, v)
		}
	}
	// Las anuladas no cuentan: solo salen si se piden expresamente.
	if v := c.ValorDe("estado"); v != "" {
		donde = append(donde, "x.Estado = ?")
		args = append(args, v)
	} else {
		donde = append(donde, "x.Estado <> ?")
		args = append(args, NovedadAnulada)
	}
	desde, hasta := inventarioRangoFechas(c, "fecha")
	if desde != nil {
		donde = append(donde, "x.Fecha >= ?")
		args = append(args, *desde)
	}
	if hasta != nil {
		donde = append(donde, "x.Fecha <= ?")
		args = append(args, *hasta)
	}

	columna := map[string]string{"pedido": "x.Pedido", "cliente": "x.Cliente", "producto": "x.Producto",
		"motivo": "x.Motivo", "estado": "x.Estado", "importe": "x.Importe"}[c.Columna()]
	if columna == "" {
		columna = "x.Fecha"
	}
	sentido := ""
	if c.Descendente() {
		sentido = " desc"
	}
	sql := "select * from (" + novedadSqlNovedades + " union all " + novedadSqlRecojos + ") x where " +
		strings.Join(donde, " and ") + " order by " + columna + sentido + ", x.Id" + sentido
	return sql, args
}

func ListarNovedades(ctx context.Context, c ConsultaTabla) (Pagina[NovedadRespuesta], error) {
	sql, args := novedadesFiltradas(c)
	total, err := db.SelectOne[int](ctx, "select count(*) from ("+sql+") t", args...)
	if err != nil {
		return Pagina[NovedadRespuesta]{}, err
	}
	items, err := db.Select[NovedadRespuesta](ctx, sql+" limit ? offset ?",
		append(args, c.PorPaginaSegura(), c.Desplazamiento())...)
	if err != nil {
		return Pagina[NovedadRespuesta]{}, err
	}
	return Pagina[NovedadRespuesta]{Items: items, Total: total, Pagina: c.PaginaSegura(), PorPagina: c.PorPaginaSegura()}, nil
}

// ExportarNovedades es lo que el listado muestra, sin paginar: para el papel, con los mismos filtros y orden.
func ExportarNovedades(ctx context.Context, c ConsultaTabla) ([]NovedadRespuesta, int, error) {
	sql, args := novedadesFiltradas(c)
	total, err := db.SelectOne[int](ctx, "select count(*) from ("+sql+") t", args...)
	if err != nil {
		return nil, 0, err
	}
	filas, err := db.Select[NovedadRespuesta](ctx, sql+" limit ?", append(args, novedadesMaximoExportar)...)
	return filas, total, err
}

func novedad(ctx context.Context, id int64) (NovedadRespuesta, error) {
	return novedadUna[NovedadRespuesta](ctx, "Novedad no encontrada", novedadSqlNovedades+" where n.Id = ?", id)
}

type NovedadOpciones struct {
	Productos []string `json:"productos"`
	Pedidos   []string `json:"pedidos"`
	Clientes  []string `json:"clientes"`
	Despachos []string `json:"despachos"`
	Motivos   []string `json:"motivos"`
}

// OpcionesNovedades es lo que hay para elegir en los filtros: solo lo que de verdad aparece en alguna novedad o
// recojo. Ofrecerlos todos serían miles de clientes para encontrar dos.
func OpcionesNovedades(ctx context.Context) (NovedadOpciones, error) {
	var o NovedadOpciones
	pares := []struct {
		destino            *[]string
		novedades, recojos string
	}{
		{&o.Productos, "select distinct p.Nombre from NovedadesEntrega n join Productos p on p.Id = n.ProductoId",
			"select distinct p.Nombre from RecojosVenta r join Productos p on p.Id = r.ProductoId"},
		{&o.Pedidos, "select distinct pe.Numero from NovedadesEntrega n join Pedidos pe on pe.Id = n.PedidoId",
			`select distinct case when pe.Id is not null then pe.Numero else nv.Numero end from RecojosVenta r
			join NotasVenta nv on nv.Id = r.NotaVentaId left join Pedidos pe on pe.Id = nv.PedidoId`},
		{&o.Clientes, `select distinct c.Nombre from NovedadesEntrega n join Pedidos pe on pe.Id = n.PedidoId
			join Clientes c on c.Id = pe.ClienteId`,
			`select distinct c.Nombre from RecojosVenta r join NotasVenta nv on nv.Id = r.NotaVentaId
			join Clientes c on c.Id = nv.ClienteId`},
		{&o.Motivos, "select distinct m.Nombre from NovedadesEntrega n join MotivosNovedad m on m.Id = n.MotivoId",
			"select distinct m.Nombre from RecojosVenta r join MotivosNovedad m on m.Id = r.MotivoId"},
	}
	for _, p := range pares {
		a, err := db.Select[string](ctx, p.novedades)
		if err != nil {
			return o, err
		}
		b, err := db.Select[string](ctx, p.recojos)
		if err != nil {
			return o, err
		}
		*p.destino = novedadJuntar(a, b)
	}
	despachos, err := db.Select[string](ctx, `select distinct d.Numero from NovedadesEntrega n
		join Despachos d on d.Id = n.DespachoId order by d.Numero`)
	if err != nil {
		return o, err
	}
	o.Despachos = despachos
	return o, nil
}

// novedadJuntar es lo de las novedades más lo de los recojos, sin repetir y en orden alfabético.
func novedadJuntar(a, b []string) []string {
	vistos := map[string]bool{}
	todos := []string{}
	for _, s := range append(a, b...) {
		if !vistos[s] {
			vistos[s] = true
			todos = append(todos, s)
		}
	}
	orden := collate.New(language.Spanish)
	slices.SortStableFunc(todos, orden.CompareString)
	return todos
}

type NovedadesResumen struct {
	Total      int         `json:"total"`
	PorRevisar int         `json:"porRevisar"`
	Recibidas  int         `json:"recibidas"`
	Faltantes  int         `json:"faltantes"`
	Importe    net.Decimal `json:"importe"`
}

// ResumenNovedades son los contadores del listado completo. Los recojos cuentan como por revisar hasta que
// entran a un almacén, y como recibidos después.
func ResumenNovedades(ctx context.Context) (NovedadesResumen, error) {
	type conteo struct {
		Total      int          `db:"Total"`
		Pendientes int          `db:"Pendientes"`
		Recibidas  int          `db:"Recibidas"`
		Faltantes  int          `db:"Faltantes"`
		Importe    *net.Decimal `db:"Importe"`
	}
	n, err := db.SelectOne[conteo](ctx, `select count(*) as Total,
		coalesce(sum(Estado = ?), 0) as Pendientes, coalesce(sum(Estado = ?), 0) as Recibidas,
		coalesce(sum(Estado = ?), 0) as Faltantes, sum(Importe) as Importe
		from NovedadesEntrega where Estado <> ?`, NovedadPendiente, NovedadRecibida, NovedadFaltante, NovedadAnulada)
	if err != nil {
		return NovedadesResumen{}, err
	}
	r, err := db.SelectOne[conteo](ctx, `select count(*) as Total,
		coalesce(sum(Estado = ?), 0) as Pendientes, coalesce(sum(Estado = ?), 0) as Recibidas
		from RecojosVenta where Estado <> ?`, models.RecojoPendiente, models.RecojoVerificado, models.RecojoAnulado)
	if err != nil {
		return NovedadesResumen{}, err
	}
	importe := net.DeEntero(0)
	if n.Importe != nil {
		importe = *n.Importe
	}
	return NovedadesResumen{Total: n.Total + r.Total, PorRevisar: n.Pendientes + r.Pendientes,
		Recibidas: n.Recibidas + r.Recibidas, Faltantes: n.Faltantes, Importe: importe}, nil
}

// ------------------------------------------------------------------ Revisión

type VerificarNovedadDatos struct {
	ResultadoID       *int64       `json:"resultadoId"`
	Estado            string       `json:"estado"`
	CantidadRegresada *net.Decimal `json:"cantidadRegresada"`
	Observacion       *string      `json:"observacion"`
}

// VerificarNovedad: el encargado cuenta lo que volvió en el camión, y la novedad queda recibida o faltante.
func VerificarNovedad(ctx context.Context, id int64, d VerificarNovedadDatos, usuarioID *int64) (NovedadRespuesta, error) {
	err := db.Transaction(ctx, func(ctx context.Context) error {
		n, err := novedadUna[models.NovedadEntrega](ctx, "Novedad no encontrada", "select * from NovedadesEntrega where Id = ? for update", id)
		if err != nil {
			return err
		}
		switch n.Estado {
		case NovedadPendiente:
		case NovedadAnulada:
			return errores.Invalido("Esta novedad está anulada: ya no se revisa.")
		case NovedadSinRetorno:
			return errores.Invalido("Esa mercadería nunca salió del almacén: no hay nada que contar.")
		default:
			return errores.Invalido("Esta novedad ya se revisó. Ábrela de nuevo si quieres corregirla.")
		}
		noEntregada := n.CantidadPedida.Menos(n.CantidadEntregada)

		// El resultado del catálogo; sin él, el estado de antes (lo que manda el APK viejo) se traduce a uno de
		// los dos sembrados.
		var resultadoID int64
		switch {
		case d.ResultadoID != nil:
			resultadoID = *d.ResultadoID
		case d.Estado == NovedadRecibida:
			resultadoID = resultadoVolvioCompleta
		case d.Estado == NovedadFaltante:
			resultadoID = resultadoFaltoAlgo
		default:
			return errores.Invalido("Elige el resultado de la revisión.")
		}
		resultado, err := novedadUna[models.ResultadoRevision](ctx, "Resultado no encontrado", "select * from ResultadosRevision where Id = ?", resultadoID)
		if err != nil {
			return err
		}
		if !resultado.Activo && d.ResultadoID != nil {
			return errores.Invalido("El resultado %s está desactivado.", resultado.Nombre)
		}

		if resultado.VolvioTodo {
			n.CantidadRegresada = &noEntregada
		} else {
			regresada := net.DeEntero(0)
			if d.CantidadRegresada != nil {
				regresada = d.CantidadRegresada.Redondear(4)
			}
			if regresada.Signo() < 0 || regresada.Cmp(noEntregada.Decimal) >= 0 {
				return errores.Invalido("Lo que volvió tiene que ser menos de lo que no se entregó. Si volvió todo, elige un resultado en que vuelva todo.")
			}
			n.CantidadRegresada = &regresada
		}
		ahora := net.Ahora()
		n.ResultadoRevisionId = &resultado.ID
		n.Estado = NovedadFaltante
		if resultado.VolvioTodo {
			n.Estado = NovedadRecibida
		}
		n.VerificadoPorId, n.VerificadoEn, n.ObservacionVerificacion = usuarioID, &ahora, limpiar(d.Observacion)
		return model.Save(ctx, &n)
	})
	if err != nil {
		return NovedadRespuesta{}, err
	}
	tiemporeal.Avisar("novedades", "verificada", novedadAviso{id})
	return novedad(ctx, id)
}

// ReabrirNovedad deshace una revisión: se contó mal y vuelve a quedar pendiente.
func ReabrirNovedad(ctx context.Context, id int64) (NovedadRespuesta, error) {
	err := db.Transaction(ctx, func(ctx context.Context) error {
		n, err := novedadUna[models.NovedadEntrega](ctx, "Novedad no encontrada", "select * from NovedadesEntrega where Id = ? for update", id)
		if err != nil {
			return err
		}
		if n.Estado != NovedadRecibida && n.Estado != NovedadFaltante {
			return errores.Invalido("Solo se puede reabrir una novedad ya revisada.")
		}
		n.Estado = NovedadPendiente
		n.ResultadoRevisionId, n.CantidadRegresada, n.VerificadoPorId, n.VerificadoEn, n.ObservacionVerificacion =
			nil, nil, nil, nil, nil
		return model.Save(ctx, &n)
	})
	if err != nil {
		return NovedadRespuesta{}, err
	}
	tiemporeal.Avisar("novedades", "reabierta", novedadAviso{id})
	return novedad(ctx, id)
}

// ------------------------------------------------------------------ Auxiliares

func novedadExigir(valor, mensaje string) (string, error) {
	limpio := strings.TrimSpace(valor)
	if limpio == "" {
		return "", errores.Invalido("%s", mensaje)
	}
	return limpio, nil
}

// novedadNombreLibre responde el conflicto si ya hay otro registro con ese nombre en el catálogo (el de motivos o
// el de resultados).
func novedadNombreLibre(ctx context.Context, tabla, nombre string, salvo int64, mensaje string) error {
	n, err := db.SelectOne[int](ctx, "select count(*) from "+tabla+" where Nombre = ? and Id <> ?", nombre, salvo)
	if err != nil {
		return err
	}
	if n > 0 {
		return errores.Conflicto("%s", mensaje)
	}
	return nil
}

// novedadUna es la primera fila de la consulta, o el 404 con ese mensaje.
func novedadUna[T any](ctx context.Context, mensaje, sql string, args ...any) (T, error) {
	lista, err := db.Select[T](ctx, sql, args...)
	if err != nil {
		var cero T
		return cero, err
	}
	if len(lista) == 0 {
		var cero T
		return cero, errores.NoEncontrado("%s", mensaje)
	}
	return lista[0], nil
}
