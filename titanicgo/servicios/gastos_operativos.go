package servicios

// Ingresos y egresos que no son ventas ni compras (GastoOperativoService en .NET): sus categorías, las
// plantillas de gastos que se repiten cada mes y los movimientos, que se postean en el libro de la cuenta.
//
// API exportada para otros módulos (la planilla registra y anula su egreso con delSistema):
//
//	CrearMovimientoOperativo(ctx, MovimientoOperativoDatos, usuarioID, delSistema) (MovimientoOperativoRespuesta, error)
//	AnularMovimientoOperativo(ctx, id, usuarioID, delSistema) (MovimientoOperativoRespuesta, error)

import (
	"context"
	"slices"
	"strings"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/support/errores"
	"app/support/net"
	"app/support/zona"
	"app/tiemporeal"
)

// TipoMovimientoOperativo y OrigenMovimiento de .NET.
const (
	OperativoIngreso = "INGRESO"
	OperativoEgreso  = "EGRESO"

	OrigenOperativo   = "OPERATIVO"
	OrigenNoOperativo = "NO_OPERATIVO"
)

// ------------------------------------------------------------------ Datos y respuestas

type CategoriaMovimientoDatos struct {
	Nombre      string  `json:"nombre"`
	Descripcion *string `json:"descripcion"`
	Tipo        string  `json:"tipo"`
	Origen      string  `json:"origen"`
	Activo      *bool   `json:"activo"`
}

type GastoRecurrenteDatos struct {
	Nombre                     string      `json:"nombre"`
	MotivoGastoID              int64       `json:"motivoGastoId"`
	MontoEstimado              net.Decimal `json:"montoEstimado"`
	DiaVencimiento             int64       `json:"diaVencimiento"`
	CuentaFinancieraSugeridaID *int64      `json:"cuentaFinancieraSugeridaId"`
	Activo                     *bool       `json:"activo"`
}

type MovimientoOperativoDatos struct {
	CuentaFinancieraID int64       `json:"cuentaFinancieraId"`
	Tipo               string      `json:"tipo"`
	MotivoGastoID      int64       `json:"motivoGastoId"`
	Monto              net.Decimal `json:"monto"`
	Fecha              *net.Fecha  `json:"fecha"`
	Descripcion        *string     `json:"descripcion"`
	GastoRecurrenteID  *int64      `json:"gastoRecurrenteId"`
}

type CategoriaMovimientoRespuesta struct {
	ID          int64   `json:"id"`
	Nombre      string  `json:"nombre"`
	Descripcion *string `json:"descripcion"`
	Tipo        string  `json:"tipo"`
	Origen      string  `json:"origen"`
	Activo      bool    `json:"activo"`
	EsSistema   bool    `json:"esSistema"`
	Usos        int     `json:"usos"`
}

type CategoriaOpcion struct {
	ID     int64  `json:"id" db:"Id"`
	Nombre string `json:"nombre" db:"Nombre"`
	Tipo   string `json:"tipo" db:"Tipo"`
	Origen string `json:"origen" db:"Origen"`
}

type GastoRecurrenteRespuesta struct {
	ID                         int64       `json:"id" db:"Id"`
	Nombre                     string      `json:"nombre" db:"Nombre"`
	MotivoGastoID              int64       `json:"motivoGastoId" db:"MotivoGastoId"`
	MotivoGasto                string      `json:"motivoGasto" db:"MotivoGasto"`
	MontoEstimado              net.Decimal `json:"montoEstimado" db:"MontoEstimado"`
	DiaVencimiento             int64       `json:"diaVencimiento" db:"DiaVencimiento"`
	CuentaFinancieraSugeridaID *int64      `json:"cuentaFinancieraSugeridaId" db:"CuentaFinancieraSugeridaId"`
	CuentaFinancieraSugerida   *string     `json:"cuentaFinancieraSugerida" db:"CuentaFinancieraSugerida"`
	Activo                     bool        `json:"activo" db:"Activo"`
}

type GastoPendiente struct {
	GastoRecurrenteID          int64       `json:"gastoRecurrenteId"`
	Nombre                     string      `json:"nombre"`
	MotivoGastoID              int64       `json:"motivoGastoId"`
	MotivoGasto                string      `json:"motivoGasto"`
	MontoEstimado              net.Decimal `json:"montoEstimado"`
	CuentaFinancieraSugeridaID *int64      `json:"cuentaFinancieraSugeridaId"`
	ProximoVencimiento         net.Fecha   `json:"proximoVencimiento"`
	Vencido                    bool        `json:"vencido"`
}

type MovimientoOperativoRespuesta struct {
	ID                 int64       `json:"id" db:"Id"`
	CuentaFinancieraID int64       `json:"cuentaFinancieraId" db:"CuentaFinancieraId"`
	CuentaFinanciera   string      `json:"cuentaFinanciera" db:"CuentaFinanciera"`
	Tipo               string      `json:"tipo" db:"Tipo"`
	MotivoGastoID      int64       `json:"motivoGastoId" db:"MotivoGastoId"`
	MotivoGasto        string      `json:"motivoGasto" db:"MotivoGasto"`
	Origen             string      `json:"origen" db:"Origen"`
	EsSistema          bool        `json:"esSistema" db:"EsSistema"`
	Monto              net.Decimal `json:"monto" db:"Monto"`
	Fecha              net.Fecha   `json:"fecha" db:"Fecha"`
	Descripcion        *string     `json:"descripcion" db:"Descripcion"`
	GastoRecurrenteID  *int64      `json:"gastoRecurrenteId" db:"GastoRecurrenteId"`
	Usuario            *string     `json:"usuario" db:"Usuario"`
	Anulado            bool        `json:"anulado" db:"Anulado"`
}

// ------------------------------------------------------------------ Categorías

func CategoriasMovimiento(ctx context.Context) ([]CategoriaMovimientoRespuesta, error) {
	type fila struct {
		models.MotivoGasto
		Usos int `db:"Usos"`
	}
	filas, err := db.Select[fila](ctx, `select m.*,
			(select count(*) from MovimientosOperativos o where o.MotivoGastoId = m.Id)
			+ (select count(*) from GastosRecurrentes g where g.MotivoGastoId = m.Id) as Usos
		from MotivosGasto m order by m.Tipo, m.Nombre`)
	if err != nil {
		return nil, err
	}
	lista := make([]CategoriaMovimientoRespuesta, len(filas))
	for i, f := range filas {
		lista[i] = categoriaRespuesta(f.MotivoGasto, f.Usos)
	}
	return lista, nil
}

// CategoriasMovimientoOpciones son las que una persona puede elegir: activas y no del sistema.
func CategoriasMovimientoOpciones(ctx context.Context, tipo string) ([]CategoriaOpcion, error) {
	sql, args := "select Id, Nombre, Tipo, Origen from MotivosGasto where Activo = 1 and EsSistema = 0", []any{}
	if strings.TrimSpace(tipo) != "" {
		sql += " and Tipo = ?"
		args = append(args, tipo)
	}
	lista, err := db.Select[CategoriaOpcion](ctx, sql+" order by Nombre", args...)
	if lista == nil {
		lista = []CategoriaOpcion{}
	}
	return lista, err
}

func CrearCategoriaMovimiento(ctx context.Context, d CategoriaMovimientoDatos) (CategoriaMovimientoRespuesta, error) {
	if err := d.validar(); err != nil {
		return CategoriaMovimientoRespuesta{}, err
	}
	if err := categoriaNombreLibre(ctx, strings.TrimSpace(d.Nombre), 0); err != nil {
		return CategoriaMovimientoRespuesta{}, err
	}
	categoria := models.MotivoGasto{FechaCreacion: net.Ahora()}
	d.aplicar(&categoria)
	if err := model.Create(ctx, &categoria); err != nil {
		return CategoriaMovimientoRespuesta{}, err
	}
	r := categoriaRespuesta(categoria, 0)
	tiemporeal.Avisar("gastosoperativos", "categoriaCreada", r)
	return r, nil
}

func EditarCategoriaMovimiento(ctx context.Context, id int64, d CategoriaMovimientoDatos) (CategoriaMovimientoRespuesta, error) {
	if err := d.validar(); err != nil {
		return CategoriaMovimientoRespuesta{}, err
	}
	categoria, err := categoriaOError(ctx, id)
	if err != nil {
		return CategoriaMovimientoRespuesta{}, err
	}
	if err := categoriaNoSistema(categoria); err != nil {
		return CategoriaMovimientoRespuesta{}, err
	}
	if err := categoriaNombreLibre(ctx, strings.TrimSpace(d.Nombre), id); err != nil {
		return CategoriaMovimientoRespuesta{}, err
	}
	usos, err := categoriaUsos(ctx, id)
	if err != nil {
		return CategoriaMovimientoRespuesta{}, err
	}
	// Lo ya registrado quedaría con una categoría de ingreso en un egreso (o al revés). El origen sí se puede
	// corregir: solo reclasifica.
	if usos > 0 && categoria.Tipo != d.Tipo {
		return CategoriaMovimientoRespuesta{}, errores.Invalido("Esta categoría ya se usa: no se le puede cambiar el tipo. Crea otra.")
	}
	d.aplicar(&categoria)
	if err := model.Save(ctx, &categoria); err != nil {
		return CategoriaMovimientoRespuesta{}, err
	}
	r := categoriaRespuesta(categoria, usos)
	tiemporeal.Avisar("gastosoperativos", "categoriaActualizada", r)
	return r, nil
}

func EliminarCategoriaMovimiento(ctx context.Context, id int64) error {
	categoria, err := categoriaOError(ctx, id)
	if err != nil {
		return err
	}
	if err := categoriaNoSistema(categoria); err != nil {
		return err
	}
	usos, err := categoriaUsos(ctx, id)
	if err != nil {
		return err
	}
	if usos > 0 {
		return errores.Invalido("La categoría se usa en %d registro(s). Desactívala en vez de eliminarla.", usos)
	}
	if err := model.Delete(ctx, &categoria); err != nil {
		return err
	}
	tiemporeal.Avisar("gastosoperativos", "categoriaEliminada", struct {
		ID int64 `json:"id"`
	}{id})
	return nil
}

func (d CategoriaMovimientoDatos) validar() error {
	return errores.Validar(
		errores.Si(strings.TrimSpace(d.Nombre) == "", "Ponle un nombre a la categoría"),
		catalogoMaximo("Nombre", d.Nombre, 60),
		catalogoMaximoNulo("Descripcion", d.Descripcion, 250),
		errores.Si(d.Tipo != OperativoIngreso && d.Tipo != OperativoEgreso, "El tipo debe ser INGRESO o EGRESO"),
		errores.Si(d.Origen != OrigenOperativo && d.Origen != OrigenNoOperativo, "El origen debe ser OPERATIVO o NO_OPERATIVO"),
	)
}

func (d CategoriaMovimientoDatos) aplicar(c *models.MotivoGasto) {
	c.Nombre = strings.TrimSpace(d.Nombre)
	c.Descripcion = limpiar(d.Descripcion)
	c.Tipo = d.Tipo
	c.Origen = d.Origen
	c.Activo = d.Activo == nil || *d.Activo
}

func categoriaRespuesta(m models.MotivoGasto, usos int) CategoriaMovimientoRespuesta {
	return CategoriaMovimientoRespuesta{ID: m.ID, Nombre: m.Nombre, Descripcion: m.Descripcion, Tipo: m.Tipo,
		Origen: m.Origen, Activo: m.Activo, EsSistema: m.EsSistema, Usos: usos}
}

func categoriaOError(ctx context.Context, id int64) (models.MotivoGasto, error) {
	lista, err := db.Select[models.MotivoGasto](ctx, "select * from MotivosGasto where Id = ?", id)
	if err != nil {
		return models.MotivoGasto{}, err
	}
	if len(lista) == 0 {
		return models.MotivoGasto{}, errores.NoEncontrado("No existe la categoría %d", id)
	}
	return lista[0], nil
}

func categoriaNoSistema(c models.MotivoGasto) error {
	if c.EsSistema {
		return errores.Invalido("%s es una categoría del sistema: no se edita ni se elimina", c.Nombre)
	}
	return nil
}

func categoriaNombreLibre(ctx context.Context, nombre string, excepto int64) error {
	n, err := db.SelectOne[int](ctx, "select count(*) from MotivosGasto where Nombre = ? and Id <> ?", nombre, excepto)
	if err != nil {
		return err
	}
	if n > 0 {
		return errores.Conflicto("Ya existe una categoría con ese nombre")
	}
	return nil
}

func categoriaUsos(ctx context.Context, id int64) (int, error) {
	return db.SelectOne[int](ctx, `select (select count(*) from MovimientosOperativos where MotivoGastoId = ?)
		+ (select count(*) from GastosRecurrentes where MotivoGastoId = ?)`, id, id)
}

// categoriaValida: que exista, esté activa y sea del mismo tipo que el movimiento (un egreso no va con una
// categoría de ingreso). Una del sistema solo la usa el sistema.
func categoriaValida(ctx context.Context, motivoGastoID int64, tipo string, delSistema bool) error {
	lista, err := db.Select[models.MotivoGasto](ctx, "select * from MotivosGasto where Id = ?", motivoGastoID)
	if err != nil {
		return err
	}
	if len(lista) == 0 {
		return errores.Invalido("Esa categoría no existe")
	}
	c := lista[0]
	if c.EsSistema && !delSistema {
		return errores.Invalido("%s es una categoría del sistema: se registra sola, no a mano", c.Nombre)
	}
	if !c.Activo {
		return errores.Invalido("La categoría %s está desactivada", c.Nombre)
	}
	if c.Tipo != tipo {
		if tipo == OperativoIngreso {
			return errores.Invalido("%s es una categoría de egreso: elige una de ingreso", c.Nombre)
		}
		return errores.Invalido("%s es una categoría de ingreso: elige una de egreso", c.Nombre)
	}
	return nil
}

// ------------------------------------------------------------------ Plantillas recurrentes

const gastoRecurrenteSelect = `select g.Id, g.Nombre, g.MotivoGastoId, coalesce(m.Nombre, '') as MotivoGasto,
	g.MontoEstimado, g.DiaVencimiento, g.CuentaFinancieraSugeridaId, c.Nombre as CuentaFinancieraSugerida, g.Activo
	from GastosRecurrentes g
	left join MotivosGasto m on m.Id = g.MotivoGastoId
	left join CuentasFinancieras c on c.Id = g.CuentaFinancieraSugeridaId`

func GastosRecurrentes(ctx context.Context) ([]GastoRecurrenteRespuesta, error) {
	lista, err := db.Select[GastoRecurrenteRespuesta](ctx, gastoRecurrenteSelect+" order by g.Activo desc, g.Nombre")
	if lista == nil {
		lista = []GastoRecurrenteRespuesta{}
	}
	return lista, err
}

func CrearGastoRecurrente(ctx context.Context, d GastoRecurrenteDatos) (GastoRecurrenteRespuesta, error) {
	if err := d.validarConCuenta(ctx); err != nil {
		return GastoRecurrenteRespuesta{}, err
	}
	recurrente := models.GastoRecurrente{FechaCreacion: net.Ahora()}
	d.aplicar(&recurrente)
	if err := model.Create(ctx, &recurrente); err != nil {
		return GastoRecurrenteRespuesta{}, err
	}
	r, err := gastoRecurrente(ctx, recurrente.ID)
	if err != nil {
		return r, err
	}
	tiemporeal.Avisar("gastosoperativos", "recurrenteCreado", r)
	return r, nil
}

func EditarGastoRecurrente(ctx context.Context, id int64, d GastoRecurrenteDatos) (GastoRecurrenteRespuesta, error) {
	if err := d.validarConCuenta(ctx); err != nil {
		return GastoRecurrenteRespuesta{}, err
	}
	recurrente, err := gastoRecurrenteOError(ctx, id)
	if err != nil {
		return GastoRecurrenteRespuesta{}, err
	}
	d.aplicar(&recurrente)
	if err := model.Save(ctx, &recurrente); err != nil {
		return GastoRecurrenteRespuesta{}, err
	}
	r, err := gastoRecurrente(ctx, id)
	if err != nil {
		return r, err
	}
	tiemporeal.Avisar("gastosoperativos", "recurrenteActualizado", r)
	return r, nil
}

func EliminarGastoRecurrente(ctx context.Context, id int64) error {
	recurrente, err := gastoRecurrenteOError(ctx, id)
	if err != nil {
		return err
	}
	pagos, err := db.SelectOne[int](ctx, "select count(*) from MovimientosOperativos where GastoRecurrenteId = ?", id)
	if err != nil {
		return err
	}
	if pagos > 0 {
		return errores.Invalido("Ya tiene pagos registrados. Desactívalo en vez de eliminarlo.")
	}
	if err := model.Delete(ctx, &recurrente); err != nil {
		return err
	}
	tiemporeal.Avisar("gastosoperativos", "recurrenteEliminado", struct {
		ID int64 `json:"id"`
	}{id})
	return nil
}

// GastosPendientes son las plantillas activas que todavía no se pagaron este mes, con su vencimiento.
func GastosPendientes(ctx context.Context) ([]GastoPendiente, error) {
	type fila struct {
		models.GastoRecurrente
		MotivoGasto *string `db:"MotivoGasto"`
		Pagado      bool    `db:"Pagado"`
	}
	hoy := zona.Hoy()
	filas, err := db.Select[fila](ctx, `select g.*, m.Nombre as MotivoGasto,
			exists(select 1 from MovimientosOperativos o where o.GastoRecurrenteId = g.Id and o.Anulado = 0
				and year(o.Fecha) = ? and month(o.Fecha) = ?) as Pagado
		from GastosRecurrentes g left join MotivosGasto m on m.Id = g.MotivoGastoId
		where g.Activo = 1 order by g.Id`, hoy.Year(), int(hoy.Month()))
	if err != nil {
		return nil, err
	}
	diasEnMes := time.Date(hoy.Year(), hoy.Month()+1, 0, 0, 0, 0, 0, time.UTC).Day()
	pendientes := []GastoPendiente{}
	for _, g := range filas {
		if g.Pagado {
			continue
		}
		dia := min(int(g.DiaVencimiento), diasEnMes)
		vencimiento := time.Date(hoy.Year(), hoy.Month(), dia, 0, 0, 0, 0, time.UTC)
		motivo := ""
		if g.MotivoGasto != nil {
			motivo = *g.MotivoGasto
		}
		pendientes = append(pendientes, GastoPendiente{GastoRecurrenteID: g.ID, Nombre: g.Nombre,
			MotivoGastoID: g.MotivoGastoId, MotivoGasto: motivo, MontoEstimado: g.MontoEstimado,
			CuentaFinancieraSugeridaID: g.CuentaFinancieraSugeridaId, ProximoVencimiento: net.Fecha{Time: vencimiento},
			Vencido: vencimiento.Before(hoy)})
	}
	slices.SortStableFunc(pendientes, func(a, b GastoPendiente) int {
		return a.ProximoVencimiento.Compare(b.ProximoVencimiento.Time)
	})
	return pendientes, nil
}

func (d GastoRecurrenteDatos) validarConCuenta(ctx context.Context) error {
	if err := errores.Validar(
		errores.Si(strings.TrimSpace(d.Nombre) == "", "Ponle un nombre"),
		catalogoMaximo("Nombre", d.Nombre, 100),
		errores.Si(d.MotivoGastoID <= 0, "Elige la categoría del gasto"),
		errores.Si(d.MontoEstimado.Signo() <= 0, "El monto estimado tiene que ser mayor a cero"),
		errores.Si(d.DiaVencimiento < 1 || d.DiaVencimiento > 31, "El día de vencimiento va de 1 a 31"),
	); err != nil {
		return err
	}
	if err := categoriaValida(ctx, d.MotivoGastoID, OperativoEgreso, false); err != nil {
		return err
	}
	if d.CuentaFinancieraSugeridaID != nil {
		if _, err := CuentaObtener(ctx, *d.CuentaFinancieraSugeridaID); err != nil {
			return err
		}
	}
	return nil
}

func (d GastoRecurrenteDatos) aplicar(g *models.GastoRecurrente) {
	g.Nombre = strings.TrimSpace(d.Nombre)
	g.MotivoGastoId = d.MotivoGastoID
	g.MontoEstimado = d.MontoEstimado
	g.DiaVencimiento = d.DiaVencimiento
	g.CuentaFinancieraSugeridaId = d.CuentaFinancieraSugeridaID
	g.Activo = d.Activo == nil || *d.Activo
}

func gastoRecurrenteOError(ctx context.Context, id int64) (models.GastoRecurrente, error) {
	lista, err := db.Select[models.GastoRecurrente](ctx, "select * from GastosRecurrentes where Id = ?", id)
	if err != nil {
		return models.GastoRecurrente{}, err
	}
	if len(lista) == 0 {
		return models.GastoRecurrente{}, errores.NoEncontrado("No existe el gasto recurrente %d", id)
	}
	return lista[0], nil
}

func gastoRecurrente(ctx context.Context, id int64) (GastoRecurrenteRespuesta, error) {
	lista, err := db.Select[GastoRecurrenteRespuesta](ctx, gastoRecurrenteSelect+" where g.Id = ?", id)
	if err != nil {
		return GastoRecurrenteRespuesta{}, err
	}
	if len(lista) == 0 {
		return GastoRecurrenteRespuesta{}, errores.NoEncontrado("No existe el gasto recurrente %d", id)
	}
	return lista[0], nil
}

// ------------------------------------------------------------------ Movimientos

const movimientoOperativoSelect = `select o.Id, o.CuentaFinancieraId, coalesce(c.Nombre, '') as CuentaFinanciera, o.Tipo,
	o.MotivoGastoId, coalesce(m.Nombre, '') as MotivoGasto, coalesce(m.Origen, '') as Origen,
	coalesce(m.EsSistema, 0) as EsSistema, o.Monto, o.Fecha, o.Descripcion, o.GastoRecurrenteId,
	u.Nombre as Usuario, o.Anulado
	from MovimientosOperativos o
	left join CuentasFinancieras c on c.Id = o.CuentaFinancieraId
	left join MotivosGasto m on m.Id = o.MotivoGastoId
	left join Usuarios u on u.Id = o.UsuarioId`

// MovimientosOperativos son los del rango de días (en UTC, como los compara .NET), del más nuevo al más viejo.
func MovimientosOperativos(ctx context.Context, desde, hasta time.Time) ([]MovimientoOperativoRespuesta, error) {
	inicio := time.Date(desde.Year(), desde.Month(), desde.Day(), 0, 0, 0, 0, time.UTC)
	fin := time.Date(hasta.Year(), hasta.Month(), hasta.Day(), 0, 0, 0, 0, time.UTC).AddDate(0, 0, 1)
	lista, err := db.Select[MovimientoOperativoRespuesta](ctx,
		movimientoOperativoSelect+" where o.Fecha >= ? and o.Fecha < ? order by o.Fecha desc, o.Id desc", inicio, fin)
	if lista == nil {
		lista = []MovimientoOperativoRespuesta{}
	}
	return lista, err
}

// CrearMovimientoOperativo registra el ingreso o egreso y lo postea en el libro de su cuenta. Los del sistema
// (la planilla, que ya revisó el saldo de su neto) usan categorías del sistema y no se frenan por saldo.
func CrearMovimientoOperativo(ctx context.Context, d MovimientoOperativoDatos, usuarioID *int64, delSistema bool) (MovimientoOperativoRespuesta, error) {
	if err := errores.Validar(
		errores.Si(d.CuentaFinancieraID <= 0, "Elige la cuenta"),
		errores.Si(d.Tipo != OperativoIngreso && d.Tipo != OperativoEgreso, "El tipo debe ser INGRESO o EGRESO"),
		errores.Si(d.MotivoGastoID <= 0, "Elige la categoría"),
		errores.Si(d.Monto.Signo() <= 0, "El monto tiene que ser mayor a cero"),
		catalogoMaximoNulo("Descripcion", d.Descripcion, 250),
	); err != nil {
		return MovimientoOperativoRespuesta{}, err
	}
	if err := categoriaValida(ctx, d.MotivoGastoID, d.Tipo, delSistema); err != nil {
		return MovimientoOperativoRespuesta{}, err
	}
	cuenta, err := CuentaObtener(ctx, d.CuentaFinancieraID)
	if err != nil {
		return MovimientoOperativoRespuesta{}, err
	}
	if !cuenta.Activo {
		return MovimientoOperativoRespuesta{}, errores.Invalido("Esa cuenta está desactivada")
	}
	// Un gasto que registra una persona sale de plata que hay.
	if d.Tipo == OperativoEgreso && !delSistema {
		if err := CuentaExigirSaldo(ctx, cuenta.ID, d.Monto); err != nil {
			return MovimientoOperativoRespuesta{}, err
		}
	}
	if d.GastoRecurrenteID != nil {
		n, err := db.SelectOne[int](ctx, "select count(*) from GastosRecurrentes where Id = ?", *d.GastoRecurrenteID)
		if err != nil {
			return MovimientoOperativoRespuesta{}, err
		}
		if n == 0 {
			return MovimientoOperativoRespuesta{}, errores.Invalido("Ese gasto recurrente no existe")
		}
	}

	fecha := net.Ahora()
	if d.Fecha != nil {
		fecha = *d.Fecha
	}
	var descripcion *string
	if d.Descripcion != nil {
		texto := strings.TrimSpace(*d.Descripcion)
		descripcion = &texto
	}
	movimiento := models.MovimientoOperativo{CuentaFinancieraId: cuenta.ID, Tipo: d.Tipo, MotivoGastoId: d.MotivoGastoID,
		Monto: d.Monto, Fecha: fecha, Descripcion: descripcion, GastoRecurrenteId: d.GastoRecurrenteID, UsuarioId: usuarioID}

	var r MovimientoOperativoRespuesta
	err = db.Transaction(ctx, func(ctx context.Context) error {
		if err := model.Create(ctx, &movimiento); err != nil {
			return err
		}
		tipoLibro := CuentaEgreso
		if d.Tipo == OperativoIngreso {
			tipoLibro = CuentaIngreso
		}
		origen := movimiento.ID
		posteo, err := CuentaPostear(ctx, CuentaAsiento{CuentaID: cuenta.ID, Tipo: tipoLibro, Monto: d.Monto,
			DocumentoOrigen: CuentaOrigenMovimientoOperativo, OrigenID: &origen, UsuarioID: usuarioID, Fecha: &fecha,
			Observacion: movimiento.Descripcion})
		if err != nil {
			return err
		}
		movimiento.MovimientoCuentaId = &posteo.ID
		if err := model.Save(ctx, &movimiento); err != nil {
			return err
		}
		if r, err = movimientoOperativo(ctx, movimiento.ID); err != nil {
			return err
		}
		return db.AfterCommit(ctx, func(context.Context) error {
			tiemporeal.Avisar("gastosoperativos", "creado", r)
			tiemporeal.Avisar("cuentasfinancieras", "movimiento", struct {
				ID int64 `json:"id"`
			}{cuenta.ID})
			return nil
		})
	})
	return r, err
}

// AnularMovimientoOperativo lo marca anulado y reversa su asiento. Uno de una categoría del sistema solo se
// anula desde su módulo (anularlo aquí dejaría la planilla como pagada sin su egreso).
func AnularMovimientoOperativo(ctx context.Context, id int64, usuarioID *int64, delSistema bool) (MovimientoOperativoRespuesta, error) {
	var r MovimientoOperativoRespuesta
	err := db.Transaction(ctx, func(ctx context.Context) error {
		lista, err := db.Select[models.MovimientoOperativo](ctx, "select * from MovimientosOperativos where Id = ? for update", id)
		if err != nil {
			return err
		}
		if len(lista) == 0 {
			return errores.NoEncontrado("No existe el movimiento %d", id)
		}
		movimiento := lista[0]
		if movimiento.Anulado {
			return errores.Invalido("Ese movimiento ya está anulado")
		}
		categoria, err := db.Select[models.MotivoGasto](ctx, "select * from MotivosGasto where Id = ?", movimiento.MotivoGastoId)
		if err != nil {
			return err
		}
		if len(categoria) > 0 && categoria[0].EsSistema && !delSistema {
			return errores.Invalido("Este movimiento lo registró el sistema (%s): se anula desde su módulo.", categoria[0].Nombre)
		}
		if movimiento.MovimientoCuentaId != nil {
			if _, err := CuentaReversar(ctx, *movimiento.MovimientoCuentaId, usuarioID); err != nil {
				return err
			}
		}
		movimiento.Anulado = true
		if err := model.Save(ctx, &movimiento); err != nil {
			return err
		}
		if r, err = movimientoOperativo(ctx, id); err != nil {
			return err
		}
		return db.AfterCommit(ctx, func(context.Context) error {
			tiemporeal.Avisar("gastosoperativos", "anulado", r)
			return nil
		})
	})
	return r, err
}

func movimientoOperativo(ctx context.Context, id int64) (MovimientoOperativoRespuesta, error) {
	lista, err := db.Select[MovimientoOperativoRespuesta](ctx, movimientoOperativoSelect+" where o.Id = ?", id)
	if err != nil {
		return MovimientoOperativoRespuesta{}, err
	}
	if len(lista) == 0 {
		return MovimientoOperativoRespuesta{}, errores.NoEncontrado("No existe el movimiento %d", id)
	}
	return lista[0], nil
}
