package feature_test

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/models"
	"app/servicios"
	"app/support/net"
	"app/tests"
)

// Credenciales públicas de SUNAT BETA: no son de ninguna empresa real.
const (
	betaRuc     = "20000000001"
	betaUsuario = "MODDATOS"
	betaClave   = "moddatos"
)

type empresaPrueba struct {
	ID            int64  `json:"id"`
	Activa        bool   `json:"activa"`
	TieneClaveSol bool   `json:"tieneClaveSol"`
	SitioWeb      string `json:"sitioWeb"`
}

type comprobantePrueba struct {
	ID             int64   `json:"id"`
	Tipo           string  `json:"tipo"`
	NumeroCompleto string  `json:"numeroCompleto"`
	NotaVentaID    *int64  `json:"notaVentaId"`
	Estado         string  `json:"estado"`
	CodigoSunat    *string `json:"codigoSunat"`
	MensajeSunat   *string `json:"mensajeSunat"`
	TieneCdr       bool    `json:"tieneCdr"`
	Entorno        string  `json:"entorno"`
	BajaEstado     *string `json:"bajaEstado"`
	BajaMensaje    *string `json:"bajaMensaje"`
}

func certificadoDePrueba(t *testing.T) string {
	t.Helper()
	pem, err := os.ReadFile(filepath.Join("..", "..", "sunat", "testdata", "certificado_prueba.pem"))
	if err != nil {
		t.Fatal(err)
	}
	return string(pem)
}

// conEmpresaBeta registra la empresa de prueba de SUNAT BETA con el certificado autofirmado y sus series.
func conEmpresaBeta(t *testing.T, client *laraveltest.Client, admin string) int64 {
	t.Helper()
	e := client.WithToken(admin).PostJSON("/api/empresa", map[string]any{"razonSocial": "EMPRESA DE PRUEBA S.A.C.",
		"nombreComercial": "PRUEBA", "ruc": betaRuc, "direccion": "AV. LOS PINOS 123", "departamento": "LIMA", "provincia": "LIMA",
		"distrito": "LIMA", "ubigeo": "150101", "usuarioSol": betaUsuario, "claveSol": betaClave, "modoPrueba": true}).
		AssertStatus(201).AssertJSONPath("activa", true).JSON[empresaPrueba]()
	ruta := "/api/empresa/" + strconv.FormatInt(e.ID, 10)
	client.WithToken(admin).PostJSON(ruta+"/certificado", map[string]any{"certificado": certificadoDePrueba(t)}).
		AssertOK().AssertJSONPath("empresa.tieneCertificado", true)
	client.WithToken(admin).PostJSON(ruta+"/series/estandar", nil).AssertOK().AssertJSONCount("", 6)
	return e.ID
}

func TestEmpresaSeCreaActivaYNuncaDevuelveSusSecretos(t *testing.T) {
	t.Setenv("FACTURACION_CLAVE_CIFRADO", "clave-de-prueba-de-los-tests")
	client := tests.New(t)
	admin := token(t, conUsuario(t, client.Context(), "Administrador"))

	client.WithToken(admin).PostJSON("/api/empresa", map[string]any{"ruc": "1"}).AssertStatus(400).
		AssertJSONPath("errors.0", "'Razon Social' no debería estar vacío.").
		AssertJSONPath("errors.2", "'Ruc' debe tener una longitud de 11 caracteres. Actualmente tiene 1 caracteres.")

	primera := client.WithToken(admin).PostJSON("/api/empresa", map[string]any{"razonSocial": "Primera SAC", "nombreComercial": "Primera",
		"ruc": "20111111111", "claveSol": "secreta", "sitioWeb": "primera.pe"}).AssertStatus(201).JSON[empresaPrueba]()
	if !primera.Activa || !primera.TieneClaveSol || primera.SitioWeb != "https://primera.pe" {
		t.Fatalf("la primera empresa = %+v, quiere activa, con clave y web con https", primera)
	}
	client.WithToken(admin).PostJSON("/api/empresa", map[string]any{"razonSocial": "Otra", "nombreComercial": "Otra", "ruc": "20111111111"}).
		AssertStatus(409).AssertJSONPath("message", "Ya existe una empresa con ese RUC")
	segunda := client.WithToken(admin).PostJSON("/api/empresa", map[string]any{"razonSocial": "Segunda SAC", "nombreComercial": "Segunda",
		"ruc": "20222222222"}).AssertStatus(201).AssertJSONPath("activa", false).JSON[empresaPrueba]()

	rutaPrimera := "/api/empresa/" + strconv.FormatInt(primera.ID, 10)
	rutaSegunda := "/api/empresa/" + strconv.FormatInt(segunda.ID, 10)
	client.WithToken(admin).DeleteJSON(rutaPrimera).AssertStatus(409)
	client.WithToken(admin).PatchJSON(rutaPrimera+"/deshabilitar", nil).AssertStatus(400)
	client.WithToken(admin).PatchJSON(rutaSegunda+"/activar", nil).AssertOK().AssertJSONPath("activa", true)
	client.WithToken(admin).Get("/api/empresa/activa").AssertOK().AssertJSONPath("id", segunda.ID)
	client.WithToken(admin).Get(rutaPrimera).AssertOK().AssertJSONPath("activa", false)

	// La clave vacía al editar deja la que estaba.
	client.WithToken(admin).PutJSON(rutaPrimera, map[string]any{"razonSocial": "Primera SAC", "nombreComercial": "Primera",
		"ruc": "20111111111", "claveSol": ""}).AssertOK().AssertJSONPath("tieneClaveSol", true)

	client.WithToken(admin).PostJSON(rutaPrimera+"/certificado", map[string]any{"certificado": "nada"}).AssertStatus(400).
		AssertJSONPath("message", "El archivo no parece un certificado .pem: debe traer la clave privada y el certificado")
	client.WithToken(admin).PostJSON(rutaPrimera+"/certificado", map[string]any{"certificado": certificadoDePrueba(t)}).AssertOK().
		AssertJSONPath("empresa.tieneCertificado", true)
	guardado, err := db.SelectOne[string](client.Context(), "select CertificadoPem from Empresas where Id = ?", primera.ID)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(guardado, "v1:") || strings.Contains(guardado, "BEGIN") {
		t.Fatal("el certificado no quedó cifrado en la base")
	}

	cuerpo := client.WithToken(admin).Get("/api/empresa").AssertOK().AssertJSONCount("", 2).Body
	if strings.Contains(cuerpo, "secreta") || strings.Contains(cuerpo, "v1:") || strings.Contains(cuerpo, "certificadoPem") {
		t.Fatal("el listado de empresas expone la clave SOL o el certificado")
	}

	series := rutaPrimera + "/series"
	client.WithToken(admin).PostJSON(series+"/estandar", nil).AssertOK().AssertJSONCount("", 6)
	client.WithToken(admin).PostJSON(series, map[string]any{"tipo": "01", "serie": "B002"}).AssertStatus(400).
		AssertJSONPath("message", "La serie debe empezar con F: así lo exige SUNAT para este documento")
	client.WithToken(admin).PostJSON(series, map[string]any{"tipo": "07", "serie": "FC02"}).AssertStatus(400).
		AssertJSONPath("message", "Indica si la serie corrige facturas o boletas")
	client.WithToken(admin).PostJSON(series, map[string]any{"tipo": "01", "serie": "f001"}).AssertStatus(409)
	nueva := client.WithToken(admin).PostJSON(series, map[string]any{"tipo": "01", "serie": "f002", "ultimoNumero": 7}).AssertOK().
		AssertJSONPath("serie", "F002").AssertJSONPath("ultimoNumero", 7).JSON[struct {
		ID int64 `json:"id"`
	}]()
	client.WithToken(admin).DeleteJSON(series + "/" + strconv.FormatInt(nueva.ID, 10)).AssertStatus(204)
}

func TestComprobantePideElPermisoDeSuTipoYUnaEmpresaLista(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	vendedor := token(t, conUsuario(t, ctx, "Boletas", [2]string{"fact.boletas", "ver"}, [2]string{"fact.boletas", "crear"}))
	admin := token(t, conUsuario(t, ctx, "Administrador"))

	client.WithToken(vendedor).Get("/api/comprobante?tipo=01").AssertStatus(403).
		AssertJSONPath("submodulo", "fact.facturas").AssertJSONPath("accion", "ver")
	client.WithToken(vendedor).Get("/api/comprobante").AssertOK().AssertJSONCount("", 0)
	client.WithToken(vendedor).PostJSON("/api/comprobante/emitir", map[string]any{"notaVentaId": 1, "tipo": "01"}).AssertStatus(403).
		AssertJSONPath("submodulo", "fact.facturas").AssertJSONPath("accion", "crear")
	client.WithToken(admin).PostJSON("/api/comprobante/emitir", map[string]any{"notaVentaId": 1, "tipo": "05"}).AssertStatus(400).
		AssertJSONPath("message", "Tipo de comprobante no válido")
	client.WithToken(admin).Get("/api/comprobante/99").AssertStatus(404).AssertJSONPath("message", "No existe el comprobante 99")

	usuario := conUsuario(t, ctx, "Cajero")
	almacen, producto, cliente, _, _ := conTiendaParaVender(t, ctx, "C", usuario.ID)
	venta := client.WithToken(admin).PostJSON("/api/notaventa", map[string]any{"clienteId": cliente, "almacenId": almacen,
		"formaPago": "CREDITO", "detalle": []map[string]any{{"productoId": producto, "cantidad": 2, "precioUnitario": 5}}}).
		AssertStatus(201).JSON[ventaPrueba]()
	client.WithToken(admin).PostJSON("/api/comprobante/emitir", map[string]any{"notaVentaId": venta.ID, "tipo": "03"}).AssertStatus(400).
		AssertJSONPath("message", "No hay una empresa activa: configúrala antes de facturar")
	client.WithToken(admin).PostJSON("/api/comprobante/emitir", map[string]any{"notaVentaId": venta.ID, "tipo": "01"}).AssertStatus(400).
		AssertJSONPath("message", "Para emitir una factura el cliente necesita un RUC de 11 dígitos")

	// Sin certificado no se firma: la venta directa que no llega a comprobante se anula y devuelve el stock.
	client.WithToken(admin).PostJSON("/api/empresa", map[string]any{"razonSocial": "Sin certificado", "nombreComercial": "SC",
		"ruc": "20333333333", "ubigeo": "150101", "usuarioSol": "U", "claveSol": "C"}).AssertStatus(201)
	client.WithToken(admin).PostJSON("/api/comprobante/emitir-directo", map[string]any{"tipo": "03", "clienteId": cliente,
		"almacenId": almacen, "formaPago": "CREDITO", "detalle": []map[string]any{{"productoId": producto, "cantidad": 1, "precioUnitario": 5}}}).
		AssertStatus(400).AssertJSONPath("message", "La empresa no tiene certificado digital. Súbelo en Configuración > Empresas")
	if got := stockEn(t, ctx, producto, almacen); got != "8" {
		t.Fatalf("stock tras la venta directa fallida = %s, quiere 8", got)
	}
}

// TestComprobanteBetaSunat emite de verdad contra SUNAT BETA (nunca producción) con la empresa y credenciales
// públicas de prueba y el certificado autofirmado: factura, boleta, nota de crédito y baja. Solo con SUNAT_BETA=1.
func TestComprobanteBetaSunat(t *testing.T) {
	if os.Getenv("SUNAT_BETA") != "1" {
		t.Skip("define SUNAT_BETA=1 para emitir contra SUNAT BETA")
	}
	t.Setenv("FACTURACION_CLAVE_CIFRADO", "clave-de-prueba-de-los-tests")
	client := tests.New(t)
	ctx := client.Context()
	usuario := conUsuario(t, ctx, "Administrador")
	admin := token(t, usuario)
	empresaID := conEmpresaBeta(t, client, admin)
	empresa, err := db.SelectOne[bool](ctx, "select ModoPrueba from Empresas where Id = ?", empresaID)
	if err != nil || !empresa {
		t.Fatal("la empresa de prueba no está en modo beta")
	}

	almacen, producto, _, _, efectivo := conTiendaParaVender(t, ctx, "B", usuario.ID)
	conClienteRuc := func(documento string) int64 {
		c := models.Cliente{Documento: documento, TipoDoc: "RUC", Nombre: "SUPERMERCADOS PERUANOS S.A.", Activo: true, FechaCreacion: net.Ahora()}
		if err := model.Create(ctx, &c); err != nil {
			t.Fatal(err)
		}
		return c.ID
	}
	cliente := conClienteRuc("20100070970")
	pausa := func() { time.Sleep(6 * time.Second) } // SUNAT BETA responde 401 a pedidos seguidos
	informe := func(nombre string, c comprobantePrueba) {
		codigo, mensaje := "", ""
		if c.CodigoSunat != nil {
			codigo = *c.CodigoSunat
		}
		if c.MensajeSunat != nil {
			mensaje = *c.MensajeSunat
		}
		t.Logf("%-14s %-10s estado=%s CDR=%q %q entorno=%s", nombre, c.NumeroCompleto, c.Estado, codigo, mensaje, c.Entorno)
		if c.Entorno != "beta" {
			t.Fatalf("%s salió al entorno %q", nombre, c.Entorno)
		}
	}

	venta := client.WithToken(admin).PostJSON("/api/notaventa", map[string]any{"clienteId": cliente, "almacenId": almacen,
		"pagos":   []map[string]any{{"metodoPagoId": efectivo, "monto": 15}},
		"detalle": []map[string]any{{"productoId": producto, "cantidad": 3, "precioUnitario": 5}}}).AssertStatus(201).JSON[ventaPrueba]()
	factura := client.WithToken(admin).PostJSON("/api/comprobante/emitir", map[string]any{"notaVentaId": venta.ID, "tipo": "01"}).
		AssertOK().JSON[comprobantePrueba]()
	informe("factura", factura)
	if factura.Estado != servicios.CpeAceptado || !factura.TieneCdr {
		t.Fatalf("la factura no fue aceptada: %+v", factura)
	}
	client.WithToken(admin).PostJSON("/api/comprobante/emitir", map[string]any{"notaVentaId": venta.ID, "tipo": "01"}).AssertStatus(409)

	pausa()
	boleta := client.WithToken(admin).PostJSON("/api/comprobante/emitir-directo", map[string]any{"tipo": "03", "clienteId": cliente,
		"almacenId": almacen, "formaPago": "CREDITO", "detalle": []map[string]any{{"productoId": producto, "cantidad": 1, "precioUnitario": 5}}}).
		AssertOK().JSON[comprobantePrueba]()
	informe("boleta", boleta)
	if boleta.Estado != servicios.CpeAceptado {
		t.Fatalf("la boleta no fue aceptada: %+v", boleta)
	}

	// Nota de crédito de anulación total: SUNAT la acepta y la venta se anula, el stock vuelve.
	pausa()
	rutaFactura := "/api/comprobante/" + strconv.FormatInt(factura.ID, 10)
	nota := client.WithToken(admin).PostJSON(rutaFactura+"/nota", map[string]any{"tipo": "07", "codMotivo": "01", "desMotivo": "Anulación de la operación"}).
		AssertOK().JSON[comprobantePrueba]()
	informe("nota crédito", nota)
	if nota.Estado != servicios.CpeAceptado {
		t.Fatalf("la nota de crédito no fue aceptada: %+v", nota)
	}
	client.WithToken(admin).Get("/api/notaventa/"+strconv.FormatInt(venta.ID, 10)).AssertOK().AssertJSONPath("estado", models.NotaVentaAnulada)
	client.WithToken(admin).Get(rutaFactura).AssertOK().AssertJSONCount("notas", 1)

	// Baja de otra factura, emitida hoy.
	pausa()
	otra := client.WithToken(admin).PostJSON("/api/comprobante/emitir-directo", map[string]any{"tipo": "01", "clienteId": cliente,
		"almacenId": almacen, "formaPago": "CREDITO", "detalle": []map[string]any{{"productoId": producto, "cantidad": 1, "precioUnitario": 5}}}).
		AssertOK().JSON[comprobantePrueba]()
	informe("factura (baja)", otra)
	pausa()
	rutaOtra := "/api/comprobante/" + strconv.FormatInt(otra.ID, 10)
	baja := client.WithToken(admin).PostJSON(rutaOtra+"/baja", map[string]any{"motivo": "Error en los datos del cliente"}).AssertOK().
		JSON[comprobantePrueba]()
	t.Logf("baja           %-10s bajaEstado=%v mensaje=%v", baja.NumeroCompleto, deref(baja.BajaEstado), deref(baja.BajaMensaje))
	if deref(baja.BajaEstado) == servicios.BajaPendiente {
		pausa()
		baja = client.WithToken(admin).PostJSON(rutaOtra+"/baja/consultar", nil).AssertOK().JSON[comprobantePrueba]()
		t.Logf("consulta baja  %-10s bajaEstado=%v mensaje=%v", baja.NumeroCompleto, deref(baja.BajaEstado), deref(baja.BajaMensaje))
	}
	if deref(baja.BajaEstado) != servicios.BajaAceptada || baja.Estado != servicios.CpeBaja {
		t.Errorf("la baja no fue aceptada: %+v", baja)
	}
	client.WithToken(admin).Get(rutaOtra + "/cdr").AssertOK()
	client.WithToken(admin).Get(rutaOtra + "/xml").AssertOK()
}

func deref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}
