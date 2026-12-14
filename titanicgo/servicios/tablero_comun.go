package servicios

// Los números de los tableros (DashboardService en .NET).
//
// Todo se agrupa por día de calle (hora de Perú), no por día UTC: una venta de las 8 de la noche es de ESE
// día. Los importes salen de las mismas fórmulas que las pantallas de cada módulo, para que el tablero y la
// pantalla nunca digan cosas distintas.
//
// Las piezas exportadas (TableroRango, TableroItem, TableroDiaDe…) las reusan los reportes de cada tablero.

import (
	"context"
	"sort"
	"time"

	"go.laravel.com/db"

	"app/models"
	"app/permisos"
	"app/support/errores"
	"app/support/net"
	"app/support/zona"
)

const (
	tableroMaximoDias   = 366
	tableroSinVendedor  = "Sin asignar"
	tableroSinCategoria = "Sin categoría"
	tableroSinCliente   = "Sin cliente"
	tableroSinProveedor = "Sin proveedor"
	tableroSinRuta      = "Sin ruta"
	tableroSinUsuario   = "Sin usuario"
)

// TableroItem es un valor con nombre: una barra, una porción de dona (DashItem). Cantidad es cuántos
// documentos o unidades hay detrás del valor, cuando importa.
type TableroItem struct {
	Nombre   string      `json:"nombre"`
	Valor    net.Decimal `json:"valor"`
	Cantidad int         `json:"cantidad"`
}

// TableroCobroDia es lo cobrado (o pagado) un día: un valor por cada método, en el orden de la lista de
// métodos de la respuesta.
type TableroCobroDia struct {
	Fecha   net.Fecha     `json:"fecha"`
	Valores []net.Decimal `json:"valores"`
}

// TableroPeriodo son los días de un tablero, a medianoche UTC. Desde, Hasta y cada día de la serie viajan
// como en .NET: una fecha que llegó con zona (?desde=…Z) se pasó a UTC y sale con "Z", y los días que se
// cuentan a partir de ella también.
type TableroPeriodo struct {
	Primero, Ultimo time.Time
	conZDesde       bool
	conZHasta       bool
}

// TableroFechaConZona marca una fecha del query que vino con zona: ASP.NET la pasaba a UTC (DateTimeKind.Utc).
func TableroFechaConZona(t time.Time) time.Time { return t.In(tableroZonaZ) }

// tableroZonaZ es la zona con que net.Fecha escribe la "Z" final.
var tableroZonaZ = net.Ahora().Location()

// TableroRango son los días del tablero: sin fechas, los últimos 30; nunca al revés ni más de 366 días.
func TableroRango(desde, hasta *time.Time) (TableroPeriodo, error) {
	p := TableroPeriodo{Ultimo: zona.Hoy()}
	if hasta != nil {
		p.Ultimo, p.conZHasta = tableroFecha(*hasta), hasta.Location() == tableroZonaZ
	}
	p.Primero, p.conZDesde = p.Ultimo.AddDate(0, 0, -29), p.conZHasta
	if desde != nil {
		p.Primero, p.conZDesde = tableroFecha(*desde), desde.Location() == tableroZonaZ
	}
	if p.Primero.After(p.Ultimo) {
		return p, errores.Invalido("El \"desde\" no puede ser después del \"hasta\".")
	}
	if p.Dias() > tableroMaximoDias {
		return p, errores.Invalido("Elige un rango de hasta %d días.", tableroMaximoDias)
	}
	return p, nil
}

// Dias es cuántos días tiene el período, contando los dos extremos.
func (p TableroPeriodo) Dias() int { return tableroDias(p.Primero, p.Ultimo) + 1 }

func (p TableroPeriodo) Desde() net.Fecha { return tableroMarcar(p.Primero, p.conZDesde) }
func (p TableroPeriodo) Hasta() net.Fecha { return tableroMarcar(p.Ultimo, p.conZHasta) }

// Fecha es un día de la serie: sale como el "desde", del que se cuenta.
func (p TableroPeriodo) Fecha(dia time.Time) net.Fecha { return tableroMarcar(dia, p.conZDesde) }

// InicioUtc y FinUtc acotan una consulta: desde el inicio del primer día hasta antes del día siguiente al
// último, en hora de Perú.
func (p TableroPeriodo) InicioUtc() time.Time { return zona.AUtc(p.Primero) }
func (p TableroPeriodo) FinUtc() time.Time    { return zona.AUtc(p.Ultimo.AddDate(0, 0, 1)) }

func tableroMarcar(dia time.Time, conZ bool) net.Fecha {
	if conZ {
		return net.Fecha{Time: dia.In(tableroZonaZ)}
	}
	return net.Fecha{Time: dia}
}

// TableroDiaDe es el día de Perú al que pertenece un instante UTC, a medianoche.
func TableroDiaDe(utc time.Time) time.Time { return tableroFecha(zona.ALocal(utc)) }

// tableroFecha es el .Date de .NET: la fecha, sin la hora.
func tableroFecha(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
}

// tableroDias es (b - a).TotalDays entre dos fechas sin hora.
func tableroDias(a, b time.Time) int { return int(b.Sub(a).Hours() / 24) }

// tableroDiaSemana: lunes = 0 … domingo = 6.
func tableroDiaSemana(t time.Time) int { return (int(t.Weekday()) + 6) % 7 }

func tableroR2(d net.Decimal) net.Decimal { return d.Redondear(2) }

// tableroCero es el 0m de .NET: sin decimales.
func tableroCero() net.Decimal { return net.DeEntero(0) }

// tableroMargen es la ganancia sobre el importe, en %, con un decimal; nil si no hubo importe.
func tableroMargen(importe, ganancia net.Decimal) *net.Decimal {
	return gananciaMargen(importe, ganancia)
}

// tableroPorciento es Math.Round(parte / total * 100, 1).
func tableroPorciento(parte, total net.Decimal) net.Decimal {
	return compraDividir(parte, total).Por(net.DeEntero(100)).Redondear(1)
}

// tableroMaximo es Math.Max de .NET: con empate gana el primero.
func tableroMaximo(a, b net.Decimal) net.Decimal {
	if a.Cmp(b.Decimal) >= 0 {
		return a
	}
	return b
}

// Las cinco barras de antigüedad de una deuda.
var tableroTramosDeuda = []struct {
	nombre string
	hasta  int
}{{"0–7 días", 7}, {"8–15 días", 15}, {"16–30 días", 30}, {"31–60 días", 60}, {"Más de 60", int(^uint32(0) >> 1)}}

// tableroDeuda es una cuenta abierta (de un cliente o de un proveedor): su saldo y qué tan vieja es.
type tableroDeuda struct {
	saldo net.Decimal
	dias  int
}

func tableroAntiguedad(deudas []tableroDeuda) []TableroItem {
	items := make([]TableroItem, len(tableroTramosDeuda))
	for i, t := range tableroTramosDeuda {
		desde := 0
		if i > 0 {
			desde = tableroTramosDeuda[i-1].hasta + 1
		}
		suma, cantidad := tableroCero(), 0
		for _, d := range deudas {
			if d.dias >= desde && d.dias <= t.hasta {
				suma = suma.Mas(d.saldo)
				cantidad++
			}
		}
		items[i] = TableroItem{Nombre: t.nombre, Valor: tableroR2(suma), Cantidad: cantidad}
	}
	return items
}

// tableroGrupo son las filas con la misma clave, en el orden en que apareció cada clave (GroupBy de LINQ).
type tableroGrupo[K comparable, T any] struct {
	clave K
	filas []T
}

func tableroAgrupar[K comparable, T any](filas []T, clave func(T) K) []tableroGrupo[K, T] {
	indice := map[K]int{}
	var grupos []tableroGrupo[K, T]
	for _, f := range filas {
		k := clave(f)
		i, ok := indice[k]
		if !ok {
			i = len(grupos)
			indice[k] = i
			grupos = append(grupos, tableroGrupo[K, T]{clave: k})
		}
		grupos[i].filas = append(grupos[i].filas, f)
	}
	return grupos
}

func tableroSumar[T any](filas []T, valor func(T) net.Decimal) net.Decimal {
	suma := tableroCero()
	for _, f := range filas {
		suma = suma.Mas(valor(f))
	}
	return suma
}

// tableroOrdenarItems es OrderByDescending(i => i.Valor): estable, como LINQ.
func tableroOrdenarItems(items []TableroItem) {
	sort.SliceStable(items, func(a, b int) bool { return items[a].Valor.Cmp(items[b].Valor.Decimal) > 0 })
}

func tableroPrimeros[T any](filas []T, n int) []T {
	if len(filas) > n {
		return filas[:n]
	}
	return filas
}

// tableroAlcance es el AlcanceFiltro de .NET para un submódulo; nil sin usuario (llamada interna).
type tableroAlcance struct {
	nivel     string
	usuarioID int64
	rutas     []int64
}

func tableroAlcanceDe(ctx context.Context, submodulo string) (*tableroAlcance, error) {
	u := models.UsuarioActual(ctx)
	if u == nil {
		return nil, nil
	}
	nivel, err := permisos.Alcance(ctx, u.ID, submodulo)
	if err != nil {
		return nil, err
	}
	rutas, err := clienteRutasDe(ctx, u.ID)
	if err != nil {
		return nil, err
	}
	return &tableroAlcance{nivel: nivel, usuarioID: u.ID, rutas: rutas}, nil
}

// restringe es "alcance is { SinRestriccion: false }".
func (a *tableroAlcance) restringe() bool { return a != nil && a.nivel != permisos.AlcanceTodos }

// condicion recorta un documento (alias doc, con su cliente en cl) a lo que ve quien pregunta: con "propios",
// lo que registró; con "mis clientes", además lo de los clientes de sus rutas (un cliente sin ruta no es de
// nadie).
func (a *tableroAlcance) condicion(doc string) (string, []any) {
	if !a.restringe() {
		return "", nil
	}
	if a.nivel == permisos.AlcancePropios || len(a.rutas) == 0 {
		return " and " + doc + ".UsuarioId = ?", []any{a.usuarioID}
	}
	return " and (" + doc + ".UsuarioId = ? or (cl.RutaId is not null and cl.RutaId in (?)))",
		[]any{a.usuarioID, db.In(a.rutas)}
}
