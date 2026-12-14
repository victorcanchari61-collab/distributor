package servicios

import (
	"context"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/support/errores"
	"app/support/net"
	"app/tiemporeal"
)

// Listas de precios (ListaPrecioService en .NET):
//   - El nombre no se repite.
//   - Siempre hay UNA predeterminada: la que se aplica al cliente sin lista propia. Marcar otra desmarca la
//     anterior, y la predeterminada no se elimina ni se desactiva sin nombrar otra antes.
//   - En una lista, una presentación no repite cantidad mínima: guardar sobre la misma clave actualiza el
//     precio en vez de duplicarlo.
//   - Una lista con precios cargados no se elimina.

type ListaPrecioDatos struct {
	Nombre           string  `json:"nombre"`
	Descripcion      *string `json:"descripcion"`
	EsPredeterminada bool    `json:"esPredeterminada"`
	Activo           *bool   `json:"activo"`
}

func (d ListaPrecioDatos) validar() error {
	return errores.Validar(
		catalogoNoVacio("Nombre", d.Nombre),
		catalogoMaximo("Nombre", d.Nombre, 80),
		catalogoMaximoNulo("Descripcion", d.Descripcion, 250),
	)
}

type PrecioDatos struct {
	PresentacionID int64        `json:"presentacionId"`
	Precio         net.Decimal  `json:"precio"`
	CantidadMinima *net.Decimal `json:"cantidadMinima"`
}

type GuardarPreciosDatos struct {
	Precios []PrecioDatos `json:"precios"`
}

func (d GuardarPreciosDatos) validar() error {
	var problemas []string
	for _, p := range d.Precios {
		problemas = append(problemas,
			errores.Si(p.PresentacionID <= 0, "Elige la presentación"),
			errores.Si(p.Precio.Signo() < 0, "El precio no puede ser negativo"),
			errores.Si(p.minima().Signo() <= 0, "La cantidad mínima debe ser mayor que cero"))
	}
	return errores.Validar(problemas...)
}

func (p PrecioDatos) minima() net.Decimal {
	if p.CantidadMinima == nil {
		return net.DeEntero(1)
	}
	return *p.CantidadMinima
}

type ListaPrecioRespuesta struct {
	ID               int64   `json:"id"`
	Nombre           string  `json:"nombre"`
	Descripcion      *string `json:"descripcion"`
	EsPredeterminada bool    `json:"esPredeterminada"`
	Activo           bool    `json:"activo"`
	Precios          int64   `json:"precios"`
}

type PrecioRespuesta struct {
	ID                 int64       `json:"id"`
	ListaPrecioID      int64       `json:"listaPrecioId"`
	ListaPrecio        string      `json:"listaPrecio"`
	PresentacionID     int64       `json:"presentacionId"`
	Presentacion       string      `json:"presentacion"`
	ProductoID         int64       `json:"productoId"`
	Producto           string      `json:"producto"`
	Precio             net.Decimal `json:"precio"`
	CantidadMinima     net.Decimal `json:"cantidadMinima"`
	PrecioUnidadBase   net.Decimal `json:"precioUnidadBase"`
	UnidadBase         string      `json:"unidadBase"`
	Activo             bool        `json:"activo"`
	FechaActualizacion net.Fecha   `json:"fechaActualizacion"`
}

type PrecioVentaRespuesta struct {
	Precio         net.Decimal  `json:"precio"`
	Origen         string       `json:"origen"`
	CantidadMinima *net.Decimal `json:"cantidadMinima"`
}

func ListasPrecio(ctx context.Context) ([]ListaPrecioRespuesta, error) {
	listas, err := db.Select[models.ListaPrecio](ctx,
		"select * from ListasPrecio order by Activo desc, EsPredeterminada desc, Nombre")
	if err != nil {
		return nil, err
	}
	type fila struct {
		ListaID  int64 `db:"ListaPrecioId"`
		Cantidad int64 `db:"Cantidad"`
	}
	conteos, err := db.Select[fila](ctx, "select ListaPrecioId, count(*) as Cantidad from Precios group by ListaPrecioId")
	if err != nil {
		return nil, err
	}
	precios := map[int64]int64{}
	for _, c := range conteos {
		precios[c.ListaID] = c.Cantidad
	}
	resp := make([]ListaPrecioRespuesta, len(listas))
	for i, l := range listas {
		resp[i] = listaRespuesta(l, precios[l.ID])
	}
	return resp, nil
}

func ListaPrecio(ctx context.Context, id int64) (ListaPrecioRespuesta, error) {
	l, err := listaOError(ctx, id)
	if err != nil {
		return ListaPrecioRespuesta{}, err
	}
	return listaConConteo(ctx, l)
}

func CrearListaPrecio(ctx context.Context, d ListaPrecioDatos) (ListaPrecioRespuesta, error) {
	if err := d.validar(); err != nil {
		return ListaPrecioRespuesta{}, err
	}
	nombre := strings.TrimSpace(d.Nombre)
	if err := listaNombreLibre(ctx, nombre, 0); err != nil {
		return ListaPrecioRespuesta{}, err
	}
	// La primera lista es la predeterminada aunque no lo pidan: sin una marcada, un cliente sin lista propia
	// se quedaría sin precios.
	hay, err := db.SelectOne[int](ctx, "select count(*) from ListasPrecio")
	if err != nil {
		return ListaPrecioRespuesta{}, err
	}

	l := models.ListaPrecio{Nombre: nombre, Descripcion: limpiar(d.Descripcion),
		EsPredeterminada: d.EsPredeterminada || hay == 0, Activo: true, FechaCreacion: net.Ahora()}
	if err := model.Create(ctx, &l); err != nil {
		return ListaPrecioRespuesta{}, err
	}
	if l.EsPredeterminada {
		if err := listaMarcarPredeterminada(ctx, l.ID); err != nil {
			return ListaPrecioRespuesta{}, err
		}
	}

	resp := listaRespuesta(l, 0)
	tiemporeal.Avisar("listasprecio", "creado", resp)
	return resp, nil
}

func EditarListaPrecio(ctx context.Context, id int64, d ListaPrecioDatos) (ListaPrecioRespuesta, error) {
	if err := d.validar(); err != nil {
		return ListaPrecioRespuesta{}, err
	}
	l, err := listaOError(ctx, id)
	if err != nil {
		return ListaPrecioRespuesta{}, err
	}
	nombre := strings.TrimSpace(d.Nombre)
	if err := listaNombreLibre(ctx, nombre, id); err != nil {
		return ListaPrecioRespuesta{}, err
	}
	activo := d.Activo == nil || *d.Activo
	if l.EsPredeterminada && !activo {
		return ListaPrecioRespuesta{}, errores.Invalido(
			"Es la lista predeterminada. Marca otra como predeterminada antes de desactivarla.")
	}

	l.Nombre, l.Descripcion, l.Activo = nombre, limpiar(d.Descripcion), activo
	if err := model.Save(ctx, &l); err != nil {
		return ListaPrecioRespuesta{}, err
	}
	resp, err := listaConConteo(ctx, l)
	if err != nil {
		return ListaPrecioRespuesta{}, err
	}
	tiemporeal.Avisar("listasprecio", "actualizado", resp)
	return resp, nil
}

func MarcarListaPredeterminada(ctx context.Context, id int64) (ListaPrecioRespuesta, error) {
	l, err := listaOError(ctx, id)
	if err != nil {
		return ListaPrecioRespuesta{}, err
	}
	if !l.Activo {
		return ListaPrecioRespuesta{}, errores.Invalido("Una lista desactivada no puede ser la predeterminada")
	}
	if err := listaMarcarPredeterminada(ctx, id); err != nil {
		return ListaPrecioRespuesta{}, err
	}
	l.EsPredeterminada = true
	resp, err := listaConConteo(ctx, l)
	if err != nil {
		return ListaPrecioRespuesta{}, err
	}
	tiemporeal.Avisar("listasprecio", "predeterminada", resp)
	return resp, nil
}

func EliminarListaPrecio(ctx context.Context, id int64) error {
	l, err := listaOError(ctx, id)
	if err != nil {
		return err
	}
	if l.EsPredeterminada {
		return errores.Invalido("Es la lista predeterminada. Marca otra antes de eliminarla.")
	}
	precios, err := listaContarPrecios(ctx, id)
	if err != nil {
		return err
	}
	if precios > 0 {
		return errores.Invalido("La lista tiene %d precio(s) cargado(s). Desactívala en vez de eliminarla.", precios)
	}
	if err := model.Delete(ctx, &l); err != nil {
		return err
	}
	tiemporeal.Avisar("listasprecio", "eliminado", map[string]any{"id": id})
	return nil
}

// ---------------------------------------------------------------- Precios

func PreciosDeLista(ctx context.Context, listaID int64) ([]PrecioRespuesta, error) {
	if _, err := listaOError(ctx, listaID); err != nil {
		return nil, err
	}
	return listaPrecios(ctx, "p.ListaPrecioId = ?", listaID)
}

func GuardarPrecios(ctx context.Context, listaID int64, d GuardarPreciosDatos) ([]PrecioRespuesta, error) {
	if err := d.validar(); err != nil {
		return nil, err
	}
	if _, err := listaOError(ctx, listaID); err != nil {
		return nil, err
	}

	for _, item := range d.Precios {
		presentaciones, err := db.Select[models.ProductoPresentacion](ctx,
			"select * from ProductoPresentaciones where Id = ?", item.PresentacionID)
		if err != nil {
			return nil, err
		}
		if len(presentaciones) == 0 {
			return nil, errores.Invalido("No existe la presentación %d", item.PresentacionID)
		}
		if !presentaciones[0].Activo {
			return nil, errores.Invalido("La presentación '%s' está desactivada", presentaciones[0].Nombre)
		}

		existentes, err := db.Select[models.PrecioProducto](ctx,
			"select * from Precios where ListaPrecioId = ? and PresentacionId = ? and CantidadMinima = ? limit 1",
			listaID, item.PresentacionID, item.minima())
		if err != nil {
			return nil, err
		}
		if len(existentes) == 0 {
			nuevo := models.PrecioProducto{ListaPrecioId: listaID, PresentacionId: item.PresentacionID,
				Precio: item.Precio, CantidadMinima: item.minima(), Activo: true, FechaActualizacion: net.Ahora()}
			if err := model.Create(ctx, &nuevo); err != nil {
				return nil, err
			}
			continue
		}
		// Misma lista, misma presentación y misma cantidad mínima: es el mismo precio, se actualiza.
		p := existentes[0]
		p.Precio, p.Activo, p.FechaActualizacion = item.Precio, true, net.Ahora()
		if err := model.Save(ctx, &p); err != nil {
			return nil, err
		}
	}

	precios, err := PreciosDeLista(ctx, listaID)
	if err != nil {
		return nil, err
	}
	tiemporeal.Avisar("listasprecio", "precios", map[string]any{"listaId": listaID})
	return precios, nil
}

func EliminarPrecio(ctx context.Context, precioID int64) error {
	p, err := catalogoBuscar[models.PrecioProducto](ctx, "Precios", precioID, "No existe el precio %d")
	if err != nil {
		return err
	}
	if err := model.Delete(ctx, &p); err != nil {
		return err
	}
	tiemporeal.Avisar("listasprecio", "precios", map[string]any{"listaId": p.ListaPrecioId})
	return nil
}

// ResolverPrecio es el escalón por volumen: de los que ya alcanzó la cantidad, el más alto (12 sacos toman el
// precio "desde 10"). Nil si la lista no tiene precio para esa presentación.
func ResolverPrecio(ctx context.Context, listaID, presentacionID int64, cantidad net.Decimal) (*PrecioRespuesta, error) {
	precios, err := listaPrecios(ctx, "p.ListaPrecioId = ? and p.PresentacionId = ? and p.Activo = 1 and p.CantidadMinima <= ?",
		listaID, presentacionID, cantidad)
	if err != nil || len(precios) == 0 {
		return nil, err
	}
	elegido := precios[0]
	for _, p := range precios[1:] {
		if p.CantidadMinima.Cmp(elegido.CantidadMinima.Decimal) > 0 {
			elegido = p
		}
	}
	return &elegido, nil
}

// ResolverPrecioVenta es el precio que corresponde cobrar: el de la lista y, si no lo tiene, el de referencia
// del producto (guardado por unidad base, así que va por el factor y al céntimo).
func ResolverPrecioVenta(ctx context.Context, listaID *int64, presentacionID int64, cantidad net.Decimal) (*PrecioVentaRespuesta, error) {
	if listaID != nil && *listaID > 0 {
		deLista, err := ResolverPrecio(ctx, *listaID, presentacionID, cantidad)
		if err != nil {
			return nil, err
		}
		if deLista != nil {
			minima := deLista.CantidadMinima
			return &PrecioVentaRespuesta{Precio: deLista.Precio, Origen: "LISTA", CantidadMinima: &minima}, nil
		}
	}

	type referencia struct {
		Factor           net.Decimal  `db:"Factor"`
		PrecioReferencia *net.Decimal `db:"PrecioReferencia"`
	}
	refs, err := db.Select[referencia](ctx, `select pp.Factor, p.PrecioReferencia from ProductoPresentaciones pp
		join Productos p on p.Id = pp.ProductoId where pp.Id = ?`, presentacionID)
	if err != nil || len(refs) == 0 {
		return nil, err
	}
	porBase := refs[0].PrecioReferencia
	if porBase == nil || porBase.Signo() <= 0 {
		return nil, nil
	}
	return &PrecioVentaRespuesta{Precio: porBase.Por(refs[0].Factor).Redondear(2), Origen: "REFERENCIA"}, nil
}

// ------------------------------------------------------------ Auxiliares

func listaOError(ctx context.Context, id int64) (models.ListaPrecio, error) {
	return catalogoBuscar[models.ListaPrecio](ctx, "ListasPrecio", id, "No existe la lista de precios %d")
}

func listaNombreLibre(ctx context.Context, nombre string, excepto int64) error {
	n, err := db.SelectOne[int](ctx, "select count(*) from ListasPrecio where Nombre = ? and Id <> ?", nombre, excepto)
	if err != nil {
		return err
	}
	if n > 0 {
		return errores.Conflicto("Ya existe una lista con ese nombre")
	}
	return nil
}

func listaContarPrecios(ctx context.Context, id int64) (int64, error) {
	return db.SelectOne[int64](ctx, "select count(*) from Precios where ListaPrecioId = ?", id)
}

func listaConConteo(ctx context.Context, l models.ListaPrecio) (ListaPrecioRespuesta, error) {
	n, err := listaContarPrecios(ctx, l.ID)
	if err != nil {
		return ListaPrecioRespuesta{}, err
	}
	return listaRespuesta(l, n), nil
}

// listaMarcarPredeterminada deja una sola predeterminada; solo se guardan (y auditan) las que cambian.
func listaMarcarPredeterminada(ctx context.Context, id int64) error {
	listas, err := db.Select[models.ListaPrecio](ctx, "select * from ListasPrecio")
	if err != nil {
		return err
	}
	for _, l := range listas {
		if l.EsPredeterminada == (l.ID == id) {
			continue
		}
		l.EsPredeterminada = l.ID == id
		if err := model.Save(ctx, &l); err != nil {
			return err
		}
	}
	return nil
}

func listaRespuesta(l models.ListaPrecio, precios int64) ListaPrecioRespuesta {
	return ListaPrecioRespuesta{ID: l.ID, Nombre: l.Nombre, Descripcion: l.Descripcion,
		EsPredeterminada: l.EsPredeterminada, Activo: l.Activo, Precios: precios}
}

func listaPrecios(ctx context.Context, condicion string, args ...any) ([]PrecioRespuesta, error) {
	type fila struct {
		models.PrecioProducto
		ListaNombre  string      `db:"ListaNombre"`
		Presentacion string      `db:"Presentacion"`
		Factor       net.Decimal `db:"Factor"`
		ProductoID   int64       `db:"ProductoId"`
		Producto     string      `db:"Producto"`
		UnidadBase   *string     `db:"UnidadBase"`
	}
	filas, err := db.Select[fila](ctx, `select p.*, l.Nombre as ListaNombre, pp.Nombre as Presentacion, pp.Factor,
		pr.Id as ProductoId, pr.Nombre as Producto, u.Codigo as UnidadBase
		from Precios p
		join ListasPrecio l on l.Id = p.ListaPrecioId
		join ProductoPresentaciones pp on pp.Id = p.PresentacionId
		join Productos pr on pr.Id = pp.ProductoId
		left join UnidadesMedida u on u.Id = pr.UnidadBaseId
		where `+condicion+`
		order by pr.Nombre, pp.Factor, p.CantidadMinima`, args...)
	if err != nil {
		return nil, err
	}
	resp := make([]PrecioRespuesta, len(filas))
	for i, f := range filas {
		resp[i] = PrecioRespuesta{ID: f.ID, ListaPrecioID: f.ListaPrecioId, ListaPrecio: f.ListaNombre,
			PresentacionID: f.PresentacionId, Presentacion: f.Presentacion, ProductoID: f.ProductoID,
			Producto: f.Producto, Precio: f.Precio, CantidadMinima: f.CantidadMinima,
			PrecioUnidadBase: listaPorUnidadBase(f.Precio, f.Factor), UnidadBase: productoTexto(f.UnidadBase),
			Activo: f.Activo, FechaActualizacion: f.FechaActualizacion}
	}
	return resp, nil
}

// listaPorUnidadBase deja comparar el saco contra el kilo suelto: el precio entre el factor, a 4 decimales,
// sin ceros sobrantes (como sale una división de decimal en .NET).
func listaPorUnidadBase(precio, factor net.Decimal) net.Decimal {
	if factor.IsZero() {
		return precio
	}
	cociente := net.Decimal{Decimal: precio.Div(factor.Decimal, 28)}.Redondear(4).String()
	if strings.Contains(cociente, ".") {
		cociente = strings.TrimRight(strings.TrimRight(cociente, "0"), ".")
	}
	return net.D(cociente)
}
