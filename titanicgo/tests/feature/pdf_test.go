package feature_test

import (
	"bytes"
	"context"
	"strconv"
	"strings"
	"testing"

	lpdf "github.com/ledongthuc/pdf"
	"go.laravel.com/db"

	"app/models"
	"app/servicios"
	"app/support/net"
	"app/tests"
)

func conEmpresaActiva(t *testing.T, ctx context.Context) {
	t.Helper()
	direccion, telefono := "Av. Los Olivos 123", "976000111"
	e := models.Empresa{RazonSocial: "TITANIC PRUEBA S.A.C.", NombreComercial: "Titanic", Ruc: "20999888777",
		Direccion: &direccion, Telefono: &telefono, Activa: true, Habilitada: true, FechaCreacion: net.Ahora()}
	crear(t, ctx, &e)
}

// textoPdf es el texto del PDF con los espacios normalizados, para buscar frases enteras.
func textoPdf(t *testing.T, contenido string) string {
	t.Helper()
	r, err := lpdf.NewReader(strings.NewReader(contenido), int64(len(contenido)))
	if err != nil {
		t.Fatalf("no es un PDF legible: %v", err)
	}
	plano, err := r.GetPlainText()
	if err != nil {
		t.Fatal(err)
	}
	var b bytes.Buffer
	if _, err := b.ReadFrom(plano); err != nil {
		t.Fatal(err)
	}
	return strings.Join(strings.Fields(b.String()), " ")
}

func assertPdf(t *testing.T, status int, cabecera map[string][]string, cuerpo, nombre string, frases ...string) {
	t.Helper()
	if status != 200 {
		t.Fatalf("status = %d, quiere 200: %s", status, cuerpo)
	}
	if got := strings.Join(cabecera["Content-Type"], ""); got != "application/pdf" {
		t.Fatalf("Content-Type = %q", got)
	}
	// Como File(bytes, "application/pdf", nombre) de .NET.
	quiere := "attachment; filename=" + nombre + "; filename*=UTF-8''" + nombre
	if got := strings.Join(cabecera["Content-Disposition"], ""); got != quiere {
		t.Fatalf("Content-Disposition = %q, quiere %q", got, quiere)
	}
	if !strings.HasPrefix(cuerpo, "%PDF-") {
		t.Fatalf("el cuerpo no es un PDF")
	}
	texto := textoPdf(t, cuerpo)
	for _, f := range frases {
		if !strings.Contains(texto, f) {
			t.Fatalf("falta %q en el PDF:\n%s", f, texto)
		}
	}
}

func TestPdfDelPedidoEnSusTresFormatosSuNotaDeVentaYElAjuste(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	usuario := conUsuario(t, ctx, "Administrador")
	admin := token(t, usuario)
	conEmpresaActiva(t, ctx)
	almacen, producto, cliente, _, efectivo := conTiendaParaVender(t, ctx, "PDF", usuario.ID)

	pedido := client.WithToken(admin).PostJSON("/api/pedido", map[string]any{"clienteId": cliente, "observacion": "Dejar en el puesto",
		"detalle": []map[string]any{{"productoId": producto, "cantidad": 2, "precioUnitario": 5.5}}}).
		AssertStatus(201).JSON[ventaPrueba]()
	ruta := "/api/pedido/" + strconv.FormatInt(pedido.ID, 10) + "/pdf"

	r := client.WithToken(admin).Get(ruta)
	assertPdf(t, r.Status, r.Header, r.Body, "pedido-"+pedido.Numero+".pdf",
		"RUC: 20999888777", "PEDIDO", "#: "+pedido.Numero, "CONDICIÓN DE PAGO: CONTADO",
		"ITEM DESCRIPCIÓN CANTIDAD PRECIO SUB TOTAL", "2 5.50 11.00",
		"SON: ONCE CON 00/100 SOLES", "Observaciones: Dejar en el puesto", "Total a Pagar: S/ 11.00", "Página 1 de 1")

	r = client.WithToken(admin).Get(ruta + "?formato=ticket")
	assertPdf(t, r.Status, r.Header, r.Body, "pedido-"+pedido.Numero+"-ticket.pdf",
		"TITANIC PRUEBA S.A.C.", "RUC 20999888777", "TOTAL S/ 11.00", "SON: ONCE CON 00/100 SOLES")

	r = client.WithToken(admin).Get(ruta + "?formato=copias")
	assertPdf(t, r.Status, r.Header, r.Body, "pedido-"+pedido.Numero+"-copias.pdf", "COPIA", "#: "+pedido.Numero)

	nota := client.WithToken(admin).PatchJSON("/api/pedido/"+strconv.FormatInt(pedido.ID, 10)+"/confirmar",
		map[string]any{"almacenId": almacen, "pagos": []map[string]any{{"metodoPagoId": efectivo, "monto": 11}}}).
		AssertOK().JSON[ventaPrueba]()
	r = client.WithToken(admin).Get("/api/notaventa/" + strconv.FormatInt(nota.ID, 10) + "/pdf?formato=TICKET")
	assertPdf(t, r.Status, r.Header, r.Body, "nota-venta-"+nota.Numero+"-ticket.pdf", "NOTA DE VENTA", nota.Numero, "Pedido: "+pedido.Numero)

	// Un documento de inventario pedido por la ruta de otro tipo no existe para esa ruta.
	ajuste, err := db.SelectOne[int64](ctx, "select Id from DocumentosInventario where Tipo = ? order by Id limit 1", servicios.InvAjuste)
	if err != nil {
		t.Fatal(err)
	}
	r = client.WithToken(admin).Get("/api/inventario/ajustes/" + strconv.FormatInt(ajuste, 10) + "/pdf")
	if r.Status != 200 || !strings.Contains(textoPdf(t, r.Body), "AJUSTE DE INVENTARIO") {
		t.Fatalf("ajuste: %d", r.Status)
	}
	client.WithToken(admin).Get("/api/inventario/transferencias/"+strconv.FormatInt(ajuste, 10)+"/pdf").AssertStatus(404).
		AssertJSONPath("message", "El documento "+strconv.FormatInt(ajuste, 10)+" no es una transferencia.")

	client.WithToken(admin).Get("/api/pedido/999999/pdf").AssertStatus(404).AssertJSONPath("message", "No existe el pedido 999999")
	soloVe := token(t, conUsuario(t, ctx, "Vendedor PDF", [2]string{"fact.pedidos", "ver"}))
	client.WithToken(soloVe).Get(ruta).AssertStatus(403).AssertJSONPath("accion", "exportar")
}

func TestPdfDeLaOrdenDeCompra(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	admin := token(t, conUsuario(t, ctx, "Administrador"))
	conEmpresaActiva(t, ctx)
	proveedor, producto := conProductoComprable(t, ctx)

	orden := client.WithToken(admin).PostJSON("/api/ordencompra", map[string]any{"proveedorId": proveedor,
		"detalle": []map[string]any{{"productoId": producto, "cantidad": 1250, "costoPresentacion": 2}}}).
		AssertStatus(201).JSON[compraPrueba]()
	r := client.WithToken(admin).Get("/api/ordencompra/" + strconv.FormatInt(orden.ID, 10) + "/pdf")
	assertPdf(t, r.Status, r.Header, r.Body, "orden-compra-"+orden.Numero+".pdf",
		"ORDEN DE COMPRA", "PROVEEDOR: Molino", "RUC/DNI: 20123456789", "CÓDIGO", "COSTO", "1,250 2.00 2,500.00",
		"SON: DOS MIL QUINIENTOS CON 00/100 SOLES")

}

func TestPdfDelComprobanteConQrYAvisoDePrueba(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	conEmpresaActiva(t, ctx)
	id, err := db.Exec(ctx, `insert into ComprobantesElectronicos (Tipo, Serie, Numero, FechaEmision, ClienteTipoDoc,
		ClienteDocumento, ClienteNombre, Moneda, OpGravada, OpExonerada, Igv, Total, DetalleJson, Estado, NombreArchivo,
		Hash, QrInfo, XmlFirmado, Entorno, FechaCreacion, TokenPublico)
		values ('03', 'B001', 7, '2026-11-08', '1', '79490360', 'PRUEBA DOBLE', 'PEN', 0, 35.5, 0, 35.5,
		'[{"descripcion":"CAMANEJO - Bolsa 5 kg","cantidad":1,"precio":35.5,"afectoIgv":false}]', 'ACEPTADO',
		'x', 'HASHPDF=', 'x', '<x/>', 'beta', utc_timestamp(6), 'tokpdf')`)
	if err != nil {
		t.Fatal(err)
	}
	nuevo, err := id.LastInsertId()
	if err != nil {
		t.Fatal(err)
	}
	for formato, nombre := range map[string]string{"a4": "boleta-B001-00000007.pdf", "ticket": "boleta-B001-00000007-ticket.pdf"} {
		contenido, archivo, err := servicios.PdfComprobante(ctx, nuevo, formato)
		if err != nil {
			t.Fatal(err)
		}
		if archivo != nombre {
			t.Fatalf("nombre = %q, quiere %q", archivo, nombre)
		}
		texto := textoPdf(t, string(contenido))
		for _, f := range []string{"BOLETA DE VENTA ELECTRÓNICA", "B001-00000007", "COMPROBANTE DE PRUEBA — SIN VALIDEZ TRIBUTARIA",
			"Hash: HASHPDF=", "TREINTA Y CINCO CON 50/100 SOLES", "Consulte su validez en sunat.gob.pe"} {
			if !strings.Contains(texto, f) {
				t.Fatalf("%s: falta %q en:\n%s", formato, f, texto)
			}
		}
	}
	if _, _, err := servicios.PdfComprobante(ctx, 999999, "a4"); err == nil {
		t.Fatal("un comprobante que no existe debería fallar")
	}
}
