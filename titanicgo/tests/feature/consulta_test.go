package feature_test

import (
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"app/tests"
)

// apisPeruFalso imita a apisperu: 200 con {"success": false} cuando no encuentra el documento.
func apisPeruFalso(t *testing.T, pedidos *atomic.Int32) {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		pedidos.Add(1)
		if r.URL.Query().Get("token") != "token-de-prueba" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/api/v1/ruc/20100000001":
			w.Write([]byte(`{"ruc":"20100000001","razonSocial":" EMPRESA DE PRUEBA S.A.C. ","nombreComercial":"-",` +
				`"direccion":"AV. SIEMPRE VIVA 123","departamento":"LIMA","provincia":"LIMA","distrito":"SAN JUAN DE LURIGANCHO",` +
				`"estado":"ACTIVO","condicion":"HABIDO","telefonos":[]}`))
		case "/api/v1/ruc/20100000002":
			w.Write([]byte(`{"ruc":"20100000002","razonSocial":"OTRA","departamento":"","distrito":null}`))
		case "/api/v1/dni/12345678":
			w.Write([]byte(`{"success":true,"dni":"12345678","nombres":"ANA MARIA","apellidoPaterno":"PEREZ","apellidoMaterno":""}`))
		case "/api/v1/ruc/20100000009":
			w.WriteHeader(http.StatusInternalServerError)
		default:
			w.Write([]byte(`{"success":false,"message":"No se encontraron resultados."}`))
		}
	}))
	t.Cleanup(srv.Close)
	t.Setenv("APISPERU_URL", srv.URL+"/api/v1/")
	t.Setenv("APISPERU_TOKEN", "token-de-prueba")
}

func TestConsultaRucYDni(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	var pedidos atomic.Int32
	apisPeruFalso(t, &pedidos)
	tk := token(t, conUsuario(t, ctx, "Vendedor"))

	client.Get("/api/consulta/ruc/20100000001").AssertUnauthorized()

	client.WithToken(tk).Get("/api/consulta/ruc/20100000001").AssertOK().
		AssertSee(`{"ruc":"20100000001","razonSocial":"EMPRESA DE PRUEBA S.A.C.","nombreComercial":"-",` +
			`"direccion":"AV. SIEMPRE VIVA 123","departamento":"Lima","provincia":"Lima","distrito":"San Juan De Lurigancho",` +
			`"estado":"ACTIVO","condicion":"HABIDO"}`)
	client.WithToken(tk).Get("/api/consulta/ruc/20100000002").AssertOK().
		AssertJSONPath("departamento", nil).AssertJSONPath("distrito", nil).AssertJSONPath("direccion", nil)
	client.WithToken(tk).Get("/api/consulta/dni/12345678").AssertOK().
		AssertSee(`{"dni":"12345678","nombres":"ANA MARIA","apellidoPaterno":"PEREZ","apellidoMaterno":"","nombreCompleto":"ANA MARIA PEREZ"}`)

	client.WithToken(tk).Get("/api/consulta/ruc/123").AssertStatus(400).
		AssertJSONPath("message", "El RUC debe tener 11 dígitos")
	client.WithToken(tk).Get("/api/consulta/dni/1234567a").AssertStatus(400).
		AssertJSONPath("message", "El DNI debe tener 8 dígitos")
	client.WithToken(tk).Get("/api/consulta/ruc/20999999999").AssertNotFound().
		AssertJSONPath("message", "No encontramos ningún RUC con ese número")
	client.WithToken(tk).Get("/api/consulta/ruc/20100000009").AssertStatus(503).
		AssertJSONPath("message", "El servicio de consulta de RUC no está disponible")

	if pedidos.Load() != 5 {
		t.Fatalf("el proveedor falso recibió %d pedidos, se esperaban 5", pedidos.Load())
	}

	t.Setenv("APISPERU_TOKEN", "")
	client.WithToken(tk).Get("/api/consulta/dni/12345678").AssertStatus(503).
		AssertJSONPath("message", "La consulta en línea no está configurada")

	t.Setenv("APISPERU_TOKEN", "token-de-prueba")
	t.Setenv("APISPERU_URL", "http://127.0.0.1:1/")
	client.WithToken(tk).Get("/api/consulta/dni/12345678").AssertStatus(503).
		AssertJSONPath("message", "No pudimos consultar el DNI en línea. Inténtalo de nuevo o ingresa los datos a mano")
}
