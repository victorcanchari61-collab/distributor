package servicios

import (
	"context"
	"encoding/json"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/support/errores"
	"app/support/net"
	"app/tiemporeal"
)

// Pisos y cuartos de un almacén, y dónde está cada producto (UbicacionService en .NET).
//
// Son dos niveles: el piso y, adentro, el cuarto. Cada punto lleva su código; la "ruta" (los códigos de arriba
// hacia abajo unidos con guion, por ejemplo P1-02) es como se nombra el lugar.

const (
	UbicacionPiso   = "PISO"
	UbicacionCuarto = "CUARTO"
)

// El guion queda fuera del código a propósito: es el que une los códigos de la ruta (P1-A-03).
var ubicacionPatronCodigo = regexp.MustCompile(`^[A-Za-z0-9._]+$`)

const (
	ubicacionMensajeCodigo = "El código lleva solo letras, números, punto o guion bajo"
	ubicacionMaximoTanda   = 500
)

// RectPlano es un rectángulo de la cuadrícula del plano, en celdas.
type RectPlano struct {
	X     int64 `json:"x"`
	Y     int64 `json:"y"`
	Ancho int64 `json:"ancho"`
	Alto  int64 `json:"alto"`
}

type UbicacionRespuesta struct {
	ID               int64       `json:"id"`
	AlmacenID        int64       `json:"almacenId"`
	PadreID          *int64      `json:"padreId"`
	Tipo             string      `json:"tipo"`
	TipoEtiqueta     string      `json:"tipoEtiqueta"`
	Codigo           string      `json:"codigo"`
	Nombre           *string     `json:"nombre"`
	Ruta             string      `json:"ruta"`
	Nivel            int         `json:"nivel"`
	Activo           bool        `json:"activo"`
	Hijos            int         `json:"hijos"`
	Productos        int         `json:"productos"`
	PlanoX           *int64      `json:"planoX"`
	PlanoY           *int64      `json:"planoY"`
	PlanoAncho       *int64      `json:"planoAncho"`
	PlanoAlto        *int64      `json:"planoAlto"`
	PlanoPartes      []RectPlano `json:"planoPartes"`
	PlanoHastaPisoID *int64      `json:"planoHastaPisoId"`
	PlanoPisos       []int64     `json:"planoPisos"`
}

type UbicacionProducto struct {
	ProductoID int64   `json:"productoId"`
	Codigo     string  `json:"codigo"`
	Producto   string  `json:"producto"`
	Categoria  *string `json:"categoria"`
	UnidadBase string  `json:"unidadBase"`
}

type LugarDeProducto struct {
	UbicacionID int64   `json:"ubicacionId"`
	Ruta        string  `json:"ruta"`
	Nombre      *string `json:"nombre"`
}

type ProductoUbicado struct {
	ProductoID int64             `json:"productoId"`
	Codigo     string            `json:"codigo"`
	Producto   string            `json:"producto"`
	Categoria  *string           `json:"categoria"`
	Marca      *string           `json:"marca"`
	UnidadBase string            `json:"unidadBase"`
	Stock      net.Decimal       `json:"stock"`
	Lugares    []LugarDeProducto `json:"lugares"`
}

type ProductosUbicados struct {
	AlmacenID int64             `json:"almacenId"`
	Lugares   int               `json:"lugares"`
	SinLugar  int               `json:"sinLugar"`
	Items     []ProductoUbicado `json:"items"`
}

type UbicacionNueva struct {
	PadreID *int64  `json:"padreId"`
	Tipo    string  `json:"tipo"`
	Codigo  *string `json:"codigo"`
	Nombre  string  `json:"nombre"`
}

type UbicacionCambio struct {
	Codigo string  `json:"codigo"`
	Nombre *string `json:"nombre"`
	Activo *bool   `json:"activo"`
}

type UbicacionAsignar struct {
	ProductoID int64 `json:"productoId"`
}

type UbicacionTanda struct {
	UbicacionID int64   `json:"ubicacionId"`
	ProductoIDs []int64 `json:"productoIds"`
	Reemplazar  bool    `json:"reemplazar"`
}

type ubicacionAviso struct {
	AlmacenID int64 `json:"almacenId"`
}

// ------------------------------------------------------------- Lectura

func Ubicaciones(ctx context.Context, almacenID int64) ([]UbicacionRespuesta, error) {
	if err := ubicacionExigirAlmacen(ctx, almacenID); err != nil {
		return nil, err
	}
	filas, err := db.Select[models.UbicacionAlmacen](ctx, "select * from UbicacionesAlmacen where AlmacenId = ? order by Id", almacenID)
	if err != nil {
		return nil, err
	}
	type conteo struct {
		UbicacionID int64 `db:"UbicacionId"`
		Total       int   `db:"Total"`
	}
	conteos, err := db.Select[conteo](ctx, `select p.UbicacionId, count(*) as Total from ProductosUbicacion p
		join UbicacionesAlmacen u on u.Id = p.UbicacionId where u.AlmacenId = ? group by p.UbicacionId`, almacenID)
	if err != nil {
		return nil, err
	}
	productos := map[int64]int{}
	for _, c := range conteos {
		productos[c.UbicacionID] = c.Total
	}
	return ubicacionArbol(filas, productos), nil
}

// ubicacionArbol arma la lista recorriendo el árbol de arriba hacia abajo: cada lugar sale seguido de lo que tiene
// adentro, y los hermanos por código. Así quien dibuja solo tiene que sangrar por el nivel.
func ubicacionArbol(filas []models.UbicacionAlmacen, productos map[int64]int) []UbicacionRespuesta {
	porPadre := map[int64][]models.UbicacionAlmacen{}
	for _, u := range filas {
		porPadre[planoClave(u.PadreId)] = append(porPadre[planoClave(u.PadreId)], u)
	}
	orden := planoOrdenarPisos(filas)
	resultado := make([]UbicacionRespuesta, 0, len(filas))

	var recorrer func(padre int64, rutaPadre string, nivel int)
	recorrer = func(padre int64, rutaPadre string, nivel int) {
		hermanos := slices.Clone(porPadre[padre])
		slices.SortStableFunc(hermanos, func(a, b models.UbicacionAlmacen) int {
			return strings.Compare(strings.ToUpper(a.Codigo), strings.ToUpper(b.Codigo))
		})
		for _, u := range hermanos {
			ruta := u.Codigo
			if rutaPadre != "" {
				ruta = rutaPadre + "-" + u.Codigo
			}
			pisos := []int64{}
			if u.Tipo != UbicacionPiso {
				pisos = planoSoloPisos(planoPisosEntre(planoClave(u.PadreId), planoClave(u.PlanoHastaPisoId), orden))
			}
			resultado = append(resultado, UbicacionRespuesta{
				ID: u.ID, AlmacenID: u.AlmacenId, PadreID: u.PadreId, Tipo: u.Tipo, TipoEtiqueta: ubicacionEtiqueta(u.Tipo),
				Codigo: u.Codigo, Nombre: u.Nombre, Ruta: ruta, Nivel: nivel, Activo: u.Activo,
				Hijos: len(porPadre[u.ID]), Productos: productos[u.ID],
				PlanoX: u.PlanoX, PlanoY: u.PlanoY, PlanoAncho: u.PlanoAncho, PlanoAlto: u.PlanoAlto,
				PlanoPartes: planoLeerPartes(u.PlanoPartes), PlanoHastaPisoID: u.PlanoHastaPisoId, PlanoPisos: pisos,
			})
			recorrer(u.ID, ruta, nivel+1)
		}
	}
	recorrer(0, "", 0)
	return resultado
}

func ubicacionEtiqueta(tipo string) string {
	switch tipo {
	case UbicacionPiso:
		return "Piso"
	case UbicacionCuarto:
		return "Lugar"
	}
	return tipo
}

func ubicacionUna(ctx context.Context, almacenID, id int64) (UbicacionRespuesta, error) {
	lista, err := Ubicaciones(ctx, almacenID)
	if err != nil {
		return UbicacionRespuesta{}, err
	}
	for _, u := range lista {
		if u.ID == id {
			return u, nil
		}
	}
	return UbicacionRespuesta{}, fmt.Errorf("ubicación %d no listada", id)
}

// ------------------------------------------------------------- Altas y cambios

func CrearUbicacion(ctx context.Context, almacenID int64, d UbicacionNueva) (UbicacionRespuesta, error) {
	conCodigo := d.Codigo != nil && strings.TrimSpace(*d.Codigo) != ""
	problemas := []string{
		errores.Si(d.Tipo != UbicacionPiso && d.Tipo != UbicacionCuarto, "Elige qué es: piso o cuarto"),
	}
	if conCodigo {
		problemas = append(problemas,
			catalogoMaximo("Codigo", *d.Codigo, 20),
			errores.Si(!ubicacionPatronCodigo.MatchString(*d.Codigo), ubicacionMensajeCodigo))
	}
	problemas = append(problemas,
		errores.Si(strings.TrimSpace(d.Nombre) == "", "Ponle un nombre"),
		catalogoMaximo("Nombre", d.Nombre, 80))
	if err := errores.Validar(problemas...); err != nil {
		return UbicacionRespuesta{}, err
	}
	if err := ubicacionExigirAlmacen(ctx, almacenID); err != nil {
		return UbicacionRespuesta{}, err
	}
	if err := ubicacionExigirPadre(ctx, almacenID, d.PadreID, d.Tipo); err != nil {
		return UbicacionRespuesta{}, err
	}

	var codigo string
	if !conCodigo {
		var err error
		if codigo, err = ubicacionSiguienteCodigo(ctx, almacenID, d.PadreID, d.Tipo); err != nil {
			return UbicacionRespuesta{}, err
		}
	} else {
		codigo = ubicacionNormalizar(*d.Codigo)
		n, err := db.SelectOne[int](ctx, "select count(*) from UbicacionesAlmacen where AlmacenId = ? and PadreId <=> ? and Codigo = ?",
			almacenID, d.PadreID, codigo)
		if err != nil {
			return UbicacionRespuesta{}, err
		}
		if n > 0 {
			return UbicacionRespuesta{}, errores.Conflicto("Ya hay un lugar con el código %s en ese mismo nivel", codigo)
		}
	}

	u := models.UbicacionAlmacen{AlmacenId: almacenID, PadreId: d.PadreID, Tipo: d.Tipo, Codigo: codigo,
		Nombre: ubicacionLimpiar(&d.Nombre), Activo: true, FechaCreacion: net.Ahora()}
	if err := model.Create(ctx, &u); err != nil {
		return UbicacionRespuesta{}, err
	}
	tiemporeal.Avisar("ubicaciones", "creada", ubicacionAviso{almacenID})
	return ubicacionUna(ctx, almacenID, u.ID)
}

func EditarUbicacion(ctx context.Context, id int64, d UbicacionCambio) (UbicacionRespuesta, error) {
	if err := errores.Validar(
		errores.Si(strings.TrimSpace(d.Codigo) == "", "Ponle un código"),
		catalogoMaximo("Codigo", d.Codigo, 20),
		errores.Si(!ubicacionPatronCodigo.MatchString(d.Codigo), ubicacionMensajeCodigo),
		catalogoMaximoNulo("Nombre", d.Nombre, 80),
	); err != nil {
		return UbicacionRespuesta{}, err
	}
	u, err := ubicacionOError(ctx, id)
	if err != nil {
		return UbicacionRespuesta{}, err
	}

	codigo := ubicacionNormalizar(d.Codigo)
	n, err := db.SelectOne[int](ctx, "select count(*) from UbicacionesAlmacen where Id <> ? and AlmacenId = ? and PadreId <=> ? and Codigo = ?",
		id, u.AlmacenId, u.PadreId, codigo)
	if err != nil {
		return UbicacionRespuesta{}, err
	}
	if n > 0 {
		return UbicacionRespuesta{}, errores.Conflicto("Ya hay un lugar con el código %s en ese mismo nivel", codigo)
	}

	activo := d.Activo == nil || *d.Activo
	// Un lugar inactivo con cosas activas adentro dejaría productos en un sitio que no se puede usar.
	if u.Activo && !activo {
		hijos, err := db.SelectOne[int](ctx, "select count(*) from UbicacionesAlmacen where PadreId = ? and Activo = 1", id)
		if err != nil {
			return UbicacionRespuesta{}, err
		}
		if hijos > 0 {
			return UbicacionRespuesta{}, errores.Invalido("Desactiva primero los lugares que tiene adentro")
		}
	}

	u.Codigo, u.Nombre, u.Activo = codigo, ubicacionLimpiar(d.Nombre), activo
	if err := model.Save(ctx, &u); err != nil {
		return UbicacionRespuesta{}, err
	}
	tiemporeal.Avisar("ubicaciones", "actualizada", ubicacionAviso{u.AlmacenId})
	return ubicacionUna(ctx, u.AlmacenId, id)
}

func EliminarUbicacion(ctx context.Context, id int64) error {
	u, err := ubicacionOError(ctx, id)
	if err != nil {
		return err
	}
	hijos, err := db.SelectOne[int](ctx, "select count(*) from UbicacionesAlmacen where PadreId = ?", id)
	if err != nil {
		return err
	}
	if hijos > 0 {
		return errores.Invalido("Tiene lugares adentro: bórralos primero, o desactívalo.")
	}
	puestos, err := db.SelectOne[int](ctx, "select count(*) from ProductosUbicacion where UbicacionId = ?", id)
	if err != nil {
		return err
	}
	if puestos > 0 {
		return errores.Invalido("Tiene productos puestos: quítalos primero, o desactívalo.")
	}
	if err := model.Delete(ctx, &u); err != nil {
		return err
	}
	tiemporeal.Avisar("ubicaciones", "eliminada", ubicacionAviso{u.AlmacenId})
	return nil
}

// ------------------------------------------------------------- Productos de un lugar

func ProductosDeUbicacion(ctx context.Context, id int64) ([]UbicacionProducto, error) {
	n, err := db.SelectOne[int](ctx, "select count(*) from UbicacionesAlmacen where Id = ?", id)
	if err != nil {
		return nil, err
	}
	if n == 0 {
		return nil, errores.NoEncontrado("Lugar no encontrado")
	}
	type fila struct {
		ProductoID int64   `db:"ProductoId"`
		Codigo     string  `db:"Codigo"`
		Producto   string  `db:"Producto"`
		Categoria  *string `db:"Categoria"`
		UnidadBase *string `db:"UnidadBase"`
	}
	filas, err := db.Select[fila](ctx, `select pu.ProductoId, p.Codigo, p.Nombre as Producto, c.Nombre as Categoria,
		un.Codigo as UnidadBase
		from ProductosUbicacion pu
		join Productos p on p.Id = pu.ProductoId
		left join Categorias c on c.Id = p.CategoriaId
		left join UnidadesMedida un on un.Id = p.UnidadBaseId
		where pu.UbicacionId = ? order by p.Nombre`, id)
	if err != nil {
		return nil, err
	}
	lista := make([]UbicacionProducto, len(filas))
	for i, f := range filas {
		lista[i] = UbicacionProducto{ProductoID: f.ProductoID, Codigo: f.Codigo, Producto: f.Producto,
			Categoria: f.Categoria, UnidadBase: ubicacionTexto(f.UnidadBase)}
	}
	return lista, nil
}

func AsignarProductoAUbicacion(ctx context.Context, id int64, d UbicacionAsignar) ([]UbicacionProducto, error) {
	if err := errores.Validar(errores.Si(d.ProductoID <= 0, "Elige el producto")); err != nil {
		return nil, err
	}
	u, err := ubicacionOError(ctx, id)
	if err != nil {
		return nil, err
	}
	if !u.Activo {
		return nil, errores.Invalido("Ese lugar está desactivado")
	}
	activo, err := db.SelectOne[int](ctx, "select count(*) from Productos where Id = ? and Activo = 1", d.ProductoID)
	if err != nil {
		return nil, err
	}
	if activo == 0 {
		return nil, errores.Invalido("Ese producto no existe o está inactivo")
	}
	ya, err := db.SelectOne[int](ctx, "select count(*) from ProductosUbicacion where UbicacionId = ? and ProductoId = ?", id, d.ProductoID)
	if err != nil {
		return nil, err
	}
	if ya > 0 {
		return nil, errores.Conflicto("Ese producto ya está en este lugar")
	}

	fila := models.ProductoUbicacion{UbicacionId: id, ProductoId: d.ProductoID, FechaCreacion: net.Ahora()}
	if err := model.Create(ctx, &fila); err != nil {
		return nil, err
	}
	tiemporeal.Avisar("ubicaciones", "productos", ubicacionAviso{u.AlmacenId})
	return ProductosDeUbicacion(ctx, id)
}

func QuitarProductoDeUbicacion(ctx context.Context, id, productoID int64) ([]UbicacionProducto, error) {
	filas, err := db.Select[models.ProductoUbicacion](ctx,
		"select * from ProductosUbicacion where UbicacionId = ? and ProductoId = ? order by Id limit 1", id, productoID)
	if err != nil {
		return nil, err
	}
	if len(filas) == 0 {
		return nil, errores.NoEncontrado("Ese producto no está en este lugar")
	}
	almacenID, err := db.SelectOne[int64](ctx, "select AlmacenId from UbicacionesAlmacen where Id = ?", id)
	if err != nil {
		return nil, err
	}
	if err := model.Delete(ctx, &filas[0]); err != nil {
		return nil, err
	}
	tiemporeal.Avisar("ubicaciones", "productos", ubicacionAviso{almacenID})
	return ProductosDeUbicacion(ctx, id)
}

// ------------------------------------------------------------- Ubicación de productos (trabajo en lote)

// ProductosUbicadosDelAlmacen son los productos del almacén con el lugar donde está cada uno: los que tienen stock
// ahí y los que ya se pusieron en un lugar (aunque hoy no tengan stock).
func ProductosUbicadosDelAlmacen(ctx context.Context, almacenID int64) (ProductosUbicados, error) {
	if err := ubicacionExigirAlmacen(ctx, almacenID); err != nil {
		return ProductosUbicados{}, err
	}
	lugares, err := Ubicaciones(ctx, almacenID)
	if err != nil {
		return ProductosUbicados{}, err
	}
	rutas := map[int64]UbicacionRespuesta{}
	for _, l := range lugares {
		rutas[l.ID] = l
	}

	type stockFila struct {
		ProductoID int64       `db:"ProductoId"`
		Stock      net.Decimal `db:"Stock"`
	}
	stocks, err := db.Select[stockFila](ctx, `select ProductoId, sum(CantidadDisponible) as Stock from CapasCosto
		where AlmacenId = ? and CantidadDisponible > 0 group by ProductoId`, almacenID)
	if err != nil {
		return ProductosUbicados{}, err
	}
	stock := map[int64]net.Decimal{}
	ids := []int64{}
	for _, s := range stocks {
		stock[s.ProductoID] = s.Stock
		ids = append(ids, s.ProductoID)
	}

	type puesto struct {
		ProductoID  int64 `db:"ProductoId"`
		UbicacionID int64 `db:"UbicacionId"`
	}
	filasPuestos, err := db.Select[puesto](ctx, `select p.ProductoId, p.UbicacionId from ProductosUbicacion p
		join UbicacionesAlmacen u on u.Id = p.UbicacionId where u.AlmacenId = ? order by p.Id`, almacenID)
	if err != nil {
		return ProductosUbicados{}, err
	}
	puestos := map[int64][]int64{}
	for _, p := range filasPuestos {
		if _, conStock := stock[p.ProductoID]; !conStock && puestos[p.ProductoID] == nil {
			ids = append(ids, p.ProductoID)
		}
		puestos[p.ProductoID] = append(puestos[p.ProductoID], p.UbicacionID)
	}

	resultado := ProductosUbicados{AlmacenID: almacenID, Lugares: len(lugares), Items: []ProductoUbicado{}}
	if len(ids) == 0 {
		return resultado, nil
	}
	type productoFila struct {
		ID         int64   `db:"Id"`
		Codigo     string  `db:"Codigo"`
		Nombre     string  `db:"Nombre"`
		Categoria  *string `db:"Categoria"`
		Marca      *string `db:"Marca"`
		UnidadBase *string `db:"UnidadBase"`
	}
	productos, err := db.Select[productoFila](ctx, `select p.Id, p.Codigo, p.Nombre, c.Nombre as Categoria,
		m.Nombre as Marca, un.Codigo as UnidadBase
		from Productos p
		left join Categorias c on c.Id = p.CategoriaId
		left join Marcas m on m.Id = p.MarcaId
		left join UnidadesMedida un on un.Id = p.UnidadBaseId
		where p.Activo = 1 and p.Id in (?) order by p.Nombre`, db.In(ids))
	if err != nil {
		return ProductosUbicados{}, err
	}
	for _, p := range productos {
		item := ProductoUbicado{ProductoID: p.ID, Codigo: p.Codigo, Producto: p.Nombre, Categoria: p.Categoria,
			Marca: p.Marca, UnidadBase: ubicacionTexto(p.UnidadBase), Stock: net.DeEntero(0), Lugares: []LugarDeProducto{}}
		if s, ok := stock[p.ID]; ok {
			item.Stock = s
		}
		for _, u := range puestos[p.ID] {
			if l, ok := rutas[u]; ok {
				item.Lugares = append(item.Lugares, LugarDeProducto{UbicacionID: u, Ruta: l.Ruta, Nombre: l.Nombre})
			}
		}
		slices.SortStableFunc(item.Lugares, func(a, b LugarDeProducto) int {
			return strings.Compare(strings.ToUpper(a.Ruta), strings.ToUpper(b.Ruta))
		})
		if len(item.Lugares) == 0 {
			resultado.SinLugar++
		}
		resultado.Items = append(resultado.Items, item)
	}
	return resultado, nil
}

func validarTanda(d UbicacionTanda, conTope bool) error {
	problemas := []string{
		errores.Si(d.UbicacionID <= 0, "Elige el lugar"),
		errores.Si(len(d.ProductoIDs) == 0, "Elige al menos un producto"),
	}
	if conTope {
		problemas = append(problemas, errores.Si(len(d.ProductoIDs) > ubicacionMaximoTanda,
			fmt.Sprintf("Elige hasta %d productos por vez", ubicacionMaximoTanda)))
	}
	return errores.Validar(problemas...)
}

// AsignarProductosAUbicacion pone varios productos en un lugar, o los mueve con Reemplazar: antes se les quita el
// lugar que tuvieran en este almacén, menos el de destino.
func AsignarProductosAUbicacion(ctx context.Context, d UbicacionTanda) (ProductosUbicados, error) {
	if err := validarTanda(d, true); err != nil {
		return ProductosUbicados{}, err
	}
	lugar, err := ubicacionOError(ctx, d.UbicacionID)
	if err != nil {
		return ProductosUbicados{}, err
	}
	if !lugar.Activo {
		return ProductosUbicados{}, errores.Invalido("Ese lugar está desactivado")
	}
	ids := ubicacionSinRepetir(d.ProductoIDs)
	validos, err := db.SelectOne[int](ctx, "select count(*) from Productos where Activo = 1 and Id in (?)", db.In(ids))
	if err != nil {
		return ProductosUbicados{}, err
	}
	if validos != len(ids) {
		return ProductosUbicados{}, errores.Invalido("Alguno de los productos no existe o está inactivo")
	}

	err = db.Transaction(ctx, func(ctx context.Context) error {
		if d.Reemplazar {
			anteriores, err := db.Select[models.ProductoUbicacion](ctx, `select p.* from ProductosUbicacion p
				join UbicacionesAlmacen u on u.Id = p.UbicacionId
				where p.ProductoId in (?) and u.AlmacenId = ? and p.UbicacionId <> ? order by p.Id`,
				db.In(ids), lugar.AlmacenId, lugar.ID)
			if err != nil {
				return err
			}
			for i := range anteriores {
				if err := model.Delete(ctx, &anteriores[i]); err != nil {
					return err
				}
			}
		}
		yaAhi, err := db.Select[int64](ctx, "select ProductoId from ProductosUbicacion where UbicacionId = ? and ProductoId in (?)",
			lugar.ID, db.In(ids))
		if err != nil {
			return err
		}
		for _, id := range ids {
			if slices.Contains(yaAhi, id) {
				continue
			}
			fila := models.ProductoUbicacion{ProductoId: id, UbicacionId: lugar.ID, FechaCreacion: net.Ahora()}
			if err := model.Create(ctx, &fila); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return ProductosUbicados{}, err
	}
	tiemporeal.Avisar("ubicaciones", "productos", ubicacionAviso{lugar.AlmacenId})
	return ProductosUbicadosDelAlmacen(ctx, lugar.AlmacenId)
}

func QuitarProductosDeUbicacion(ctx context.Context, d UbicacionTanda) (ProductosUbicados, error) {
	if err := validarTanda(d, false); err != nil {
		return ProductosUbicados{}, err
	}
	lugar, err := ubicacionOError(ctx, d.UbicacionID)
	if err != nil {
		return ProductosUbicados{}, err
	}
	filas, err := db.Select[models.ProductoUbicacion](ctx,
		"select * from ProductosUbicacion where UbicacionId = ? and ProductoId in (?) order by Id",
		lugar.ID, db.In(ubicacionSinRepetir(d.ProductoIDs)))
	if err != nil {
		return ProductosUbicados{}, err
	}
	err = db.Transaction(ctx, func(ctx context.Context) error {
		for i := range filas {
			if err := model.Delete(ctx, &filas[i]); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return ProductosUbicados{}, err
	}
	tiemporeal.Avisar("ubicaciones", "productos", ubicacionAviso{lugar.AlmacenId})
	return ProductosUbicadosDelAlmacen(ctx, lugar.AlmacenId)
}

// ------------------------------------------------------------- Ayudas

func ubicacionExigirAlmacen(ctx context.Context, almacenID int64) error {
	n, err := db.SelectOne[int](ctx, "select count(*) from Almacenes where Id = ?", almacenID)
	if err != nil {
		return err
	}
	if n == 0 {
		return errores.NoEncontrado("Almacén no encontrado")
	}
	return nil
}

func ubicacionOError(ctx context.Context, id int64) (models.UbicacionAlmacen, error) {
	filas, err := db.Select[models.UbicacionAlmacen](ctx, "select * from UbicacionesAlmacen where Id = ?", id)
	if err != nil {
		return models.UbicacionAlmacen{}, err
	}
	if len(filas) == 0 {
		return models.UbicacionAlmacen{}, errores.NoEncontrado("Lugar no encontrado")
	}
	return filas[0], nil
}

// ubicacionExigirPadre dice dónde puede ir cada tipo: un PISO va directo en el almacén; un CUARTO va adentro de un
// piso (o directo en el almacén, si no se usan pisos). En la raíz no se mezclan: lo decide el primer lugar creado.
func ubicacionExigirPadre(ctx context.Context, almacenID int64, padreID *int64, tipo string) error {
	if padreID == nil {
		enRaiz, err := db.Select[string](ctx, "select distinct Tipo from UbicacionesAlmacen where AlmacenId = ? and PadreId is null", almacenID)
		if err != nil {
			return err
		}
		hayPisos, hayCuartos := slices.Contains(enRaiz, UbicacionPiso), slices.Contains(enRaiz, UbicacionCuarto)
		if tipo == UbicacionCuarto && hayPisos {
			return errores.Invalido("Este almacén usa pisos: el cuarto va adentro de un piso.")
		}
		if tipo == UbicacionPiso && hayCuartos && !hayPisos {
			return errores.Invalido("Este almacén no usa pisos: sus cuartos están sueltos. Para usar pisos, primero quita esos cuartos.")
		}
		return nil
	}

	if tipo == UbicacionPiso {
		return errores.Invalido("Un piso va directo en el almacén, no adentro de otro lugar.")
	}
	filas, err := db.Select[models.UbicacionAlmacen](ctx, "select * from UbicacionesAlmacen where Id = ?", *padreID)
	if err != nil {
		return err
	}
	if len(filas) == 0 {
		return errores.Invalido("Ese lugar de arriba no existe")
	}
	padre := filas[0]
	switch {
	case padre.AlmacenId != almacenID:
		return errores.Invalido("Ese lugar es de otro almacén")
	case !padre.Activo:
		return errores.Invalido("Ese lugar de arriba está desactivado")
	case padre.Tipo != UbicacionPiso:
		return errores.Invalido("Un cuarto va adentro de un piso, no adentro de otro cuarto.")
	}
	return nil
}

// ubicacionSiguienteCodigo es el próximo código libre de un nivel, siguiendo el número más alto entre los
// hermanos: un piso lleva P y su número (P1, P2...); lo de adentro, un número de dos cifras (01, 02...). Uno
// escrito a mano que no siga la serie ("AZ") no cuenta para el número, pero tampoco se pisa.
func ubicacionSiguienteCodigo(ctx context.Context, almacenID int64, padreID *int64, tipo string) (string, error) {
	esPiso := tipo == UbicacionPiso
	formar := func(n int) string {
		if esPiso {
			return "P" + strconv.Itoa(n)
		}
		return fmt.Sprintf("%02d", n)
	}
	numero := func(codigo string) int {
		cifras := codigo
		if esPiso {
			cifras = ""
			if strings.HasPrefix(codigo, "P") || strings.HasPrefix(codigo, "p") {
				cifras = codigo[1:]
			}
		}
		if cifras == "" || strings.Trim(cifras, "0123456789") != "" {
			return 0
		}
		n, err := strconv.ParseInt(cifras, 10, 32)
		if err != nil {
			return 0
		}
		return int(n)
	}

	usados, err := db.Select[string](ctx, "select Codigo from UbicacionesAlmacen where AlmacenId = ? and PadreId <=> ?", almacenID, padreID)
	if err != nil {
		return "", err
	}
	ocupados := map[string]bool{}
	siguiente := 0
	for _, c := range usados {
		ocupados[strings.ToUpper(c)] = true
		siguiente = max(siguiente, numero(c))
	}
	siguiente++
	for ocupados[strings.ToUpper(formar(siguiente))] {
		siguiente++
	}
	return formar(siguiente), nil
}

func ubicacionNormalizar(codigo string) string { return strings.ToUpper(strings.TrimSpace(codigo)) }

func ubicacionLimpiar(texto *string) *string { return limpiar(texto) }

func ubicacionTexto(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

func ubicacionSinRepetir(ids []int64) []int64 {
	vistos := map[int64]bool{}
	lista := []int64{}
	for _, id := range ids {
		if !vistos[id] {
			vistos[id] = true
			lista = append(lista, id)
		}
	}
	return lista
}

// planoLeerPartes son las partes extra guardadas en PlanoPartes; vacío si no tiene o no se leen.
func planoLeerPartes(texto *string) []RectPlano {
	partes := []RectPlano{}
	if texto == nil || strings.TrimSpace(*texto) == "" {
		return partes
	}
	if json.Unmarshal([]byte(*texto), &partes) != nil || partes == nil {
		return []RectPlano{}
	}
	return partes
}
