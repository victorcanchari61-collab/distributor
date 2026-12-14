package feature_test

import (
	"bytes"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/textproto"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"go.laravel.com/webtest"

	"app/servicios"
	"app/tests"
)

type flotaCreado struct {
	ID int64 `json:"id"`
}

func TestFlotaTiposVehiculosYConductores(t *testing.T) {
	client := tests.New(t)
	api := client.WithToken(token(t, conUsuario(t, client.Context(), "Administrador")))

	api.PostJSON("/api/tipovehiculo", map[string]any{"nombre": "  "}).
		AssertStatus(400).AssertJSONPath("message", "Ponle un nombre al tipo de vehículo")
	tipo := api.PostJSON("/api/tipovehiculo", map[string]any{"nombre": " Camión ", "capacidadKgReferencia": 3500}).
		AssertStatus(201).AssertJSONPath("nombre", "Camión").AssertJSONPath("activo", true).
		AssertJSONPath("vehiculos", 0).JSON[flotaCreado]()
	api.PostJSON("/api/tipovehiculo", map[string]any{"nombre": "Camión"}).
		AssertStatus(409).AssertJSONPath("message", "Ya existe un tipo de vehículo con ese nombre")
	api.PutJSON("/api/tipovehiculo/999", map[string]any{"nombre": "X"}).
		AssertStatus(404).AssertJSONPath("message", "Tipo de vehículo no encontrado")

	hoy := time.Now().UTC()
	conductor := api.PostJSON("/api/conductor", map[string]any{"nombre": " Juan ", "documento": " 123 ",
		"licenciaVence": hoy.AddDate(0, 0, -1).Format("2006-01-02")}).
		AssertStatus(201).AssertJSONPath("nombre", "Juan").AssertJSONPath("documento", "123").
		AssertJSONPath("estadoDocumentos", "vencido").AssertJSONPath("vencimientos.0.diasRestantes", -1).
		JSON[flotaCreado]()
	api.PostJSON("/api/conductor", map[string]any{"nombre": "Otro", "documento": "123"}).
		AssertStatus(409).AssertJSONPath("message", "Ya hay un conductor con el documento 123")
	api.PostJSON("/api/conductor", map[string]any{"nombre": "Otro"}).
		AssertStatus(400).AssertJSONPath("message", "El documento es obligatorio")

	api.PostJSON("/api/vehiculo", map[string]any{"placa": "abc 123", "tipoVehiculoId": 999}).
		AssertStatus(400).AssertJSONPath("message", "Elige el tipo de vehículo")
	api.PostJSON("/api/vehiculo", map[string]any{"placa": "abc 123", "tipoVehiculoId": tipo.ID, "conductorId": 999}).
		AssertStatus(400).AssertJSONPath("message", "El conductor elegido no existe")
	vehiculo := api.PostJSON("/api/vehiculo", map[string]any{"placa": " abc 123", "tipoVehiculoId": tipo.ID,
		"conductorId": conductor.ID, "soatVence": hoy.AddDate(0, 0, 10).Format("2006-01-02")}).
		AssertStatus(201).AssertJSONPath("placa", "ABC123").AssertJSONPath("tipoVehiculo", "Camión").
		AssertJSONPath("conductor", "Juan").AssertJSONPath("vencimientos.0.estado", "porVencer").
		AssertJSONPath("vencimientos.1.estado", "sinFecha").AssertJSONPath("vencimientos.1.vence", nil).
		AssertJSONPath("estadoDocumentos", "porVencer").JSON[flotaCreado]()
	api.PostJSON("/api/vehiculo", map[string]any{"placa": "ABC123", "tipoVehiculoId": tipo.ID}).
		AssertStatus(409).AssertJSONPath("message", "Ya hay un vehículo con la placa ABC123")

	api.GetJSON("/api/vehiculo/resumen").AssertOK().AssertJSONPath("vehiculos", 1).AssertJSONPath("porVencer", 1)
	api.GetJSON("/api/conductor/resumen").AssertOK().AssertJSONPath("conLicenciaVencida", 1)
	api.GetJSON("/api/conductor/"+strconv.FormatInt(conductor.ID, 10)).AssertOK().AssertJSONPath("vehiculos.0", "ABC123")
	api.GetJSON("/api/tipovehiculo").AssertOK().AssertJSONPath("0.vehiculos", 1)

	api.PutJSON("/api/vehiculo/"+strconv.FormatInt(vehiculo.ID, 10), map[string]any{"placa": "xyz-9", "tipoVehiculoId": tipo.ID, "activo": false}).
		AssertOK().AssertJSONPath("placa", "XYZ-9").AssertJSONPath("activo", false).AssertJSONPath("conductor", nil)
}

func TestFlotaRecorridoConservaElOrdenDeLaSemana(t *testing.T) {
	client := tests.New(t)
	api := client.WithToken(token(t, conUsuario(t, client.Context(), "Administrador")))

	tipo := api.PostJSON("/api/tipovehiculo", map[string]any{"nombre": "Furgón"}).AssertStatus(201).JSON[flotaCreado]()
	v := api.PostJSON("/api/vehiculo", map[string]any{"placa": "R1", "tipoVehiculoId": tipo.ID}).AssertStatus(201).JSON[flotaCreado]()
	ruta := api.PostJSON("/api/ruta", map[string]any{"nombre": "Centro"}).AssertStatus(201).JSON[flotaCreado]()
	recorrido := "/api/vehiculo/" + strconv.FormatInt(v.ID, 10) + "/recorrido"

	api.GetJSON("/api/vehiculo/999/recorrido").AssertStatus(404).AssertJSONPath("message", "No existe el vehículo 999")
	api.PutJSON(recorrido, map[string]any{"dias": map[string]any{"feriado": []int64{ruta.ID}}}).
		AssertStatus(400).AssertJSONPath("message", "'feriado' no es un día de la semana")
	api.PutJSON(recorrido, map[string]any{"dias": map[string]any{"lunes": []int64{999}}}).
		AssertStatus(400).AssertJSONPath("message", "Alguna de las rutas elegidas no existe")

	cuerpo := `{"dias":{"sábado":[` + strconv.FormatInt(ruta.ID, 10) + `],"Miércoles":[0,` + strconv.FormatInt(ruta.ID, 10) + `,` +
		strconv.FormatInt(ruta.ID, 10) + `],"domingo":[]}}`
	pedido := httptest.NewRequest(http.MethodPut, recorrido, strings.NewReader(cuerpo))
	pedido.Header.Set("Content-Type", "application/json")
	pedido.Header.Set("Accept", "application/json")
	res := api.Do(pedido).AssertOK()
	esperado := `{"vehiculoId":` + strconv.FormatInt(v.ID, 10) + `,"dias":{"MIERCOLES":[` + strconv.FormatInt(ruta.ID, 10) +
		`],"SABADO":[` + strconv.FormatInt(ruta.ID, 10) + `]}}`
	if got := strings.TrimSpace(res.Body); got != esperado {
		t.Fatalf("recorrido:\n got %s\nwant %s", got, esperado)
	}
	api.PutJSON(recorrido, map[string]any{"dias": map[string]any{}}).AssertOK().AssertJSONPath("dias", map[string]any{})
}

func TestSubirImagen(t *testing.T) {
	client := tests.New(t)
	servicios.ArchivosDirectorio = t.TempDir()
	sinPermisos := client.WithToken(token(t, conUsuario(t, client.Context(), "Sin permisos")))

	subir := func(nombre, tipo string, contenido []byte, carpeta string) *webtest.Response {
		var cuerpo bytes.Buffer
		form := multipart.NewWriter(&cuerpo)
		cabecera := textproto.MIMEHeader{}
		cabecera.Set("Content-Disposition", `form-data; name="archivo"; filename="`+nombre+`"`)
		cabecera.Set("Content-Type", tipo)
		parte, _ := form.CreatePart(cabecera)
		parte.Write(contenido)
		form.Close()
		pedido := httptest.NewRequest(http.MethodPost, "/api/archivo/imagen?carpeta="+carpeta, &cuerpo)
		pedido.Header.Set("Content-Type", form.FormDataContentType())
		pedido.Header.Set("Accept", "application/json")
		return sinPermisos.Do(pedido)
	}

	png := []byte("\x89PNG\r\n\x1a\nfalso")
	subir("foto.gif", "image/gif", png, "vehiculos").AssertStatus(400).
		AssertJSONPath("message", "Solo se aceptan imágenes JPG, PNG o WEBP")
	// Un ejecutable renombrado a .png no pasa aunque el navegador diga que es una imagen.
	subir("foto.png", "image/png", []byte("MZ\x90\x00programa"), "vehiculos").AssertStatus(400).
		AssertJSONPath("message", "El archivo no parece una imagen")
	subir("foto.png", "image/png", nil, "vehiculos").AssertStatus(400).AssertJSONPath("message", "No llegó ningún archivo")

	subido := subir("Foto.PNG", "image/png", png, "../otra").AssertOK().JSON[struct {
		Ruta string `json:"ruta"`
	}]()
	if !strings.HasPrefix(subido.Ruta, "/uploads/general/") || !strings.HasSuffix(subido.Ruta, ".png") ||
		len(strings.TrimSuffix(strings.TrimPrefix(subido.Ruta, "/uploads/general/"), ".png")) != 32 {
		t.Fatalf("ruta inesperada %q", subido.Ruta)
	}
	guardado, err := os.ReadFile(filepath.Join(servicios.ArchivosDirectorio, "general", filepath.Base(subido.Ruta)))
	if err != nil || !bytes.Equal(guardado, png) {
		t.Fatalf("el archivo no quedó guardado: %v", err)
	}
}
