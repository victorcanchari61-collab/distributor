package servicios

import (
	"context"
	"slices"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/support/errores"
	"app/support/net"
	"app/tiemporeal"
)

// Almacenes y motivos de movimiento (InventarioService en .NET, secciones Almacenes y Motivos).

const inventarioTipoAlmacen = "ALMACEN"

var inventarioTiposAlmacen = []string{"ALMACEN", "DEPOSITO", "TIENDA", "CASA", "EDIFICIO"}

var inventarioEtiquetasAlmacen = map[string]string{
	"ALMACEN": "Almacén", "DEPOSITO": "Depósito", "TIENDA": "Tienda", "CASA": "Casa", "EDIFICIO": "Edificio",
}

type AlmacenDatos struct {
	Codigo      string  `json:"codigo"`
	Nombre      string  `json:"nombre"`
	Tipo        *string `json:"tipo"`
	Direccion   *string `json:"direccion"`
	DistritoID  *int64  `json:"distritoId"`
	Referencia  *string `json:"referencia"`
	Responsable *string `json:"responsable"`
	Telefono    *string `json:"telefono"`
	EsPrincipal bool    `json:"esPrincipal"`
	Activo      *bool   `json:"activo"`
}

func (d AlmacenDatos) validar() error {
	tipoValido := d.Tipo == nil || strings.TrimSpace(*d.Tipo) == "" ||
		slices.Contains(inventarioTiposAlmacen, strings.ToUpper(strings.TrimSpace(*d.Tipo)))
	return errores.Validar(
		catalogoNoVacio("Codigo", d.Codigo),
		catalogoMaximo("Codigo", d.Codigo, 15),
		catalogoNoVacio("Nombre", d.Nombre),
		catalogoMaximo("Nombre", d.Nombre, 80),
		catalogoMaximoNulo("Direccion", d.Direccion, 250),
		errores.Si(!tipoValido, "Elige un tipo: almacén, depósito, tienda, casa o edificio"),
		catalogoMaximoNulo("Referencia", d.Referencia, 250),
		catalogoMaximoNulo("Responsable", d.Responsable, 80),
		catalogoMaximoNulo("Telefono", d.Telefono, 20),
	)
}

type AlmacenRespuesta struct {
	ID             int64       `json:"id"`
	Codigo         string      `json:"codigo"`
	Nombre         string      `json:"nombre"`
	Tipo           string      `json:"tipo"`
	TipoEtiqueta   string      `json:"tipoEtiqueta"`
	Direccion      *string     `json:"direccion"`
	DistritoID     *int64      `json:"distritoId"`
	Distrito       *string     `json:"distrito"`
	ProvinciaID    *int64      `json:"provinciaId"`
	Provincia      *string     `json:"provincia"`
	DepartamentoID *int64      `json:"departamentoId"`
	Departamento   *string     `json:"departamento"`
	Referencia     *string     `json:"referencia"`
	Responsable    *string     `json:"responsable"`
	Telefono       *string     `json:"telefono"`
	EsPrincipal    bool        `json:"esPrincipal"`
	Activo         bool        `json:"activo"`
	Ubicaciones    int64       `json:"ubicaciones"`
	Productos      int64       `json:"productos"`
	Valorizado     net.Decimal `json:"valorizado"`
}

// AlmacenOpcion es lo que necesita un selector de almacén.
type AlmacenOpcion struct {
	ID          int64  `json:"id"`
	Codigo      string `json:"codigo"`
	Nombre      string `json:"nombre"`
	EsPrincipal bool   `json:"esPrincipal"`
	Activo      bool   `json:"activo"`
}

type inventarioAlmacenFila struct {
	models.Almacen
	Distrito       *string `db:"DistritoNombre"`
	ProvinciaID    *int64  `db:"ProvinciaId"`
	Provincia      *string `db:"ProvinciaNombre"`
	DepartamentoID *int64  `db:"DepartamentoId"`
	Departamento   *string `db:"DepartamentoNombre"`
}

const inventarioAlmacenesSQL = `select a.*, d.Nombre as DistritoNombre, pr.Id as ProvinciaId, pr.Nombre as ProvinciaNombre,
	dep.Id as DepartamentoId, dep.Nombre as DepartamentoNombre
	from Almacenes a
	left join Distritos d on d.Id = a.DistritoId
	left join Provincias pr on pr.Id = d.ProvinciaId
	left join Departamentos dep on dep.Id = pr.DepartamentoId`

type inventarioTotales struct {
	AlmacenID  int64       `db:"AlmacenId"`
	Productos  int64       `db:"Productos"`
	Valorizado net.Decimal `db:"Valorizado"`
}

func Almacenes(ctx context.Context) ([]AlmacenRespuesta, error) {
	filas, err := db.Select[inventarioAlmacenFila](ctx, inventarioAlmacenesSQL+" order by a.Activo desc, a.EsPrincipal desc, a.Nombre")
	if err != nil {
		return nil, err
	}
	totales, err := inventarioTotalesPorAlmacen(ctx, nil)
	if err != nil {
		return nil, err
	}
	ubicaciones, err := inventarioUbicacionesPorAlmacen(ctx)
	if err != nil {
		return nil, err
	}
	lista := make([]AlmacenRespuesta, len(filas))
	for i, f := range filas {
		lista[i] = inventarioAlmacenRespuesta(f, totales[f.ID], ubicaciones[f.ID])
	}
	return lista, nil
}

// AlmacenesOpciones son los activos, para elegir dónde vender, comprar o mover.
func AlmacenesOpciones(ctx context.Context) ([]AlmacenOpcion, error) {
	todos, err := Almacenes(ctx)
	if err != nil {
		return nil, err
	}
	lista := []AlmacenOpcion{}
	for _, a := range todos {
		if a.Activo {
			lista = append(lista, AlmacenOpcion{a.ID, a.Codigo, a.Nombre, a.EsPrincipal, a.Activo})
		}
	}
	return lista, nil
}

func Almacen(ctx context.Context, id int64) (AlmacenRespuesta, error) {
	filas, err := db.Select[inventarioAlmacenFila](ctx, inventarioAlmacenesSQL+" where a.Id = ?", id)
	if err != nil {
		return AlmacenRespuesta{}, err
	}
	if len(filas) == 0 {
		return AlmacenRespuesta{}, errores.NoEncontrado("No existe el almacén %d", id)
	}
	totales, err := inventarioTotalesPorAlmacen(ctx, &id)
	if err != nil {
		return AlmacenRespuesta{}, err
	}
	ubicaciones, err := inventarioUbicacionesPorAlmacen(ctx)
	if err != nil {
		return AlmacenRespuesta{}, err
	}
	return inventarioAlmacenRespuesta(filas[0], totales[id], ubicaciones[id]), nil
}

func CrearAlmacen(ctx context.Context, d AlmacenDatos) (AlmacenRespuesta, error) {
	if err := d.validar(); err != nil {
		return AlmacenRespuesta{}, err
	}
	codigo := strings.ToUpper(strings.TrimSpace(d.Codigo))
	if err := inventarioCodigoAlmacenLibre(ctx, codigo, 0); err != nil {
		return AlmacenRespuesta{}, err
	}
	cuantos, err := db.SelectOne[int64](ctx, "select count(*) from Almacenes")
	if err != nil {
		return AlmacenRespuesta{}, err
	}
	// El primero es el principal: sin uno marcado, una entrada sin almacén no sabría dónde ir.
	esPrimero := cuantos == 0
	distrito, err := inventarioDistritoValido(ctx, d.DistritoID)
	if err != nil {
		return AlmacenRespuesta{}, err
	}
	a := models.Almacen{
		Codigo: codigo, Nombre: strings.TrimSpace(d.Nombre), Tipo: inventarioTipoDe(d.Tipo),
		Direccion: limpiar(d.Direccion), DistritoId: distrito, Referencia: limpiar(d.Referencia),
		Responsable: limpiar(d.Responsable), Telefono: limpiar(d.Telefono),
		EsPrincipal: esPrimero || d.EsPrincipal, Activo: true, FechaCreacion: net.Ahora(),
	}
	if a.EsPrincipal && !esPrimero {
		if err := inventarioQuitarPrincipal(ctx); err != nil {
			return AlmacenRespuesta{}, err
		}
	}
	if err := model.Create(ctx, &a); err != nil {
		return AlmacenRespuesta{}, err
	}
	// Se vuelve a leer para traer el distrito, la provincia y el departamento por su nombre.
	r, err := Almacen(ctx, a.ID)
	if err != nil {
		return AlmacenRespuesta{}, err
	}
	tiemporeal.Avisar("almacenes", "creado", r)
	return r, nil
}

func EditarAlmacen(ctx context.Context, id int64, d AlmacenDatos) (AlmacenRespuesta, error) {
	if err := d.validar(); err != nil {
		return AlmacenRespuesta{}, err
	}
	a, err := InventarioAlmacen(ctx, id)
	if err != nil {
		return AlmacenRespuesta{}, err
	}
	codigo := strings.ToUpper(strings.TrimSpace(d.Codigo))
	if err := inventarioCodigoAlmacenLibre(ctx, codigo, id); err != nil {
		return AlmacenRespuesta{}, err
	}
	activo := d.Activo == nil || *d.Activo
	if d.EsPrincipal && !activo {
		return AlmacenRespuesta{}, errores.Invalido("El almacén principal no se puede desactivar")
	}
	// Siempre tiene que haber uno: para quitarle el principal a este, se marca otro y este se desmarca solo.
	if a.EsPrincipal && !d.EsPrincipal {
		return AlmacenRespuesta{}, errores.Invalido("Marca otro almacén como principal; este dejará de serlo automáticamente")
	}
	if d.EsPrincipal && !a.EsPrincipal {
		if err := inventarioQuitarPrincipal(ctx); err != nil {
			return AlmacenRespuesta{}, err
		}
	}

	a.Codigo, a.Nombre, a.Direccion = codigo, strings.TrimSpace(d.Nombre), limpiar(d.Direccion)
	// Los datos nuevos solo se tocan si el cliente los manda: una versión vieja de la app no sabe que existen y,
	// si se tomara su silencio como "borrar", le quitaría el distrito y el responsable puestos desde la web.
	if d.Tipo != nil {
		distrito, err := inventarioDistritoValido(ctx, d.DistritoID)
		if err != nil {
			return AlmacenRespuesta{}, err
		}
		a.Tipo, a.DistritoId = inventarioTipoDe(d.Tipo), distrito
		a.Referencia, a.Responsable, a.Telefono = limpiar(d.Referencia), limpiar(d.Responsable), limpiar(d.Telefono)
	}
	a.EsPrincipal, a.Activo = d.EsPrincipal, activo
	if err := model.Save(ctx, &a); err != nil {
		return AlmacenRespuesta{}, err
	}
	r, err := Almacen(ctx, id)
	if err != nil {
		return AlmacenRespuesta{}, err
	}
	tiemporeal.Avisar("almacenes", "actualizado", r)
	return r, nil
}

func EliminarAlmacen(ctx context.Context, id int64) error {
	a, err := InventarioAlmacen(ctx, id)
	if err != nil {
		return err
	}
	if a.EsPrincipal {
		return errores.Invalido("El almacén principal no se elimina")
	}
	movimientos, err := db.SelectOne[int64](ctx, "select count(*) from MovimientosInventario where AlmacenId = ?", id)
	if err != nil {
		return err
	}
	if movimientos > 0 {
		return errores.Invalido("El almacén tiene %d movimiento(s). Desactívalo en vez de eliminarlo.", movimientos)
	}
	// Los lugares (pisos, cuartos...) cuelgan del almacén: sin esto borrarlo reventaba con la llave foránea.
	lugares, err := db.SelectOne[int64](ctx, "select count(*) from UbicacionesAlmacen where AlmacenId = ?", id)
	if err != nil {
		return err
	}
	if lugares > 0 {
		return errores.Invalido("El almacén tiene %d lugar(es) definidos (pisos, cuartos...). Bórralos primero, o desactívalo.", lugares)
	}
	if err := model.Delete(ctx, &a); err != nil {
		return err
	}
	tiemporeal.Avisar("almacenes", "eliminado", inventarioAvisoID{id})
	return nil
}

func inventarioAlmacenRespuesta(f inventarioAlmacenFila, t inventarioTotales, ubicaciones int64) AlmacenRespuesta {
	etiqueta, ok := inventarioEtiquetasAlmacen[f.Tipo]
	if !ok {
		etiqueta = f.Tipo
	}
	valorizado := InventarioRedondear(t.Valorizado, 2)
	if t.AlmacenID == 0 {
		valorizado = net.DeEntero(0)
	}
	return AlmacenRespuesta{
		ID: f.ID, Codigo: f.Codigo, Nombre: f.Nombre, Tipo: f.Tipo, TipoEtiqueta: etiqueta,
		Direccion: f.Direccion, DistritoID: f.DistritoId, Distrito: f.Distrito,
		ProvinciaID: f.ProvinciaID, Provincia: f.Provincia, DepartamentoID: f.DepartamentoID, Departamento: f.Departamento,
		Referencia: f.Referencia, Responsable: f.Responsable, Telefono: f.Telefono,
		EsPrincipal: f.EsPrincipal, Activo: f.Activo, Ubicaciones: ubicaciones,
		Productos: t.Productos, Valorizado: valorizado,
	}
}

// inventarioTotalesPorAlmacen: productos con saldo y lo que valen, de todos los almacenes en una consulta.
func inventarioTotalesPorAlmacen(ctx context.Context, almacenID *int64) (map[int64]inventarioTotales, error) {
	filas, err := db.Select[inventarioTotales](ctx, `select AlmacenId, count(distinct ProductoId) as Productos,
		sum(CantidadDisponible * CostoUnitario) as Valorizado
		from CapasCosto where CantidadDisponible > 0 and (? is null or AlmacenId = ?) group by AlmacenId`, almacenID, almacenID)
	if err != nil {
		return nil, err
	}
	totales := map[int64]inventarioTotales{}
	for _, f := range filas {
		totales[f.AlmacenID] = f
	}
	return totales, nil
}

func inventarioUbicacionesPorAlmacen(ctx context.Context) (map[int64]int64, error) {
	type fila struct {
		AlmacenID int64 `db:"AlmacenId"`
		Total     int64 `db:"Total"`
	}
	filas, err := db.Select[fila](ctx, "select AlmacenId, count(*) as Total from UbicacionesAlmacen group by AlmacenId")
	if err != nil {
		return nil, err
	}
	conteo := map[int64]int64{}
	for _, f := range filas {
		conteo[f.AlmacenID] = f.Total
	}
	return conteo, nil
}

func inventarioCodigoAlmacenLibre(ctx context.Context, codigo string, excepto int64) error {
	n, err := db.SelectOne[int64](ctx, "select count(*) from Almacenes where Codigo = ? and Id <> ?", codigo, excepto)
	if err != nil {
		return err
	}
	if n > 0 {
		return errores.Conflicto("Ya existe un almacén con ese código")
	}
	return nil
}

// inventarioQuitarPrincipal desmarca al principal actual: solo puede haber uno.
func inventarioQuitarPrincipal(ctx context.Context) error {
	principales, err := db.Select[models.Almacen](ctx, "select * from Almacenes where EsPrincipal = 1")
	if err != nil {
		return err
	}
	for i := range principales {
		principales[i].EsPrincipal = false
		if err := model.Save(ctx, &principales[i]); err != nil {
			return err
		}
	}
	return nil
}

// inventarioDistritoValido: el distrito tiene que existir en el ubigeo oficial (si no, rompe la llave foránea).
func inventarioDistritoValido(ctx context.Context, distritoID *int64) (*int64, error) {
	if distritoID == nil {
		return nil, nil
	}
	n, err := db.SelectOne[int64](ctx, "select count(*) from Distritos where Id = ?", *distritoID)
	if err != nil {
		return nil, err
	}
	if n == 0 {
		return nil, errores.Invalido("Ese distrito no existe")
	}
	return distritoID, nil
}

func inventarioTipoDe(tipo *string) string {
	if tipo == nil || strings.TrimSpace(*tipo) == "" {
		return inventarioTipoAlmacen
	}
	return strings.ToUpper(strings.TrimSpace(*tipo))
}

// ---------------------------------------------------------------- Motivos

type MotivoDatos struct {
	Codigo string  `json:"codigo"`
	Nombre string  `json:"nombre"`
	Tipo   *string `json:"tipo"`
	Activo *bool   `json:"activo"`
}

func (d MotivoDatos) validar() error {
	return errores.Validar(
		catalogoNoVacio("Codigo", d.Codigo),
		catalogoMaximo("Codigo", d.Codigo, 25),
		catalogoNoVacio("Nombre", d.Nombre),
		catalogoMaximo("Nombre", d.Nombre, 80),
		errores.Si(d.Tipo == nil || (*d.Tipo != InvEntrada && *d.Tipo != InvSalida), "El tipo debe ser ENTRADA o SALIDA"),
	)
}

type MotivoRespuesta struct {
	ID          int64  `json:"id"`
	Codigo      string `json:"codigo"`
	Nombre      string `json:"nombre"`
	Tipo        string `json:"tipo"`
	DelSistema  bool   `json:"delSistema"`
	PideCosto   bool   `json:"pideCosto"`
	Activo      bool   `json:"activo"`
	Movimientos int64  `json:"movimientos"`
}

func Motivos(ctx context.Context) ([]MotivoRespuesta, error) {
	motivos, err := db.Select[models.MotivoMovimiento](ctx,
		"select * from MotivosMovimiento order by Activo desc, DelSistema, Nombre")
	if err != nil {
		return nil, err
	}
	type fila struct {
		MotivoID int64 `db:"MotivoId"`
		Total    int64 `db:"Total"`
	}
	conteos, err := db.Select[fila](ctx, "select MotivoId, count(*) as Total from MovimientosInventario group by MotivoId")
	if err != nil {
		return nil, err
	}
	usos := map[int64]int64{}
	for _, c := range conteos {
		usos[c.MotivoID] = c.Total
	}
	lista := make([]MotivoRespuesta, len(motivos))
	for i, m := range motivos {
		lista[i] = inventarioMotivoRespuesta(m, usos[m.ID])
	}
	return lista, nil
}

func CrearMotivo(ctx context.Context, d MotivoDatos) (MotivoRespuesta, error) {
	if err := d.validar(); err != nil {
		return MotivoRespuesta{}, err
	}
	codigo := strings.ToUpper(strings.TrimSpace(d.Codigo))
	if err := inventarioCodigoMotivoLibre(ctx, codigo, 0); err != nil {
		return MotivoRespuesta{}, err
	}
	// Si suma stock hay que decir cuánto costó; si resta, se hereda.
	m := models.MotivoMovimiento{Codigo: codigo, Nombre: strings.TrimSpace(d.Nombre), Tipo: *d.Tipo,
		PideCosto: *d.Tipo == InvEntrada, Activo: true, FechaCreacion: net.Ahora()}
	if err := model.Create(ctx, &m); err != nil {
		return MotivoRespuesta{}, err
	}
	r := inventarioMotivoRespuesta(m, 0)
	tiemporeal.Avisar("motivos", "creado", r)
	return r, nil
}

func EditarMotivo(ctx context.Context, id int64, d MotivoDatos) (MotivoRespuesta, error) {
	if err := d.validar(); err != nil {
		return MotivoRespuesta{}, err
	}
	m, err := InventarioMotivo(ctx, id)
	if err != nil {
		return MotivoRespuesta{}, err
	}
	// Los del sistema los usa cada venta y cada compra: cambiarles el signo o el código descuadraría
	// movimientos históricos.
	if m.DelSistema {
		return MotivoRespuesta{}, errores.Invalido("Los motivos del sistema no se modifican: los usa cada documento que mueve stock.")
	}
	codigo := strings.ToUpper(strings.TrimSpace(d.Codigo))
	if err := inventarioCodigoMotivoLibre(ctx, codigo, id); err != nil {
		return MotivoRespuesta{}, err
	}
	movimientos, err := db.SelectOne[int64](ctx, "select count(*) from MovimientosInventario where MotivoId = ?", id)
	if err != nil {
		return MotivoRespuesta{}, err
	}
	if movimientos > 0 && *d.Tipo != m.Tipo {
		return MotivoRespuesta{}, errores.Invalido("El motivo ya tiene %d movimiento(s): no se puede cambiar de entrada a salida.", movimientos)
	}
	m.Codigo, m.Nombre, m.Tipo = codigo, strings.TrimSpace(d.Nombre), *d.Tipo
	m.PideCosto = *d.Tipo == InvEntrada
	m.Activo = d.Activo == nil || *d.Activo
	if err := model.Save(ctx, &m); err != nil {
		return MotivoRespuesta{}, err
	}
	r := inventarioMotivoRespuesta(m, movimientos)
	tiemporeal.Avisar("motivos", "actualizado", r)
	return r, nil
}

func EliminarMotivo(ctx context.Context, id int64) error {
	m, err := InventarioMotivo(ctx, id)
	if err != nil {
		return err
	}
	if m.DelSistema {
		return errores.Invalido("Los motivos del sistema no se eliminan")
	}
	movimientos, err := db.SelectOne[int64](ctx, "select count(*) from MovimientosInventario where MotivoId = ?", id)
	if err != nil {
		return err
	}
	if movimientos > 0 {
		return errores.Invalido("El motivo tiene %d movimiento(s). Desactívalo en vez de eliminarlo.", movimientos)
	}
	if err := model.Delete(ctx, &m); err != nil {
		return err
	}
	tiemporeal.Avisar("motivos", "eliminado", inventarioAvisoID{id})
	return nil
}

func inventarioCodigoMotivoLibre(ctx context.Context, codigo string, excepto int64) error {
	n, err := db.SelectOne[int64](ctx, "select count(*) from MotivosMovimiento where Codigo = ? and Id <> ?", codigo, excepto)
	if err != nil {
		return err
	}
	if n > 0 {
		return errores.Conflicto("Ya existe un motivo con ese código")
	}
	return nil
}

func inventarioMotivoRespuesta(m models.MotivoMovimiento, movimientos int64) MotivoRespuesta {
	return MotivoRespuesta{ID: m.ID, Codigo: m.Codigo, Nombre: m.Nombre, Tipo: m.Tipo, DelSistema: m.DelSistema,
		PideCosto: m.PideCosto, Activo: m.Activo, Movimientos: movimientos}
}
