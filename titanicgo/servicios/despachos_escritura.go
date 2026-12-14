package servicios

import (
	"context"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/support/errores"
	"app/support/net"
	"app/support/zona"
	"app/tiemporeal"
)

// DespachoDatos es lo que se carga en un camión para un día: las rutas, el vehículo, el conductor y los pedidos.
type DespachoDatos struct {
	Fecha        *net.Fecha `json:"fecha"`
	PedidosDesde *net.Fecha `json:"pedidosDesde"`
	PedidosHasta *net.Fecha `json:"pedidosHasta"`
	RutaIDs      []int64    `json:"rutaIds"`
	DiaVisita    *string    `json:"diaVisita"`
	// RutaID es para quien aún manda una sola ruta: se toma como la única de RutaIDs.
	RutaID      int64   `json:"rutaId"`
	VehiculoID  int64   `json:"vehiculoId"`
	ConductorID int64   `json:"conductorId"`
	Observacion *string `json:"observacion"`
	PedidoIDs   []int64 `json:"pedidoIds"`
}

// rutas son las del pedido, sin repetir y en el orden en que llegaron.
func (d DespachoDatos) rutas() []int64 {
	rutas := []int64{}
	for _, id := range d.RutaIDs {
		if id > 0 && !slices.Contains(rutas, id) {
			rutas = append(rutas, id)
		}
	}
	if len(rutas) == 0 && d.RutaID > 0 {
		rutas = append(rutas, d.RutaID)
	}
	return rutas
}

var despachoDiasValidos = []string{"LUNES", "MARTES", "MIERCOLES", "JUEVES", "VIERNES", "SABADO", "DOMINGO"}

func despachoValidar(ctx context.Context, d DespachoDatos) error {
	if d.PedidosDesde != nil && d.PedidosHasta != nil && despachoDia(d.PedidosDesde.Time).After(despachoDia(d.PedidosHasta.Time)) {
		return errores.Invalido("%s", `El "desde" de los pedidos no puede ser después del "hasta".`)
	}
	// Un despacho trabaja un día de visita: si viene, tiene que ser un día de verdad.
	if dia := clienteNormalizarDia(d.DiaVisita); dia != nil && !slices.Contains(despachoDiasValidos, *dia) {
		return errores.Invalido("'%s' no es un día de visita", *d.DiaVisita)
	}
	rutas := d.rutas()
	if len(rutas) == 0 {
		return errores.Invalido("Elige al menos una ruta")
	}
	existentes, err := db.SelectOne[int](ctx, "select count(*) from Rutas where Id in (?)", db.In(rutas))
	if err != nil {
		return err
	}
	if existentes != len(rutas) {
		return errores.Invalido("Alguna de las rutas elegidas no existe")
	}
	vehiculos, err := db.Select[models.Vehiculo](ctx, "select * from Vehiculos where Id = ?", d.VehiculoID)
	if err != nil {
		return err
	}
	if len(vehiculos) == 0 {
		return errores.Invalido("Elige el vehículo")
	}
	if !vehiculos[0].Activo {
		return errores.Invalido("El vehículo %s está desactivado", vehiculos[0].Placa)
	}
	conductores, err := db.Select[models.Conductor](ctx, "select * from Conductores where Id = ?", d.ConductorID)
	if err != nil {
		return err
	}
	if len(conductores) == 0 {
		return errores.Invalido("Elige el conductor")
	}
	if !conductores[0].Activo {
		return errores.Invalido("%s está desactivado", conductores[0].Nombre)
	}
	return nil
}

// despachoPedidosValidos son los pedidos que de verdad se pueden cargar. Se comprueba contra la base y no se confía
// en lo que llegó: entre que la pantalla listó los disponibles y se guardó, otro pudo cargar el mismo pedido.
func despachoPedidosValidos(ctx context.Context, d DespachoDatos, despachoID *int64) ([]int64, error) {
	pedidos := []int64{}
	for _, id := range d.PedidoIDs {
		if !slices.Contains(pedidos, id) {
			pedidos = append(pedidos, id)
		}
	}
	if len(pedidos) == 0 {
		return pedidos, nil
	}
	disponibles, err := PedidosDisponiblesDespacho(ctx, d.rutas(), despachoID, d.DiaVisita)
	if err != nil {
		return nil, err
	}
	validos := map[int64]bool{}
	for _, p := range disponibles {
		validos[p.PedidoID] = true
	}
	// Los que ya son de este despacho y siguen siendo suyos: entran igual.
	if despachoID != nil {
		propios, err := db.Select[int64](ctx, "select PedidoId from DespachoDetalles where DespachoId = ?", *despachoID)
		if err != nil {
			return nil, err
		}
		for _, p := range propios {
			validos[p] = true
		}
	}
	for _, p := range pedidos {
		if !validos[p] {
			return nil, errores.Invalido("Alguno de los pedidos ya no está disponible: puede que otro despacho lo haya tomado.")
		}
	}
	return pedidos, nil
}

func despachoSiguienteNumero(ctx context.Context) (string, error) {
	ultimos, err := db.Select[string](ctx, "select Numero from Despachos order by Id desc limit 1 for update")
	if err != nil {
		return "", err
	}
	correlativo := 1
	if len(ultimos) > 0 {
		partes := strings.Split(ultimos[0], "-")
		if n, err := strconv.ParseInt(strings.TrimSpace(partes[len(partes)-1]), 10, 32); err == nil {
			correlativo = int(n) + 1
		}
	}
	return fmt.Sprintf("DP-%04d", correlativo), nil
}

func despachoLimpiar(texto *string) *string {
	if texto == nil || strings.TrimSpace(*texto) == "" {
		return nil
	}
	limpio := strings.TrimSpace(*texto)
	return &limpio
}

func despachoFechaDia(f *net.Fecha) *net.Fecha {
	if f == nil {
		return nil
	}
	return &net.Fecha{Time: despachoDia(f.Time)}
}

func despachoUsuario(ctx context.Context) *int64 {
	if u := models.UsuarioActual(ctx); u != nil {
		id := u.ID
		return &id
	}
	return nil
}

func CrearDespacho(ctx context.Context, d DespachoDatos) (DespachoRespuesta, error) {
	if err := despachoValidar(ctx, d); err != nil {
		return DespachoRespuesta{}, err
	}
	rutas := d.rutas()
	var despacho models.Despacho
	err := db.Transaction(ctx, func(ctx context.Context) error {
		numero, err := despachoSiguienteNumero(ctx)
		if err != nil {
			return err
		}
		pedidos, err := despachoPedidosValidos(ctx, d, nil)
		if err != nil {
			return err
		}
		// Hoy es el de Perú: de noche, la fecha en UTC ya es la de mañana.
		fecha := zona.Hoy()
		if d.Fecha != nil {
			fecha = despachoDia(d.Fecha.Time)
		}
		despacho = models.Despacho{Numero: numero, Fecha: net.Fecha{Time: fecha},
			PedidosDesde: despachoFechaDia(d.PedidosDesde), PedidosHasta: despachoFechaDia(d.PedidosHasta),
			DiaVisita: clienteNormalizarDia(d.DiaVisita), RutaId: rutas[0], VehiculoId: d.VehiculoID,
			ConductorId: d.ConductorID, Estado: DespachoArmado, Observacion: despachoLimpiar(d.Observacion),
			UsuarioId: despachoUsuario(ctx), FechaCreacion: net.Ahora()}
		if err := model.Create(ctx, &despacho); err != nil {
			return err
		}
		for _, r := range rutas {
			if err := model.Create(ctx, &models.DespachoRuta{DespachoId: despacho.ID, RutaId: r}); err != nil {
				return err
			}
		}
		for _, p := range pedidos {
			if err := model.Create(ctx, &models.DespachoDetalle{DespachoId: despacho.ID, PedidoId: p}); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return DespachoRespuesta{}, err
	}
	return despachoAvisar(ctx, despacho.ID, "creado")
}

func EditarDespacho(ctx context.Context, id int64, d DespachoDatos) (DespachoRespuesta, error) {
	if err := despachoValidar(ctx, d); err != nil {
		return DespachoRespuesta{}, err
	}
	err := db.Transaction(ctx, func(ctx context.Context) error {
		despacho, err := despachoBloquear(ctx, id)
		if err != nil {
			return err
		}
		if despacho.Estado == DespachoAnulado {
			return errores.Invalido("Este despacho está anulado.")
		}
		rutas := d.rutas()
		if d.Fecha != nil {
			despacho.Fecha = net.Fecha{Time: despachoDia(d.Fecha.Time)}
		}
		despacho.PedidosDesde = despachoFechaDia(d.PedidosDesde)
		despacho.PedidosHasta = despachoFechaDia(d.PedidosHasta)
		despacho.DiaVisita = clienteNormalizarDia(d.DiaVisita)
		despacho.RutaId = rutas[0]
		despacho.VehiculoId = d.VehiculoID
		despacho.ConductorId = d.ConductorID
		despacho.Observacion = despachoLimpiar(d.Observacion)

		validos, err := despachoPedidosValidos(ctx, d, &id)
		if err != nil {
			return err
		}
		// Un pedido ya entregado no se saca del camión: la venta quedaría sin decir en qué reparto salió.
		entregados, err := db.Select[int64](ctx, `select x.PedidoId from DespachoDetalles x where x.DespachoId = ?
			and exists (select 1 from NotasVenta nv where nv.PedidoId = x.PedidoId and nv.Estado <> ?)`, id, models.NotaVentaAnulada)
		if err != nil {
			return err
		}
		for _, p := range entregados {
			if !slices.Contains(validos, p) {
				return errores.Invalido("No puedes quitar del despacho un pedido que ya se entregó y facturó.")
			}
		}

		if err := model.Save(ctx, &despacho); err != nil {
			return err
		}
		// Las rutas se sincronizan: se quitan las que ya no van y se agregan las nuevas.
		actualesRutas, err := db.Select[models.DespachoRuta](ctx, "select * from DespachoRutas where DespachoId = ? order by Id", id)
		if err != nil {
			return err
		}
		for i := range actualesRutas {
			if !slices.Contains(rutas, actualesRutas[i].RutaId) {
				if err := model.Delete(ctx, &actualesRutas[i]); err != nil {
					return err
				}
			}
		}
		for _, r := range rutas {
			if !slices.ContainsFunc(actualesRutas, func(x models.DespachoRuta) bool { return x.RutaId == r }) {
				if err := model.Create(ctx, &models.DespachoRuta{DespachoId: id, RutaId: r}); err != nil {
					return err
				}
			}
		}
		actuales, err := db.Select[models.DespachoDetalle](ctx, "select * from DespachoDetalles where DespachoId = ? order by Id", id)
		if err != nil {
			return err
		}
		for i := range actuales {
			if !slices.Contains(validos, actuales[i].PedidoId) {
				if err := model.Delete(ctx, &actuales[i]); err != nil {
					return err
				}
			}
		}
		for _, p := range validos {
			if !slices.ContainsFunc(actuales, func(x models.DespachoDetalle) bool { return x.PedidoId == p }) {
				if err := model.Create(ctx, &models.DespachoDetalle{DespachoId: id, PedidoId: p}); err != nil {
					return err
				}
			}
		}
		return nil
	})
	if err != nil {
		return DespachoRespuesta{}, err
	}
	return despachoAvisar(ctx, id, "actualizado")
}

func AnularDespacho(ctx context.Context, id int64) (DespachoRespuesta, error) {
	err := db.Transaction(ctx, func(ctx context.Context) error {
		despacho, err := despachoBloquear(ctx, id)
		if err != nil {
			return err
		}
		if despacho.Estado == DespachoAnulado {
			return errores.Invalido("Este despacho ya está anulado.")
		}
		// Con algo ya entregado, anularlo borraría el rastro de por dónde salió esa mercadería.
		entregados, err := db.SelectOne[int](ctx, `select count(*) from DespachoDetalles x where x.DespachoId = ?
			and exists (select 1 from NotasVenta nv where nv.PedidoId = x.PedidoId and nv.Estado <> ?)`, id, models.NotaVentaAnulada)
		if err != nil {
			return err
		}
		if entregados > 0 {
			return errores.Invalido("Este despacho ya tiene entregas facturadas: no se puede anular.")
		}
		despacho.Estado = DespachoAnulado
		return model.Save(ctx, &despacho)
	})
	if err != nil {
		return DespachoRespuesta{}, err
	}
	return despachoAvisar(ctx, id, "anulado")
}

func despachoBloquear(ctx context.Context, id int64) (models.Despacho, error) {
	filas, err := db.Select[models.Despacho](ctx, "select * from Despachos where Id = ? for update", id)
	if err != nil {
		return models.Despacho{}, err
	}
	if len(filas) == 0 {
		return models.Despacho{}, errores.NoEncontrado("No existe el despacho %d", id)
	}
	return filas[0], nil
}

// despachoAvisar es el despacho como quedó (sin las novedades, igual que .NET al guardar) y el aviso en tiempo real.
func despachoAvisar(ctx context.Context, id int64, accion string) (DespachoRespuesta, error) {
	lista, err := despachosCompletos(ctx, []int64{id}, false)
	if err != nil {
		return DespachoRespuesta{}, err
	}
	if len(lista) == 0 {
		return DespachoRespuesta{}, errores.NoEncontrado("No existe el despacho %d", id)
	}
	tiemporeal.Avisar("despachos", accion, lista[0])
	return lista[0], nil
}
