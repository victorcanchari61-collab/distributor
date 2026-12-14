package servicios

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"strings"
	"time"
	"unicode"

	"app/support/errores"
)

// La consulta de RUC y DNI va contra apisperu desde el servidor: el token es una credencial y en el navegador
// quedaría a la vista de cualquiera.

type ConsultaRucRespuesta struct {
	Ruc             string  `json:"ruc"`
	RazonSocial     string  `json:"razonSocial"`
	NombreComercial *string `json:"nombreComercial"`
	Direccion       *string `json:"direccion"`
	Departamento    *string `json:"departamento"`
	Provincia       *string `json:"provincia"`
	Distrito        *string `json:"distrito"`
	Estado          *string `json:"estado"`
	Condicion       *string `json:"condicion"`
}

type ConsultaDniRespuesta struct {
	Dni             string `json:"dni"`
	Nombres         string `json:"nombres"`
	ApellidoPaterno string `json:"apellidoPaterno"`
	ApellidoMaterno string `json:"apellidoMaterno"`
	NombreCompleto  string `json:"nombreCompleto"`
}

var (
	rucValido       = regexp.MustCompile(`^[0-9]{11}$`)
	dniValido       = regexp.MustCompile(`^[0-9]{8}$`)
	clienteConsulta = &http.Client{Timeout: 15 * time.Second}
)

func ConsultarRuc(ctx context.Context, ruc string) (ConsultaRucRespuesta, error) {
	if !rucValido.MatchString(ruc) {
		return ConsultaRucRespuesta{}, errores.Invalido("El RUC debe tener 11 dígitos")
	}
	raiz, err := consultarApisPeru(ctx, "ruc/"+ruc, "RUC")
	if err != nil {
		return ConsultaRucRespuesta{}, err
	}
	return ConsultaRucRespuesta{
		Ruc:             valorO(consultaTexto(raiz, "ruc"), ruc),
		RazonSocial:     valorO(consultaTexto(raiz, "razonSocial"), ""),
		NombreComercial: consultaTexto(raiz, "nombreComercial"),
		Direccion:       consultaTexto(raiz, "direccion"),
		Departamento:    capitalizar(consultaTexto(raiz, "departamento")),
		Provincia:       capitalizar(consultaTexto(raiz, "provincia")),
		Distrito:        capitalizar(consultaTexto(raiz, "distrito")),
		Estado:          consultaTexto(raiz, "estado"),
		Condicion:       consultaTexto(raiz, "condicion"),
	}, nil
}

func ConsultarDni(ctx context.Context, dni string) (ConsultaDniRespuesta, error) {
	if !dniValido.MatchString(dni) {
		return ConsultaDniRespuesta{}, errores.Invalido("El DNI debe tener 8 dígitos")
	}
	raiz, err := consultarApisPeru(ctx, "dni/"+dni, "DNI")
	if err != nil {
		return ConsultaDniRespuesta{}, err
	}
	nombres := valorO(consultaTexto(raiz, "nombres"), "")
	paterno := valorO(consultaTexto(raiz, "apellidoPaterno"), "")
	materno := valorO(consultaTexto(raiz, "apellidoMaterno"), "")
	partes := make([]string, 0, 3)
	for _, p := range []string{nombres, paterno, materno} {
		if strings.TrimSpace(p) != "" {
			partes = append(partes, p)
		}
	}
	return ConsultaDniRespuesta{
		Dni:             valorO(consultaTexto(raiz, "dni"), dni),
		Nombres:         nombres,
		ApellidoPaterno: paterno,
		ApellidoMaterno: materno,
		NombreCompleto:  strings.Join(partes, " "),
	}, nil
}

// consultarApisPeru devuelve el JSON ya validado. Cuando no encuentra el documento apisperu responde 200 con
// {"success": false}, así que no basta con mirar el código HTTP.
func consultarApisPeru(ctx context.Context, ruta, tipo string) (map[string]json.RawMessage, error) {
	token := strings.TrimSpace(os.Getenv("APISPERU_TOKEN"))
	if token == "" {
		return nil, &errores.App{Status: http.StatusServiceUnavailable, Mensaje: "La consulta en línea no está configurada"}
	}
	base := strings.TrimSpace(os.Getenv("APISPERU_URL"))
	if base == "" {
		base = "https://dniruc.apisperu.com/api/v1/"
	}
	direccion := strings.TrimRight(base, "/") + "/" + ruta + "?token=" + url.QueryEscape(token)

	pedido, err := http.NewRequestWithContext(ctx, http.MethodGet, direccion, nil)
	if err != nil {
		return nil, err
	}
	respuesta, err := clienteConsulta.Do(pedido)
	if err != nil {
		slog.Warn("No se pudo contactar al servicio de consulta", "tipo", tipo, "error", sinToken(err.Error(), token))
		return nil, &errores.App{Status: http.StatusServiceUnavailable,
			Mensaje: fmt.Sprintf("No pudimos consultar el %s en línea. Inténtalo de nuevo o ingresa los datos a mano", tipo)}
	}
	defer respuesta.Body.Close()
	cuerpo, err := io.ReadAll(respuesta.Body)
	if err != nil {
		return nil, err
	}
	if respuesta.StatusCode < 200 || respuesta.StatusCode > 299 {
		slog.Warn("La consulta respondió con error", "tipo", tipo, "codigo", respuesta.StatusCode, "cuerpo", string(cuerpo))
		return nil, &errores.App{Status: http.StatusServiceUnavailable,
			Mensaje: fmt.Sprintf("El servicio de consulta de %s no está disponible", tipo)}
	}
	var raiz map[string]json.RawMessage
	if err := json.Unmarshal(cuerpo, &raiz); err != nil {
		return nil, fmt.Errorf("respuesta de consulta de %s ilegible: %w", tipo, err)
	}
	if exito, ok := raiz["success"]; ok && strings.TrimSpace(string(exito)) == "false" {
		return nil, errores.NoEncontrado("No encontramos ningún %s con ese número", tipo)
	}
	return raiz, nil
}

func sinToken(texto, token string) string {
	return strings.ReplaceAll(texto, url.QueryEscape(token), "***")
}

func consultaTexto(raiz map[string]json.RawMessage, propiedad string) *string {
	crudo, ok := raiz[propiedad]
	if !ok {
		return nil
	}
	var texto string
	if json.Unmarshal(crudo, &texto) != nil || strings.TrimSpace(texto) == "" {
		return nil
	}
	texto = strings.TrimSpace(texto)
	return &texto
}

func valorO(s *string, siNo string) string {
	if s == nil {
		return siNo
	}
	return *s
}

// capitalizar deja "LIMA" como "Lima": SUNAT devuelve todo en mayúsculas.
func capitalizar(texto *string) *string {
	if texto == nil {
		return nil
	}
	palabras := strings.FieldsFunc(*texto, func(r rune) bool { return r == ' ' })
	for i, p := range palabras {
		runas := []rune(p)
		if len(runas) == 1 {
			palabras[i] = strings.ToUpper(p)
			continue
		}
		palabras[i] = string(unicode.ToUpper(runas[0])) + strings.ToLower(string(runas[1:]))
	}
	resultado := strings.Join(palabras, " ")
	return &resultado
}
