package servicios

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"unicode/utf16"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/support/errores"
	"app/support/net"
	"app/tiemporeal"
)

// Categorías, marcas y unidades de medida (CatalogoService en .NET). El nombre (o el código, en unidades) no
// se repite; lo que está en uso no se elimina, se desactiva; y las unidades del sistema no se eliminan nunca,
// porque dan sentido a las conversiones ya guardadas.

var catalogoTiposUnidad = []string{"CONTEO", "PESO", "VOLUMEN"}

type CategoriaDatos struct {
	Nombre      string  `json:"nombre"`
	Descripcion *string `json:"descripcion"`
	Activo      *bool   `json:"activo"`
}

type MarcaDatos struct {
	Nombre string `json:"nombre"`
	Activo *bool  `json:"activo"`
}

type UnidadDatos struct {
	Codigo       string `json:"codigo"`
	Nombre       string `json:"nombre"`
	Tipo         string `json:"tipo"`
	Fraccionable bool   `json:"fraccionable"`
	Activo       *bool  `json:"activo"`
}

type CategoriaRespuesta struct {
	ID          int64   `json:"id"`
	Nombre      string  `json:"nombre"`
	Descripcion *string `json:"descripcion"`
	Activo      bool    `json:"activo"`
	Productos   int64   `json:"productos"`
}

type MarcaRespuesta struct {
	ID        int64  `json:"id"`
	Nombre    string `json:"nombre"`
	Activo    bool   `json:"activo"`
	Productos int64  `json:"productos"`
}

type UnidadRespuesta struct {
	ID           int64  `json:"id"`
	Codigo       string `json:"codigo"`
	Nombre       string `json:"nombre"`
	Tipo         string `json:"tipo"`
	Fraccionable bool   `json:"fraccionable"`
	Activo       bool   `json:"activo"`
	DelSistema   bool   `json:"delSistema"`
	Usos         int64  `json:"usos"`
}

// ------------------------------------------------------------------ Categorías

func Categorias(ctx context.Context) ([]CategoriaRespuesta, error) {
	type fila struct {
		models.Categoria
		Productos int64 `db:"Productos"`
	}
	filas, err := db.Select[fila](ctx, `select c.*, (select count(*) from Productos p where p.CategoriaId = c.Id) as Productos
		from Categorias c order by c.Activo desc, c.Nombre`)
	if err != nil {
		return nil, err
	}
	lista := make([]CategoriaRespuesta, len(filas))
	for i, f := range filas {
		lista[i] = catalogoCategoria(f.Categoria, f.Productos)
	}
	return lista, nil
}

func Categoria(ctx context.Context, id int64) (CategoriaRespuesta, error) {
	c, err := catalogoBuscar[models.Categoria](ctx, "Categorias", id, "No existe la categoría %d")
	if err != nil {
		return CategoriaRespuesta{}, err
	}
	n, err := catalogoContar(ctx, "select count(*) from Productos where CategoriaId = ?", id)
	if err != nil {
		return CategoriaRespuesta{}, err
	}
	return catalogoCategoria(c, n), nil
}

func CrearCategoria(ctx context.Context, d CategoriaDatos) (CategoriaRespuesta, error) {
	if err := d.validar(); err != nil {
		return CategoriaRespuesta{}, err
	}
	nombre := strings.TrimSpace(d.Nombre)
	if err := catalogoLibre(ctx, "select count(*) from Categorias where Nombre = ? and Id <> ?", nombre, 0,
		"Ya existe una categoría con ese nombre"); err != nil {
		return CategoriaRespuesta{}, err
	}
	c := models.Categoria{Nombre: nombre, Descripcion: limpiar(d.Descripcion), Activo: true, FechaCreacion: net.Ahora()}
	if err := model.Create(ctx, &c); err != nil {
		return CategoriaRespuesta{}, err
	}
	r := catalogoCategoria(c, 0)
	tiemporeal.Avisar("categorias", "creado", r)
	return r, nil
}

func EditarCategoria(ctx context.Context, id int64, d CategoriaDatos) (CategoriaRespuesta, error) {
	if err := d.validar(); err != nil {
		return CategoriaRespuesta{}, err
	}
	c, err := catalogoBuscar[models.Categoria](ctx, "Categorias", id, "No existe la categoría %d")
	if err != nil {
		return CategoriaRespuesta{}, err
	}
	nombre := strings.TrimSpace(d.Nombre)
	if err := catalogoLibre(ctx, "select count(*) from Categorias where Nombre = ? and Id <> ?", nombre, id,
		"Ya existe una categoría con ese nombre"); err != nil {
		return CategoriaRespuesta{}, err
	}
	c.Nombre, c.Descripcion, c.Activo = nombre, limpiar(d.Descripcion), d.Activo == nil || *d.Activo
	if err := model.Save(ctx, &c); err != nil {
		return CategoriaRespuesta{}, err
	}
	n, err := catalogoContar(ctx, "select count(*) from Productos where CategoriaId = ?", id)
	if err != nil {
		return CategoriaRespuesta{}, err
	}
	r := catalogoCategoria(c, n)
	tiemporeal.Avisar("categorias", "actualizado", r)
	return r, nil
}

func EliminarCategoria(ctx context.Context, id int64) error {
	c, err := catalogoBuscar[models.Categoria](ctx, "Categorias", id, "No existe la categoría %d")
	if err != nil {
		return err
	}
	n, err := catalogoContar(ctx, "select count(*) from Productos where CategoriaId = ?", id)
	if err != nil {
		return err
	}
	if n > 0 {
		return errores.Invalido("La categoría tiene %d producto(s). Desactívala en vez de eliminarla.", n)
	}
	if err := model.Delete(ctx, &c); err != nil {
		return err
	}
	tiemporeal.Avisar("categorias", "eliminado", map[string]int64{"id": id})
	return nil
}

func (d CategoriaDatos) validar() error {
	return errores.Validar(
		catalogoNoVacio("Nombre", d.Nombre),
		catalogoMaximo("Nombre", d.Nombre, 80),
		catalogoMaximoNulo("Descripcion", d.Descripcion, 250),
	)
}

func catalogoCategoria(c models.Categoria, productos int64) CategoriaRespuesta {
	return CategoriaRespuesta{ID: c.ID, Nombre: c.Nombre, Descripcion: c.Descripcion, Activo: c.Activo, Productos: productos}
}

// ---------------------------------------------------------------------- Marcas

func Marcas(ctx context.Context) ([]MarcaRespuesta, error) {
	type fila struct {
		models.Marca
		Productos int64 `db:"Productos"`
	}
	filas, err := db.Select[fila](ctx, `select m.*, (select count(*) from Productos p where p.MarcaId = m.Id) as Productos
		from Marcas m order by m.Activo desc, m.Nombre`)
	if err != nil {
		return nil, err
	}
	lista := make([]MarcaRespuesta, len(filas))
	for i, f := range filas {
		lista[i] = catalogoMarca(f.Marca, f.Productos)
	}
	return lista, nil
}

func Marca(ctx context.Context, id int64) (MarcaRespuesta, error) {
	m, err := catalogoBuscar[models.Marca](ctx, "Marcas", id, "No existe la marca %d")
	if err != nil {
		return MarcaRespuesta{}, err
	}
	n, err := catalogoContar(ctx, "select count(*) from Productos where MarcaId = ?", id)
	if err != nil {
		return MarcaRespuesta{}, err
	}
	return catalogoMarca(m, n), nil
}

func CrearMarca(ctx context.Context, d MarcaDatos) (MarcaRespuesta, error) {
	if err := d.validar(); err != nil {
		return MarcaRespuesta{}, err
	}
	nombre := strings.TrimSpace(d.Nombre)
	if err := catalogoLibre(ctx, "select count(*) from Marcas where Nombre = ? and Id <> ?", nombre, 0,
		"Ya existe una marca con ese nombre"); err != nil {
		return MarcaRespuesta{}, err
	}
	m := models.Marca{Nombre: nombre, Activo: true, FechaCreacion: net.Ahora()}
	if err := model.Create(ctx, &m); err != nil {
		return MarcaRespuesta{}, err
	}
	r := catalogoMarca(m, 0)
	tiemporeal.Avisar("marcas", "creado", r)
	return r, nil
}

func EditarMarca(ctx context.Context, id int64, d MarcaDatos) (MarcaRespuesta, error) {
	if err := d.validar(); err != nil {
		return MarcaRespuesta{}, err
	}
	m, err := catalogoBuscar[models.Marca](ctx, "Marcas", id, "No existe la marca %d")
	if err != nil {
		return MarcaRespuesta{}, err
	}
	nombre := strings.TrimSpace(d.Nombre)
	if err := catalogoLibre(ctx, "select count(*) from Marcas where Nombre = ? and Id <> ?", nombre, id,
		"Ya existe una marca con ese nombre"); err != nil {
		return MarcaRespuesta{}, err
	}
	m.Nombre, m.Activo = nombre, d.Activo == nil || *d.Activo
	if err := model.Save(ctx, &m); err != nil {
		return MarcaRespuesta{}, err
	}
	n, err := catalogoContar(ctx, "select count(*) from Productos where MarcaId = ?", id)
	if err != nil {
		return MarcaRespuesta{}, err
	}
	r := catalogoMarca(m, n)
	tiemporeal.Avisar("marcas", "actualizado", r)
	return r, nil
}

func EliminarMarca(ctx context.Context, id int64) error {
	m, err := catalogoBuscar[models.Marca](ctx, "Marcas", id, "No existe la marca %d")
	if err != nil {
		return err
	}
	n, err := catalogoContar(ctx, "select count(*) from Productos where MarcaId = ?", id)
	if err != nil {
		return err
	}
	if n > 0 {
		return errores.Invalido("La marca tiene %d producto(s). Desactívala en vez de eliminarla.", n)
	}
	if err := model.Delete(ctx, &m); err != nil {
		return err
	}
	tiemporeal.Avisar("marcas", "eliminado", map[string]int64{"id": id})
	return nil
}

func (d MarcaDatos) validar() error {
	return errores.Validar(catalogoNoVacio("Nombre", d.Nombre), catalogoMaximo("Nombre", d.Nombre, 80))
}

func catalogoMarca(m models.Marca, productos int64) MarcaRespuesta {
	return MarcaRespuesta{ID: m.ID, Nombre: m.Nombre, Activo: m.Activo, Productos: productos}
}

// -------------------------------------------------------------------- Unidades

// catalogoUsosUnidad cuenta dónde se usa una unidad: como base del producto, como unidad del contenido
// envasado o dentro de una presentación. Cualquiera de los tres impide borrarla.
const catalogoUsosUnidad = `(select count(*) from Productos p where p.UnidadBaseId = u.Id)
	+ (select count(*) from Productos p where p.ContenidoUnidadId = u.Id)
	+ (select count(*) from ProductoPresentaciones p where p.UnidadId = u.Id)`

func Unidades(ctx context.Context) ([]UnidadRespuesta, error) {
	type fila struct {
		models.UnidadMedida
		Usos int64 `db:"Usos"`
	}
	filas, err := db.Select[fila](ctx, "select u.*, "+catalogoUsosUnidad+` as Usos
		from UnidadesMedida u order by u.Activo desc, u.Tipo, u.Codigo`)
	if err != nil {
		return nil, err
	}
	lista := make([]UnidadRespuesta, len(filas))
	for i, f := range filas {
		lista[i] = catalogoUnidad(f.UnidadMedida, f.Usos)
	}
	return lista, nil
}

func Unidad(ctx context.Context, id int64) (UnidadRespuesta, error) {
	u, err := catalogoBuscar[models.UnidadMedida](ctx, "UnidadesMedida", id, "No existe la unidad %d")
	if err != nil {
		return UnidadRespuesta{}, err
	}
	n, err := catalogoUsos(ctx, id)
	if err != nil {
		return UnidadRespuesta{}, err
	}
	return catalogoUnidad(u, n), nil
}

func CrearUnidad(ctx context.Context, d UnidadDatos) (UnidadRespuesta, error) {
	if err := d.validar(); err != nil {
		return UnidadRespuesta{}, err
	}
	// En mayúsculas: es el que sale impreso y no tiene sentido tener "kg" y "KG" como unidades distintas.
	codigo := strings.ToUpper(strings.TrimSpace(d.Codigo))
	if err := catalogoLibre(ctx, "select count(*) from UnidadesMedida where Codigo = ? and Id <> ?", codigo, 0,
		"Ya existe una unidad con ese código"); err != nil {
		return UnidadRespuesta{}, err
	}
	u := models.UnidadMedida{Codigo: codigo, Nombre: strings.TrimSpace(d.Nombre), Tipo: d.Tipo,
		Fraccionable: d.Fraccionable, Activo: true, FechaCreacion: net.Ahora()}
	if err := model.Create(ctx, &u); err != nil {
		return UnidadRespuesta{}, err
	}
	r := catalogoUnidad(u, 0)
	tiemporeal.Avisar("unidades", "creado", r)
	return r, nil
}

func EditarUnidad(ctx context.Context, id int64, d UnidadDatos) (UnidadRespuesta, error) {
	if err := d.validar(); err != nil {
		return UnidadRespuesta{}, err
	}
	u, err := catalogoBuscar[models.UnidadMedida](ctx, "UnidadesMedida", id, "No existe la unidad %d")
	if err != nil {
		return UnidadRespuesta{}, err
	}
	codigo := strings.ToUpper(strings.TrimSpace(d.Codigo))
	if err := catalogoLibre(ctx, "select count(*) from UnidadesMedida where Codigo = ? and Id <> ?", codigo, id,
		"Ya existe una unidad con ese código"); err != nil {
		return UnidadRespuesta{}, err
	}
	u.Codigo, u.Nombre, u.Tipo, u.Fraccionable = codigo, strings.TrimSpace(d.Nombre), d.Tipo, d.Fraccionable
	u.Activo = d.Activo == nil || *d.Activo
	if err := model.Save(ctx, &u); err != nil {
		return UnidadRespuesta{}, err
	}
	n, err := catalogoUsos(ctx, id)
	if err != nil {
		return UnidadRespuesta{}, err
	}
	r := catalogoUnidad(u, n)
	tiemporeal.Avisar("unidades", "actualizado", r)
	return r, nil
}

func EliminarUnidad(ctx context.Context, id int64) error {
	u, err := catalogoBuscar[models.UnidadMedida](ctx, "UnidadesMedida", id, "No existe la unidad %d")
	if err != nil {
		return err
	}
	if u.DelSistema {
		return errores.Invalido("Las unidades del sistema no se eliminan. Puedes desactivarla.")
	}
	n, err := catalogoUsos(ctx, id)
	if err != nil {
		return err
	}
	if n > 0 {
		return errores.Invalido("La unidad se usa en %d producto(s) o presentación(es). Desactívala en vez de eliminarla.", n)
	}
	if err := model.Delete(ctx, &u); err != nil {
		return err
	}
	tiemporeal.Avisar("unidades", "eliminado", map[string]int64{"id": id})
	return nil
}

func (d UnidadDatos) validar() error {
	return errores.Validar(
		catalogoNoVacio("Codigo", d.Codigo),
		catalogoMaximo("Codigo", d.Codigo, 10),
		catalogoNoVacio("Nombre", d.Nombre),
		catalogoMaximo("Nombre", d.Nombre, 60),
		errores.Si(!slices.Contains(catalogoTiposUnidad, d.Tipo), "El tipo debe ser CONTEO, PESO o VOLUMEN"),
	)
}

func catalogoUsos(ctx context.Context, id int64) (int64, error) {
	return catalogoContar(ctx, "select "+catalogoUsosUnidad+" from UnidadesMedida u where u.Id = ?", id)
}

func catalogoUnidad(u models.UnidadMedida, usos int64) UnidadRespuesta {
	return UnidadRespuesta{ID: u.ID, Codigo: u.Codigo, Nombre: u.Nombre, Tipo: u.Tipo, Fraccionable: u.Fraccionable,
		Activo: u.Activo, DelSistema: u.DelSistema, Usos: usos}
}

// ------------------------------------------------------------------ Auxiliares

func catalogoBuscar[M any](ctx context.Context, tabla string, id int64, noExiste string) (M, error) {
	lista, err := db.Select[M](ctx, "select * from "+tabla+" where Id = ?", id)
	if err != nil {
		var cero M
		return cero, err
	}
	if len(lista) == 0 {
		var cero M
		return cero, errores.NoEncontrado(noExiste, id)
	}
	return lista[0], nil
}

func catalogoContar(ctx context.Context, consulta string, args ...any) (int64, error) {
	return db.SelectOne[int64](ctx, consulta, args...)
}

func catalogoLibre(ctx context.Context, consulta, valor string, excepto int64, mensaje string) error {
	n, err := catalogoContar(ctx, consulta, valor, excepto)
	if err != nil {
		return err
	}
	if n > 0 {
		return errores.Conflicto("%s", mensaje)
	}
	return nil
}

// Los mensajes por defecto de FluentValidation en español, que es lo que el panel ya muestra.

func catalogoNoVacio(campo, valor string) string {
	return errores.Si(strings.TrimSpace(valor) == "", fmt.Sprintf("'%s' no debería estar vacío.", campo))
}

func catalogoMaximo(campo, valor string, maximo int) string {
	n := len(utf16.Encode([]rune(valor)))
	return errores.Si(n > maximo,
		fmt.Sprintf("'%s' debe ser menor o igual que %d caracteres. Ingresó %d caracteres.", campo, maximo, n))
}

func catalogoMaximoNulo(campo string, valor *string, maximo int) string {
	if valor == nil {
		return ""
	}
	return catalogoMaximo(campo, *valor, maximo)
}
