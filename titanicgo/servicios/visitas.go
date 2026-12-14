package servicios

// Visitas (VisitaService): a qué clientes toca visitar cada día según su día de visita, y a cuáles ya se les tomó
// pedido ese día.

import (
	"context"
	"slices"
	"sort"
	"strings"
	"time"

	"go.laravel.com/db"
	"golang.org/x/text/collate"
	"golang.org/x/text/language"

	"app/models"
	"app/permisos"
	"app/support/errores"
	"app/support/net"
	"app/support/zona"
)

const visitasSubmodulo = "dms.visitas"

// visitaMaximoDias es el tope de días por consulta: un rango abierto por error (el año entero) traería cientos
// de miles de filas. Con dos semanas se cubre cualquier uso real.
const visitaMaximoDias = 14

// VisitaDias son los días de visita en orden de semana (DiaSemana.Todos).
var VisitaDias = []string{"LUNES", "MARTES", "MIERCOLES", "JUEVES", "VIERNES", "SABADO", "DOMINGO"}

const visitaSemana = "SEMANA"

// VisitaFecha es un día de la lista de visitas. Sufijo es como sale escrita la zona: "" si llegó sin zona, "Z" si
// llegó con zona (se pasa a UTC) y el desfase de Perú para "hoy", que es la hora local del servidor.
type VisitaFecha struct {
	Dia    time.Time
	Sufijo string
}

func (f VisitaFecha) MarshalJSON() ([]byte, error) {
	return []byte(`"` + f.Dia.Format("2006-01-02") + "T00:00:00" + f.Sufijo + `"`), nil
}

func (f VisitaFecha) masDias(n int) VisitaFecha {
	return VisitaFecha{Dia: f.Dia.AddDate(0, 0, n), Sufijo: f.Sufijo}
}

// VisitaHoy es DateTime.Today: el día de hoy en Perú, escrito con su desfase.
func VisitaHoy() VisitaFecha { return VisitaFecha{Dia: zona.Hoy(), Sufijo: "-05:00"} }

// VisitaDiaDe lee una fecha de la consulta: con zona se pasa a UTC; sin ella se toma tal cual. Solo importa el día.
func VisitaDiaDe(t time.Time, conZona bool) VisitaFecha {
	sufijo := ""
	if conZona {
		t, sufijo = t.UTC(), "Z"
	}
	return VisitaFecha{Dia: time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC), Sufijo: sufijo}
}

type VisitaFiltro struct {
	Desde, Hasta       *VisitaFecha
	RutaID, VendedorID *int64
	Dia                string
}

type VisitaRespuesta struct {
	Fecha           VisitaFecha  `json:"fecha"`
	Dia             string       `json:"dia"`
	ClienteID       int64        `json:"clienteId"`
	Cliente         string       `json:"cliente"`
	Documento       string       `json:"documento"`
	Direccion       *string      `json:"direccion"`
	Mercado         *string      `json:"mercado"`
	Telefono        *string      `json:"telefono"`
	RutaID          *int64       `json:"rutaId"`
	Ruta            *string      `json:"ruta"`
	VendedorID      *int64       `json:"vendedorId"`
	Vendedor        *string      `json:"vendedor"`
	Atendido        bool         `json:"atendido"`
	PedidoID        *int64       `json:"pedidoId"`
	PedidoNumero    *string      `json:"pedidoNumero"`
	Total           net.Decimal  `json:"total"`
	Riesgo          *string      `json:"riesgo"`
	CaidaPct        *net.Decimal `json:"caidaPct"`
	AccionPendiente *string      `json:"accionPendiente"`
	AccionVencida   bool         `json:"accionVencida"`
}

type VisitasResumen struct {
	Programadas int         `json:"programadas"`
	Atendidas   int         `json:"atendidas"`
	Pendientes  int         `json:"pendientes"`
	Total       net.Decimal `json:"total"`
}

type VisitaRuta struct {
	ID     int64  `json:"id" db:"Id"`
	Nombre string `json:"nombre" db:"Nombre"`
}

// VisitaNormalizarDia deja el día como se guarda: mayúsculas y sin tilde; vacío si no vino.
func VisitaNormalizarDia(dia string) string {
	if strings.TrimSpace(dia) == "" {
		return ""
	}
	return strings.NewReplacer("Á", "A", "É", "E", "Í", "I", "Ó", "O", "Ú", "U").
		Replace(strings.ToUpper(strings.TrimSpace(dia)))
}

// visitaRango es el rango que se pide. Con día (o SEMANA), los de ese día en la semana de desde (o de hoy); si no,
// desde..hasta, y sin nada, hoy.
func visitaRango(f VisitaFiltro) (VisitaFecha, VisitaFecha, error) {
	if d := VisitaNormalizarDia(f.Dia); d != "" {
		if d != visitaSemana && !slices.Contains(VisitaDias, d) {
			return VisitaFecha{}, VisitaFecha{}, errores.Invalido("El día de visita no es válido.")
		}
		ref := VisitaHoy()
		if f.Desde != nil {
			ref = *f.Desde
		}
		lunes := ref.masDias(-((int(ref.Dia.Weekday()) + 6) % 7))
		if d == visitaSemana {
			return lunes, lunes.masDias(6), nil
		}
		fecha := lunes.masDias(slices.Index(VisitaDias, d))
		return fecha, fecha, nil
	}
	inicio := VisitaHoy()
	if f.Desde != nil {
		inicio = *f.Desde
	}
	fin := inicio
	if f.Hasta != nil {
		fin = *f.Hasta
	}
	return inicio, fin, nil
}

// visitaDiaDeSemana es DiaSemana.De.
func visitaDiaDeSemana(t time.Time) string { return VisitaDias[(int(t.Weekday())+6)%7] }

// visitaDiasDel son los días del rango, en orden y acotados. Todos llevan la zona del primero.
func visitaDiasDel(desde, hasta VisitaFecha) []VisitaFecha {
	fin := hasta.Dia
	if fin.Before(desde.Dia) {
		fin = desde.Dia
	}
	total := min(int(fin.Sub(desde.Dia).Hours()/24)+1, visitaMaximoDias)
	dias := make([]VisitaFecha, total)
	for i := range dias {
		dias[i] = desde.masDias(i)
	}
	return dias
}

type visitaCliente struct {
	ID        int64   `db:"Id"`
	Nombre    string  `db:"Nombre"`
	Documento string  `db:"Documento"`
	Direccion *string `db:"Direccion"`
	Telefono  *string `db:"Telefono"`
	DiaVisita string  `db:"DiaVisita"`
	RutaID    *int64  `db:"RutaId"`
	Ruta      *string `db:"Ruta"`
	Mercado   *string `db:"Mercado"`
}

type visitaPedido struct {
	ID        int64       `db:"Id"`
	ClienteID int64       `db:"ClienteId"`
	Fecha     time.Time   `db:"Fecha"`
	Numero    string      `db:"Numero"`
	Total     net.Decimal `db:"Total"`
}

type visitaClave struct {
	cliente int64
	dia     time.Time
}

// Visitas son los clientes que toca visitar en el rango: primero los que faltan atender.
func Visitas(ctx context.Context, f VisitaFiltro) ([]VisitaRespuesta, error) {
	desde, hasta, err := visitaRango(f)
	if err != nil {
		return nil, err
	}
	dias := visitaDiasDel(desde, hasta)

	var nombresDias []string
	for _, d := range dias {
		if n := visitaDiaDeSemana(d.Dia); !slices.Contains(nombresDias, n) {
			nombresDias = append(nombresDias, n)
		}
	}
	clientes, err := visitaClientes(ctx, nombresDias, f.RutaID, f.VendedorID)
	if err != nil {
		return nil, err
	}
	pedidos, err := visitaPedidos(ctx, clientes, dias)
	if err != nil {
		return nil, err
	}
	vendedores, err := visitaVendedoresPorRuta(ctx)
	if err != nil {
		return nil, err
	}
	riesgos := visitaRiesgos(ctx)

	visitas := []VisitaRespuesta{}
	for _, fecha := range dias {
		dia := visitaDiaDeSemana(fecha.Dia)
		for _, c := range clientes {
			if c.DiaVisita != dia {
				continue
			}
			v := VisitaRespuesta{Fecha: fecha, Dia: dia, ClienteID: c.ID, Cliente: c.Nombre, Documento: c.Documento,
				Direccion: c.Direccion, Mercado: c.Mercado, Telefono: c.Telefono, RutaID: c.RutaID, Ruta: c.Ruta,
				Total: net.DeEntero(0)}
			var ruta int64
			if c.RutaID != nil {
				ruta = *c.RutaID
			}
			if nombres, ok := vendedores[ruta]; ok {
				v.Vendedor = &nombres
			}
			if p, ok := pedidos[visitaClave{c.ID, fecha.Dia}]; ok {
				v.Atendido, v.PedidoID, v.PedidoNumero, v.Total = true, &p.ID, &p.Numero, p.Total
			}
			if r, ok := riesgos[c.ID]; ok {
				estado := r.Estado
				v.Riesgo, v.CaidaPct, v.AccionPendiente, v.AccionVencida = &estado, r.CaidaPct, r.ProximaAccion, r.SeguimientoVencido
			}
			visitas = append(visitas, v)
		}
	}

	// OrderBy de .NET: estable, y los textos con la cultura (null antes que cualquier texto).
	cultura := collate.New(language.Spanish)
	texto := func(a, b *string) int {
		switch {
		case a == nil && b == nil:
			return 0
		case a == nil:
			return -1
		case b == nil:
			return 1
		}
		return cultura.CompareString(*a, *b)
	}
	sort.SliceStable(visitas, func(i, j int) bool {
		a, b := visitas[i], visitas[j]
		if !a.Fecha.Dia.Equal(b.Fecha.Dia) {
			return a.Fecha.Dia.Before(b.Fecha.Dia)
		}
		if a.Atendido != b.Atendido {
			return !a.Atendido
		}
		if c := texto(a.Mercado, b.Mercado); c != 0 {
			return c < 0
		}
		return cultura.CompareString(a.Cliente, b.Cliente) < 0
	})
	return visitas, nil
}

// ResumenVisitas son los totales de la misma lista.
func ResumenVisitas(ctx context.Context, f VisitaFiltro) (VisitasResumen, error) {
	visitas, err := Visitas(ctx, f)
	if err != nil {
		return VisitasResumen{}, err
	}
	r := VisitasResumen{Programadas: len(visitas), Total: net.DeEntero(0)}
	for _, v := range visitas {
		if v.Atendido {
			r.Atendidas++
		} else {
			r.Pendientes++
		}
		r.Total = r.Total.Mas(v.Total)
	}
	return r, nil
}

// VisitaRutas son las rutas activas que quien pide puede elegir: todas para el administrador, las suyas para el resto.
func VisitaRutas(ctx context.Context) ([]VisitaRuta, error) {
	misRutas, todas, err := visitaRutasVisibles(ctx)
	if err != nil {
		return nil, err
	}
	consulta, args := "select Id, Nombre from Rutas where Activo = 1", []any{}
	if !todas {
		if len(misRutas) == 0 {
			return []VisitaRuta{}, nil
		}
		consulta += " and Id in (?)"
		args = append(args, db.In(misRutas))
	}
	return db.Select[VisitaRuta](ctx, consulta+" order by Nombre", args...)
}

// visitaRutasVisibles son las rutas a cargo de quien pide (todas=true si es administrador). Esta lista es "a
// quién me toca visitar", y eso es por ruta: no depende del alcance de Pedidos, y quien no tiene rutas no ve nada.
func visitaRutasVisibles(ctx context.Context) ([]int64, bool, error) {
	u := models.UsuarioActual(ctx)
	if u == nil {
		return []int64{}, false, nil
	}
	admin, err := permisos.EsAdministrador(ctx, u.ID)
	if err != nil || admin {
		return nil, admin, err
	}
	rutas, err := db.Select[int64](ctx, "select RutaId from UsuarioRutas where UsuarioId = ?", u.ID)
	return rutas, false, err
}

func visitaClientes(ctx context.Context, dias []string, rutaID, vendedorID *int64) ([]visitaCliente, error) {
	if len(dias) == 0 {
		return nil, nil
	}
	consulta := `select c.Id, c.Nombre, c.Documento, c.Direccion, c.Telefono, c.DiaVisita, c.RutaId,
		r.Nombre as Ruta, m.Nombre as Mercado
		from Clientes c left join Rutas r on r.Id = c.RutaId left join Mercados m on m.Id = c.MercadoId
		where c.Activo = 1 and c.DiaVisita is not null and c.DiaVisita in (?)`
	args := []any{db.In(dias)}
	if rutaID != nil {
		consulta += " and c.RutaId = ?"
		args = append(args, *rutaID)
	}
	// "El vendedor" es quien tiene las rutas a cargo: sus clientes son los de sus rutas.
	if vendedorID != nil {
		consulta += " and c.RutaId in (select RutaId from UsuarioRutas where UsuarioId = ?)"
		args = append(args, *vendedorID)
	}
	misRutas, todas, err := visitaRutasVisibles(ctx)
	if err != nil {
		return nil, err
	}
	if !todas {
		if len(misRutas) == 0 {
			return nil, nil
		}
		consulta += " and c.RutaId in (?)"
		args = append(args, db.In(misRutas))
	}
	return db.Select[visitaCliente](ctx, consulta+" order by c.Id", args...)
}

// visitaPedidos es el pedido de cada cliente en cada día del rango (si hubo más de uno ese día, el último). Un
// pedido anulado no cuenta: ese cliente sigue sin pedido. Las líneas anuladas no suman.
func visitaPedidos(ctx context.Context, clientes []visitaCliente, dias []VisitaFecha) (map[visitaClave]visitaPedido, error) {
	porClave := map[visitaClave]visitaPedido{}
	if len(clientes) == 0 || len(dias) == 0 {
		return porClave, nil
	}
	ids := make([]int64, len(clientes))
	for i, c := range clientes {
		ids[i] = c.ID
	}
	// Los días son de Perú y Fecha está en UTC: la ventana se corre cinco horas.
	desde := dias[0].Dia.Add(5 * time.Hour)
	hasta := dias[len(dias)-1].Dia.AddDate(0, 0, 1).Add(5 * time.Hour)
	pedidos, err := db.Select[visitaPedido](ctx, `select p.Id, p.ClienteId, p.Fecha, p.Numero,
		coalesce((select sum(d.Cantidad * d.PrecioUnitario) from PedidoDetalle d where d.PedidoId = p.Id and d.Anulado = 0), 0.0) as Total
		from Pedidos p where p.ClienteId in (?) and p.Estado <> ? and p.Fecha >= ? and p.Fecha < ?`,
		db.In(ids), PedidoAnulado, desde, hasta)
	if err != nil {
		return nil, err
	}
	for _, p := range pedidos {
		l := zona.ALocal(p.Fecha)
		clave := visitaClave{p.ClienteID, time.Date(l.Year(), l.Month(), l.Day(), 0, 0, 0, 0, time.UTC)}
		if previo, ok := porClave[clave]; !ok || p.ID > previo.ID {
			porClave[clave] = p
		}
	}
	return porClave, nil
}

// visitaVendedoresPorRuta es quién tiene cada ruta a cargo (puede ser más de uno), para rotular la visita.
func visitaVendedoresPorRuta(ctx context.Context) (map[int64]string, error) {
	filas, err := db.Select[struct {
		RutaID int64  `db:"RutaId"`
		Nombre string `db:"Nombre"`
	}](ctx, "select ur.RutaId, u.Nombre from UsuarioRutas ur join Usuarios u on u.Id = ur.UsuarioId where u.Activo = 1")
	if err != nil {
		return nil, err
	}
	nombres := map[int64][]string{}
	for _, f := range filas {
		nombres[f.RutaID] = append(nombres[f.RutaID], f.Nombre)
	}
	cultura := collate.New(language.Spanish)
	porRuta := make(map[int64]string, len(nombres))
	for ruta, n := range nombres {
		sort.SliceStable(n, func(i, j int) bool { return cultura.CompareString(n[i], n[j]) < 0 })
		porRuta[ruta] = strings.Join(n, ", ")
	}
	return porRuta, nil
}

// visitaRiesgos es el estado de cada cliente por su caída de compras y su próximo contacto, lo mismo que ve Clientes
// con caída. Solo para quien puede abrir ese reporte (la lista de visitas no es la puerta de atrás al CRM); si el
// cálculo falla, las visitas salen igual, sin estado.
func visitaRiesgos(ctx context.Context) map[int64]CaidaFila {
	u := models.UsuarioActual(ctx)
	if u == nil {
		return nil
	}
	if puede, err := permisos.Puede(ctx, u.ID, "crm.caida", permisos.Ver); err != nil || !puede {
		return nil
	}
	caida, err := CaidaDeClientes(ctx, CaidaConsulta{})
	if err != nil {
		return nil
	}
	riesgos := make(map[int64]CaidaFila, len(caida.Items))
	for _, f := range caida.Items {
		riesgos[f.ID] = f
	}
	return riesgos
}
