package servicios

import (
	"context"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/support/errores"
	"app/support/net"
	"app/tiemporeal"
)

// Lo que el almacén pide que se compre (SolicitudCompraService en .NET). De una solicitud sale la orden de compra;
// esta parte no maneja costos ni proveedores.

const (
	SolicitudCompraBorrador  = "BORRADOR"
	SolicitudCompraPendiente = "PENDIENTE"
	SolicitudCompraAtendida  = "ATENDIDA"
	SolicitudCompraRechazada = "RECHAZADA"
	SolicitudCompraAnulada   = "ANULADA"

	solicitudCompraNormal  = "NORMAL"
	solicitudCompraUrgente = "URGENTE"

	solicitudCompraSubmodulo = "compras.solicitudes"
)

// SolicitudCompraExigirAtendible falla si con la solicitud ya no se puede hacer una orden. Atendida también vale:
// de una misma solicitud se pueden hacer varias órdenes, una por proveedor.
func SolicitudCompraExigirAtendible(ctx context.Context, id int64) error {
	s, err := solicitudCompraFila(ctx, id)
	if err != nil {
		return err
	}
	if s == nil {
		return errores.NoEncontrado("No existe la solicitud de compra %d", id)
	}
	if s.Estado != SolicitudCompraPendiente && s.Estado != SolicitudCompraAtendida {
		return errores.Invalido("La solicitud %s está %s: ya no se puede hacer una orden con ella.",
			s.Numero, strings.ToLower(s.Estado))
	}
	return nil
}

// SolicitudCompraMarcarAtendida pasa a Atendida una solicitud pendiente cuando sale su orden. Si no existe o ya no
// está pendiente, no hace nada.
func SolicitudCompraMarcarAtendida(ctx context.Context, id int64) error {
	s, err := solicitudCompraFila(ctx, id)
	if err != nil || s == nil || s.Estado != SolicitudCompraPendiente {
		return err
	}
	ahora := net.Ahora()
	s.Estado, s.FechaRespuesta = SolicitudCompraAtendida, &ahora
	if err := model.Save(ctx, s); err != nil {
		return err
	}
	tiemporeal.Avisar("solicitudescompra", "atendido", struct {
		ID int64 `json:"id"`
	}{id})
	return nil
}

func solicitudCompraFila(ctx context.Context, id int64) (*models.SolicitudCompra, error) {
	filas, err := db.Select[models.SolicitudCompra](ctx, "select * from SolicitudesCompra where Id = ?", id)
	if err != nil || len(filas) == 0 {
		return nil, err
	}
	return &filas[0], nil
}
