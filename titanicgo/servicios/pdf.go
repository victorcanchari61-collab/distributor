package servicios

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"

	"go.laravel.com/db"

	"app/models"
	"app/pdf"
	"app/support/errores"
	"app/support/net"
)

/*
 * Los documentos en PDF (PdfService en .NET): cada uno se traduce a un pdf.Documento y la plantilla del formato
 * lo dibuja. Aquí solo vive la traducción; el dibujo está en el paquete pdf.
 */

// ArchivoPdf es el PDF y el nombre con el que se descarga.
type ArchivoPdf struct {
	Contenido []byte
	Nombre    string
}

func archivoPdf(d pdf.Documento, f pdf.Formato, tipo string) (ArchivoPdf, error) {
	contenido, err := pdf.Generar(d, f)
	if err != nil {
		return ArchivoPdf{}, err
	}
	return ArchivoPdf{contenido, pdf.Nombre(tipo, d.Numero, f)}, nil
}

func pdfEmpresa(ctx context.Context) (pdf.Empresa, error) {
	lista, err := db.Select[models.Empresa](ctx, "select * from Empresas where Activa = 1 order by Id limit 1")
	if err != nil {
		return pdf.Empresa{}, err
	}
	if len(lista) == 0 {
		return pdf.Empresa{}, errores.NoEncontrado("No hay una empresa activa configurada")
	}
	e := lista[0]
	return pdf.Empresa{
		RazonSocial: e.RazonSocial, Ruc: e.Ruc, Direccion: pdfTexto(e.Direccion), Departamento: pdfTexto(e.Departamento),
		Provincia: pdfTexto(e.Provincia), Distrito: pdfTexto(e.Distrito), Telefono: pdfTexto(e.Telefono),
		Email: pdfTexto(e.Email), SitioWeb: pdfTexto(e.SitioWeb),
	}, nil
}

func pdfTexto(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

// pdfParte son los datos de contacto del cliente o proveedor; si ya no existe, el papel sale sin ellos.
type pdfParte struct{ documento, direccion, telefono string }

func pdfCliente(ctx context.Context, id int64) pdfParte {
	c, err := Cliente(ctx, id)
	if err != nil {
		return pdfParte{}
	}
	return pdfParte{c.Documento, pdfTexto(c.Direccion), pdfTexto(c.Telefono)}
}

func pdfProveedor(ctx context.Context, id int64) pdfParte {
	p, err := Proveedor(ctx, id)
	if err != nil {
		return pdfParte{}
	}
	return pdfParte{p.Documento, pdfTexto(p.Direccion), pdfTexto(p.Telefono)}
}

// La línea tal como se vendió: en unidad base ("250 KG × 5.90"), o por presentación ("5 sacos a 295.00") si la
// presentación lleva el marcador. El importe es el mismo.
func pdfLineaVenta(l LineaVentaRespuesta) pdf.Linea {
	if l.PrecioPorPresentacion {
		unidad := pdfTexto(l.Presentacion)
		if unidad == "" {
			unidad = l.UnidadBase
		}
		return pdf.Linea{Codigo: l.Codigo, Producto: l.Producto, Presentacion: pdfTexto(l.Presentacion),
			Cantidad: l.CantidadPresentacion, Unidad: unidad, PrecioUnitario: l.PrecioPresentacion, Importe: l.Subtotal}
	}
	return pdf.Linea{Codigo: l.Codigo, Producto: l.Producto, Presentacion: pdfTexto(l.Presentacion),
		Cantidad: l.Cantidad, Unidad: l.UnidadBase, PrecioUnitario: l.PrecioUnitario, Importe: l.Subtotal}
}

// pdfLineaCosto es una línea de compra, inventario o préstamo: por presentación, el costo de cada una se saca del
// total de la línea (la base guarda el costo por unidad base).
func pdfLineaCosto(codigo, producto string, presentacion *string, unidadBase string, porPresentacion bool,
	cantPresentacion, cantidad, costoUnitario, costoTotal net.Decimal) pdf.Linea {
	if porPresentacion && cantPresentacion.Signo() > 0 {
		unidad := pdfTexto(presentacion)
		if unidad == "" {
			unidad = unidadBase
		}
		costo := net.Decimal{Decimal: costoTotal.Div(cantPresentacion.Decimal, 28)}.Redondear(2)
		return pdf.Linea{Codigo: codigo, Producto: producto, Presentacion: pdfTexto(presentacion),
			Cantidad: cantPresentacion, Unidad: unidad, PrecioUnitario: costo, Importe: costoTotal}
	}
	return pdf.Linea{Codigo: codigo, Producto: producto, Presentacion: pdfTexto(presentacion),
		Cantidad: cantidad, Unidad: unidadBase, PrecioUnitario: costoUnitario, Importe: costoTotal}
}

// --- Ventas ---

// PdfPedido tiene tres formatos: la hoja, el ticket y la hoja con las dos copias (la del cliente y la que vuelve
// firmada).
func PdfPedido(ctx context.Context, id int64, f pdf.Formato) (ArchivoPdf, error) {
	d, err := pdfDocumentoPedido(ctx, id)
	if err != nil {
		return ArchivoPdf{}, err
	}
	return archivoPdf(d, f, "pedido")
}

func pdfDocumentoPedido(ctx context.Context, id int64) (pdf.Documento, error) {
	p, err := Pedido(ctx, id)
	if err != nil {
		return pdf.Documento{}, err
	}
	empresa, err := pdfEmpresa(ctx)
	if err != nil {
		return pdf.Documento{}, err
	}
	cliente := pdfCliente(ctx, p.ClienteID)

	// La condición va primero: es lo que el repartidor mira al llegar, si deja la mercadería solo contra el
	// dinero o si va fiada.
	condicion := "CONTADO"
	if p.CondicionPago == "CREDITO" {
		condicion = "CRÉDITO"
	}
	datos := []pdf.Dato{{Etiqueta: "Condición de pago", Valor: condicion}}
	if pdfTexto(p.ListaPrecio) != "" {
		datos = append(datos, pdf.Dato{Etiqueta: "Lista de precios", Valor: *p.ListaPrecio})
	}
	if pdfTexto(p.Almacen) != "" {
		datos = append(datos, pdf.Dato{Etiqueta: "Almacén", Valor: *p.Almacen})
	}

	// Una línea quitada al editar se conserva marcada: en el papel no se pinta.
	var lineas []pdf.Linea
	for _, l := range p.Detalle {
		if !l.Anulado {
			lineas = append(lineas, pdfLineaVenta(l))
		}
	}
	return pdf.Documento{
		Titulo: "PEDIDO", Numero: p.Numero, Fecha: p.Fecha.UTC(), Anulado: p.Estado == "ANULADO",
		EtiquetaParte: "Cliente", ParteNombre: p.Cliente,
		ParteDocumento: cliente.documento, ParteDireccion: cliente.direccion, ParteTelefono: cliente.telefono,
		Datos: datos, EtiquetaImporte: "Precio",
		// Lo firma el cliente en su puesto: el código interno no le dice nada y le quita ancho a la descripción.
		OcultarCodigo: true,
		Lineas:        lineas, Total: p.Total, Observacion: pdfTexto(p.Observacion),
		Usuario: pdfTexto(p.Usuario), UsuarioTelefono: pdfTexto(p.UsuarioTelefono), EtiquetaUsuario: "VENDEDOR",
		Empresa: empresa,
	}, nil
}

func PdfNotaVenta(ctx context.Context, id int64, f pdf.Formato) (ArchivoPdf, error) {
	v, err := NotaVenta(ctx, id)
	if err != nil {
		return ArchivoPdf{}, err
	}
	empresa, err := pdfEmpresa(ctx)
	if err != nil {
		return ArchivoPdf{}, err
	}
	cliente := pdfCliente(ctx, v.ClienteID)

	forma := "Contado"
	if v.FormaPago == "CREDITO" {
		forma = "Crédito"
	}
	datos := []pdf.Dato{{Etiqueta: "Forma de pago", Valor: forma}, {Etiqueta: "Almacén", Valor: v.Almacen}}
	if pdfTexto(v.PedidoNumero) != "" {
		datos = append(datos, pdf.Dato{Etiqueta: "Pedido", Valor: *v.PedidoNumero})
	}
	var lineas []pdf.Linea
	for _, l := range v.Detalle {
		if !l.Anulado {
			lineas = append(lineas, pdfLineaVenta(l))
		}
	}
	// Un pago anulado no se cobró: sumarlo diría que está pagada.
	var pagos []pdf.Pago
	for _, p := range v.Pagos {
		if !p.Anulado {
			pagos = append(pagos, pdf.Pago{Metodo: p.MetodoPago, Monto: p.Monto})
		}
	}
	d := pdf.Documento{
		Titulo: "NOTA DE VENTA", Numero: v.Numero, Fecha: v.Fecha.UTC(), Anulado: v.Estado == "ANULADA",
		EtiquetaParte: "Cliente", ParteNombre: v.Cliente,
		ParteDocumento: cliente.documento, ParteDireccion: cliente.direccion, ParteTelefono: cliente.telefono,
		Datos: datos, EtiquetaImporte: "Precio", Lineas: lineas, Total: v.Total,
		OpGravada: v.OpGravada, Igv: v.Igv, OpExonerada: v.OpExonerada,
		Pagos: pagos, TotalPagado: v.TotalPagado, Observacion: pdfTexto(v.Observacion),
		Usuario: pdfTexto(v.Usuario), UsuarioTelefono: pdfTexto(v.UsuarioTelefono), EtiquetaUsuario: "VENDEDOR",
		Empresa: empresa,
	}
	return archivoPdf(d, f, "nota-venta")
}

// --- Compras ---

func PdfOrdenCompra(ctx context.Context, id int64, f pdf.Formato) (ArchivoPdf, error) {
	o, err := OrdenCompra(ctx, id)
	if err != nil {
		return ArchivoPdf{}, err
	}
	empresa, err := pdfEmpresa(ctx)
	if err != nil {
		return ArchivoPdf{}, err
	}
	prov := pdfProveedor(ctx, o.ProveedorID)
	var datos []pdf.Dato
	if o.FechaEsperada != nil {
		datos = append(datos, pdf.Dato{Etiqueta: "Entrega esperada", Valor: o.FechaEsperada.UTC().Format("02/01/2006")})
	}
	var lineas []pdf.Linea
	for _, l := range o.Detalle {
		lineas = append(lineas, pdfLineaCosto(l.Codigo, l.Producto, l.Presentacion, l.UnidadBase,
			l.PrecioPorPresentacion, l.CantidadPresentacion, l.Cantidad, l.CostoUnitario, l.CostoTotal))
	}
	d := pdf.Documento{
		Titulo: "ORDEN DE COMPRA", Numero: o.Numero, Fecha: o.Fecha.UTC(), Anulado: o.Estado == "ANULADA",
		EtiquetaParte: "Proveedor", ParteNombre: o.Proveedor,
		ParteDocumento: prov.documento, ParteDireccion: prov.direccion, ParteTelefono: prov.telefono,
		Datos: datos, EtiquetaImporte: "Costo", Lineas: lineas, Total: o.Total,
		Observacion: pdfTexto(o.Observacion), Usuario: pdfTexto(o.Usuario), Empresa: empresa,
	}
	return archivoPdf(d, f, "orden-compra")
}

func PdfCompra(ctx context.Context, id int64, f pdf.Formato) (ArchivoPdf, error) {
	c, err := CompraDetallada(ctx, id)
	if err != nil {
		return ArchivoPdf{}, err
	}
	empresa, err := pdfEmpresa(ctx)
	if err != nil {
		return ArchivoPdf{}, err
	}
	prov := pdfProveedor(ctx, c.ProveedorID)
	forma := "Contado"
	if c.FormaPago == "CREDITO" {
		forma = "Crédito"
	}
	datos := []pdf.Dato{{Etiqueta: "Forma de pago", Valor: forma}}
	// El comprobante del proveedor: sin ese número la compra no se casa con su factura.
	if comprobante := pdf.Juntar("-", pdfTexto(c.SerieComprobante), pdfTexto(c.NumeroComprobante)); comprobante != "" {
		datos = append(datos, pdf.Dato{Etiqueta: c.TipoComprobante, Valor: comprobante})
	}
	if pdfTexto(c.OrdenCompraNumero) != "" {
		datos = append(datos, pdf.Dato{Etiqueta: "Orden", Valor: *c.OrdenCompraNumero})
	}
	var lineas []pdf.Linea
	for _, l := range c.Detalle {
		lineas = append(lineas, pdfLineaCosto(l.Codigo, l.Producto, l.Presentacion, l.UnidadBase,
			l.PrecioPorPresentacion, l.CantidadPresentacion, l.Cantidad, l.CostoUnitario, l.CostoTotal))
	}
	var pagos []pdf.Pago
	for _, p := range c.Pagos {
		if !p.Anulado {
			pagos = append(pagos, pdf.Pago{Metodo: p.MetodoPago, Monto: p.Monto})
		}
	}
	d := pdf.Documento{
		Titulo: "COMPRA", Numero: c.Numero, Fecha: c.Fecha.UTC(), Anulado: c.Estado == "ANULADA",
		EtiquetaParte: "Proveedor", ParteNombre: c.Proveedor,
		ParteDocumento: prov.documento, ParteDireccion: prov.direccion, ParteTelefono: prov.telefono,
		Datos: datos, EtiquetaImporte: "Costo", Lineas: lineas, Total: c.Total,
		Pagos: pagos, TotalPagado: c.TotalPagado,
		Observacion: pdfTexto(c.Observacion), Usuario: pdfTexto(c.Usuario), Empresa: empresa,
	}
	return archivoPdf(d, f, "compra")
}

// --- Inventario: mercadería que se mueve y alguien tiene que firmar ---

// pdfInventario trae el documento y comprueba que sea del tipo que promete la ruta: los cuatro comparten tabla y
// numeración, y sin esto se pediría un ajuste por la ruta de transferencias con el permiso equivocado.
func pdfInventario(ctx context.Context, id int64, tipo, nombre string) (DocumentoInventarioRespuesta, pdf.Documento, error) {
	d, err := InventarioDocumento(ctx, id)
	if err != nil {
		return d, pdf.Documento{}, err
	}
	if d.Tipo != tipo {
		return d, pdf.Documento{}, errores.NoEncontrado("El documento %d no es una %s.", id, nombre)
	}
	empresa, err := pdfEmpresa(ctx)
	if err != nil {
		return d, pdf.Documento{}, err
	}
	var lineas []pdf.Linea
	for _, l := range d.Detalle {
		lineas = append(lineas, pdfLineaInventario(l))
	}
	return d, pdf.Documento{
		Titulo: d.Tipo, Numero: d.Numero, Fecha: d.Fecha.UTC(), Anulado: d.Estado == "ANULADO",
		EtiquetaParte: "Almacén", ParteNombre: d.Almacen, EtiquetaImporte: "Costo",
		Lineas: lineas, Total: d.Total, Observacion: pdfTexto(d.Observacion), Usuario: pdfTexto(d.Usuario),
		Empresa: empresa,
	}, nil
}

func pdfLineaInventario(l LineaDocumentoRespuesta) pdf.Linea {
	return pdfLineaCosto(l.Codigo, l.Producto, l.Presentacion, l.UnidadBase, l.PrecioPorPresentacion,
		l.CantidadPresentacion, l.Cantidad, l.CostoUnitario, l.CostoTotal)
}

func PdfAjuste(ctx context.Context, id int64, f pdf.Formato) (ArchivoPdf, error) {
	ajuste, d, err := pdfInventario(ctx, id, InvAjuste, "ajuste")
	if err != nil {
		return ArchivoPdf{}, err
	}
	// Un ajuste no va dirigido a nadie: lo que hay que ver arriba es por qué se movió el stock.
	d.Titulo = "AJUSTE DE INVENTARIO"
	d.EtiquetaParte, d.ParteNombre = "Motivo", ajuste.Motivo
	d.Datos = []pdf.Dato{{Etiqueta: "Almacén", Valor: ajuste.Almacen}}
	return archivoPdf(d, f, "ajuste")
}

func PdfTransferencia(ctx context.Context, id int64, f pdf.Formato) (ArchivoPdf, error) {
	envio, d, err := pdfInventario(ctx, id, InvTransferencia, "transferencia")
	if err != nil {
		return ArchivoPdf{}, err
	}
	d.Titulo = "TRANSFERENCIA"
	d.EtiquetaParte, d.ParteNombre = "Almacén destino", "—"
	if envio.AlmacenDestino != nil {
		d.ParteNombre = *envio.AlmacenDestino
	}
	d.Datos = []pdf.Dato{{Etiqueta: "Almacén origen", Valor: envio.Almacen}}
	// Solo las salidas: cada producto se guarda dos veces (sale de un almacén y entra al otro), y sin el filtro
	// el papel diría el doble de lo que viaja.
	d.Lineas = nil
	for _, l := range envio.Detalle {
		if l.Tipo == InvSalida {
			d.Lineas = append(d.Lineas, pdfLineaInventario(l))
		}
	}
	return archivoPdf(d, f, "transferencia")
}

func PdfRecepcion(ctx context.Context, id int64, f pdf.Formato) (ArchivoPdf, error) {
	recepcion, d, err := pdfInventario(ctx, id, InvRecepcion, "recepción")
	if err != nil {
		return ArchivoPdf{}, err
	}
	datos := []pdf.Dato{{Etiqueta: "Almacén", Valor: recepcion.Almacen}}
	// Quien firma que llegó necesita saber de quién vino, y eso está en la compra, no en el documento.
	parte := "—"
	if recepcion.Compra != nil {
		parte = *recepcion.Compra
	}
	if recepcion.CompraID != nil {
		compra, err := CompraDetallada(ctx, *recepcion.CompraID)
		if err != nil {
			return ArchivoPdf{}, err
		}
		parte = compra.Proveedor
		datos = append([]pdf.Dato{{Etiqueta: "Compra", Valor: compra.Numero}}, datos...)
	}
	d.Titulo = "RECEPCIÓN"
	d.EtiquetaParte, d.ParteNombre = "Proveedor", parte
	d.Datos = datos
	return archivoPdf(d, f, "recepcion")
}

func PdfPrestamo(ctx context.Context, id int64, f pdf.Formato) (ArchivoPdf, error) {
	p, err := Prestamo(ctx, id)
	if err != nil {
		return ArchivoPdf{}, err
	}
	empresa, err := pdfEmpresa(ctx)
	if err != nil {
		return ArchivoPdf{}, err
	}
	dado := p.Tipo == "DADO"
	titulo, etiqueta := "PRÉSTAMO RECIBIDO", "Recibido de"
	if dado {
		titulo, etiqueta = "PRÉSTAMO ENTREGADO", "Prestado a"
	}
	estado := "Pendiente"
	if p.Estado == "DEVUELTO" {
		estado = "Devuelto"
	}
	var lineas []pdf.Linea
	for _, l := range p.Detalle {
		lineas = append(lineas, pdfLineaCosto(l.Codigo, l.Producto, l.Presentacion, l.UnidadBase,
			l.PrecioPorPresentacion, l.CantidadPresentacion, l.Cantidad, l.CostoUnitario, l.CostoTotal))
	}
	// Un préstamo no se anula, se devuelve: el estado va como un dato más.
	d := pdf.Documento{
		Titulo: titulo, Numero: p.Numero, Fecha: p.Fecha.UTC(),
		EtiquetaParte: etiqueta, ParteNombre: p.Contraparte,
		Datos:           []pdf.Dato{{Etiqueta: "Almacén", Valor: p.Almacen}, {Etiqueta: "Estado", Valor: estado}},
		EtiquetaImporte: "Costo", Lineas: lineas, Total: p.Total,
		Observacion: pdfTexto(p.Observacion), Usuario: pdfTexto(p.Usuario), Empresa: empresa,
	}
	return archivoPdf(d, f, "prestamo")
}

func PdfDevolucionPrestamo(ctx context.Context, id int64, f pdf.Formato) (ArchivoPdf, error) {
	_, d, err := pdfInventario(ctx, id, InvDevolucionPrestamo, "devolución de préstamo")
	if err != nil {
		return ArchivoPdf{}, err
	}
	d.Titulo = "DEVOLUCIÓN DE PRÉSTAMO"
	return archivoPdf(d, f, "devolucion-prestamo")
}

// --- Comprobante electrónico ---

func init() {
	PdfComprobante = func(ctx context.Context, id int64, formato string) ([]byte, string, error) {
		a, err := PdfDeComprobante(ctx, id, pdf.FormatoDe(formato))
		return a.Contenido, a.Nombre, err
	}
}

type pdfComprobanteFila struct {
	Tipo             string      `db:"Tipo"`
	Serie            string      `db:"Serie"`
	Numero           int64       `db:"Numero"`
	FechaEmision     net.Fecha   `db:"FechaEmision"`
	ClienteTipoDoc   string      `db:"ClienteTipoDoc"`
	ClienteDocumento string      `db:"ClienteDocumento"`
	ClienteNombre    string      `db:"ClienteNombre"`
	ClienteDireccion *string     `db:"ClienteDireccion"`
	OpGravada        net.Decimal `db:"OpGravada"`
	OpExonerada      net.Decimal `db:"OpExonerada"`
	Igv              net.Decimal `db:"Igv"`
	Total            net.Decimal `db:"Total"`
	CodMotivo        *string     `db:"CodMotivo"`
	DesMotivo        *string     `db:"DesMotivo"`
	DetalleJson      string      `db:"DetalleJson"`
	Estado           string      `db:"Estado"`
	Hash             string      `db:"Hash"`
	Entorno          string      `db:"Entorno"`
	NotaVentaNumero  *string     `db:"NotaVentaNumero"`
	AfectadoNumero   *string     `db:"AfectadoNumero"`
	Usuario          *string     `db:"Usuario"`
}

type pdfLineaComprobante struct {
	Descripcion string      `json:"descripcion"`
	Cantidad    net.Decimal `json:"cantidad"`
	Precio      net.Decimal `json:"precio"`
}

var pdfTiposCpe = map[string]struct{ nombre, archivo string }{
	"01": {"Factura electrónica", "factura"},
	"03": {"Boleta de venta electrónica", "boleta"},
	"07": {"Nota de crédito electrónica", "nota-credito"},
	"08": {"Nota de débito electrónica", "nota-debito"},
}

// PdfDeComprobante es la representación impresa de un comprobante electrónico: el mismo papel, con el QR que
// pide SUNAT, el hash de la firma y las franjas de lo que todavía no vale.
func PdfDeComprobante(ctx context.Context, id int64, f pdf.Formato) (ArchivoPdf, error) {
	filas, err := db.Select[pdfComprobanteFila](ctx, `
		select c.Tipo, c.Serie, c.Numero, c.FechaEmision, c.ClienteTipoDoc, c.ClienteDocumento, c.ClienteNombre,
		       c.ClienteDireccion, c.OpGravada, c.OpExonerada, c.Igv, c.Total, c.CodMotivo, c.DesMotivo,
		       c.DetalleJson, c.Estado, c.Hash, c.Entorno,
		       case when nv.SoloComprobante = 0 then nv.Numero end as NotaVentaNumero,
		       case when a.Id is not null then concat(a.Serie, '-', a.Numero) end as AfectadoNumero,
		       u.Nombre as Usuario
		from ComprobantesElectronicos c
		left join NotasVenta nv on nv.Id = c.NotaVentaId
		left join ComprobantesElectronicos a on a.Id = c.AfectadoId
		left join Usuarios u on u.Id = c.UsuarioId
		where c.Id = ?`, id)
	if err != nil {
		return ArchivoPdf{}, err
	}
	if len(filas) == 0 {
		return ArchivoPdf{}, errores.NoEncontrado("Comprobante %d no encontrado", id)
	}
	c := filas[0]
	empresa, err := pdfEmpresa(ctx)
	if err != nil {
		return ArchivoPdf{}, err
	}
	tipo := pdfTiposCpe[c.Tipo]
	if tipo.nombre == "" {
		tipo.nombre, tipo.archivo = c.Tipo, "nota-debito"
	}
	esNota := c.Tipo == "07" || c.Tipo == "08"

	// SUNAT imprime el correlativo a 8 dígitos: F001-00000010.
	numero := c.Serie + "-" + fmt.Sprintf("%08d", c.Numero)

	var datos []pdf.Dato
	if esNota {
		if pdfTexto(c.AfectadoNumero) != "" {
			datos = append(datos, pdf.Dato{Etiqueta: "Documento que modifica", Valor: *c.AfectadoNumero})
		}
		datos = append(datos, pdf.Dato{Etiqueta: "Motivo", Valor: pdfTexto(c.CodMotivo) + " · " + pdfTexto(c.DesMotivo)})
	} else if pdfTexto(c.NotaVentaNumero) != "" {
		datos = append(datos, pdf.Dato{Etiqueta: "Nota de venta", Valor: *c.NotaVentaNumero})
	}

	var avisos []string
	if c.Entorno != "produccion" {
		avisos = append(avisos, "COMPROBANTE DE PRUEBA — SIN VALIDEZ TRIBUTARIA")
	}
	switch c.Estado {
	case "RECHAZADO":
		avisos = append(avisos, "RECHAZADO POR SUNAT — SIN VALIDEZ")
	case "GENERADO", "ERROR":
		avisos = append(avisos, "SUNAT TODAVÍA NO LO CONFIRMA")
	}

	// Lo que lee el QR, en el orden de SUNAT: RUC | tipo | serie | número | IGV | total | fecha | tipo y número
	// de documento del cliente.
	qr := strings.Join([]string{empresa.Ruc, c.Tipo, c.Serie, strconv.FormatInt(c.Numero, 10), pdf.Fijo(c.Igv), pdf.Fijo(c.Total),
		c.FechaEmision.UTC().Format("2006-01-02"), c.ClienteTipoDoc, c.ClienteDocumento}, "|") + "|"

	var detalle []pdfLineaComprobante
	if err := json.Unmarshal([]byte(c.DetalleJson), &detalle); err != nil {
		return ArchivoPdf{}, err
	}
	var lineas []pdf.Linea
	for _, l := range detalle {
		lineas = append(lineas, pdf.Linea{Producto: l.Descripcion, Cantidad: l.Cantidad, PrecioUnitario: l.Precio,
			Importe: l.Cantidad.Por(l.Precio).Redondear(2)})
	}

	documento := c.ClienteDocumento
	if documento == "-" {
		documento = ""
	}
	d := pdf.Documento{
		// Dos renglones: el recuadro es angosto para "BOLETA DE VENTA ELECTRÓNICA".
		Titulo: strings.ReplaceAll(strings.ToUpper(tipo.nombre), " ELECTRÓNICA", "\nELECTRÓNICA"),
		Numero: numero, Fecha: c.FechaEmision.UTC(), SinHora: true,
		EtiquetaParte: "Cliente", ParteNombre: c.ClienteNombre, ParteDocumento: documento,
		ParteDireccion: pdfTexto(c.ClienteDireccion), Datos: datos, EtiquetaImporte: "Precio", OcultarCodigo: true,
		Lineas: lineas, Total: c.Total, OpGravada: c.OpGravada, Igv: c.Igv, OpExonerada: c.OpExonerada,
		Usuario: pdfTexto(c.Usuario), EtiquetaUsuario: "EMITIÓ", Avisos: avisos,
		QrTexto: qr, Hash: c.Hash,
		PieLegal: "Representación impresa de la " + strings.ToLower(tipo.nombre) + ". Consulte su validez en sunat.gob.pe",
		Empresa:  empresa,
	}
	// El ticket y la hoja; las dos copias son solo del pedido.
	if f == pdf.Copias {
		f = pdf.A4
	}
	contenido, err := pdf.Generar(d, f)
	if err != nil {
		return ArchivoPdf{}, err
	}
	return ArchivoPdf{contenido, pdf.Nombre(tipo.archivo, numero, f)}, nil
}
