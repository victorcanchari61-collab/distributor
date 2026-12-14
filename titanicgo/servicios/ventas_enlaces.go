package servicios

import "context"

// Enlaces entre módulos que en .NET eran servicios inyectados: se conectan aquí para no crear ciclos entre
// archivos que se escribieron por separado.
func init() {
	// Quitar mercadería al editar una venta se registra como devolución (DevolucionService.CrearAsync). Quien
	// la registra es el usuario de la petición, que es el mismo que edita la venta.
	VentaCrearDevolucion = func(ctx context.Context, notaVentaID int64, motivo string, lineas []VentaLineaDevolucion, _ *int64) error {
		detalle := make([]DevolucionLineaDatos, len(lineas))
		for i, l := range lineas {
			reingresa := l.ReingresaStock
			detalle[i] = DevolucionLineaDatos{NotaVentaDetalleID: l.NotaVentaDetalleID, Cantidad: l.Cantidad, ReingresaStock: &reingresa}
		}
		_, err := CrearDevolucionCliente(ctx, DevolucionDatos{NotaVentaID: notaVentaID, Motivo: &motivo, Detalle: detalle})
		return err
	}
}
