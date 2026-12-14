package servicios

// Los tableros de CRM, RR. HH. y Configuración (la segunda mitad de DashboardModulosService en .NET).

import (
	"context"
	"slices"
	"strings"
	"time"

	"go.laravel.com/db"

	"app/permisos"
	"app/support/net"
	"app/support/zona"
)

// ------------------------------------------------------------------ CRM

type TableroDiaGestiones struct {
	Fecha         net.Fecha `json:"fecha"`
	Gestiones     int       `json:"gestiones"`
	Oportunidades int       `json:"oportunidades"`
}

type TableroCrm struct {
	Desde                net.Fecha              `json:"desde"`
	Hasta                net.Fecha              `json:"hasta"`
	SoloPropio           bool                   `json:"soloPropio"`
	Gestiones            int                    `json:"gestiones"`
	ClientesGestionados  int                    `json:"clientesGestionados"`
	Serie                []TableroDiaGestiones  `json:"serie"`
	PorResultado         []TableroModItem       `json:"porResultado"`
	PorTipo              []TableroModItem       `json:"porTipo"`
	SeguimientosVencidos int                    `json:"seguimientosVencidos"`
	SeguimientosHoy      int                    `json:"seguimientosHoy"`
	EstadosCaida         *[]TableroModItem      `json:"estadosCaida"`
	ClientesEnCaida      *int                   `json:"clientesEnCaida"`
	MontoEnRiesgo        *net.Decimal           `json:"montoEnRiesgo"`
	VendedoresCaida      *[]TableroModItem      `json:"vendedoresCaida"`
	PorCategoria         *[]TableroModItemColor `json:"porCategoria"`
	Subieron             *int                   `json:"subieron"`
	Bajaron              *int                   `json:"bajaron"`
}

func TableroDeCrm(ctx context.Context, desde, hasta *time.Time) (TableroCrm, error) {
	primero, ultimo, err := tmRango(desde, hasta)
	if err != nil {
		return TableroCrm{}, err
	}
	uid, err := tmUsuario(ctx)
	if err != nil {
		return TableroCrm{}, err
	}
	// Las gestiones con el alcance del CRM: quien está acotado ve las de sus clientes y sus rutas.
	alcance, err := permisos.Alcance(ctx, uid, CaidaSubmodulo)
	if err != nil {
		return TableroCrm{}, err
	}
	rutas, err := clienteRutasDe(ctx, uid)
	if err != nil {
		return TableroCrm{}, err
	}
	sinRestriccion := alcance == permisos.AlcanceTodos
	acotar := func(alias string) (string, []any) {
		if sinRestriccion {
			return "", nil
		}
		if len(rutas) == 0 {
			return " and (" + alias + ".VendedorId = ?)", []any{uid}
		}
		return " and (" + alias + ".VendedorId = ? or " + alias + ".RutaId in (?))", []any{uid, db.In(rutas)}
	}

	inicioUtc, finUtc := zona.AUtc(primero), zona.AUtc(ultimo.AddDate(0, 0, 1))
	filtro, args := "", []any{inicioUtc, finUtc}
	if !sinRestriccion {
		cond, extra := acotar("c")
		filtro = " and (g.UsuarioId = ? or (1 = 1" + cond + "))"
		args = append(append(args, uid), extra...)
	}
	type gestion struct {
		ClienteID    int64     `db:"ClienteId"`
		Fecha        net.Fecha `db:"Fecha"`
		TipoContacto string    `db:"TipoContacto"`
		Resultado    string    `db:"Resultado"`
	}
	gestiones, err := db.Select[gestion](ctx, `select g.ClienteId, g.Fecha, g.TipoContacto, g.Resultado
		from GestionesCliente g join Clientes c on c.Id = g.ClienteId
		where g.Fecha >= ? and g.Fecha < ?`+filtro+" order by g.Id", args...)
	if err != nil {
		return TableroCrm{}, err
	}
	diaDe := func(g gestion) time.Time { return caidaDiaDe(g.Fecha.Time) }

	clientes := map[int64]bool{}
	for _, g := range gestiones {
		clientes[g.ClienteID] = true
	}
	dias := caidaDiasEntre(primero, ultimo) + 1
	serie := make([]TableroDiaGestiones, dias)
	for i := range dias {
		d := primero.AddDate(0, 0, i)
		del := productosDonde(gestiones, func(g gestion) bool { return diaDe(g).Equal(d) })
		serie[i] = TableroDiaGestiones{Fecha: tmFecha(d), Gestiones: len(del),
			Oportunidades: len(productosDonde(del, func(g gestion) bool { return g.Resultado == "OPORTUNIDAD" }))}
	}
	// En el orden del catálogo (de lo mejor a lo perdido), que es como se leen los colores.
	porResultado := make([]TableroModItem, 0, len(CaidaResultados))
	for _, r := range CaidaResultados {
		porResultado = append(porResultado, tmItem(r.Etiqueta, len(productosDonde(gestiones, func(g gestion) bool { return g.Resultado == r.Clave }))))
	}
	porTipo := []TableroModItem{}
	for _, t := range CaidaTiposContacto {
		if n := len(productosDonde(gestiones, func(g gestion) bool { return g.TipoContacto == t })); n > 0 {
			porTipo = append(porTipo, tmItem(CaidaTipoContactoEtiqueta(t), n))
		}
	}
	slices.SortStableFunc(porTipo, func(a, b TableroModItem) int { return b.Valor.Cmp(a.Valor.Decimal) })

	// La agenda de hoy (AgendaAsync con todos los visibles y 0 días): vencidos y los que tocan hoy.
	ahora := time.Now().UTC()
	limite := zona.AUtc(zona.Hoy().AddDate(0, 0, 1))
	condAgenda, argsAgenda := acotar("c")
	type agenda struct {
		Vencidos int `db:"Vencidos"`
		Hoy      int `db:"Hoy"`
	}
	ag, err := db.SelectOne[agenda](ctx, `select coalesce(sum(g.ProximoSeguimiento < ?), 0) as Vencidos,
		coalesce(sum(g.ProximoSeguimiento >= ?), 0) as Hoy
		from GestionesCliente g join Clientes c on c.Id = g.ClienteId
		where g.SeguimientoEstado = 'PROGRAMADO' and g.ProximoSeguimiento is not null and g.ProximoSeguimiento < ?`+condAgenda,
		append([]any{ahora, ahora, limite}, argsAgenda...)...)
	if err != nil {
		return TableroCrm{}, err
	}

	respuesta := TableroCrm{
		Desde: tmFecha(primero), Hasta: tmFecha(ultimo), SoloPropio: !sinRestriccion,
		Gestiones: len(gestiones), ClientesGestionados: len(clientes), Serie: serie,
		PorResultado: porResultado, PorTipo: porTipo,
		SeguimientosVencidos: ag.Vencidos, SeguimientosHoy: ag.Hoy,
	}

	// La caída se mide en el mismo período del tablero, contra el tramo anterior (como Clientes con caída).
	if ve, err := tmPuedeVer(ctx, "crm.caida"); err != nil {
		return TableroCrm{}, err
	} else if ve {
		caida, err := CaidaDeClientes(ctx, CaidaConsulta{Desde: &primero, Hasta: &ultimo})
		if err != nil {
			return TableroCrm{}, err
		}
		estados := make([]TableroModItem, 0, len(caida.Estados))
		enCaida, monto := 0, caidaCero
		for _, e := range caida.Estados {
			estados = append(estados, tmItem(e.Etiqueta, e.Clientes))
			if e.Estado == CaidaCritico || e.Estado == CaidaRiesgo {
				enCaida += e.Clientes
				monto = monto.Mas(e.Monto)
			}
		}
		monto = tmR2(monto)
		respuesta.EstadosCaida, respuesta.ClientesEnCaida, respuesta.MontoEnRiesgo = tmLista(estados), &enCaida, &monto
	}

	if ve, err := tmPuedeVer(ctx, "crm.vendedores"); err != nil {
		return TableroCrm{}, err
	} else if ve {
		vendedores, err := CaidaDeVendedores(ctx, &primero, &ultimo, "")
		if err != nil {
			return TableroCrm{}, err
		}
		// Todos los que tienen cartera: el tablero muestra qué parte de ella está sana.
		conCartera := productosDonde(vendedores.Items, func(v CaidaVendedorFila) bool { return v.Clientes > 0 })
		slices.SortStableFunc(conCartera, func(a, b CaidaVendedorFila) int {
			pa := InventarioDividir(net.DeEntero(int64(a.ClientesEnCaida)), net.DeEntero(int64(a.Clientes)))
			pb := InventarioDividir(net.DeEntero(int64(b.ClientesEnCaida)), net.DeEntero(int64(b.Clientes)))
			if d := pb.Cmp(pa.Decimal); d != 0 {
				return d
			}
			return b.MontoRiesgo.Cmp(a.MontoRiesgo.Decimal)
		})
		if len(conCartera) > tmTopBarras {
			conCartera = conCartera[:tmTopBarras]
		}
		items := make([]TableroModItem, len(conCartera))
		for i, v := range conCartera {
			items[i] = TableroModItem{Nombre: v.Vendedor, Valor: net.DeEntero(int64(v.ClientesEnCaida)), Cantidad: v.Clientes}
		}
		respuesta.VendedoresCaida = tmLista(items)
	}

	if ve, err := tmPuedeVer(ctx, "crm.categorizacion"); err != nil {
		return TableroCrm{}, err
	} else if ve {
		categorias, err := Categorizacion(ctx)
		if err != nil {
			return TableroCrm{}, err
		}
		porCliente, err := ClientesCategorizados(ctx)
		if err != nil {
			return TableroCrm{}, err
		}
		items := make([]TableroModItemColor, len(categorias.Categorias))
		for i, c := range categorias.Categorias {
			color := c.Color
			items[i] = TableroModItemColor{Nombre: c.Codigo + " · " + c.Nombre, Valor: net.DeEntero(c.Clientes), Color: &color}
		}
		subieron, bajaron := 0, 0
		for _, c := range porCliente {
			switch c.Movimiento {
			case "SUBE":
				subieron++
			case "BAJA":
				bajaron++
			}
		}
		respuesta.PorCategoria, respuesta.Subieron, respuesta.Bajaron = tmLista(items), &subieron, &bajaron
	}
	return respuesta, nil
}

// ------------------------------------------------------------------ RR. HH.

type TableroDiaAsistencia struct {
	Fecha     net.Fecha `json:"fecha"`
	Presentes int       `json:"presentes"`
	Tardanzas int       `json:"tardanzas"`
	Faltas    int       `json:"faltas"`
	Permisos  int       `json:"permisos"`
}

type TableroFilaAsistencia struct {
	Empleado string    `json:"empleado"`
	Marcas   []*string `json:"marcas"`
}

type TableroRrhh struct {
	Desde                net.Fecha                `json:"desde"`
	Hasta                net.Fecha                `json:"hasta"`
	EmpleadosActivos     int                      `json:"empleadosActivos"`
	Ingresos             int                      `json:"ingresos"`
	Ceses                int                      `json:"ceses"`
	Serie                *[]TableroDiaAsistencia  `json:"serie"`
	PorEstado            *[]TableroModItem        `json:"porEstado"`
	MatrizFechas         *[]net.Fecha             `json:"matrizFechas"`
	Matriz               *[]TableroFilaAsistencia `json:"matriz"`
	Asistencia           *net.Decimal             `json:"asistencia"`
	Puntualidad          *net.Decimal             `json:"puntualidad"`
	Incidencias          *[]TableroModItem        `json:"incidencias"`
	PorArea              []TableroModItem         `json:"porArea"`
	PlanillaPorSemana    *[]TableroModItem        `json:"planillaPorSemana"`
	PlanillaPagada       *net.Decimal             `json:"planillaPagada"`
	PlanillaCascada      *[]TableroModItem        `json:"planillaCascada"`
	AdelantosPendientes  *net.Decimal             `json:"adelantosPendientes"`
	EmpleadosConAdelanto *int                     `json:"empleadosConAdelanto"`
}

const (
	asistenciaPresente = "PRESENTE"
	asistenciaTardanza = "TARDANZA"
	asistenciaFalta    = "FALTA"
	asistenciaPermiso  = "PERMISO"
)

func TableroDeRrhh(ctx context.Context, desde, hasta *time.Time) (TableroRrhh, error) {
	primero, ultimo, err := tmRango(desde, hasta)
	if err != nil {
		return TableroRrhh{}, err
	}
	if _, err := tmUsuario(ctx); err != nil {
		return TableroRrhh{}, err
	}
	finExclusivo := ultimo.AddDate(0, 0, 1)
	type empleado struct {
		Activo       bool       `db:"Activo"`
		Area         *string    `db:"Area"`
		FechaIngreso *net.Fecha `db:"FechaIngreso"`
		FechaCese    *net.Fecha `db:"FechaCese"`
	}
	empleados, err := db.Select[empleado](ctx, "select Activo, Area, FechaIngreso, FechaCese from Empleados order by Id")
	if err != nil {
		return TableroRrhh{}, err
	}
	enRango := func(f *net.Fecha) bool { return f != nil && !f.Before(primero) && f.Before(finExclusivo) }
	activos := productosDonde(empleados, func(e empleado) bool { return e.Activo })
	respuesta := TableroRrhh{
		Desde: tmFecha(primero), Hasta: tmFecha(ultimo),
		EmpleadosActivos: len(activos),
		Ingresos:         len(productosDonde(empleados, func(e empleado) bool { return enRango(e.FechaIngreso) })),
		Ceses:            len(productosDonde(empleados, func(e empleado) bool { return enRango(e.FechaCese) })),
		PorArea: tmConOtros(tmContar(activos, func(e empleado) string {
			if caidaTextoVacio(e.Area) {
				return tmSinArea
			}
			return strings.TrimSpace(*e.Area)
		})),
	}

	if ve, err := tmPuedeVer(ctx, "rrhh.asistencia"); err != nil {
		return TableroRrhh{}, err
	} else if ve {
		if err := tmAsistencia(ctx, &respuesta, primero, ultimo); err != nil {
			return TableroRrhh{}, err
		}
	}

	if ve, err := tmPuedeVer(ctx, "rrhh.planilla"); err != nil {
		return TableroRrhh{}, err
	} else if ve {
		if err := tmPlanilla(ctx, &respuesta, primero, finExclusivo); err != nil {
			return TableroRrhh{}, err
		}
	}

	if ve, err := tmPuedeVer(ctx, "rrhh.adelantos"); err != nil {
		return TableroRrhh{}, err
	} else if ve {
		type adelanto struct {
			EmpleadoID int64       `db:"EmpleadoId"`
			Saldo      net.Decimal `db:"Saldo"`
		}
		pendientes, err := db.Select[adelanto](ctx, "select EmpleadoId, Monto - MontoDescontado as Saldo from AdelantosEmpleado where Estado = 'PENDIENTE' order by Id")
		if err != nil {
			return TableroRrhh{}, err
		}
		saldo := tmR2(caidaSumar(pendientes, func(a adelanto) net.Decimal { return a.Saldo }))
		distintos := map[int64]bool{}
		for _, a := range pendientes {
			distintos[a.EmpleadoID] = true
		}
		n := len(distintos)
		respuesta.AdelantosPendientes, respuesta.EmpleadosConAdelanto = &saldo, &n
	}
	return respuesta, nil
}

func tmAsistencia(ctx context.Context, respuesta *TableroRrhh, primero, ultimo time.Time) error {
	// La fecha de una marca es un día (sin hora): se compara tal cual.
	type marca struct {
		Fecha      net.Fecha `db:"Fecha"`
		Estado     string    `db:"Estado"`
		EmpleadoID int64     `db:"EmpleadoId"`
		Empleado   string    `db:"Empleado"`
	}
	marcas, err := db.Select[marca](ctx, `select a.Fecha, a.Estado, a.EmpleadoId, concat(e.Nombres, ' ', e.Apellidos) as Empleado
		from Asistencias a join Empleados e on e.Id = a.EmpleadoId
		where a.Anulado = 0 and a.Fecha >= ? and a.Fecha < ? order by a.Id`, primero, ultimo.AddDate(0, 0, 1))
	if err != nil {
		return err
	}
	diaDe := func(m marca) time.Time { return caidaSoloDia(m.Fecha.Time) }
	cuenta := func(ms []marca, estado string) int {
		return len(productosDonde(ms, func(m marca) bool { return m.Estado == estado }))
	}

	dias := caidaDiasEntre(primero, ultimo) + 1
	serie := make([]TableroDiaAsistencia, dias)
	for i := range dias {
		d := primero.AddDate(0, 0, i)
		del := productosDonde(marcas, func(m marca) bool { return diaDe(m).Equal(d) })
		serie[i] = TableroDiaAsistencia{Fecha: tmFecha(d), Presentes: cuenta(del, asistenciaPresente),
			Tardanzas: cuenta(del, asistenciaTardanza), Faltas: cuenta(del, asistenciaFalta), Permisos: cuenta(del, asistenciaPermiso)}
	}
	presentes, tardanzas := cuenta(marcas, asistenciaPresente), cuenta(marcas, asistenciaTardanza)
	respuesta.Serie = tmLista(serie)
	respuesta.PorEstado = tmLista([]TableroModItem{
		{Nombre: "Presente", Valor: net.DeEntero(int64(presentes))},
		{Nombre: "Tardanza", Valor: net.DeEntero(int64(tardanzas))},
		{Nombre: "Falta", Valor: net.DeEntero(int64(cuenta(marcas, asistenciaFalta)))},
		{Nombre: "Permiso", Valor: net.DeEntero(int64(cuenta(marcas, asistenciaPermiso)))},
	})
	respuesta.Asistencia = tmPct(presentes+tardanzas, len(marcas))
	respuesta.Puntualidad = tmPct(presentes, presentes+tardanzas)

	type claveEmpleado struct {
		id     int64
		nombre string
	}
	orden, grupos := []claveEmpleado{}, map[claveEmpleado][]marca{}
	for _, m := range marcas {
		if m.Estado != asistenciaFalta && m.Estado != asistenciaTardanza {
			continue
		}
		k := claveEmpleado{m.EmpleadoID, m.Empleado}
		if _, ok := grupos[k]; !ok {
			orden = append(orden, k)
		}
		grupos[k] = append(grupos[k], m)
	}
	incidencias := make([]TableroModItem, 0, len(orden))
	for _, k := range orden {
		g := grupos[k]
		incidencias = append(incidencias, TableroModItem{Nombre: strings.TrimSpace(k.nombre), Valor: net.DeEntero(int64(len(g))),
			Cantidad: cuenta(g, asistenciaFalta)})
	}
	slices.SortStableFunc(incidencias, func(a, b TableroModItem) int {
		if d := b.Valor.Cmp(a.Valor.Decimal); d != 0 {
			return d
		}
		return b.Cantidad - a.Cantidad
	})
	if len(incidencias) > tmTopBarras {
		incidencias = incidencias[:tmTopBarras]
	}
	respuesta.Incidencias = tmLista(incidencias)

	// La matriz: los últimos 31 días del período (más no se lee) y una fila por empleado activo, con su marca.
	inicioMatriz := primero
	if caidaDiasEntre(primero, ultimo) >= 31 {
		inicioMatriz = ultimo.AddDate(0, 0, -30)
	}
	fechas := []net.Fecha{}
	for d := inicioMatriz; !d.After(ultimo); d = d.AddDate(0, 0, 1) {
		fechas = append(fechas, tmFecha(d))
	}
	type activo struct {
		ID     int64  `db:"Id"`
		Nombre string `db:"Nombre"`
	}
	activos, err := db.Select[activo](ctx, "select Id, concat(Nombres, ' ', Apellidos) as Nombre from Empleados where Activo = 1 order by Nombres, Apellidos")
	if err != nil {
		return err
	}
	type claveMarca struct {
		empleado int64
		dia      time.Time
	}
	marcaDe := map[claveMarca]string{}
	for _, m := range marcas {
		if !diaDe(m).Before(inicioMatriz) {
			marcaDe[claveMarca{m.EmpleadoID, diaDe(m)}] = m.Estado
		}
	}
	codigo := func(estado string) string {
		switch estado {
		case asistenciaPresente:
			return "P"
		case asistenciaTardanza:
			return "T"
		case asistenciaFalta:
			return "F"
		}
		return "E"
	}
	matriz := make([]TableroFilaAsistencia, len(activos))
	for i, e := range activos {
		fila := TableroFilaAsistencia{Empleado: strings.TrimSpace(e.Nombre), Marcas: make([]*string, len(fechas))}
		for j, f := range fechas {
			if est, ok := marcaDe[claveMarca{e.ID, f.Time.UTC()}]; ok {
				c := codigo(est)
				fila.Marcas[j] = &c
			}
		}
		matriz[i] = fila
	}
	respuesta.MatrizFechas, respuesta.Matriz = tmLista(fechas), tmLista(matriz)
	return nil
}

func tmPlanilla(ctx context.Context, respuesta *TableroRrhh, primero, finExclusivo time.Time) error {
	// Las semanas que tocan el período, en orden; se ven también las aún no pagadas (en borrador). El neto va con la
	// cuenta de PlanillaService.HistorialAsync (costo laboral sin bajar de cero, menos faltantes y adelantos).
	type semana struct {
		ID        int64       `db:"Id"`
		Desde     net.Fecha   `db:"Desde"`
		Estado    string      `db:"Estado"`
		TotalNeto net.Decimal `db:"TotalNeto"`
	}
	semanas, err := db.Select[semana](ctx, `select p.Id, p.Desde, p.Estado,
		coalesce((select sum(case when d.SueldoSemanal - d.DescuentoInasistencias + d.ExtraFeriados + d.Bonos - d.OtrosDescuentos > 0
			then d.SueldoSemanal - d.DescuentoInasistencias + d.ExtraFeriados + d.Bonos - d.OtrosDescuentos else 0 end
			- d.DescuentoFaltantes - d.DescuentoAdelantos) from PlanillaDetalles d where d.PlanillaSemanalId = p.Id), 0.0) as TotalNeto
		from PlanillasSemanales p where p.Estado <> 'ANULADA' and p.Hasta >= ? and p.Desde < ?
		order by p.Desde, p.Id desc`, primero, finExclusivo)
	if err != nil {
		return err
	}
	porSemana := make([]TableroModItem, len(semanas))
	pagadas := []semana{}
	ids := make([]int64, len(semanas))
	for i, s := range semanas {
		pagada := 0
		if s.Estado == "PAGADA" {
			pagada = 1
			pagadas = append(pagadas, s)
		}
		porSemana[i] = TableroModItem{Nombre: s.Desde.Format("02/01"), Valor: tmR2(s.TotalNeto), Cantidad: pagada}
		ids[i] = s.ID
	}
	pagado := tmR2(caidaSumar(pagadas, func(s semana) net.Decimal { return s.TotalNeto }))
	respuesta.PlanillaPorSemana, respuesta.PlanillaPagada = tmLista(porSemana), &pagado

	// La cascada sale de las líneas de esas mismas planillas. "Inasistencias y otros" se saca por diferencia con el
	// costo laboral, que no baja de cero por persona: así los pasos siempre llegan al neto.
	type linea struct {
		SueldoSemanal          net.Decimal `db:"SueldoSemanal"`
		DescuentoInasistencias net.Decimal `db:"DescuentoInasistencias"`
		ExtraFeriados          net.Decimal `db:"ExtraFeriados"`
		Bonos                  net.Decimal `db:"Bonos"`
		OtrosDescuentos        net.Decimal `db:"OtrosDescuentos"`
		DescuentoFaltantes     net.Decimal `db:"DescuentoFaltantes"`
		DescuentoAdelantos     net.Decimal `db:"DescuentoAdelantos"`
	}
	lineas := []linea{}
	if len(ids) > 0 {
		lineas, err = db.Select[linea](ctx, `select SueldoSemanal, DescuentoInasistencias, ExtraFeriados, Bonos, OtrosDescuentos,
			DescuentoFaltantes, DescuentoAdelantos from PlanillaDetalles where PlanillaSemanalId in (?) order by Id`, db.In(ids))
		if err != nil {
			return err
		}
	}
	costo := func(l linea) net.Decimal {
		return caidaMayor(caidaCero, l.SueldoSemanal.Menos(l.DescuentoInasistencias).Mas(l.ExtraFeriados).Mas(l.Bonos).Menos(l.OtrosDescuentos))
	}
	sueldos := caidaSumar(lineas, func(l linea) net.Decimal { return l.SueldoSemanal })
	extras := caidaSumar(lineas, func(l linea) net.Decimal { return l.ExtraFeriados.Mas(l.Bonos) })
	costoTotal := caidaSumar(lineas, costo)
	respuesta.PlanillaCascada = tmLista([]TableroModItem{
		{Nombre: "Sueldos", Valor: tmR2(sueldos)},
		{Nombre: "Feriados y bonos", Valor: tmR2(extras)},
		{Nombre: "Inasistencias y otros", Valor: tmR2(sueldos.Mas(extras).Menos(costoTotal))},
		{Nombre: "Faltantes", Valor: tmR2(caidaSumar(lineas, func(l linea) net.Decimal { return l.DescuentoFaltantes }))},
		{Nombre: "Adelantos", Valor: tmR2(caidaSumar(lineas, func(l linea) net.Decimal { return l.DescuentoAdelantos }))},
		{Nombre: "Neto", Valor: tmR2(caidaSumar(lineas, func(l linea) net.Decimal {
			return costo(l).Menos(l.DescuentoFaltantes).Menos(l.DescuentoAdelantos)
		}))},
	})
	return nil
}

// ------------------------------------------------------------------ Configuración

type TableroDiaCambios struct {
	Fecha   net.Fecha `json:"fecha"`
	Cambios int       `json:"cambios"`
}

type TableroConfig struct {
	Desde                 net.Fecha            `json:"desde"`
	Hasta                 net.Fecha            `json:"hasta"`
	UsuariosActivos       int                  `json:"usuariosActivos"`
	UsuariosInactivos     int                  `json:"usuariosInactivos"`
	Roles                 int                  `json:"roles"`
	UsuariosPorRol        []TableroModItem     `json:"usuariosPorRol"`
	SolicitudesPendientes *int                 `json:"solicitudesPendientes"`
	SolicitudesAprobadas  *int                 `json:"solicitudesAprobadas"`
	SolicitudesRechazadas *int                 `json:"solicitudesRechazadas"`
	PermisosSueltos       *int                 `json:"permisosSueltos"`
	Cambios               *int                 `json:"cambios"`
	Eliminaciones         *int                 `json:"eliminaciones"`
	CambiosPorDia         *[]TableroDiaCambios `json:"cambiosPorDia"`
	PorAccion             *[]TableroModItem    `json:"porAccion"`
	PorEntidad            *[]TableroModItem    `json:"porEntidad"`
	PorUsuario            *[]TableroModItem    `json:"porUsuario"`
}

func TableroDeConfig(ctx context.Context, desde, hasta *time.Time) (TableroConfig, error) {
	primero, ultimo, err := tmRango(desde, hasta)
	if err != nil {
		return TableroConfig{}, err
	}
	if _, err := tmUsuario(ctx); err != nil {
		return TableroConfig{}, err
	}
	inicioUtc, finUtc := zona.AUtc(primero), zona.AUtc(ultimo.AddDate(0, 0, 1))

	type usuario struct {
		Activo bool   `db:"Activo"`
		Rol    string `db:"Rol"`
	}
	usuarios, err := db.Select[usuario](ctx, "select u.Activo, coalesce(r.Nombre, 'Sin rol') as Rol from Usuarios u left join Roles r on r.Id = u.RolId order by u.Id")
	if err != nil {
		return TableroConfig{}, err
	}
	roles, err := db.SelectOne[int](ctx, "select count(*) from Roles where Activo = 1")
	if err != nil {
		return TableroConfig{}, err
	}
	activos := productosDonde(usuarios, func(u usuario) bool { return u.Activo })
	porRol := tmContar(activos, func(u usuario) string { return u.Rol })
	slices.SortStableFunc(porRol, func(a, b TableroModItem) int { return b.Valor.Cmp(a.Valor.Decimal) })
	respuesta := TableroConfig{Desde: tmFecha(primero), Hasta: tmFecha(ultimo), UsuariosActivos: len(activos),
		UsuariosInactivos: len(usuarios) - len(activos), Roles: roles, UsuariosPorRol: porRol}

	if ve, err := tmPuedeVer(ctx, "config.accesos"); err != nil {
		return TableroConfig{}, err
	} else if ve {
		// Las pendientes, todas (es trabajo por hacer); las resueltas, las pedidas en el período.
		type solicitudes struct {
			Pendientes int `db:"Pendientes"`
			Aprobadas  int `db:"Aprobadas"`
			Rechazadas int `db:"Rechazadas"`
		}
		s, err := db.SelectOne[solicitudes](ctx, `select coalesce(sum(Estado = 0), 0) as Pendientes, coalesce(sum(Estado = 1), 0) as Aprobadas,
			coalesce(sum(Estado = 2), 0) as Rechazadas from SolicitudesPermiso
			where Estado = 0 or (FechaSolicitud >= ? and FechaSolicitud < ?)`, inicioUtc, finUtc)
		if err != nil {
			return TableroConfig{}, err
		}
		// Los permisos sueltos que ahora mismo sirven: uno de una vez sin usar, uno temporal sin vencer o uno fijo.
		sueltos, err := db.SelectOne[int](ctx, `select count(*) from UsuarioPermisos p join Usuarios u on u.Id = p.UsuarioId
			where p.Revocado = 0 and u.Activo = 1 and (
				(p.Alcance = ? and p.Usos = 0) or (p.Alcance = ? and p.ExpiraEn is not null and p.ExpiraEn > ?)
				or p.Alcance not in (?, ?))`, permisos.UnaVez, permisos.Temporal, time.Now().UTC(), permisos.UnaVez, permisos.Temporal)
		if err != nil {
			return TableroConfig{}, err
		}
		respuesta.SolicitudesPendientes, respuesta.SolicitudesAprobadas = &s.Pendientes, &s.Aprobadas
		respuesta.SolicitudesRechazadas, respuesta.PermisosSueltos = &s.Rechazadas, &sueltos
	}

	if ve, err := tmPuedeVer(ctx, "config.auditoria"); err != nil {
		return TableroConfig{}, err
	} else if ve {
		if err := tmAuditoria(ctx, &respuesta, primero, ultimo, inicioUtc, finUtc); err != nil {
			return TableroConfig{}, err
		}
	}
	return respuesta, nil
}

func tmAuditoria(ctx context.Context, respuesta *TableroConfig, primero, ultimo, inicioUtc, finUtc time.Time) error {
	type grupo struct {
		Clave string `db:"Clave"`
		Total int    `db:"Total"`
	}
	const rango = "from Auditoria a where a.Fecha >= ? and a.Fecha < ?"
	porAccion, err := db.Select[grupo](ctx, "select a.Accion as Clave, count(*) as Total "+rango+" group by a.Accion", inicioUtc, finUtc)
	if err != nil {
		return err
	}
	porEntidad, err := db.Select[grupo](ctx, "select a.Entidad as Clave, count(*) as Total "+rango+" group by a.Entidad", inicioUtc, finUtc)
	if err != nil {
		return err
	}
	porUsuario, err := db.Select[grupo](ctx, `select case when u.Id is not null then u.Nombre else 'Sistema' end as Clave, count(*) as Total
		from Auditoria a left join Usuarios u on u.Id = a.UsuarioId where a.Fecha >= ? and a.Fecha < ?
		group by case when u.Id is not null then u.Nombre else 'Sistema' end`, inicioUtc, finUtc)
	if err != nil {
		return err
	}
	fechas, err := db.Select[net.Fecha](ctx, "select a.Fecha "+rango, inicioUtc, finUtc)
	if err != nil {
		return err
	}
	porDia := map[time.Time]int{}
	for _, f := range fechas {
		porDia[caidaDiaDe(f.Time)]++
	}
	total := func(accion string) int {
		for _, a := range porAccion {
			if a.Clave == accion {
				return a.Total
			}
		}
		return 0
	}
	cambios, eliminaciones := len(fechas), total("ELIMINADO")
	dias := caidaDiasEntre(primero, ultimo) + 1
	serie := make([]TableroDiaCambios, dias)
	for i := range dias {
		d := primero.AddDate(0, 0, i)
		serie[i] = TableroDiaCambios{Fecha: tmFecha(d), Cambios: porDia[d.UTC()]}
	}
	entidades := make([]TableroModItem, len(porEntidad))
	for i, e := range porEntidad {
		entidades[i] = tmItem(tmLegible(e.Clave), e.Total)
	}
	slices.SortStableFunc(porUsuario, func(a, b grupo) int { return b.Total - a.Total })
	if len(porUsuario) > tmTopBarras {
		porUsuario = porUsuario[:tmTopBarras]
	}
	usuarios := make([]TableroModItem, len(porUsuario))
	for i, u := range porUsuario {
		usuarios[i] = tmItem(u.Clave, u.Total)
	}
	respuesta.Cambios, respuesta.Eliminaciones, respuesta.CambiosPorDia = &cambios, &eliminaciones, tmLista(serie)
	respuesta.PorAccion = tmLista([]TableroModItem{
		{Nombre: "Creados", Valor: net.DeEntero(int64(total("CREADO")))},
		{Nombre: "Modificados", Valor: net.DeEntero(int64(total("ACTUALIZADO")))},
		{Nombre: "Eliminados", Valor: net.DeEntero(int64(eliminaciones))},
	})
	respuesta.PorEntidad = tmLista(tmConOtros(entidades))
	respuesta.PorUsuario = tmLista(usuarios)
	return nil
}
