package servicios

import (
	"context"
	"fmt"
	"math/big"
	"slices"
	"strconv"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/models"
	"app/permisos"
	"app/support/errores"
	"app/support/net"
	"app/tiemporeal"
)

type LineaSolicitudCompraDatos struct {
	ProductoID     int64       `json:"productoId"`
	PresentacionID *int64      `json:"presentacionId"`
	Cantidad       net.Decimal `json:"cantidad"`
	Nota           *string     `json:"nota"`
}

type SolicitudCompraDatos struct {
	AlmacenID   int64                       `json:"almacenId"`
	Urgencia    *string                     `json:"urgencia"`
	Observacion *string                     `json:"observacion"`
	Enviar      bool                        `json:"enviar"`
	Detalle     []LineaSolicitudCompraDatos `json:"detalle"`
}

type RechazoSolicitudCompra struct {
	Motivo *string `json:"motivo"`
}

type OrdenDeSolicitud struct {
	ID     int64  `json:"id"`
	Numero string `json:"numero"`
	Estado string `json:"estado"`
}

type SolicitudCompraFila struct {
	ID             int64              `json:"id"`
	Numero         string             `json:"numero"`
	Fecha          net.Fecha          `json:"fecha"`
	AlmacenID      int64              `json:"almacenId"`
	Almacen        string             `json:"almacen"`
	Urgencia       string             `json:"urgencia"`
	Estado         string             `json:"estado"`
	Observacion    *string            `json:"observacion"`
	MotivoRechazo  *string            `json:"motivoRechazo"`
	FechaRespuesta *net.Fecha         `json:"fechaRespuesta"`
	UsuarioID      *int64             `json:"usuarioId"`
	Solicitante    *string            `json:"solicitante"`
	Lineas         int                `json:"lineas"`
	Ordenes        []OrdenDeSolicitud `json:"ordenes"`
}

type LineaSolicitudCompra struct {
	ID                   int64        `json:"id"`
	ProductoID           int64        `json:"productoId"`
	Codigo               string       `json:"codigo"`
	Producto             string       `json:"producto"`
	UnidadBase           string       `json:"unidadBase"`
	PresentacionID       *int64       `json:"presentacionId"`
	Presentacion         *string      `json:"presentacion"`
	Factor               net.Decimal  `json:"factor"`
	CantidadPresentacion net.Decimal  `json:"cantidadPresentacion"`
	Cantidad             net.Decimal  `json:"cantidad"`
	Nota                 *string      `json:"nota"`
	CostoSugerido        *net.Decimal `json:"costoSugerido"`
}

// SolicitudCompraRespuesta lleva el detalle primero: .NET escribe la propiedad de la clase derivada antes que
// las heredadas de la fila.
type SolicitudCompraRespuesta struct {
	Detalle []LineaSolicitudCompra `json:"detalle"`
	SolicitudCompraFila
}

type SugerenciaSolicitud struct {
	ProductoID       int64       `json:"productoId"`
	Codigo           string      `json:"codigo"`
	Producto         string      `json:"producto"`
	UnidadBase       string      `json:"unidadBase"`
	Stock            net.Decimal `json:"stock"`
	StockMinimo      net.Decimal `json:"stockMinimo"`
	CantidadSugerida net.Decimal `json:"cantidadSugerida"`
}

// solicitudCompraCabecera es una solicitud con el nombre de su almacén y de quien la pidió.
type solicitudCompraCabecera struct {
	models.SolicitudCompra
	AlmacenNombre *string `db:"AlmacenNombre"`
	Solicitante   *string `db:"Solicitante"`
	Lineas        int     `db:"Lineas"`
}

const solicitudCompraSelect = `select s.*, a.Nombre as AlmacenNombre, u.Nombre as Solicitante,
	(select count(*) from SolicitudCompraDetalle d where d.SolicitudCompraId = s.Id) as Lineas
	from SolicitudesCompra s
	left join Almacenes a on a.Id = s.AlmacenId
	left join Usuarios u on u.Id = s.UsuarioId`

func SolicitudesCompra(ctx context.Context, estado string) ([]SolicitudCompraFila, error) {
	uid := solicitudCompraUsuario(ctx)
	solo, err := solicitudCompraSoloDe(ctx)
	if err != nil {
		return nil, err
	}

	sql := solicitudCompraSelect + ` where (? is null or s.UsuarioId = ?) and (s.Estado <> ? or s.UsuarioId = ?)`
	args := []any{solo, solo, SolicitudCompraBorrador, uid}
	if strings.TrimSpace(estado) != "" {
		sql += " and s.Estado = ?"
		args = append(args, estado)
	}
	// Lo pendiente y lo urgente primero: es lo que Compras tiene que mirar. Los borradores propios, a continuación.
	sql += ` order by case when s.Estado = ? then 0 when s.Estado = ? then 1 else 2 end, s.Urgencia = ? desc, s.Fecha desc
		limit 500`
	args = append(args, SolicitudCompraPendiente, SolicitudCompraBorrador, solicitudCompraUrgente)

	filas, err := db.Select[solicitudCompraCabecera](ctx, sql, args...)
	if err != nil {
		return nil, err
	}
	ids := make([]int64, len(filas))
	for i, f := range filas {
		ids[i] = f.ID
	}
	ordenes, err := solicitudCompraOrdenes(ctx, ids)
	if err != nil {
		return nil, err
	}
	lista := make([]SolicitudCompraFila, len(filas))
	for i, f := range filas {
		lista[i] = solicitudCompraFilaDe(f, ordenes[f.ID])
	}
	return lista, nil
}

func SolicitudCompraPorID(ctx context.Context, id int64) (SolicitudCompraRespuesta, error) {
	s, err := solicitudCompraVisible(ctx, id)
	if err != nil {
		return SolicitudCompraRespuesta{}, err
	}
	return solicitudCompraCompleta(ctx, s)
}

func CrearSolicitudCompra(ctx context.Context, d SolicitudCompraDatos) (SolicitudCompraRespuesta, error) {
	if err := d.validar(); err != nil {
		return SolicitudCompraRespuesta{}, err
	}
	if err := solicitudCompraExigirAlmacen(ctx, d.AlmacenID); err != nil {
		return SolicitudCompraRespuesta{}, err
	}

	var id int64
	estado := SolicitudCompraBorrador
	if d.Enviar {
		estado = SolicitudCompraPendiente
	}
	err := db.Transaction(ctx, func(ctx context.Context) error {
		lineas, err := solicitudCompraLineas(ctx, d.Detalle)
		if err != nil {
			return err
		}
		numero, err := solicitudCompraSiguienteNumero(ctx)
		if err != nil {
			return err
		}
		ahora := net.Ahora()
		s := models.SolicitudCompra{Numero: numero, AlmacenId: d.AlmacenID, Fecha: ahora, FechaCreacion: ahora,
			Urgencia: solicitudCompraUrgencia(d.Urgencia), Estado: estado, Observacion: solicitudCompraLimpiar(d.Observacion),
			UsuarioId: solicitudCompraUsuario(ctx)}
		if err := model.Create(ctx, &s); err != nil {
			return err
		}
		id = s.ID
		return solicitudCompraGuardarLineas(ctx, id, lineas)
	})
	if err != nil {
		return SolicitudCompraRespuesta{}, err
	}

	creada, err := SolicitudCompraPorID(ctx, id)
	if err != nil {
		return SolicitudCompraRespuesta{}, err
	}
	// Un borrador no le importa a nadie más: solo se avisa cuando llega al administrador.
	if estado == SolicitudCompraPendiente {
		tiemporeal.Avisar("solicitudescompra", "creado", creada)
	}
	return creada, nil
}

func EditarSolicitudCompra(ctx context.Context, id int64, d SolicitudCompraDatos) (SolicitudCompraRespuesta, error) {
	if err := d.validar(); err != nil {
		return SolicitudCompraRespuesta{}, err
	}
	s, err := solicitudCompraVisible(ctx, id)
	if err != nil {
		return SolicitudCompraRespuesta{}, err
	}
	if err := solicitudCompraExigirEditable(s.SolicitudCompra, "corregir"); err != nil {
		return SolicitudCompraRespuesta{}, err
	}
	if err := solicitudCompraExigirAlmacen(ctx, d.AlmacenID); err != nil {
		return SolicitudCompraRespuesta{}, err
	}

	// Un borrador se puede guardar y enviar en el mismo paso.
	seEnvia := s.Estado == SolicitudCompraBorrador && d.Enviar
	err = db.Transaction(ctx, func(ctx context.Context) error {
		// Las líneas se reemplazan enteras: una solicitud es corta y esto evita cuadrar quién se quedó y quién no.
		anteriores, err := db.Select[models.SolicitudCompraDetalle](ctx,
			"select * from SolicitudCompraDetalle where SolicitudCompraId = ? order by Id", id)
		if err != nil {
			return err
		}
		for i := range anteriores {
			if err := model.Delete(ctx, &anteriores[i]); err != nil {
				return err
			}
		}
		lineas, err := solicitudCompraLineas(ctx, d.Detalle)
		if err != nil {
			return err
		}

		m := s.SolicitudCompra
		if seEnvia {
			m.Estado = SolicitudCompraPendiente
		}
		m.AlmacenId, m.Urgencia, m.Observacion = d.AlmacenID, solicitudCompraUrgencia(d.Urgencia), solicitudCompraLimpiar(d.Observacion)
		if err := model.Save(ctx, &m); err != nil {
			return err
		}
		return solicitudCompraGuardarLineas(ctx, id, lineas)
	})
	if err != nil {
		return SolicitudCompraRespuesta{}, err
	}

	actualizada, err := SolicitudCompraPorID(ctx, id)
	if err != nil {
		return SolicitudCompraRespuesta{}, err
	}
	if actualizada.Estado == SolicitudCompraPendiente {
		accion := "actualizado"
		if seEnvia {
			accion = "creado"
		}
		tiemporeal.Avisar("solicitudescompra", accion, actualizada)
	}
	return actualizada, nil
}

func EnviarSolicitudCompra(ctx context.Context, id int64) (SolicitudCompraRespuesta, error) {
	s, err := solicitudCompraVisible(ctx, id)
	if err != nil {
		return SolicitudCompraRespuesta{}, err
	}
	if s.Estado != SolicitudCompraBorrador {
		return SolicitudCompraRespuesta{}, errores.Invalido("La %s ya no es un borrador: está %s.", s.Numero, strings.ToLower(s.Estado))
	}
	if s.Lineas == 0 {
		return SolicitudCompraRespuesta{}, errores.Invalido("Agrega al menos un producto antes de enviarla.")
	}

	m := s.SolicitudCompra
	m.Estado = SolicitudCompraPendiente
	if err := model.Save(ctx, &m); err != nil {
		return SolicitudCompraRespuesta{}, err
	}

	enviada, err := SolicitudCompraPorID(ctx, id)
	if err != nil {
		return SolicitudCompraRespuesta{}, err
	}
	tiemporeal.Avisar("solicitudescompra", "creado", enviada)
	return enviada, nil
}

func AnularSolicitudCompra(ctx context.Context, id int64) error {
	s, err := solicitudCompraVisible(ctx, id)
	if err != nil {
		return err
	}
	if err := solicitudCompraExigirEditable(s.SolicitudCompra, "anular"); err != nil {
		return err
	}
	m := s.SolicitudCompra
	m.Estado = SolicitudCompraAnulada
	if err := model.Save(ctx, &m); err != nil {
		return err
	}
	tiemporeal.Avisar("solicitudescompra", "anulado", struct {
		ID int64 `json:"id"`
	}{id})
	return nil
}

func RechazarSolicitudCompra(ctx context.Context, id int64, d RechazoSolicitudCompra) (SolicitudCompraRespuesta, error) {
	motivo := ""
	if d.Motivo != nil {
		motivo = *d.Motivo
	}
	if err := errores.Validar(
		errores.Si(strings.TrimSpace(motivo) == "", "Escribe por qué se rechaza"),
		catalogoMaximo("Motivo", motivo, 250),
	); err != nil {
		return SolicitudCompraRespuesta{}, err
	}

	s, err := solicitudCompraVisible(ctx, id)
	if err != nil {
		return SolicitudCompraRespuesta{}, err
	}
	if s.Estado != SolicitudCompraPendiente {
		return SolicitudCompraRespuesta{}, errores.Invalido("Solo se puede rechazar una solicitud Pendiente. La %s está %s.",
			s.Numero, strings.ToLower(s.Estado))
	}

	m := s.SolicitudCompra
	limpio, ahora := strings.TrimSpace(motivo), net.Ahora()
	m.Estado, m.MotivoRechazo, m.FechaRespuesta = SolicitudCompraRechazada, &limpio, &ahora
	if err := model.Save(ctx, &m); err != nil {
		return SolicitudCompraRespuesta{}, err
	}

	rechazada, err := SolicitudCompraPorID(ctx, id)
	if err != nil {
		return SolicitudCompraRespuesta{}, err
	}
	tiemporeal.Avisar("solicitudescompra", "rechazado", rechazada)
	return rechazada, nil
}

// SugerenciasSolicitudCompra son los productos del almacén bajo su mínimo, con lo que falta para llegar al doble del
// mínimo en números enteros hacia arriba: pedir 2.3 sacos no tiene sentido.
func SugerenciasSolicitudCompra(ctx context.Context, almacenID int64) ([]SugerenciaSolicitud, error) {
	if err := solicitudCompraExigirAlmacen(ctx, almacenID); err != nil {
		return nil, err
	}
	stock, err := Stock(ctx, &almacenID)
	if err != nil {
		return nil, err
	}
	var bajos []StockRespuesta
	for _, s := range stock {
		if s.BajoMinimo && s.StockMinimo.Signo() > 0 {
			bajos = append(bajos, s)
		}
	}
	slices.SortStableFunc(bajos, func(a, b StockRespuesta) int { return a.Stock.Cmp(b.Stock.Decimal) })

	lista := make([]SugerenciaSolicitud, 0, len(bajos))
	dos, uno := numeric.FromInt(2), numeric.FromInt(1)
	for _, s := range bajos {
		actual := s.Stock.Decimal
		if actual.Sign() < 0 {
			actual = numeric.FromInt(0)
		}
		falta := solicitudCompraTecho(s.StockMinimo.Mul(dos).Sub(actual))
		if falta.Cmp(uno) < 0 {
			falta = uno
		}
		lista = append(lista, SugerenciaSolicitud{ProductoID: s.ProductoID, Codigo: s.Codigo, Producto: s.Producto,
			UnidadBase: s.UnidadBase, Stock: s.Stock, StockMinimo: s.StockMinimo, CantidadSugerida: net.Decimal{Decimal: falta}})
	}
	return lista, nil
}

// ---------------------------------------------------------------- apoyo

func (d SolicitudCompraDatos) validar() error {
	problemas := []string{
		errores.Si(d.AlmacenID <= 0, "Elige el almacén para el que se pide"),
		errores.Si(d.Urgencia != nil && strings.TrimSpace(*d.Urgencia) != "" &&
			!slices.Contains([]string{solicitudCompraNormal, solicitudCompraUrgente}, strings.ToUpper(strings.TrimSpace(*d.Urgencia))),
			"La urgencia es NORMAL o URGENTE"),
		catalogoMaximoNulo("Observacion", d.Observacion, 250),
		errores.Si(len(d.Detalle) == 0, "Agrega al menos un producto"),
	}
	for _, l := range d.Detalle {
		problemas = append(problemas,
			errores.Si(l.ProductoID <= 0, "Elige el producto"),
			errores.Si(l.Cantidad.Signo() <= 0, "La cantidad tiene que ser mayor que cero"),
			catalogoMaximoNulo("Nota", l.Nota, 150),
		)
	}
	return errores.Validar(problemas...)
}

func solicitudCompraUsuario(ctx context.Context) *int64 {
	if u := models.UsuarioActual(ctx); u != nil {
		return &u.ID
	}
	return nil
}

// solicitudCompraSoloDe es el id de quien pide si solo ve lo suyo, o nil si ve todas. El almacenero ve sus
// solicitudes; Compras y administración ven todas. Cualquier alcance distinto de "todos" se lee como "solo las
// mías", porque una solicitud no tiene clientes de por medio.
func solicitudCompraSoloDe(ctx context.Context) (*int64, error) {
	uid := solicitudCompraUsuario(ctx)
	if uid == nil {
		menos := int64(-1)
		return &menos, nil
	}
	alcance, err := permisos.Alcance(ctx, *uid, solicitudCompraSubmodulo)
	if err != nil {
		return nil, err
	}
	if alcance == permisos.AlcanceTodos {
		return nil, nil
	}
	return uid, nil
}

// solicitudCompraVisible trae la solicitud si quien pregunta la puede ver. Quien solo ve lo suyo no distingue una
// ajena de una que no existe, y el borrador de otro tampoco se ve.
func solicitudCompraVisible(ctx context.Context, id int64) (solicitudCompraCabecera, error) {
	filas, err := db.Select[solicitudCompraCabecera](ctx, solicitudCompraSelect+" where s.Id = ?", id)
	if err != nil {
		return solicitudCompraCabecera{}, err
	}
	noExiste := errores.NoEncontrado("No existe la solicitud de compra %d", id)
	if len(filas) == 0 {
		return solicitudCompraCabecera{}, noExiste
	}
	s := filas[0]
	solo, err := solicitudCompraSoloDe(ctx)
	if err != nil {
		return solicitudCompraCabecera{}, err
	}
	if solo != nil && (s.UsuarioId == nil || *s.UsuarioId != *solo) {
		return solicitudCompraCabecera{}, noExiste
	}
	if uid := solicitudCompraUsuario(ctx); s.Estado == SolicitudCompraBorrador &&
		(s.UsuarioId == nil || uid == nil || *s.UsuarioId != *uid) {
		return solicitudCompraCabecera{}, noExiste
	}
	return s, nil
}

func solicitudCompraExigirEditable(s models.SolicitudCompra, accion string) error {
	if s.Estado != SolicitudCompraBorrador && s.Estado != SolicitudCompraPendiente {
		return errores.Invalido("Solo se puede %s una solicitud en borrador o pendiente. La %s está %s.",
			accion, s.Numero, strings.ToLower(s.Estado))
	}
	return nil
}

func solicitudCompraExigirAlmacen(ctx context.Context, almacenID int64) error {
	almacenes, err := db.Select[models.Almacen](ctx, "select * from Almacenes where Id = ?", almacenID)
	if err != nil {
		return err
	}
	if len(almacenes) == 0 {
		return errores.Invalido("El almacén indicado no existe")
	}
	if !almacenes[0].Activo {
		return errores.Invalido("El almacén está desactivado")
	}
	return nil
}

func solicitudCompraSiguienteNumero(ctx context.Context) (string, error) {
	ultimos, err := db.Select[string](ctx, "select Numero from SolicitudesCompra order by Id desc limit 1")
	if err != nil {
		return "", err
	}
	correlativo := 1
	if len(ultimos) > 0 {
		partes := strings.Split(ultimos[0], "-")
		if n, err := strconv.Atoi(partes[len(partes)-1]); err == nil {
			correlativo = n + 1
		}
	}
	return fmt.Sprintf("SC-%04d", correlativo), nil
}

func solicitudCompraLineas(ctx context.Context, detalle []LineaSolicitudCompraDatos) ([]models.SolicitudCompraDetalle, error) {
	ids := make([]int64, 0, len(detalle))
	for _, l := range detalle {
		if !slices.Contains(ids, l.ProductoID) {
			ids = append(ids, l.ProductoID)
		}
	}
	productos := map[int64]models.Producto{}
	presentaciones := map[int64][]models.ProductoPresentacion{}
	if len(ids) > 0 {
		lista, err := db.Select[models.Producto](ctx, "select * from Productos where Id in (?)", db.In(ids))
		if err != nil {
			return nil, err
		}
		for _, p := range lista {
			productos[p.ID] = p
		}
		pres, err := db.Select[models.ProductoPresentacion](ctx, "select * from ProductoPresentaciones where ProductoId in (?)", db.In(ids))
		if err != nil {
			return nil, err
		}
		for _, p := range pres {
			presentaciones[p.ProductoId] = append(presentaciones[p.ProductoId], p)
		}
	}

	lineas := make([]models.SolicitudCompraDetalle, 0, len(detalle))
	for _, l := range detalle {
		p, ok := productos[l.ProductoID]
		if !ok {
			return nil, errores.Invalido("No existe el producto %d", l.ProductoID)
		}
		if !p.Activo {
			return nil, errores.Invalido("'%s' está desactivado: no se puede pedir.", p.Nombre)
		}
		factor := numeric.FromInt(1)
		if l.PresentacionID != nil {
			i := slices.IndexFunc(presentaciones[p.ID], func(x models.ProductoPresentacion) bool { return x.ID == *l.PresentacionID })
			if i < 0 {
				return nil, errores.Invalido("La presentación indicada no es de '%s'.", p.Nombre)
			}
			factor = presentaciones[p.ID][i].Factor.Decimal
		}
		lineas = append(lineas, models.SolicitudCompraDetalle{ProductoId: p.ID, PresentacionId: l.PresentacionID,
			CantidadPresentacion: l.Cantidad, Cantidad: net.Decimal{Decimal: l.Cantidad.Mul(factor)},
			Nota: solicitudCompraLimpiar(l.Nota)})
	}
	return lineas, nil
}

func solicitudCompraGuardarLineas(ctx context.Context, id int64, lineas []models.SolicitudCompraDetalle) error {
	for i := range lineas {
		lineas[i].SolicitudCompraId = id
		if err := model.Create(ctx, &lineas[i]); err != nil {
			return err
		}
	}
	return nil
}

func solicitudCompraOrdenes(ctx context.Context, ids []int64) (map[int64][]OrdenDeSolicitud, error) {
	resultado := map[int64][]OrdenDeSolicitud{}
	if len(ids) == 0 {
		return resultado, nil
	}
	type fila struct {
		SolicitudID int64  `db:"SolicitudCompraId"`
		ID          int64  `db:"Id"`
		Numero      string `db:"Numero"`
		Estado      string `db:"Estado"`
	}
	filas, err := db.Select[fila](ctx, `select SolicitudCompraId, Id, Numero, Estado from OrdenesCompra
		where SolicitudCompraId in (?) order by Id`, db.In(ids))
	if err != nil {
		return nil, err
	}
	for _, f := range filas {
		resultado[f.SolicitudID] = append(resultado[f.SolicitudID], OrdenDeSolicitud{ID: f.ID, Numero: f.Numero, Estado: f.Estado})
	}
	return resultado, nil
}

func solicitudCompraFilaDe(s solicitudCompraCabecera, ordenes []OrdenDeSolicitud) SolicitudCompraFila {
	if ordenes == nil {
		ordenes = []OrdenDeSolicitud{}
	}
	almacen := ""
	if s.AlmacenNombre != nil {
		almacen = *s.AlmacenNombre
	}
	return SolicitudCompraFila{ID: s.ID, Numero: s.Numero, Fecha: s.Fecha, AlmacenID: s.AlmacenId, Almacen: almacen,
		Urgencia: s.Urgencia, Estado: s.Estado, Observacion: s.Observacion, MotivoRechazo: s.MotivoRechazo,
		FechaRespuesta: s.FechaRespuesta, UsuarioID: s.UsuarioId, Solicitante: s.Solicitante, Lineas: s.Lineas, Ordenes: ordenes}
}

func solicitudCompraCompleta(ctx context.Context, s solicitudCompraCabecera) (SolicitudCompraRespuesta, error) {
	ordenes, err := solicitudCompraOrdenes(ctx, []int64{s.ID})
	if err != nil {
		return SolicitudCompraRespuesta{}, err
	}
	type linea struct {
		models.SolicitudCompraDetalle
		Codigo          *string      `db:"Codigo"`
		Producto        *string      `db:"Producto"`
		UnidadBase      *string      `db:"UnidadBase"`
		Presentacion    *string      `db:"Presentacion"`
		CostoReferencia *net.Decimal `db:"CostoReferencia"`
	}
	filas, err := db.Select[linea](ctx, `select d.*, p.Codigo, p.Nombre as Producto, u.Codigo as UnidadBase,
		pr.Nombre as Presentacion, p.CostoReferencia
		from SolicitudCompraDetalle d
		left join Productos p on p.Id = d.ProductoId
		left join UnidadesMedida u on u.Id = p.UnidadBaseId
		left join ProductoPresentaciones pr on pr.Id = d.PresentacionId
		where d.SolicitudCompraId = ? order by d.Id`, s.ID)
	if err != nil {
		return SolicitudCompraRespuesta{}, err
	}

	r := SolicitudCompraRespuesta{SolicitudCompraFila: solicitudCompraFilaDe(s, ordenes[s.ID]), Detalle: []LineaSolicitudCompra{}}
	r.Lineas = len(filas)
	for _, f := range filas {
		factor := net.DeEntero(1)
		if f.CantidadPresentacion.Signo() > 0 {
			factor = solicitudCompraDividir(f.Cantidad, f.CantidadPresentacion)
		}
		var costo *net.Decimal
		if f.CostoReferencia != nil {
			c := net.Decimal{Decimal: f.CostoReferencia.Mul(factor.Decimal)}.Redondear(4)
			costo = &c
		}
		r.Detalle = append(r.Detalle, LineaSolicitudCompra{ID: f.ID, ProductoID: f.ProductoId, Codigo: solicitudCompraTexto(f.Codigo),
			Producto: solicitudCompraTexto(f.Producto), UnidadBase: solicitudCompraTexto(f.UnidadBase), PresentacionID: f.PresentacionId,
			Presentacion: f.Presentacion, Factor: factor, CantidadPresentacion: f.CantidadPresentacion,
			Cantidad: f.Cantidad, Nota: f.Nota, CostoSugerido: costo})
	}
	return r, nil
}

// solicitudCompraDividir es la división de decimal de .NET: si el cociente es exacto se queda con la escala que
// prefiere .NET (la del dividendo menos la del divisor, o la que haga falta); si no, con 28-29 dígitos.
func solicitudCompraDividir(a, b net.Decimal) net.Decimal {
	exacto := a.Div(b.Decimal, 40)
	if exacto.Mul(b.Decimal).Equal(a.Decimal) {
		preferida := max(0, a.Scale()-b.Scale())
		texto := exacto.String()
		if i := strings.IndexByte(texto, '.'); i >= 0 {
			decimales := strings.TrimRight(texto[i+1:], "0")
			if len(decimales) < 40 {
				return net.Decimal{Decimal: exacto.Round(max(preferida, len(decimales)))}
			}
		}
	}
	return InventarioDividir(a, b)
}

// solicitudCompraTecho es Math.Ceiling de un decimal: el entero de arriba, sin decimales.
func solicitudCompraTecho(d numeric.Decimal) numeric.Decimal {
	texto := d.String()
	entero, fraccion, _ := strings.Cut(texto, ".")
	n, _ := new(big.Int).SetString(entero, 10)
	if strings.Trim(fraccion, "0") != "" && d.Sign() > 0 {
		n.Add(n, big.NewInt(1))
	}
	if n.Sign() == 0 {
		return numeric.FromInt(0)
	}
	return numeric.MustParse(n.String())
}

func solicitudCompraUrgencia(urgencia *string) string {
	if urgencia == nil || strings.TrimSpace(*urgencia) == "" {
		return solicitudCompraNormal
	}
	return strings.ToUpper(strings.TrimSpace(*urgencia))
}

func solicitudCompraLimpiar(texto *string) *string { return limpiar(texto) }

func solicitudCompraTexto(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}
