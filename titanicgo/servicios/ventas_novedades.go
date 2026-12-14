package servicios

import (
	"bytes"
	"context"
	"encoding/json"
	"sort"
	"strconv"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/support/errores"
	"app/support/net"
	"app/tiemporeal"
)

// Las novedades de entrega que nacen de Ventas (la parte de NovedadService que usa VentasService) y el
// historial de ediciones de un pedido o una nota.

type ventaAvisoNovedad struct {
	PedidoID   int64  `json:"pedidoId"`
	DespachoID *int64 `json:"despachoId"`
}

// ventaDespachoVigente es el camión en el que va el pedido ahora: el despacho armado más reciente que lo lleva.
func ventaDespachoVigente(ctx context.Context, pedidoID int64) (*int64, error) {
	ids, err := db.Select[int64](ctx, `select d.Id from Despachos d where d.Estado = ?
		and exists (select 1 from DespachoDetalles x where x.DespachoId = d.Id and x.PedidoId = ?)
		order by d.Id desc limit 1`, ventaDespachoArmado, pedidoID)
	if err != nil || len(ids) == 0 {
		return nil, err
	}
	return &ids[0], nil
}

// ventaEstadoInicial: si la mercadería tiene que volver, queda pendiente de que el encargado la cuente.
func ventaEstadoInicial(m models.MotivoNovedad) string {
	if m.RegresaAlAlmacen {
		return NovedadPendiente
	}
	return NovedadSinRetorno
}

func ventaRegistrarLineas(ctx context.Context, pedidoID, notaVentaID int64, cambios []ventaCambioEntrega,
	motivos map[int64]models.MotivoNovedad, usuarioID *int64) error {
	if len(cambios) == 0 {
		return nil
	}
	despachoID, err := ventaDespachoVigente(ctx, pedidoID)
	if err != nil {
		return err
	}
	ahora := net.Ahora()
	for _, c := range cambios {
		lineaID, notaID := c.linea.ID, notaVentaID
		n := models.NovedadEntrega{Tipo: NovedadTipoLinea, PedidoId: pedidoID, PedidoDetalleId: &lineaID,
			NotaVentaId: &notaID, DespachoId: despachoID, ProductoId: c.linea.ProductoId,
			PresentacionId: c.linea.PresentacionId, CantidadPedida: c.linea.Cantidad, CantidadEntregada: c.entregada,
			Importe: c.importe, MotivoId: c.motivoID, Observacion: limpiar(c.observacion), UsuarioId: usuarioID,
			Fecha: ahora, Estado: ventaEstadoInicial(motivos[c.motivoID])}
		if err := model.Create(ctx, &n); err != nil {
			return err
		}
	}
	return db.AfterCommit(ctx, func(context.Context) error {
		tiemporeal.Avisar("novedades", "registradas", ventaAvisoNovedad{pedidoID, despachoID})
		return nil
	})
}

func ventaRegistrarNoEntregado(ctx context.Context, v VentaPedido, motivo models.MotivoNovedad, observacion *string, usuarioID *int64) error {
	despachoID, err := ventaDespachoVigente(ctx, v.Pedido.ID)
	if err != nil {
		return err
	}
	// Una sola marca por pedido y camión: dos toques seguidos no deben duplicar lo que hay que revisar.
	marcadas, err := db.SelectOne[int](ctx, `select count(*) from NovedadesEntrega where PedidoId = ? and Tipo = ?
		and Estado <> ? and DespachoId <=> ?`, v.Pedido.ID, NovedadTipoPedido, NovedadAnulada, despachoID)
	if err != nil {
		return err
	}
	if marcadas > 0 {
		return errores.Conflicto("Este pedido ya está marcado como no entregado.")
	}
	var lineas []models.PedidoDetalle
	for _, d := range v.Detalle {
		if !d.Anulado {
			lineas = append(lineas, d)
		}
	}
	if len(lineas) == 0 {
		return errores.Invalido("Este pedido no tiene productos.")
	}
	ahora := net.Ahora()
	for _, l := range lineas {
		lineaID := l.ID
		n := models.NovedadEntrega{Tipo: NovedadTipoPedido, PedidoId: v.Pedido.ID, PedidoDetalleId: &lineaID,
			DespachoId: despachoID, ProductoId: l.ProductoId, PresentacionId: l.PresentacionId,
			CantidadPedida: l.Cantidad, CantidadEntregada: ventaCero(),
			Importe: l.CantidadPresentacion.Por(l.PrecioPresentacion).Redondear(2), MotivoId: motivo.ID,
			Observacion: limpiar(observacion), UsuarioId: usuarioID, Fecha: ahora, Estado: ventaEstadoInicial(motivo)}
		if err := model.Create(ctx, &n); err != nil {
			return err
		}
	}
	return db.AfterCommit(ctx, func(context.Context) error {
		tiemporeal.Avisar("novedades", "noEntregado", ventaAvisoNovedad{v.Pedido.ID, despachoID})
		return nil
	})
}

func ventaDeshacerNoEntregado(ctx context.Context, pedidoID int64) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		marcas, err := db.Select[models.NovedadEntrega](ctx, `select * from NovedadesEntrega where PedidoId = ? and Tipo = ?
			and Estado <> ? order by Id`, pedidoID, NovedadTipoPedido, NovedadAnulada)
		if err != nil {
			return err
		}
		if len(marcas) == 0 {
			return errores.Invalido("Este pedido no está marcado como no entregado.")
		}
		// Ya contada por el encargado: deshacerla borraría un rastro que alguien revisó.
		for _, m := range marcas {
			if m.Estado == NovedadRecibida || m.Estado == NovedadFaltante {
				return errores.Invalido("El encargado ya revisó esa mercadería: no se puede quitar la marca.")
			}
		}
		for i := range marcas {
			marcas[i].Estado = NovedadAnulada
			if err := model.Save(ctx, &marcas[i]); err != nil {
				return err
			}
		}
		return db.AfterCommit(ctx, func(context.Context) error {
			tiemporeal.Avisar("novedades", "noEntregadoQuitado", struct {
				PedidoID int64 `json:"pedidoId"`
			}{pedidoID})
			return nil
		})
	})
}

// ventaAnularNovedades deja sin efecto lo que sigue abierto (pendiente o sin retorno). Lo que el encargado ya
// contó se respeta: ahí hubo una revisión de verdad.
func ventaAnularNovedades(ctx context.Context, donde string, args ...any) error {
	abiertas, err := db.Select[models.NovedadEntrega](ctx, "select * from NovedadesEntrega where "+donde+
		" and Estado in (?, ?) order by Id", append(args, NovedadPendiente, NovedadSinRetorno)...)
	if err != nil {
		return err
	}
	for i := range abiertas {
		abiertas[i].Estado = NovedadAnulada
		if err := model.Save(ctx, &abiertas[i]); err != nil {
			return err
		}
	}
	return nil
}

// ------------------------------------------------------------------ Historial

// AuditoriaRespuesta es un registro de la bitácora (AuditoriaResponse). Los valores se devuelven tal como se
// guardaron, en el mismo orden.
type AuditoriaRespuesta struct {
	ID                int64         `json:"id"`
	Fecha             net.Fecha     `json:"fecha"`
	UsuarioID         *int64        `json:"usuarioId"`
	Usuario           string        `json:"usuario"`
	Entidad           string        `json:"entidad"`
	EntidadID         string        `json:"entidadId"`
	Accion            string        `json:"accion"`
	ValoresAnteriores *ventaValores `json:"valoresAnteriores"`
	ValoresNuevos     *ventaValores `json:"valoresNuevos"`
	Descripcion       *string       `json:"descripcion"`
}

// ventaValores es un objeto JSON que conserva el orden de sus claves (el Dictionary de .NET).
type ventaValores struct {
	claves  []string
	valores map[string]json.RawMessage
}

func ventaLeerValores(texto *string) *ventaValores {
	if texto == nil || len(bytes.TrimSpace([]byte(*texto))) == 0 {
		return nil
	}
	v := &ventaValores{valores: map[string]json.RawMessage{}}
	dec := json.NewDecoder(bytes.NewReader([]byte(*texto)))
	if t, err := dec.Token(); err != nil || t != json.Delim('{') {
		return nil
	}
	for dec.More() {
		t, err := dec.Token()
		if err != nil {
			return nil
		}
		clave, _ := t.(string)
		var valor json.RawMessage
		if err := dec.Decode(&valor); err != nil {
			return nil
		}
		v.poner(clave, valor)
	}
	return v
}

func (v *ventaValores) poner(clave string, valor json.RawMessage) {
	if _, ya := v.valores[clave]; !ya {
		v.claves = append(v.claves, clave)
	}
	v.valores[clave] = valor
}

func (v *ventaValores) MarshalJSON() ([]byte, error) {
	var b bytes.Buffer
	b.WriteByte('{')
	for i, clave := range v.claves {
		if i > 0 {
			b.WriteByte(',')
		}
		k, _ := json.Marshal(clave)
		b.Write(k)
		b.WriteByte(':')
		b.Write(v.valores[clave])
	}
	b.WriteByte('}')
	return b.Bytes(), nil
}

type ventaAuditoriaFila struct {
	ID                int64     `db:"Id"`
	Fecha             net.Fecha `db:"Fecha"`
	UsuarioID         *int64    `db:"UsuarioId"`
	Usuario           *string   `db:"Usuario"`
	Entidad           string    `db:"Entidad"`
	EntidadID         string    `db:"EntidadId"`
	Accion            string    `db:"Accion"`
	ValoresAnteriores *string   `db:"ValoresAnteriores"`
	ValoresNuevos     *string   `db:"ValoresNuevos"`
}

type ventaLineaHistorial struct {
	producto string
	cantidad net.Decimal
}

// ventaHistorial es lo que se le cambió a los productos del documento después de crearlo: solo las ediciones
// de sus líneas, con el nombre del producto. Una línea anulada se muestra como si pasara de N a 0.
func ventaHistorial(ctx context.Context, entidadLinea string, lineas map[int64]ventaLineaHistorial) ([]AuditoriaRespuesta, error) {
	resultado := []AuditoriaRespuesta{}
	if len(lineas) == 0 {
		return resultado, nil
	}
	ids := make([]string, 0, len(lineas))
	for id := range lineas {
		ids = append(ids, strconv.FormatInt(id, 10))
	}
	filas, err := db.Select[ventaAuditoriaFila](ctx, `select a.Id, a.Fecha, a.UsuarioId, u.Nombre as Usuario, a.Entidad,
		a.EntidadId, a.Accion, a.ValoresAnteriores, a.ValoresNuevos from Auditoria a left join Usuarios u on u.Id = a.UsuarioId
		where a.Entidad = ? and a.EntidadId in (?) and a.Accion = 'ACTUALIZADO'`, entidadLinea, db.In(ids))
	if err != nil {
		return nil, err
	}
	for _, f := range filas {
		r := AuditoriaRespuesta{ID: f.ID, Fecha: f.Fecha, UsuarioID: f.UsuarioID, Usuario: "Sistema", Entidad: f.Entidad,
			EntidadID: f.EntidadID, Accion: f.Accion, ValoresAnteriores: ventaLeerValores(f.ValoresAnteriores),
			ValoresNuevos: ventaLeerValores(f.ValoresNuevos)}
		if f.Usuario != nil {
			r.Usuario = *f.Usuario
		}
		lineaID, err := strconv.ParseInt(f.EntidadID, 10, 64)
		if linea, ok := lineas[lineaID]; err == nil && ok {
			producto := linea.producto
			r.Descripcion = &producto
			if r.ValoresNuevos != nil && ventaEsVerdadero(r.ValoresNuevos.valores["Anulado"]) {
				if r.ValoresAnteriores == nil {
					r.ValoresAnteriores = &ventaValores{valores: map[string]json.RawMessage{}}
				}
				r.ValoresNuevos.poner("CantidadPresentacion", json.RawMessage("0"))
				r.ValoresAnteriores.poner("CantidadPresentacion", json.RawMessage(linea.cantidad.String()))
			}
		}
		resultado = append(resultado, r)
	}
	sort.SliceStable(resultado, func(i, j int) bool {
		if !resultado[i].Fecha.Equal(resultado[j].Fecha.Time) {
			return resultado[i].Fecha.After(resultado[j].Fecha.Time)
		}
		return resultado[i].ID > resultado[j].ID
	})
	return resultado, nil
}

func ventaEsVerdadero(valor json.RawMessage) bool {
	switch string(bytes.TrimSpace(valor)) {
	case "true", `"true"`, `"True"`, `"TRUE"`:
		return true
	}
	return false
}

func HistorialPedido(ctx context.Context, id int64) ([]AuditoriaRespuesta, error) {
	if _, err := ventaCargarPedido(ctx, id); err != nil {
		return nil, err
	}
	pedidos, err := ventaPedidos(ctx, "p.Id = ?", []any{id}, false)
	if err != nil || len(pedidos) == 0 {
		return nil, err
	}
	lineas := map[int64]ventaLineaHistorial{}
	for _, l := range pedidos[0].Detalle {
		lineas[l.ID] = ventaLineaHistorial{l.Producto, l.CantidadPresentacion}
	}
	return ventaHistorial(ctx, "PedidoDetalle", lineas)
}

func HistorialNotaVenta(ctx context.Context, id int64) ([]AuditoriaRespuesta, error) {
	nota, err := ventaNotaRespuesta(ctx, id, false)
	if err != nil {
		return nil, err
	}
	lineas := map[int64]ventaLineaHistorial{}
	for _, l := range nota.Detalle {
		lineas[l.ID] = ventaLineaHistorial{l.Producto, l.CantidadPresentacion}
	}
	return ventaHistorial(ctx, "NotaVentaDetalle", lineas)
}
