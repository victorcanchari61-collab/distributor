package tiemporeal

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/coder/websocket"

	"app/sesion"
)

var relevo sync.Once

// iniciarRelevo escucha el hub de .NET y reenvía sus avisos a las PCs conectadas aquí. Mientras convivan los
// dos backends, lo que todavía se guarda en .NET también avisa en tiempo real. Se va cuando .NET se apague.
func iniciarRelevo() {
	destino := os.Getenv("DOTNET_URL")
	if destino == "" {
		destino = "http://127.0.0.1:5220"
	}
	relevo.Do(func() { go escucharDotNet(destino) })
}

func escucharDotNet(base string) {
	espera := time.Second
	for {
		inicio := time.Now()
		if err := conectarDotNet(base); err != nil {
			registrar("Relevo de tiempo real con .NET caído", "error", err)
		}
		if time.Since(inicio) > time.Minute {
			espera = time.Second
		}
		time.Sleep(espera)
		espera = min(espera*2, 30*time.Second)
	}
}

func conectarDotNet(base string) error {
	token, err := sesion.EmitirServicio()
	if err != nil {
		return err
	}
	ctx := context.Background()
	ws := strings.Replace(base, "http", "ws", 1) + "/hubs/cambios?access_token=" + url.QueryEscape(token)
	conn, _, err := websocket.Dial(ctx, ws, &websocket.DialOptions{HTTPHeader: http.Header{}})
	if err != nil {
		return err
	}
	defer conn.CloseNow()
	conn.SetReadLimit(4 << 20)

	if err := conn.Write(ctx, websocket.MessageText, []byte(`{"protocol":"json","version":1}`+string(separador))); err != nil {
		return err
	}
	registrar("Relevo de tiempo real conectado al hub de .NET")

	for {
		_, datos, err := conn.Read(ctx)
		if err != nil {
			return err
		}
		for _, parte := range strings.Split(string(datos), string(separador)) {
			var m struct {
				Type      int      `json:"type"`
				Target    string   `json:"target"`
				Arguments []Cambio `json:"arguments"`
			}
			if parte == "" || json.Unmarshal([]byte(parte), &m) != nil {
				continue
			}
			switch {
			case m.Type == tipoInvocacion && m.Target == "cambio" && len(m.Arguments) == 1:
				difundir(m.Arguments[0])
			case m.Type == tipoPing:
				_ = conn.Write(ctx, websocket.MessageText, []byte(`{"type":6}`+string(separador)))
			}
		}
	}
}
