// Package tiemporeal es el hub /hubs/cambios: cuando alguien guarda algo en una PC, el resto se entera sin
// recargar. Habla el protocolo JSON de SignalR (el de CambiosHub en .NET), así el panel y la app móvil se
// conectan con el mismo cliente @microsoft/signalr / signalr_netcore de siempre.
//
// El hub no expone métodos: solo recibe conexiones y les empuja el evento "cambio".
package tiemporeal

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"log/slog"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/coder/websocket"

	"app/sesion"
)

// separador cierra cada mensaje del protocolo de SignalR.
const separador = '\x1e'

const (
	tipoInvocacion = 1
	tipoPing       = 6
	tipoCierre     = 7
)

// Cambio es lo que recibe connection.on("cambio", …) en el panel.
type Cambio struct {
	Modulo string `json:"modulo"`
	Accion string `json:"accion"`
	Datos  any    `json:"datos"`
	Fecha  string `json:"fecha"`
}

var hub = struct {
	sync.Mutex
	clientes map[*cliente]struct{}
}{clientes: map[*cliente]struct{}{}}

type cliente struct {
	salida chan []byte
}

// Avisar empuja el cambio a todas las PCs conectadas. Es informativo: nunca falla ni bloquea la operación
// que ya se guardó.
func Avisar(modulo, accion string, datos any) {
	difundir(Cambio{Modulo: modulo, Accion: accion, Datos: datos, Fecha: time.Now().UTC().Format(time.RFC3339Nano)})
}

func difundir(c Cambio) {
	mensaje, err := json.Marshal(map[string]any{"type": tipoInvocacion, "target": "cambio", "arguments": []any{c}})
	if err != nil {
		return
	}
	mensaje = append(mensaje, separador)

	hub.Lock()
	defer hub.Unlock()
	for cl := range hub.clientes {
		select {
		case cl.salida <- mensaje:
		default: // un cliente lento no frena a los demás; se pierde este aviso, no la conexión
		}
	}
}

// Negociar es POST /hubs/cambios/negotiate: el cliente pregunta cómo conectarse y se le ofrece WebSocket.
func Negociar(w http.ResponseWriter, r *http.Request) {
	if !autenticado(r) {
		http.Error(w, "", http.StatusUnauthorized)
		return
	}
	iniciarRelevo()

	id := aleatorio()
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{
		"negotiateVersion": 1,
		"connectionId":     id,
		"connectionToken":  id,
		"availableTransports": []any{
			map[string]any{"transport": "WebSockets", "transferFormats": []string{"Text", "Binary"}},
		},
	})
}

// Conectar es GET /hubs/cambios: la conexión WebSocket que queda abierta recibiendo avisos.
func Conectar(w http.ResponseWriter, r *http.Request) {
	if !autenticado(r) {
		http.Error(w, "", http.StatusUnauthorized)
		return
	}
	conn, err := websocket.Accept(w, r, &websocket.AcceptOptions{InsecureSkipVerify: true})
	if err != nil {
		return
	}
	defer conn.CloseNow()

	ctx := r.Context()
	if err := saludo(ctx, conn); err != nil {
		return
	}

	cl := &cliente{salida: make(chan []byte, 64)}
	hub.Lock()
	hub.clientes[cl] = struct{}{}
	hub.Unlock()
	defer func() {
		hub.Lock()
		delete(hub.clientes, cl)
		hub.Unlock()
	}()

	// Lo que manda el cliente (pings, cierre) se lee aparte; al cortarse la lectura termina la conexión.
	ctx, cancelar := context.WithCancel(ctx)
	defer cancelar()
	go func() {
		defer cancelar()
		for {
			_, datos, err := conn.Read(ctx)
			if err != nil || strings.Contains(string(datos), `"type":7`) {
				return
			}
		}
	}()

	ping := time.NewTicker(15 * time.Second)
	defer ping.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case mensaje := <-cl.salida:
			if conn.Write(ctx, websocket.MessageText, mensaje) != nil {
				return
			}
		case <-ping.C:
			if conn.Write(ctx, websocket.MessageText, []byte(`{"type":6}`+string(separador))) != nil {
				return
			}
		}
	}
}

// saludo es el handshake de SignalR: el cliente pide el protocolo JSON y se le responde "{}" si es ese.
func saludo(ctx context.Context, conn *websocket.Conn) error {
	ctx, cancelar := context.WithTimeout(ctx, 15*time.Second)
	defer cancelar()
	_, datos, err := conn.Read(ctx)
	if err != nil {
		return err
	}
	var pedido struct {
		Protocol string `json:"protocol"`
	}
	_ = json.Unmarshal([]byte(strings.TrimRight(string(datos), string(separador))), &pedido)
	if pedido.Protocol != "json" {
		_ = conn.Write(ctx, websocket.MessageText, []byte(`{"error":"Solo se admite el protocolo json."}`+string(separador)))
		return errSinProtocolo
	}
	return conn.Write(ctx, websocket.MessageText, []byte("{}"+string(separador)))
}

var errSinProtocolo = &errorTexto{"protocolo no admitido"}

type errorTexto struct{ s string }

func (e *errorTexto) Error() string { return e.s }

// autenticado acepta el token por cabecera o, como manda SignalR al abrir el WebSocket, por query string.
func autenticado(r *http.Request) bool {
	token := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
	if token == "" {
		token = r.URL.Query().Get("access_token")
	}
	_, err := sesion.Validar(token)
	return err == nil
}

func aleatorio() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

func registrar(msg string, args ...any) { slog.Info(msg, args...) }
