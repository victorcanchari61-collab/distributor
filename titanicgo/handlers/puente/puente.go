// Package puente reenvía al backend .NET lo que todavía no está migrado a Go.
//
// Mientras dure la migración, el panel llama a /api, /hubs y /uploads como siempre. Las rutas que ya
// existen en Go las atiende Go (la más específica gana); el resto pasa por aquí hacia .NET, así que el
// panel funciona completo desde el primer día y cada módulo se migra sin cortar nada.
package puente

import (
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
)

// DotNet es el proxy hacia el backend .NET. DOTNET_URL lo cambia; por defecto, el de desarrollo.
//
// 127.0.0.1 y no localhost: en Windows, localhost prueba primero IPv6 y pierde ~200 ms por petición.
var DotNet http.Handler = nuevo(os.Getenv("DOTNET_URL"))

func nuevo(destino string) http.Handler {
	if destino == "" {
		destino = "http://127.0.0.1:5220"
	}
	u, err := url.Parse(destino)
	if err != nil {
		panic("DOTNET_URL inválida: " + err.Error())
	}

	proxy := httputil.NewSingleHostReverseProxy(u)
	// -1: manda cada trozo apenas llega, para que no se atasquen las respuestas largas (PDF, Excel).
	proxy.FlushInterval = -1
	proxy.ErrorHandler = func(w http.ResponseWriter, _ *http.Request, _ error) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadGateway)
		_, _ = w.Write([]byte(`{"statusCode":502,"message":"El backend .NET no responde."}`))
	}

	return proxy
}
