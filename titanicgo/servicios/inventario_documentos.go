package servicios

import (
	"context"

	"go.laravel.com/db"

	"app/support/errores"
	"app/support/net"
)

// Los documentos que mueven stock: el listado por familia (ajustes, transferencias, recepciones) y el detalle.

type DocumentoInventarioRespuesta struct {
	ID               int64                     `json:"id"`
	Numero           string                    `json:"numero"`
	Tipo             string                    `json:"tipo"`
	Fecha            net.Fecha                 `json:"fecha"`
	AlmacenID        int64                     `json:"almacenId"`
	Almacen          string                    `json:"almacen"`
	AlmacenDestinoID *int64                    `json:"almacenDestinoId"`
	AlmacenDestino   *string                   `json:"almacenDestino"`
	CompraID         *int64                    `json:"compraId"`
	Compra           *string                   `json:"compra"`
	MotivoID         int64                     `json:"motivoId"`
	Motivo           string                    `json:"motivo"`
	MotivoTipo       string                    `json:"motivoTipo"`
	Estado           string                    `json:"estado"`
	Observacion      *string                   `json:"observacion"`
	Usuario          *string                   `json:"usuario"`
	AnuladoPor       *string                   `json:"anuladoPor"`
	Total            net.Decimal               `json:"total"`
	Lineas           int64                     `json:"lineas"`
	Detalle          []LineaDocumentoRespuesta `json:"detalle"`
}

type LineaDocumentoRespuesta struct {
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
	CostoUnitario         net.Decimal `json:"costoUnitario"`
	CostoTotal            net.Decimal `json:"costoTotal"`
	Tipo                  string      `json:"tipo"`
	AlmacenID             int64       `json:"almacenId"`
	Almacen               string      `json:"almacen"`
}

type ResumenDocumentosRespuesta struct {
	Total       int64 `json:"total"`
	Confirmados int64 `json:"confirmados"`
	Anulados    int64 `json:"anulados"`
}

type inventarioDocumentoFila struct {
	ID               int64       `db:"Id"`
	Numero           string      `db:"Numero"`
	Tipo             string      `db:"Tipo"`
	Fecha            net.Fecha   `db:"Fecha"`
	AlmacenID        int64       `db:"AlmacenId"`
	Almacen          *string     `db:"Almacen"`
	AlmacenDestinoID *int64      `db:"AlmacenDestinoId"`
	AlmacenDestino   *string     `db:"AlmacenDestino"`
	CompraID         *int64      `db:"CompraId"`
	Compra           *string     `db:"Compra"`
	MotivoID         int64       `db:"MotivoId"`
	Motivo           *string     `db:"Motivo"`
	MotivoTipo       *string     `db:"MotivoTipo"`
	Estado           string      `db:"Estado"`
	Observacion      *string     `db:"Observacion"`
	Usuario          *string     `db:"Usuario"`
	AnuladoPor       *string     `db:"AnuladoPor"`
	Total            net.Decimal `db:"Total"`
	Lineas           int64       `db:"Lineas"`
}

// "Anulado por" como subconsulta: ni se cargan los movimientos ni se consulta una vez por cada anulado.
const inventarioDocumentosSQL = `select d.Id, d.Numero, d.Tipo, d.Fecha, d.AlmacenId, a.Nombre as Almacen,
	d.AlmacenDestinoId, ad.Nombre as AlmacenDestino, d.CompraId, c.Numero as Compra, d.MotivoId,
	mo.Nombre as Motivo, mo.Tipo as MotivoTipo, d.Estado, d.Observacion, u.Nombre as Usuario,
	case when d.Estado = 'ANULADO' then (select x.Numero from DocumentosInventario x where x.DocumentoAnuladoId = d.Id limit 1) end as AnuladoPor,
	coalesce((select sum(m.CostoTotal) from MovimientosInventario m where m.DocumentoId = d.Id), 0) as Total,
	(select count(*) from MovimientosInventario m where m.DocumentoId = d.Id) as Lineas
	from DocumentosInventario d
	left join Almacenes a on a.Id = d.AlmacenId
	left join Almacenes ad on ad.Id = d.AlmacenDestinoId
	left join Compras c on c.Id = d.CompraId
	left join MotivosMovimiento mo on mo.Id = d.MotivoId
	left join Usuarios u on u.Id = d.UsuarioId`

// inventarioFamilia: sin familia, todo. Con familia, el propio tipo o la anulación de un documento de esa
// familia: sin el segundo término, anular una transferencia la haría desaparecer de su propia pantalla.
func inventarioFamilia(familia *string) (string, []any) {
	if familia == nil {
		return " where 1 = 1", nil
	}
	return ` where (d.Tipo = ? or (d.Tipo = 'ANULACION' and exists (select 1 from DocumentosInventario o
		where o.Id = d.DocumentoAnuladoId and o.Tipo = ?)))`, []any{*familia, *familia}
}

func ListarDocumentosInventario(ctx context.Context, c ConsultaTabla, familia *string) (Pagina[DocumentoInventarioRespuesta], error) {
	where, args := inventarioFamilia(familia)
	if texto := c.TextoBuscado(); texto != "" {
		like := Like(texto)
		where += " and (d.Numero like ? or (a.Id is not null and a.Nombre like ?) or (mo.Id is not null and mo.Nombre like ?))"
		args = append(args, like, like, like)
	}
	if v := c.ValorDe("numero"); v != "" {
		where, args = where+" and d.Numero like ?", append(args, Like(v))
	}
	if v := c.ValorDe("almacen"); v != "" {
		where, args = where+" and a.Nombre = ?", append(args, v)
	}
	if v := c.ValorDe("almacenDestino"); v != "" {
		where, args = where+" and ad.Nombre = ?", append(args, v)
	}
	if v := c.ValorDe("compra"); v != "" {
		where, args = where+" and c.Numero = ?", append(args, v)
	}
	if v := c.ValorDe("motivo"); v != "" {
		where, args = where+" and mo.Nombre = ?", append(args, v)
	}
	if v := c.ValorDe("estado"); v != "" {
		where, args = where+" and d.Estado = ?", append(args, v)
	}
	desde, hasta := inventarioRangoFechas(c, "fecha")
	if desde != nil {
		where, args = where+" and d.Fecha >= ?", append(args, *desde)
	}
	if hasta != nil {
		where, args = where+" and d.Fecha <= ?", append(args, *hasta)
	}

	total, err := db.SelectOne[int](ctx, "select count(*) from ("+inventarioDocumentosSQL+where+") t", args...)
	if err != nil {
		return Pagina[DocumentoInventarioRespuesta]{}, err
	}
	sentido := " desc"
	if !c.Descendente() {
		sentido = ""
	}
	columna := map[string]string{"numero": "d.Numero", "almacen": "a.Nombre", "motivo": "mo.Nombre", "estado": "d.Estado"}[c.Columna()]
	if columna == "" {
		columna = "d.Fecha"
	}
	filas, err := db.Select[inventarioDocumentoFila](ctx, inventarioDocumentosSQL+where+
		" order by "+columna+sentido+", d.Id"+sentido+" limit ? offset ?",
		append(args, c.PorPaginaSegura(), c.Desplazamiento())...)
	if err != nil {
		return Pagina[DocumentoInventarioRespuesta]{}, err
	}
	items := make([]DocumentoInventarioRespuesta, len(filas))
	for i, f := range filas {
		items[i] = inventarioDocumentoRespuesta(f, nil)
	}
	return Pagina[DocumentoInventarioRespuesta]{Items: items, Total: total, Pagina: c.PaginaSegura(), PorPagina: c.PorPaginaSegura()}, nil
}

func ResumenDocumentosInventario(ctx context.Context, familia *string) (ResumenDocumentosRespuesta, error) {
	where, args := inventarioFamilia(familia)
	type fila struct {
		Total       int64 `db:"Total"`
		Confirmados int64 `db:"Confirmados"`
		Anulados    int64 `db:"Anulados"`
	}
	r, err := db.SelectOne[fila](ctx, `select count(*) as Total,
		coalesce(sum(d.Estado = 'CONFIRMADO'), 0) as Confirmados, coalesce(sum(d.Estado = 'ANULADO'), 0) as Anulados
		from DocumentosInventario d`+where, args...)
	return ResumenDocumentosRespuesta(r), err
}

// InventarioDocumento es un documento con su detalle, como lo devuelve el GET de cada tipo.
func InventarioDocumento(ctx context.Context, id int64) (DocumentoInventarioRespuesta, error) {
	filas, err := db.Select[inventarioDocumentoFila](ctx, inventarioDocumentosSQL+" where d.Id = ?", id)
	if err != nil {
		return DocumentoInventarioRespuesta{}, err
	}
	if len(filas) == 0 {
		return DocumentoInventarioRespuesta{}, errores.NoEncontrado("No existe el documento %d", id)
	}
	lineas, err := db.Select[struct {
		ID                    int64       `db:"Id"`
		ProductoID            int64       `db:"ProductoId"`
		Codigo                *string     `db:"Codigo"`
		Producto              *string     `db:"Producto"`
		UnidadBase            *string     `db:"UnidadBase"`
		PresentacionID        *int64      `db:"PresentacionId"`
		Presentacion          *string     `db:"Presentacion"`
		CantidadPresentacion  net.Decimal `db:"CantidadPresentacion"`
		PrecioPorPresentacion *bool       `db:"PrecioPorPresentacion"`
		Cantidad              net.Decimal `db:"Cantidad"`
		CostoUnitario         net.Decimal `db:"CostoUnitario"`
		CostoTotal            net.Decimal `db:"CostoTotal"`
		Tipo                  string      `db:"Tipo"`
		AlmacenID             int64       `db:"AlmacenId"`
		Almacen               *string     `db:"Almacen"`
	}](ctx, `select m.Id, m.ProductoId, p.Codigo, p.Nombre as Producto, u.Codigo as UnidadBase, m.PresentacionId,
		pr.Nombre as Presentacion, m.CantidadPresentacion, pr.PrecioPorPresentacion, m.Cantidad, m.CostoUnitario,
		m.CostoTotal, m.Tipo, m.AlmacenId, a.Nombre as Almacen
		from MovimientosInventario m
		left join Productos p on p.Id = m.ProductoId
		left join UnidadesMedida u on u.Id = p.UnidadBaseId
		left join ProductoPresentaciones pr on pr.Id = m.PresentacionId
		left join Almacenes a on a.Id = m.AlmacenId
		where m.DocumentoId = ? order by m.Id`, id)
	if err != nil {
		return DocumentoInventarioRespuesta{}, err
	}
	detalle := make([]LineaDocumentoRespuesta, len(lineas))
	for i, l := range lineas {
		detalle[i] = LineaDocumentoRespuesta{
			ID: l.ID, ProductoID: l.ProductoID, Codigo: inventarioDeref(l.Codigo), Producto: inventarioDeref(l.Producto),
			UnidadBase: inventarioDeref(l.UnidadBase), PresentacionID: l.PresentacionID, Presentacion: l.Presentacion,
			CantidadPresentacion: l.CantidadPresentacion, PrecioPorPresentacion: inventarioDeref(l.PrecioPorPresentacion),
			Cantidad: l.Cantidad, CostoUnitario: l.CostoUnitario, CostoTotal: l.CostoTotal, Tipo: l.Tipo,
			AlmacenID: l.AlmacenID, Almacen: inventarioDeref(l.Almacen),
		}
	}
	return inventarioDocumentoRespuesta(filas[0], detalle), nil
}

func inventarioDocumentoRespuesta(f inventarioDocumentoFila, detalle []LineaDocumentoRespuesta) DocumentoInventarioRespuesta {
	if detalle == nil {
		detalle = []LineaDocumentoRespuesta{}
	}
	return DocumentoInventarioRespuesta{
		ID: f.ID, Numero: f.Numero, Tipo: f.Tipo, Fecha: f.Fecha, AlmacenID: f.AlmacenID, Almacen: inventarioDeref(f.Almacen),
		AlmacenDestinoID: f.AlmacenDestinoID, AlmacenDestino: f.AlmacenDestino, CompraID: f.CompraID, Compra: f.Compra,
		MotivoID: f.MotivoID, Motivo: inventarioDeref(f.Motivo), MotivoTipo: inventarioDeref(f.MotivoTipo),
		Estado: f.Estado, Observacion: f.Observacion, Usuario: f.Usuario, AnuladoPor: f.AnuladoPor,
		Total: InventarioRedondear(f.Total, 2), Lineas: f.Lineas, Detalle: detalle,
	}
}
