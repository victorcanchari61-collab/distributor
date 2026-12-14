package servicios

import (
	"context"
	"time"

	"go.laravel.com/db"

	"app/models"
	"app/permisos"
	"app/support/net"
	"app/support/zona"
)

type TableroDiaPedidos struct {
	Fecha       net.Fecha `json:"fecha"`
	Pendientes  int       `json:"pendientes"`
	Confirmados int       `json:"confirmados"`
	Anulados    int       `json:"anulados"`
}

type TableroReparto struct {
	Desde              net.Fecha           `json:"desde"`
	Hasta              net.Fecha           `json:"hasta"`
	SoloPropio         bool                `json:"soloPropio"`
	Serie              []TableroDiaPedidos `json:"serie"`
	PorEstado          []TableroItem       `json:"porEstado"`
	Embudo             []TableroItem       `json:"embudo"`
	NovedadesPorMotivo *[]TableroItem      `json:"novedadesPorMotivo"`
	ImporteNovedades   net.Decimal         `json:"importeNovedades"`
	EntregaCompleta    *net.Decimal        `json:"entregaCompleta"`
}

func TableroDeReparto(ctx context.Context, desde, hasta *time.Time) (TableroReparto, error) {
	periodo, err := TableroRango(desde, hasta)
	if err != nil {
		return TableroReparto{}, err
	}
	primero, ultimo := periodo.Primero, periodo.Ultimo
	alcance, err := tableroAlcanceDe(ctx, "fact.pedidos")
	if err != nil {
		return TableroReparto{}, err
	}
	filtro, filtroArgs := alcance.condicion("p")
	inicio, fin := zona.AUtc(primero), zona.AUtc(ultimo.AddDate(0, 0, 1))

	// ConNovedad: salió con faltantes o recortes (alguna novedad vigente lo dice). Cobrado: la venta vigente
	// quedó totalmente cobrada.
	type pedido struct {
		Fecha      time.Time `db:"Fecha"`
		Estado     string    `db:"Estado"`
		ConNovedad bool      `db:"ConNovedad"`
		Cobrado    bool      `db:"Cobrado"`
	}
	pedidos, err := db.Select[pedido](ctx, `select p.Fecha, p.Estado,
		exists(select 1 from NovedadesEntrega nv where nv.PedidoId = p.Id and nv.Estado <> 'ANULADA') as ConNovedad,
		exists(select 1 from NotasVenta v where v.PedidoId = p.Id and v.Estado = 'CONFIRMADA'
			and coalesce((select sum(x.Monto) from PagoVenta x where x.NotaVentaId = v.Id and not x.Anulado), 0.0)
				>= coalesce((select sum(d.Cantidad * d.PrecioUnitario) from NotaVentaDetalle d
					where d.NotaVentaId = v.Id and not d.Anulado), 0.0)) as Cobrado
		from Pedidos p
		left join Clientes cl on cl.Id = p.ClienteId
		where p.Fecha >= ? and p.Fecha < ?`+filtro, append([]any{inicio, fin}, filtroArgs...)...)
	if err != nil {
		return TableroReparto{}, err
	}

	dias := tableroDias(primero, ultimo) + 1
	serie := make([]TableroDiaPedidos, dias)
	for i := range serie {
		dia := primero.AddDate(0, 0, i)
		s := TableroDiaPedidos{Fecha: periodo.Fecha(dia)}
		for _, p := range pedidos {
			if !TableroDiaDe(p.Fecha).Equal(dia) {
				continue
			}
			switch p.Estado {
			case PedidoPendiente:
				s.Pendientes++
			case PedidoConfirmado:
				s.Confirmados++
			case PedidoAnulado:
				s.Anulados++
			}
		}
		serie[i] = s
	}

	vigentes, confirmados, pendientes, anulados, completos, cobrados := 0, 0, 0, 0, 0, 0
	for _, p := range pedidos {
		switch p.Estado {
		case PedidoPendiente:
			pendientes++
		case PedidoConfirmado:
			confirmados++
			if !p.ConNovedad {
				completos++
			}
			if p.Cobrado {
				cobrados++
			}
		case PedidoAnulado:
			anulados++
		}
		if p.Estado != PedidoAnulado {
			vigentes++
		}
	}
	cuenta := func(nombre string, n int) TableroItem {
		return TableroItem{Nombre: nombre, Valor: net.DeEntero(int64(n))}
	}

	r := TableroReparto{
		Desde:      periodo.Desde(),
		Hasta:      periodo.Hasta(),
		SoloPropio: alcance.restringe(),
		Serie:      serie,
		PorEstado: []TableroItem{cuenta("Pendientes", pendientes), cuenta("Convertidos a venta", confirmados),
			cuenta("Anulados", anulados)},
		Embudo: []TableroItem{cuenta("Pedidos tomados", vigentes), cuenta("Convertidos a venta", confirmados),
			cuenta("Entregados completos", completos), cuenta("Cobrados del todo", cobrados)},
		ImporteNovedades: tableroCero(),
	}
	if confirmados > 0 {
		e := tableroPorciento(net.DeEntero(int64(completos)), net.DeEntero(int64(confirmados)))
		r.EntregaCompleta = &e
	}

	// Las novedades tienen su propio permiso: quien ve pedidos no necesariamente ve por qué se recortaron.
	u := models.UsuarioActual(ctx)
	if u == nil {
		return r, nil
	}
	puede, err := permisos.Puede(ctx, u.ID, "tms.novedades", permisos.Ver)
	if err != nil || !puede {
		return r, err
	}
	novedades, err := db.Select[tableroMovimiento](ctx, `select n.Fecha, n.Importe as Monto,
		coalesce(m.Nombre, 'Sin motivo') as Metodo, null as Usuario, false as Credito
		from NovedadesEntrega n left join MotivosNovedad m on m.Id = n.MotivoId
		where n.Estado <> 'ANULADA' and n.Fecha >= ? and n.Fecha < ?`, inicio, fin)
	if err != nil {
		return TableroReparto{}, err
	}
	// Sin el permiso queda en null (no en una lista vacía): así el panel sabe que no puede verlas.
	porMotivo := tableroItemsPor(novedades, func(n tableroMovimiento) string { return n.Metodo })
	r.NovedadesPorMotivo = &porMotivo
	r.ImporteNovedades = tableroR2(tableroSumar(novedades, tableroMonto))
	return r, nil
}
