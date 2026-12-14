package routes

import (
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/pdf"
	"app/permisos"
)

/*
 * rutasPdf registra PdfController. Faltan los PDFs de módulos que todavía no están en Go (despachos y su carga,
 * planillas, empleados, asistencia, adelantos, novedades y los reportes de los tableros): cada uno se agrega
 * aquí con una línea cuando su módulo llegue, traduciendo sus datos a un pdf.Documento o con su propia maqueta.
 *
 * El PDF del comprobante electrónico vive en las rutas de Comprobantes (exige el permiso según el tipo) y usa
 * servicios.PdfComprobante.
 */
func rutasPdf(publico, conSesion *routing.Router) {
	documentos := []struct {
		ruta, submodulo string
		handler         web.Handler
	}{
		{"/pedido/{id}/pdf", "fact.pedidos", pdf.Pedido},
		{"/notaventa/{id}/pdf", "fact.notaventa", pdf.NotaVenta},
		{"/ordencompra/{id}/pdf", "compras.ordenes", pdf.OrdenCompra},
		{"/compra/{id}/pdf", "compras.compras", pdf.Compra},
		// Los documentos de inventario comparten tabla e ids, pero cada uno pide el permiso de su submódulo.
		{"/inventario/ajustes/{id}/pdf", "inv.ajustes", pdf.Ajuste},
		{"/inventario/transferencias/{id}/pdf", "inv.transferencias", pdf.Transferencia},
		{"/inventario/recepciones/{id}/pdf", "compras.recepciones", pdf.Recepcion},
		{"/inventario/prestamos/{id}/pdf", "inv.prestamos", pdf.Prestamo},
		{"/inventario/prestamos/devoluciones/{id}/pdf", "inv.prestamos", pdf.DevolucionPrestamo},
	}
	for _, d := range documentos {
		conSesion.Middleware(permisos.Exige(d.submodulo, permisos.Exportar)).Get(d.ruta, d.handler).Where("id", routing.Number)
	}
}
