package servicios

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/permisos"
	"app/support/errores"
	"app/support/net"
	"app/support/zona"
	"app/tiemporeal"
)

// Categoría de los clientes según lo que compraron en el ciclo anterior (CategorizacionService en .NET).
//
// La categoría se calcula una vez por ciclo y queda fija hasta el siguiente: no se mueve con cada venta. Un
// cliente es de la categoría más alta cuyo "desde" no pasa de lo que compró; los activos sin compras en el
// ciclo quedan en la última (F), que arranca en cero.

var (
	categorizacionCodigos = []string{"A", "B", "C", "D", "E", "F"}
	categorizacionCiclos  = []string{"MENSUAL", "TRIMESTRAL", "CUATRIMESTRAL", "ANUAL"}
	categorizacionColores = []string{"sky", "emerald", "amber", "orange", "violet", "slate", "rose"}
)

type CategoriaClienteDatos struct {
	Codigo *string     `json:"codigo"`
	Nombre *string     `json:"nombre"`
	Color  *string     `json:"color"`
	Desde  net.Decimal `json:"desde"`
}

type CategorizacionDatos struct {
	Ciclo      *string                 `json:"ciclo"`
	Categorias []CategoriaClienteDatos `json:"categorias"`
}

type CategoriaClienteRespuesta struct {
	Codigo   string       `json:"codigo"`
	Nombre   string       `json:"nombre"`
	Color    string       `json:"color"`
	Desde    net.Decimal  `json:"desde"`
	Hasta    *net.Decimal `json:"hasta"`
	Clientes int64        `json:"clientes"`
}

type CategorizacionVentana struct {
	EvaluadoDesde net.Fecha `json:"evaluadoDesde"`
	EvaluadoHasta net.Fecha `json:"evaluadoHasta"`
	VigenteDesde  net.Fecha `json:"vigenteDesde"`
	VigenteHasta  net.Fecha `json:"vigenteHasta"`
}

// CategorizacionPeriodos va en el orden de los ciclos, como el diccionario de .NET.
type CategorizacionPeriodos struct {
	Mensual       CategorizacionVentana `json:"MENSUAL"`
	Trimestral    CategorizacionVentana `json:"TRIMESTRAL"`
	Cuatrimestral CategorizacionVentana `json:"CUATRIMESTRAL"`
	Anual         CategorizacionVentana `json:"ANUAL"`
}

type CalculoVigenteRespuesta struct {
	ID          int64                 `json:"id"`
	Ciclo       string                `json:"ciclo"`
	Ventana     CategorizacionVentana `json:"ventana"`
	CalculadoEn net.Fecha             `json:"calculadoEn"`
	Automatico  bool                  `json:"automatico"`
	Usuario     *string               `json:"usuario"`
	Clientes    int64                 `json:"clientes"`
	Vencido     bool                  `json:"vencido"`
}

type CategorizacionRespuesta struct {
	Ciclo         string                      `json:"ciclo"`
	Categorias    []CategoriaClienteRespuesta `json:"categorias"`
	Ventana       CategorizacionVentana       `json:"ventana"`
	Periodos      CategorizacionPeriodos      `json:"periodos"`
	Recalculado   bool                        `json:"recalculado"`
	Vigente       *CalculoVigenteRespuesta    `json:"vigente"`
	CicloDistinto bool                        `json:"cicloDistinto"`
}

type ClienteCategoriaRespuesta struct {
	ClienteID         int64       `json:"clienteId"`
	Codigo            string      `json:"codigo"`
	Documento         string      `json:"documento"`
	Nombre            string      `json:"nombre"`
	Ruta              *string     `json:"ruta"`
	Mercado           *string     `json:"mercado"`
	Categoria         string      `json:"categoria"`
	Monto             net.Decimal `json:"monto"`
	CategoriaAnterior *string     `json:"categoriaAnterior"`
	Movimiento        string      `json:"movimiento"`
}

// ------------------------------------------------------------- Configuración

func Categorizacion(ctx context.Context) (CategorizacionRespuesta, error) {
	config, err := categorizacionConfiguracion(ctx)
	if err != nil {
		return CategorizacionRespuesta{}, err
	}
	categorias, err := db.Select[models.CategoriaCliente](ctx, "select * from CategoriasCliente order by Codigo")
	if err != nil {
		return CategorizacionRespuesta{}, err
	}

	hoy := zona.Hoy()
	vigente, err := clienteCalculoVigente(ctx)
	if err != nil {
		return CategorizacionRespuesta{}, err
	}
	conteo := map[string]int64{}
	if vigente != nil {
		type fila struct {
			Codigo   string `db:"Codigo"`
			Clientes int64  `db:"Clientes"`
		}
		filas, err := db.Select[fila](ctx,
			"select Codigo, count(*) as Clientes from ClientesCategoria where CalculoId = ? group by Codigo", vigente.ID)
		if err != nil {
			return CategorizacionRespuesta{}, err
		}
		for _, f := range filas {
			conteo[f.Codigo] = f.Clientes
		}
	}

	r := CategorizacionRespuesta{
		Ciclo:   config.Ciclo,
		Ventana: categorizacionVentana(config.Ciclo, hoy),
		Periodos: CategorizacionPeriodos{
			Mensual:       categorizacionVentana("MENSUAL", hoy),
			Trimestral:    categorizacionVentana("TRIMESTRAL", hoy),
			Cuatrimestral: categorizacionVentana("CUATRIMESTRAL", hoy),
			Anual:         categorizacionVentana("ANUAL", hoy),
		},
		Categorias: make([]CategoriaClienteRespuesta, len(categorias)),
	}
	// "Hasta" es el "desde" de la categoría de arriba, menos un sol.
	for i, c := range categorias {
		r.Categorias[i] = CategoriaClienteRespuesta{Codigo: c.Codigo, Nombre: c.Nombre, Color: c.Color, Desde: c.Desde,
			Clientes: conteo[c.Codigo]}
		if i > 0 {
			hasta := categorias[i-1].Desde.Menos(net.DeEntero(1))
			r.Categorias[i].Hasta = &hasta
		}
	}

	if vigente != nil {
		var usuario *string
		if vigente.UsuarioId != nil {
			nombres, err := db.Select[string](ctx, "select Nombre from Usuarios where Id = ?", *vigente.UsuarioId)
			if err != nil {
				return CategorizacionRespuesta{}, err
			}
			if len(nombres) > 0 {
				usuario = &nombres[0]
			}
		}
		r.Vigente = &CalculoVigenteRespuesta{
			ID: vigente.ID, Ciclo: vigente.Ciclo,
			Ventana:     CategorizacionVentana{vigente.EvaluadoDesde, vigente.EvaluadoHasta, vigente.VigenteDesde, vigente.VigenteHasta},
			CalculadoEn: vigente.CalculadoEn, Automatico: vigente.Automatico, Usuario: usuario, Clientes: vigente.Clientes,
			Vencido: vigente.VigenteHasta.Before(hoy),
		}
		r.CicloDistinto = vigente.Ciclo != config.Ciclo
	}
	return r, nil
}

func GuardarCategorizacion(ctx context.Context, d CategorizacionDatos) (CategorizacionRespuesta, error) {
	if err := d.validar(); err != nil {
		return CategorizacionRespuesta{}, err
	}

	enviadas := map[string]CategoriaClienteDatos{}
	for _, c := range d.Categorias {
		enviadas[strings.ToUpper(strings.TrimSpace(*c.Codigo))] = c
	}
	completas := len(enviadas) == len(categorizacionCodigos) && len(d.Categorias) == len(categorizacionCodigos)
	for _, codigo := range categorizacionCodigos {
		if _, ok := enviadas[codigo]; !ok {
			completas = false
		}
	}
	if !completas {
		return CategorizacionRespuesta{}, errores.Invalido("Tienen que ser las seis categorías, de la A a la F")
	}

	// De la A a la F el monto baja: si no, un cliente podría caer en una categoría "más alta" con menos compras. La
	// última arranca en cero para que nadie se quede sin categoría.
	for i := 1; i < len(categorizacionCodigos); i++ {
		actual, anterior := categorizacionCodigos[i], categorizacionCodigos[i-1]
		if enviadas[actual].Desde.Cmp(enviadas[anterior].Desde.Decimal) >= 0 {
			return CategorizacionRespuesta{}, errores.Invalido("El monto de la %s tiene que ser menor que el de la %s", actual, anterior)
		}
	}
	if !enviadas["F"].Desde.IsZero() {
		return CategorizacionRespuesta{}, errores.Invalido("La última categoría tiene que empezar en cero")
	}

	config, err := categorizacionConfiguracion(ctx)
	if err != nil {
		return CategorizacionRespuesta{}, err
	}
	cambioCiclo := config.Ciclo != *d.Ciclo

	err = db.Transaction(ctx, func(ctx context.Context) error {
		categorias, err := db.Select[models.CategoriaCliente](ctx, "select * from CategoriasCliente order by Id")
		if err != nil {
			return err
		}
		for _, c := range categorias {
			nueva, ok := enviadas[c.Codigo]
			if !ok {
				return fmt.Errorf("categoría %s sin datos", c.Codigo)
			}
			nombre := strings.TrimSpace(*nueva.Nombre)
			cambio := c.Nombre != nombre || c.Color != *nueva.Color || c.Desde.Cmp(nueva.Desde.Decimal) != 0
			c.Nombre, c.Color = nombre, *nueva.Color
			// El monto se cambia solo si es otro: 35000 y 35000.00 son lo mismo y no son un cambio que auditar.
			if c.Desde.Cmp(nueva.Desde.Decimal) != 0 {
				c.Desde = nueva.Desde
			}
			if cambio {
				if err := model.Save(ctx, &c); err != nil {
					return err
				}
			}
		}

		config.Ciclo = *d.Ciclo
		config.ActualizadoEn = net.Ahora()
		if u := models.UsuarioActual(ctx); u != nil {
			config.UsuarioId = &u.ID
		} else {
			config.UsuarioId = nil
		}
		return model.Save(ctx, &config)
	})
	if err != nil {
		return CategorizacionRespuesta{}, err
	}

	// Cambiar el ciclo cambia qué compras se miran y cuándo cambia el resultado: se recalcula en el acto con los
	// tramos ya guardados. Cambiar solo montos o nombres no recalcula: eso lo decide quien pulsa "Calcular ahora".
	if cambioCiclo {
		if err := categorizacionCalcularCiclo(ctx, false); err != nil {
			return CategorizacionRespuesta{}, err
		}
	}
	tiemporeal.Avisar("categorizacion", "configurada", nil)

	r, err := Categorizacion(ctx)
	r.Recalculado = cambioCiclo
	return r, err
}

func (d CategorizacionDatos) validar() error {
	problemas := []string{
		errores.Si(d.Ciclo == nil || !slices.Contains(categorizacionCiclos, *d.Ciclo),
			"El ciclo tiene que ser mensual, trimestral, cuatrimestral o anual"),
		errores.Si(len(d.Categorias) == 0, "Faltan las categorías"),
	}
	for _, c := range d.Categorias {
		problemas = append(problemas,
			errores.Si(c.Codigo == nil || strings.TrimSpace(*c.Codigo) == "", "Falta el código de la categoría"),
			errores.Si(c.Nombre == nil || strings.TrimSpace(*c.Nombre) == "", "Toda categoría necesita un nombre"),
			catalogoMaximoNulo("Nombre", c.Nombre, 30),
			errores.Si(c.Color == nil || !slices.Contains(categorizacionColores, *c.Color), "Ese color no existe"),
			errores.Si(c.Desde.Sign() < 0, "Los montos tienen que ser desde 0"),
		)
	}
	return errores.Validar(problemas...)
}

// ------------------------------------------------------------- Cálculo

func CalcularCategorizacion(ctx context.Context) (CategorizacionRespuesta, error) {
	if err := categorizacionCalcularCiclo(ctx, false); err != nil {
		return CategorizacionRespuesta{}, err
	}
	return Categorizacion(ctx)
}

// CalcularCategorizacionSiCorresponde es la revisión periódica: recalcula cuando empezó un ciclo nuevo y, si el
// ciclo ya está calculado, les da categoría a los clientes que llegaron después. Antes del primer cálculo no hace
// nada: ponerlo en marcha lo decide una persona.
func CalcularCategorizacionSiCorresponde(ctx context.Context) (bool, error) {
	hay, err := db.SelectOne[int](ctx, "select count(*) from CalculosCategorizacion")
	if err != nil || hay == 0 {
		return false, err
	}
	config, err := categorizacionConfiguracion(ctx)
	if err != nil {
		return false, err
	}
	ventana := categorizacionVentana(config.Ciclo, zona.Hoy())
	ya, err := db.SelectOne[int](ctx, "select count(*) from CalculosCategorizacion where Ciclo = ? and VigenteDesde = ?",
		config.Ciclo, ventana.VigenteDesde.Time)
	if err != nil {
		return false, err
	}
	if ya > 0 {
		_, err := CompletarSinCategoria(ctx, nil)
		return false, err
	}
	return true, categorizacionCalcularCiclo(ctx, true)
}

func categorizacionCalcularCiclo(ctx context.Context, automatico bool) error {
	config, err := categorizacionConfiguracion(ctx)
	if err != nil {
		return err
	}
	ventana := categorizacionVentana(config.Ciclo, zona.Hoy())

	categorias, err := db.Select[models.CategoriaCliente](ctx, "select * from CategoriasCliente order by Desde desc")
	if err != nil {
		return err
	}
	ventas, err := categorizacionVentasNetas(ctx, zona.AUtc(ventana.EvaluadoDesde.Time),
		zona.AUtc(ventana.EvaluadoHasta.AddDate(0, 0, 1)), nil)
	if err != nil {
		return err
	}
	clientes, err := db.Select[int64](ctx, "select Id from Clientes where Activo = 1 order by Id")
	if err != nil {
		return err
	}

	calculo := models.CalculoCategorizacion{
		Ciclo: config.Ciclo, EvaluadoDesde: ventana.EvaluadoDesde, EvaluadoHasta: ventana.EvaluadoHasta,
		VigenteDesde: ventana.VigenteDesde, VigenteHasta: ventana.VigenteHasta,
		CalculadoEn: net.Ahora(), Automatico: automatico, Clientes: int64(len(clientes)),
	}
	if u := models.UsuarioActual(ctx); u != nil && !automatico {
		calculo.UsuarioId = &u.ID
	}

	err = db.Transaction(ctx, func(ctx context.Context) error {
		// Calcular de nuevo en el mismo ciclo reemplaza al anterior en vez de dejar dos.
		previos, err := db.Select[models.CalculoCategorizacion](ctx,
			"select * from CalculosCategorizacion where Ciclo = ? and VigenteDesde = ?", config.Ciclo, ventana.VigenteDesde.Time)
		if err != nil {
			return err
		}
		for _, p := range previos {
			if err := model.Delete(ctx, &p); err != nil {
				return err
			}
		}
		if err := model.Create(ctx, &calculo); err != nil {
			return err
		}
		filas := make([]categorizacionFila, len(clientes))
		for i, id := range clientes {
			codigo, monto, err := categorizacionDe(categorias, ventas[id])
			if err != nil {
				return err
			}
			filas[i] = categorizacionFila{id, codigo, monto}
		}
		return categorizacionInsertar(ctx, calculo.ID, filas)
	})
	if err != nil {
		return err
	}
	tiemporeal.Avisar("categorizacion", "calculada", map[string]int64{"calculoId": calculo.ID})
	return nil
}

// CompletarSinCategoria le da categoría, con lo comprado en el ciclo que se evaluó, a los clientes activos que
// no entraron en el cálculo vigente (todos si ids es nil). Así quedan donde les habría tocado.
func CompletarSinCategoria(ctx context.Context, ids []int64) (int, error) {
	vigente, err := clienteCalculoVigente(ctx)
	if err != nil || vigente == nil {
		return 0, err
	}
	filtro, args := "1 = 1", []any{}
	if ids != nil {
		if len(ids) == 0 {
			return 0, nil
		}
		filtro, args = "c.Id in (?)", []any{db.In(ids)}
	}
	pendientes, err := db.Select[int64](ctx, `select c.Id from Clientes c where c.Activo = 1 and `+filtro+`
		and not exists (select 1 from ClientesCategoria x where x.CalculoId = ? and x.ClienteId = c.Id) order by c.Id`,
		append(args, vigente.ID)...)
	if err != nil || len(pendientes) == 0 {
		return 0, err
	}
	categorias, err := db.Select[models.CategoriaCliente](ctx, "select * from CategoriasCliente order by Desde desc")
	if err != nil {
		return 0, err
	}
	ventas, err := categorizacionVentasNetas(ctx, zona.AUtc(vigente.EvaluadoDesde.Time),
		zona.AUtc(vigente.EvaluadoHasta.AddDate(0, 0, 1)), pendientes)
	if err != nil {
		return 0, err
	}

	err = db.Transaction(ctx, func(ctx context.Context) error {
		filas := make([]categorizacionFila, len(pendientes))
		for i, id := range pendientes {
			codigo, monto, err := categorizacionDe(categorias, ventas[id])
			if err != nil {
				return err
			}
			filas[i] = categorizacionFila{id, codigo, monto}
		}
		if err := categorizacionInsertar(ctx, vigente.ID, filas); err != nil {
			return err
		}
		vigente.Clientes += int64(len(pendientes))
		return model.Save(ctx, vigente)
	})
	if err != nil {
		return 0, err
	}
	tiemporeal.Avisar("categorizacion", "completada", map[string]int{"clientes": len(pendientes)})
	return len(pendientes), nil
}

type categorizacionFila struct {
	clienteID int64
	codigo    string
	monto     net.Decimal
}

// categorizacionDe es la categoría más alta cuyo "desde" no pasa de lo comprado. Una devolución grande puede
// dejar el neto en negativo: cuenta como cero.
func categorizacionDe(categorias []models.CategoriaCliente, venta *net.Decimal) (string, net.Decimal, error) {
	monto := net.DeEntero(0)
	if venta != nil && venta.Signo() > 0 {
		monto = *venta
	}
	monto = monto.Redondear(2)
	for _, c := range categorias {
		if c.Desde.Cmp(monto.Decimal) <= 0 {
			return c.Codigo, monto, nil
		}
	}
	return "", monto, errSinCategoria
}

// categorizacionInsertar guarda las filas por tandas: son una por cliente activo. No se auditan, como en .NET.
func categorizacionInsertar(ctx context.Context, calculoID int64, filas []categorizacionFila) error {
	const tanda = 500
	for inicio := 0; inicio < len(filas); inicio += tanda {
		parte := filas[inicio:min(inicio+tanda, len(filas))]
		valores := make([]string, len(parte))
		args := make([]any, 0, len(parte)*4)
		for i, f := range parte {
			valores[i] = "(?, ?, ?, ?)"
			args = append(args, calculoID, f.clienteID, f.codigo, f.monto)
		}
		if _, err := db.Exec(ctx, "insert into ClientesCategoria (CalculoId, ClienteId, Codigo, Monto) values "+
			strings.Join(valores, ", "), args...); err != nil {
			return err
		}
	}
	return nil
}

// categorizacionVentasNetas es lo comprado por cada cliente en [ini, fin) (UTC): las líneas vigentes menos lo
// recogido, con IGV. Es la misma "venta" de la Cartera en riesgo.
func categorizacionVentasNetas(ctx context.Context, ini, fin time.Time, ids []int64) (map[int64]*net.Decimal, error) {
	filtro, extra := "", []any{}
	if ids != nil {
		filtro, extra = " and n.ClienteId in (?)", []any{db.In(ids)}
	}
	type venta struct {
		ClienteID int64       `db:"ClienteId"`
		Importe   net.Decimal `db:"Importe"`
	}
	vendido, err := db.Select[venta](ctx, `select n.ClienteId, sum(d.CantidadPresentacion * d.PrecioPresentacion) as Importe
		from NotaVentaDetalle d join NotasVenta n on n.Id = d.NotaVentaId
		where d.Anulado = 0 and n.Estado <> ? and n.Fecha >= ? and n.Fecha < ?`+filtro+` group by n.ClienteId`,
		append([]any{models.NotaVentaAnulada, ini, fin}, extra...)...)
	if err != nil {
		return nil, err
	}
	recogido, err := db.Select[venta](ctx, `select n.ClienteId, sum(r.Importe) as Importe
		from RecojosVenta r join NotasVenta n on n.Id = r.NotaVentaId
		where r.Estado <> ? and n.Estado <> ? and n.Fecha >= ? and n.Fecha < ?`+filtro+` group by n.ClienteId`,
		append([]any{models.RecojoAnulado, models.NotaVentaAnulada, ini, fin}, extra...)...)
	if err != nil {
		return nil, err
	}
	netas := map[int64]*net.Decimal{}
	for _, v := range vendido {
		netas[v.ClienteID] = &v.Importe
	}
	for _, r := range recogido {
		actual := net.DeEntero(0)
		if v, ok := netas[r.ClienteID]; ok {
			actual = *v
		}
		resto := actual.Menos(r.Importe)
		netas[r.ClienteID] = &resto
	}
	return netas, nil
}

// ------------------------------------------------------------- Clientes

func ClientesCategorizados(ctx context.Context) ([]ClienteCategoriaRespuesta, error) {
	vigente, err := clienteCalculoVigente(ctx)
	if err != nil || vigente == nil {
		return []ClienteCategoriaRespuesta{}, err
	}

	// El cálculo anterior: el que regía antes que el vigente. Puede tener la misma fecha de inicio si se cambió
	// el ciclo a mitad de camino y se calculó de nuevo.
	anteriores, err := db.Select[int64](ctx, `select Id from CalculosCategorizacion where Id <> ? and VigenteDesde <= ?
		order by VigenteDesde desc, CalculadoEn desc limit 1`, vigente.ID, vigente.VigenteDesde.Time)
	if err != nil {
		return nil, err
	}
	previas := map[int64]string{}
	if len(anteriores) > 0 {
		filas, err := db.Select[models.ClienteCategoria](ctx, "select * from ClientesCategoria where CalculoId = ?", anteriores[0])
		if err != nil {
			return nil, err
		}
		for _, f := range filas {
			previas[f.ClienteId] = f.Codigo
		}
	}

	visibles, args, err := categorizacionVisibles(ctx, "c", "crm.cartera")
	if err != nil {
		return nil, err
	}
	type fila struct {
		ID        int64       `db:"Id"`
		Documento string      `db:"Documento"`
		Nombre    string      `db:"Nombre"`
		Ruta      *string     `db:"Ruta"`
		Mercado   *string     `db:"Mercado"`
		Codigo    string      `db:"Codigo"`
		Monto     net.Decimal `db:"Monto"`
	}
	filas, err := db.Select[fila](ctx, `select c.Id, c.Documento, c.Nombre, r.Nombre as Ruta, m.Nombre as Mercado, cc.Codigo, cc.Monto
		from ClientesCategoria cc join Clientes c on c.Id = cc.ClienteId
		left join Rutas r on r.Id = c.RutaId left join Mercados m on m.Id = c.MercadoId
		where cc.CalculoId = ? and `+visibles+` order by cc.Monto desc, c.Nombre`, append([]any{vigente.ID}, args...)...)
	if err != nil {
		return nil, err
	}

	lista := make([]ClienteCategoriaRespuesta, len(filas))
	for i, f := range filas {
		r := ClienteCategoriaRespuesta{ClienteID: f.ID, Codigo: clienteCodigoDe(f.ID), Documento: f.Documento,
			Nombre: f.Nombre, Ruta: f.Ruta, Mercado: f.Mercado, Categoria: f.Codigo, Monto: f.Monto}
		if antes, ok := previas[f.ID]; ok {
			r.CategoriaAnterior = &antes
		}
		r.Movimiento = categorizacionMovimiento(len(anteriores) > 0, r.CategoriaAnterior, f.Codigo)
		lista[i] = r
	}
	return lista, nil
}

// categorizacionMovimiento: A es la más alta, así que una letra "menor" es una categoría mejor.
func categorizacionMovimiento(hayAnterior bool, antes *string, ahora string) string {
	switch {
	case !hayAnterior:
		return ""
	case antes == nil:
		return "NUEVO"
	case ahora == *antes:
		return "IGUAL"
	case ahora < *antes:
		return "SUBE"
	default:
		return "BAJA"
	}
}

// categorizacionVisibles son los clientes que quien pregunta puede ver con su alcance en ese submódulo: los que
// tiene asignados o los de sus rutas. Sin usuario (procesos internos) no se restringe.
func categorizacionVisibles(ctx context.Context, alias, submodulo string) (string, []any, error) {
	u := models.UsuarioActual(ctx)
	if u == nil {
		return "1 = 1", nil, nil
	}
	alcance, err := permisos.Alcance(ctx, u.ID, submodulo)
	if err != nil || alcance == permisos.AlcanceTodos {
		return "1 = 1", nil, err
	}
	rutas, err := clienteRutasDe(ctx, u.ID)
	if err != nil {
		return "", nil, err
	}
	if len(rutas) == 0 {
		return alias + ".VendedorId = ?", []any{u.ID}, nil
	}
	return "(" + alias + ".VendedorId = ? or " + alias + ".RutaId in (?))", []any{u.ID, db.In(rutas)}, nil
}

// ------------------------------------------------------------- Ayudas

func categorizacionConfiguracion(ctx context.Context) (models.ConfiguracionCategorizacion, error) {
	lista, err := db.Select[models.ConfiguracionCategorizacion](ctx, "select * from ConfiguracionCategorizacion order by Id limit 1")
	if err != nil {
		return models.ConfiguracionCategorizacion{}, err
	}
	if len(lista) == 0 {
		return models.ConfiguracionCategorizacion{}, errores.NoEncontrado("Falta la configuración de categorización: aplica las migraciones.")
	}
	return lista[0], nil
}

// categorizacionVentana son las fechas de un ciclo respecto de un día: el ciclo en el que cae y el anterior, que
// es el que se evalúa. Los ciclos son de calendario (trimestre ene-mar, cuatrimestre ene-abr...), salvo el anual,
// que es una ventana móvil de los doce meses anteriores al mes en curso y se renueva cada 1.º de mes.
func categorizacionVentana(ciclo string, dia time.Time) CategorizacionVentana {
	fecha := func(t time.Time) net.Fecha { return net.Fecha{Time: t} }
	if ciclo == "ANUAL" {
		desdeMes := time.Date(dia.Year(), dia.Month(), 1, 0, 0, 0, 0, time.UTC)
		return CategorizacionVentana{fecha(desdeMes.AddDate(-1, 0, 0)), fecha(desdeMes.AddDate(0, 0, -1)),
			fecha(desdeMes), fecha(desdeMes.AddDate(0, 1, -1))}
	}
	meses := map[string]int{"MENSUAL": 1, "TRIMESTRAL": 3, "CUATRIMESTRAL": 4}[ciclo]
	if meses == 0 {
		meses = 12
	}
	primerMes := (int(dia.Month())-1)/meses*meses + 1
	vigenteDesde := time.Date(dia.Year(), time.Month(primerMes), 1, 0, 0, 0, 0, time.UTC)
	cambiaEl := vigenteDesde.AddDate(0, meses, 0)
	return CategorizacionVentana{fecha(vigenteDesde.AddDate(0, -meses, 0)), fecha(vigenteDesde.AddDate(0, 0, -1)),
		fecha(vigenteDesde), fecha(cambiaEl.AddDate(0, 0, -1))}
}
